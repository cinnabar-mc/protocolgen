// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

// CreatePhoto is a packet that allows players to export photos from their portfolios into items in their
// inventory. This packet only works on the Education Edition version of Minecraft.
type CreatePhoto struct {
	RawID uint64
	// PhotoName is the name of the photo.
	PhotoName     string
	PhotoItemName string
}

// ID ...
func (*CreatePhoto) ID() uint32 {
	return IDCreatePhoto
}

func (pk *CreatePhoto) Marshal(io protocol.IO) {
	io.Uint64(&pk.RawID)
	io.String(&pk.PhotoName)
	io.String(&pk.PhotoItemName)
}
