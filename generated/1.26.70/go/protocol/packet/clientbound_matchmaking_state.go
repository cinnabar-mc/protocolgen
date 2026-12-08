// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

// ClientboundMatchmakingState is sent by the server to inform the client of the state of the matchmaking
// process that it is part of.
type ClientboundMatchmakingState struct {
	// State is the state that the matchmaking process is currently in. It is one of the MatchmakingState
	// constants above.
	State protocol.MatchmakingState
	// DestinationName is the name of the destination that the client is being matchmade into.
	DestinationName string
	// Options holds optional details about what triggered the change in matchmaking state.
	Options protocol.Optional[protocol.MatchmakingStateOptions]
}

// ID ...
func (*ClientboundMatchmakingState) ID() uint32 {
	return IDClientboundMatchmakingState
}

func (pk *ClientboundMatchmakingState) Marshal(io protocol.IO) {
	pk.State.Marshal(io)
	io.StringLimits(&pk.DestinationName, 0, 100)
	protocol.OptionalMarshaler(io, &pk.Options)
}
