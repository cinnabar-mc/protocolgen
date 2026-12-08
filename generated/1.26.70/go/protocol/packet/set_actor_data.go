// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

// SetActorData is sent by the server to update the entity metadata of an entity. It includes flags such as if
// the entity is on fire, but also properties such as the air it has left until it starts drowning.
type SetActorData struct {
	TargetRuntimeID   uint64
	ActorData         protocol.SynchedActorDataCopyableDataList
	SynchedProperties protocol.PropertySyncData
	// Tick is the server tick at which the packet was sent. It is used in relation to
	// CorrectPlayerMovePrediction.
	Tick uint64
}

// ID ...
func (*SetActorData) ID() uint32 {
	return IDSetActorData
}

func (pk *SetActorData) Marshal(io protocol.IO) {
	io.ActorRuntimeID(&pk.TargetRuntimeID)
	pk.ActorData.Marshal(io)
	pk.SynchedProperties.Marshal(io)
	io.PlayerInputTick(&pk.Tick)
}
