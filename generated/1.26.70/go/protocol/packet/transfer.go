// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

// Transfer is sent by the server to transfer a player from the current server to another. Doing so will fully
// disconnect the client, bring it back to the main menu and make it connect to the next server.
type Transfer struct {
	ServerAddress string
	ServerPort    uint16
	// ReloadWorld currently has an unknown usage.
	ReloadWorld             bool
	GatheringsConfiguration protocol.Optional[protocol.ServerConfigurationGatheringsConfigurationJoinInfo]
	ServerTransferSettings  protocol.Optional[protocol.TransferPlayerUIOptions]
}

// ID ...
func (*Transfer) ID() uint32 {
	return IDTransfer
}

func (pk *Transfer) Marshal(io protocol.IO) {
	io.String(&pk.ServerAddress)
	io.Uint16(&pk.ServerPort)
	io.Bool(&pk.ReloadWorld)
	protocol.OptionalMarshaler(io, &pk.GatheringsConfiguration)
	protocol.OptionalMarshaler(io, &pk.ServerTransferSettings)
}
