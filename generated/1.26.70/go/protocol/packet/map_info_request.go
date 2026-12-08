// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

// MapInfoRequest is sent by the client to request the server to deliver information of a certain map in the
// inventory of the player. The server should respond with a ClientBoundMapItemData packet.
type MapInfoRequest struct {
	MapUniqueID      int64
	ClientPixelsList []protocol.PixelRequest
}

// ID ...
func (*MapInfoRequest) ID() uint32 {
	return IDMapInfoRequest
}

func (pk *MapInfoRequest) Marshal(io protocol.IO) {
	io.ActorUniqueID(&pk.MapUniqueID)
	protocol.FuncSliceLimits(io, &pk.ClientPixelsList, io.Uint32, 0, 16384, func(value *protocol.PixelRequest) {
		value.Marshal(io)
	})
}
