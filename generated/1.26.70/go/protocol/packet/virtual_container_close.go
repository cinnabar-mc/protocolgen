// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

type VirtualContainerClose struct {
	SessionID uint64
	Kind      protocol.VirtualContainerCloseKind
	Cause     protocol.VirtualContainerCloseCause
}

// ID ...
func (*VirtualContainerClose) ID() uint32 {
	return IDVirtualContainerClose
}

func (pk *VirtualContainerClose) Marshal(io protocol.IO) {
	io.Varuint64(&pk.SessionID)
	protocol.Minimum(io, &pk.SessionID, 1)
	pk.Kind.Marshal(io)
	pk.Cause.Marshal(io)
}
