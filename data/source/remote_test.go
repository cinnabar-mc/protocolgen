package source

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"
)

// TestReadRemoteAuthenticatesCache preserves digest checks without reading bundled inputs.
func TestReadRemoteAuthenticatesCache(t *testing.T) {
	payload := []byte("synthetic remote metadata")
	digest := fmt.Sprintf("%x", sha256.Sum256(payload))
	cache := t.TempDir()
	path := filepath.Join(cache, digest)
	inputs := &Sources{Lock: Lock{Inputs: map[string]Input{
		"remote": {SHA256: digest},
		"local":  {Path: "inputs/local.json", SHA256: digest},
	}}}
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := inputs.ReadRemote(context.Background(), "remote", cache); err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("authenticated remote cache = %q, %v", got, err)
	}
	for _, name := range []string{"local", "missing"} {
		if _, err := inputs.ReadRemote(context.Background(), name, cache); err == nil {
			t.Fatalf("accepted non-remote input %q", name)
		}
	}
	if err := os.WriteFile(path, []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	requests := serveDownloads(t, func(*http.Request) io.Reader { return bytes.NewReader(payload) })
	if got, err := inputs.ReadRemote(context.Background(), "remote", cache); err != nil || !bytes.Equal(got, payload) || *requests != 1 {
		t.Fatalf("damaged cache = %q, %v after %d requests", got, err, *requests)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("cache was not repaired: %q, %v", got, err)
	}
}

func TestReadRemoteRepairsUnreadableCache(t *testing.T) {
	inputs, err := Open("")
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte("synthetic remote archive")
	input := inputs.Lock.Inputs["resource_pack"]
	input.SHA256 = fmt.Sprintf("%x", sha256.Sum256(payload))
	inputs.Lock.Inputs["resource_pack"] = input
	cache := t.TempDir()
	path := filepath.Join(cache, input.SHA256)
	if err := os.WriteFile(path, payload, 0o000); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(path); err == nil {
		t.Skip("test user can read files without read permission")
	} else if !os.IsPermission(err) {
		t.Fatal(err)
	}
	requests := serveDownloads(t, func(*http.Request) io.Reader { return bytes.NewReader(payload) })
	if got, err := inputs.Read(t.Context(), "resource_pack", cache); err != nil || !bytes.Equal(got, payload) || *requests != 1 {
		t.Fatalf("unreadable cache = %q, %v after %d requests", got, err, *requests)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("cache was not repaired: %q, %v", got, err)
	}
}

func TestReadRemoteUsesConfiguredTransport(t *testing.T) {
	inputs, err := Open("")
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte("synthetic remote archive")
	input := inputs.Lock.Inputs["resource_pack"]
	input.SHA256 = fmt.Sprintf("%x", sha256.Sum256(payload))
	inputs.Lock.Inputs["resource_pack"] = input

	// The fallback transport cannot serve this archive.
	fallback := serveDownloads(t, func(*http.Request) io.Reader { return strings.NewReader("fallback") })
	original := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
		if want := inputs.URL("resource_pack"); request.URL.String() != want {
			t.Fatalf("request URL = %q, want %q", request.URL, want)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(payload)), Request: request}, nil
	})}
	t.Cleanup(func() { http.DefaultClient = original })
	if got, err := inputs.ReadRemote(t.Context(), "resource_pack", ""); err != nil || !bytes.Equal(got, payload) || *fallback != 0 {
		t.Fatalf("download = %q, %v after %d fallback requests", got, err, *fallback)
	}
}

// TestReadRemoteSurvivesBadDownloads runs slow and stalled transfers on a fake clock.
func TestReadRemoteSurvivesBadDownloads(t *testing.T) {
	original := http.DefaultClient
	http.DefaultClient = &http.Client{Timeout: 2 * time.Minute}
	t.Cleanup(func() { http.DefaultClient = original })
	payload := []byte("synthetic remote metadata")
	complete := func(*http.Request) io.Reader { return bytes.NewReader(payload) }
	stalled := func(request *http.Request) io.Reader {
		return io.MultiReader(bytes.NewReader(payload[:5]), readerFunc(func([]byte) (int, error) {
			<-request.Context().Done()
			return 0, request.Context().Err()
		}))
	}
	slow := func(request *http.Request) io.Reader {
		body := iotest.OneByteReader(bytes.NewReader(payload))
		return readerFunc(func(p []byte) (int, error) {
			time.Sleep(50 * time.Second)
			if err := request.Context().Err(); err != nil {
				return 0, err
			}
			return body.Read(p)
		})
	}
	truncated := func(*http.Request) io.Reader { return bytes.NewReader(payload[:5]) }
	for _, test := range []struct {
		name     string
		bodies   []func(*http.Request) io.Reader
		requests int
		fails    string
	}{
		{"slow", []func(*http.Request) io.Reader{slow, slow}, 1, ""},
		{"stalled once", []func(*http.Request) io.Reader{stalled, complete}, 2, ""},
		{"truncated once", []func(*http.Request) io.Reader{truncated, complete}, 2, ""},
		{"always stalled", []func(*http.Request) io.Reader{stalled, stalled}, 2, "no data for"},
		{"always truncated", []func(*http.Request) io.Reader{truncated, truncated}, 2, "digest"},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				next := 0
				requests := serveDownloads(t, func(request *http.Request) io.Reader {
					next++
					return test.bodies[next-1](request)
				})
				digest := fmt.Sprintf("%x", sha256.Sum256(payload))
				inputs := &Sources{Lock: Lock{Inputs: map[string]Input{"remote": {SHA256: digest}}}}
				cache := t.TempDir()
				got, err := inputs.ReadRemote(t.Context(), "remote", cache)
				if (err != nil) != (test.fails != "") || err != nil && !strings.Contains(err.Error(), test.fails) || *requests != test.requests {
					t.Fatalf("download = %q, %v after %d requests", got, err, *requests)
				}
				cached, cacheErr := os.ReadFile(filepath.Join(cache, digest))
				if test.fails != "" {
					if got != nil || !os.IsNotExist(cacheErr) {
						t.Fatalf("failed download returned %q and cached %q", got, cached)
					}
				} else if !bytes.Equal(got, payload) || !bytes.Equal(cached, payload) {
					t.Fatalf("download = %q, cached %q", got, cached)
				}
			})
		})
	}
}

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(request *http.Request) (*http.Response, error) { return f(request) }

// serveDownloads answers every request in the test with body and counts them.
func serveDownloads(t *testing.T, body func(*http.Request) io.Reader) *int {
	requests := new(int)
	original := http.DefaultTransport
	http.DefaultTransport = transportFunc(func(request *http.Request) (*http.Response, error) {
		*requests++
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(body(request)), Request: request}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = original })
	return requests
}

// TestRemoteClientOmitsGeneratorPayloads checks the linked executable, not source imports.
func TestRemoteClientOmitsGeneratorPayloads(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "remote-client")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	command := exec.Command("go", "build", "-o", binary, "./testdata/remoteclient")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build remote client: %v\n%s", err, output)
	}
	if output, err := exec.Command(binary).CombinedOutput(); err != nil {
		t.Fatalf("run remote client: %v\n%s", err, output)
	}
	contents, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	err = fs.WalkDir(bundled, "inputs", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		payload, err := bundled.ReadFile(path)
		if err != nil {
			return err
		}
		// Small sequences can occur in ordinary program strings by coincidence.
		if len(payload) >= 1024 && bytes.Contains(contents, payload) {
			t.Errorf("remote-only executable contains generator input %s (%d bytes)", path, len(payload))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
