// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"

	"github.com/go-gl/mathgl/mgl32"
)

// CorrectPlayerMovePrediction is sent by the server if and only if StartGame.ServerAuthoritativeMovementMode
// is set to AuthoritativeMovementModeServerWithRewind. The packet is used to correct movement at a specific
// point in time.
type CorrectPlayerMovePrediction struct {
	// PredictionType is the type of prediction that was corrected. It is one of the constants above.
	PredictionType protocol.RewindType
	Pos            mgl32.Vec3
	PosDelta       mgl32.Vec3
	// Rotation is the rotation of the player at the tick written in the field below.
	Rotation mgl32.Vec2
	// VehicleAngularVelocity is the angular velocity of the vehicle that the rider is riding.
	VehicleAngularVelocity protocol.Optional[float32]
	// OnGround specifies if the player was on the ground at the time of the tick below.
	OnGround bool
	// Tick is the tick of the movement which was corrected by this packet.
	Tick uint64
}

// ID ...
func (*CorrectPlayerMovePrediction) ID() uint32 {
	return IDCorrectPlayerMovePrediction
}

func (pk *CorrectPlayerMovePrediction) Marshal(io protocol.IO) {
	pk.PredictionType.Marshal(io)
	io.Vec3(&pk.Pos)
	io.Vec3(&pk.PosDelta)
	io.Vec2(&pk.Rotation)
	protocol.OptionalFunc(io, &pk.VehicleAngularVelocity, io.Float32)
	io.Bool(&pk.OnGround)
	io.PlayerInputTick(&pk.Tick)
}
