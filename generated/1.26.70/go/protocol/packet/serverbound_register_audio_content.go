// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

// ServerboundRegisterAudioContent is sent by the client to register service signed audio content for the
// authenticated player session.
type ServerboundRegisterAudioContent struct {
	// Registrations is a list of audio content registered by the client.
	Registrations []protocol.AudioContentRegistrationEntry
}

// ID ...
func (*ServerboundRegisterAudioContent) ID() uint32 {
	return IDServerboundRegisterAudioContent
}

func (pk *ServerboundRegisterAudioContent) Marshal(io protocol.IO) {
	protocol.SliceLimits(io, &pk.Registrations, 0, 64)
}
