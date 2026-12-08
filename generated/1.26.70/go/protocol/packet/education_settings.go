// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

// EducationSettings is a packet sent by the server to update Minecraft: Education Edition related settings.
// It is unused by the normal base game.
type EducationSettings struct {
	CodeBuilderDefaultURI        string
	CodeBuilderTitle             string
	CanResizeCodeBuilder         bool
	DisableLegacyTitleBar        bool
	PostProcessFilter            string
	ScreenshotBorderResourcePath string
	AgentCapabilities            protocol.Optional[protocol.AgentCapabilities]
	LocalSettings                protocol.EducationLocalLevelSettings
	DeprecatedAlwaysFalse        bool
	ExternalLinkSettings         protocol.Optional[protocol.ExternalLinkSettings]
}

// ID ...
func (*EducationSettings) ID() uint32 {
	return IDEducationSettings
}

func (pk *EducationSettings) Marshal(io protocol.IO) {
	io.String(&pk.CodeBuilderDefaultURI)
	io.String(&pk.CodeBuilderTitle)
	io.Bool(&pk.CanResizeCodeBuilder)
	io.Bool(&pk.DisableLegacyTitleBar)
	io.String(&pk.PostProcessFilter)
	io.String(&pk.ScreenshotBorderResourcePath)
	protocol.OptionalMarshaler(io, &pk.AgentCapabilities)
	pk.LocalSettings.Marshal(io)
	io.Bool(&pk.DeprecatedAlwaysFalse)
	protocol.OptionalMarshaler(io, &pk.ExternalLinkSettings)
}
