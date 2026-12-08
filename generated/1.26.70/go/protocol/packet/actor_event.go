// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"

	"github.com/go-gl/mathgl/mgl32"
)

// ActorEvent is sent by the server when a particular event happens that has to do with an entity. Some of
// these events are entity-specific, for example a wolf shaking itself dry, but others are used for each
// entity, such as dying.
type ActorEvent struct {
	TargetRuntimeID uint64
	EventID         protocol.ActorEventType
	Data            int32
	// FireAtPosition is the position in the same world at which the event should fire. If this is not present,
	// the position entity will be used instead.
	FireAtPosition protocol.Optional[mgl32.Vec3]
}

// ID ...
func (*ActorEvent) ID() uint32 {
	return IDActorEvent
}

func (pk *ActorEvent) Marshal(io protocol.IO) {
	io.ActorRuntimeID(&pk.TargetRuntimeID)
	pk.EventID.Marshal(io)
	io.Varint32(&pk.Data)
	protocol.OptionalFunc(io, &pk.FireAtPosition, io.Vec3)
}
