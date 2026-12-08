// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

// ClientboundPlayAudioContent is sent by the server to make the client play signed audio content, using the
// sound options authored by the server.
type ClientboundPlayAudioContent struct {
	// SharedMetadata is a compact JWT holding signed metadata of the audio content.
	SharedMetadata protocol.AudioSignedAudioContent
	// PlaybackContent is a compact JWT holding the signed content used to play back the audio.
	PlaybackContent protocol.AudioSignedAudioContent
	// PlaybackType is the type of playback. It is one of the protocol.AudioContentPlaybackType constants.
	PlaybackType string
	PlaySound    protocol.AudioSound
}

// ID ...
func (*ClientboundPlayAudioContent) ID() uint32 {
	return IDClientboundPlayAudioContent
}

func (pk *ClientboundPlayAudioContent) Marshal(io protocol.IO) {
	pk.SharedMetadata.Marshal(io)
	pk.PlaybackContent.Marshal(io)
	io.String(&pk.PlaybackType)
	pk.PlaySound.Marshal(io)
}
