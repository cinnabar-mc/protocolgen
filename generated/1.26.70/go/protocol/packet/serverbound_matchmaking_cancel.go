// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

// ServerboundMatchmakingCancel is sent by the client to the server to request cancellation of the matchmaking
// ticket that it currently holds.
type ServerboundMatchmakingCancel struct {
}

// ID ...
func (*ServerboundMatchmakingCancel) ID() uint32 {
	return IDServerboundMatchmakingCancel
}

func (pk *ServerboundMatchmakingCancel) Marshal(io protocol.IO) {
}
