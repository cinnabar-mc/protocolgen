// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"

	"github.com/google/uuid"
)

// PlayerSkin is sent by the client to the server when it updates its own skin using the in-game skin picker.
// It is relayed by the server, or sent if the server changes the skin of a player on its own accord. Note
// that the packet can only be sent for players that are in the player list at the time of sending.
type PlayerSkin struct {
	// UUID is the UUID of the player as sent in the Login packet when the client joined the server. It must match
	// this UUID exactly for the skin to show up on the player.
	UUID                 uuid.UUID
	SerializedSkin       protocol.SerializedSkin
	LocalizedNewSkinName string
	LocalizedOldSkinName string
}

// ID ...
func (*PlayerSkin) ID() uint32 {
	return IDPlayerSkin
}

func (pk *PlayerSkin) Marshal(io protocol.IO) {
	io.UUID(&pk.UUID)
	pk.SerializedSkin.Marshal(io)
	io.String(&pk.LocalizedNewSkinName)
	io.String(&pk.LocalizedOldSkinName)
}
