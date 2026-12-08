// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

type VirtualContainerOpen struct {
	ContainerID uint8
	SessionID   uint64
	Title       string
	Slots       []protocol.NetworkItemStackDescriptorSerializedData
}

// ID ...
func (*VirtualContainerOpen) ID() uint32 {
	return IDVirtualContainerOpen
}

func (pk *VirtualContainerOpen) Marshal(io protocol.IO) {
	io.Uint8(&pk.ContainerID)
	io.Varuint64(&pk.SessionID)
	protocol.Minimum(io, &pk.SessionID, 1)
	io.StringLimits(&pk.Title, 0, 256)
	protocol.SliceLimits(io, &pk.Slots, 1, 54)
}
