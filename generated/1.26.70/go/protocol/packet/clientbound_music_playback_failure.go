// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

type ClientboundMusicPlaybackFailure struct {
	Failures []protocol.MusicPlaybackFailureEntry
}

// ID ...
func (*ClientboundMusicPlaybackFailure) ID() uint32 {
	return IDClientboundMusicPlaybackFailure
}

func (pk *ClientboundMusicPlaybackFailure) Marshal(io protocol.IO) {
	protocol.SliceLimits(io, &pk.Failures, 0, 28)
}
