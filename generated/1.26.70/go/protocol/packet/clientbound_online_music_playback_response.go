// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

type ClientboundOnlineMusicPlaybackResponse struct {
	RequestID       uint32
	State           string
	SharedMetadata  protocol.AudioSignedAudioContent
	PlaybackContent protocol.AudioSignedAudioContent
}

// ID ...
func (*ClientboundOnlineMusicPlaybackResponse) ID() uint32 {
	return IDClientboundOnlineMusicPlaybackResponse
}

func (pk *ClientboundOnlineMusicPlaybackResponse) Marshal(io protocol.IO) {
	io.Uint32(&pk.RequestID)
	io.String(&pk.State)
	pk.SharedMetadata.Marshal(io)
	pk.PlaybackContent.Marshal(io)
}
