// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

type ServerboundRequestOnlineMusicPlayback struct {
	RequestID      uint32
	SoundEventName string
}

// ID ...
func (*ServerboundRequestOnlineMusicPlayback) ID() uint32 {
	return IDServerboundRequestOnlineMusicPlayback
}

func (pk *ServerboundRequestOnlineMusicPlayback) Marshal(io protocol.IO) {
	io.Uint32(&pk.RequestID)
	io.StringLimits(&pk.SoundEventName, 1, 256)
}
