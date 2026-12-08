// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

// ClientboundStonecutterSetRecipe is sent by the server to the client when the selected recipe of a
// stonecutter container is changed server-side.
type ClientboundStonecutterSetRecipe struct {
	PlayerID int64
	// ContainerID is the ID of the stonecutter container that the recipe was selected in.
	ContainerID uint8
	// RecipeIndex is the index of the recipe that is selected in the stonecutter UI.
	RecipeIndex int32
}

// ID ...
func (*ClientboundStonecutterSetRecipe) ID() uint32 {
	return IDClientboundStonecutterSetRecipe
}

func (pk *ClientboundStonecutterSetRecipe) Marshal(io protocol.IO) {
	io.ActorUniqueID(&pk.PlayerID)
	io.Uint8(&pk.ContainerID)
	io.Varint32(&pk.RecipeIndex)
}
