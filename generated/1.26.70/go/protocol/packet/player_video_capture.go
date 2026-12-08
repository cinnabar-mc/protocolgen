// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

// PlayerVideoCapture packet is sent by the server to start or stop video recording for a player. This packet
// only works on development builds and has no effect on retail builds. When recording, the client will save
// individual frames to '/LocalCache/minecraftpe' in the format specified below.
type PlayerVideoCapture struct {
	StartVideoCapture protocol.PlayerVideoCaptureData
	StopVideoCapture  protocol.PlayerVideoCaptureData
}

// ID ...
func (*PlayerVideoCapture) ID() uint32 {
	return IDPlayerVideoCapture
}

func (pk *PlayerVideoCapture) Marshal(io protocol.IO) {
	protocol.MarshalPlayerVideoCaptureData(io, &pk.StartVideoCapture)
	protocol.MarshalPlayerVideoCaptureData(io, &pk.StopVideoCapture)
}
