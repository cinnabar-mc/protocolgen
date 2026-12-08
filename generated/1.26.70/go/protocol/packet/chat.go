// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

type Chat struct {
	SignedChat protocol.SignedChat
	RoomID     protocol.Optional[string]
	Formatting protocol.Optional[protocol.ChatFormatting]
}

// ID ...
func (*Chat) ID() uint32 {
	return IDChat
}

func (pk *Chat) Marshal(io protocol.IO) {
	pk.SignedChat.Marshal(io)
	protocol.OptionalFunc(io, &pk.RoomID, func(value *string) {
		io.StringLimits(value, 0, 128)
	})
	protocol.OptionalMarshaler(io, &pk.Formatting)
}
