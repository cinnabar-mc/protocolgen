// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

// ActorPickRequest is sent by the client when it tries to pick an entity, so that it gets a spawn egg which
// can spawn that entity.
type ActorPickRequest struct {
	ActorID  int64
	MaxSlots uint8
	// WithData is true if the pick request requests the entity metadata.
	WithData bool
}

// ID ...
func (*ActorPickRequest) ID() uint32 {
	return IDActorPickRequest
}

func (pk *ActorPickRequest) Marshal(io protocol.IO) {
	io.Int64(&pk.ActorID)
	io.Uint8(&pk.MaxSlots)
	io.Bool(&pk.WithData)
}
