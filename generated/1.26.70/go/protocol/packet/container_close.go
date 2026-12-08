// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

// ContainerClose is sent by the server to close a container the player currently has opened, which was opened
// using the ContainerOpen packet, or by the client to tell the server it closed a particular container, such
// as the crafting grid.
type ContainerClose struct {
	ContainerID uint8
	// ContainerType is the type of container that the server is trying to close. This is used to validate on the
	// client side whether or not the server's close request is valid.
	ContainerType        uint8
	ServerInitiatedClose bool
}

// ID ...
func (*ContainerClose) ID() uint32 {
	return IDContainerClose
}

func (pk *ContainerClose) Marshal(io protocol.IO) {
	io.Uint8(&pk.ContainerID)
	io.Uint8(&pk.ContainerType)
	io.Bool(&pk.ServerInitiatedClose)
}
