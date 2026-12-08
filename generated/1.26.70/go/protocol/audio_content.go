// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package protocol

// AudioContentRegistrationEntry is an entry sent by the client in the ServerboundRegisterAudioContent packet
// to register service signed audio content for the session.
type AudioContentRegistrationEntry struct {
	// AudioContentID is the ID of the audio content that is registered.
	AudioContentID string
	// SharedMetadata is a compact JWT holding signed metadata shared between the client and server.
	SharedMetadata AudioSignedAudioContent
	// ServerContent is a compact JWT holding signed content intended for the server.
	ServerContent AudioSignedAudioContent
	// PlaybackContent is a compact JWT holding signed content used to play back the audio.
	PlaybackContent AudioSignedAudioContent
}

// Marshal reads or writes AudioContentRegistrationEntry using its canonical wire layout.
func (x *AudioContentRegistrationEntry) Marshal(io IO) {
	io.StringLimits(&x.AudioContentID, 1, 36)
	x.SharedMetadata.Marshal(io)
	x.ServerContent.Marshal(io)
	x.PlaybackContent.Marshal(io)
}
