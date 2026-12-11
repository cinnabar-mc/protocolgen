package registry

import (
	"bytes"
	"slices"
	"testing"
)

// TestPayloadsReturnPrivateCopies prevents a consumer from corrupting another caller's data.
func TestPayloadsReturnPrivateCopies(t *testing.T) {
	for name, read := range map[string]func() []byte{
		"blocks": BlockStatesNBT, "data-driven blocks": DataDrivenBlocksNBT, "items": ItemsNBT,
	} {
		t.Run(name, func(t *testing.T) {
			first, original := read(), read()
			if len(first) == 0 {
				t.Fatal("payload is empty")
			}
			first[0] ^= 0xff
			if !bytes.Equal(read(), original) {
				t.Fatal("caller changed the shared payload")
			}
		})
	}
}

// TestDefinitionOnlyKeepsComponentOnlyBlocksNative checks blocks on both sides of the rule.
func TestDefinitionOnlyKeepsComponentOnlyBlocksNative(t *testing.T) {
	for name, want := range map[string]bool{
		"minecraft:calcite_stairs":  true,
		"minecraft:calcite_pillar":  true,
		"minecraft:calcite_wall":    false,
		"minecraft:snow_brick_wall": false,
		"minecraft:stone":           false,
	} {
		if got := DefinitionOnly(name); got != want {
			t.Errorf("DefinitionOnly(%q) = %v, want %v", name, got, want)
		}
	}
	if !slices.IsSorted(definitionOnlyBlocks[:]) || len(definitionOnlyBlocks) > DataDrivenBlockCount {
		t.Fatalf("definition-only list is unsorted or larger than the data-driven set")
	}
}
