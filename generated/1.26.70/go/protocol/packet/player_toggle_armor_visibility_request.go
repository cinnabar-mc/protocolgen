// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

type PlayerToggleArmorVisibilityRequest struct {
	HideArmor bool
}

// ID ...
func (*PlayerToggleArmorVisibilityRequest) ID() uint32 {
	return IDPlayerToggleArmorVisibilityRequest
}

func (pk *PlayerToggleArmorVisibilityRequest) Marshal(io protocol.IO) {
	io.Bool(&pk.HideArmor)
}
