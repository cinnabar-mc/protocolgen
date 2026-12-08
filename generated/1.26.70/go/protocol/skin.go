// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package protocol

import (
	"github.com/google/uuid"
)

// PersonaPiece represents a piece of a persona skin. All pieces are sent separately.
type PersonaPieceType uint32

const (
	PersonaPieceTypeUnknown       PersonaPieceType = 0
	PersonaPieceTypeSkeleton      PersonaPieceType = 1
	PersonaPieceTypeBody          PersonaPieceType = 2
	PersonaPieceTypeSkin          PersonaPieceType = 3
	PersonaPieceTypeBottom        PersonaPieceType = 4
	PersonaPieceTypeFeet          PersonaPieceType = 5
	PersonaPieceTypeDress         PersonaPieceType = 6
	PersonaPieceTypeTop           PersonaPieceType = 7
	PersonaPieceTypeHighPants     PersonaPieceType = 8
	PersonaPieceTypeHands         PersonaPieceType = 9
	PersonaPieceTypeOuterwear     PersonaPieceType = 10
	PersonaPieceTypeFacialHair    PersonaPieceType = 11
	PersonaPieceTypeMouth         PersonaPieceType = 12
	PersonaPieceTypeEyes          PersonaPieceType = 13
	PersonaPieceTypeHair          PersonaPieceType = 14
	PersonaPieceTypeHood          PersonaPieceType = 15
	PersonaPieceTypeBack          PersonaPieceType = 16
	PersonaPieceTypeFaceAccessory PersonaPieceType = 17
	PersonaPieceTypeHead          PersonaPieceType = 18
	PersonaPieceTypeLegs          PersonaPieceType = 19
	PersonaPieceTypeLeftLeg       PersonaPieceType = 20
	PersonaPieceTypeRightLeg      PersonaPieceType = 21
	PersonaPieceTypeArms          PersonaPieceType = 22
	PersonaPieceTypeLeftArm       PersonaPieceType = 23
	PersonaPieceTypeRightArm      PersonaPieceType = 24
	PersonaPieceTypeCapes         PersonaPieceType = 25
	PersonaPieceTypeClassicSkin   PersonaPieceType = 26
	PersonaPieceTypeEmote         PersonaPieceType = 27
	PersonaPieceTypeCoCo          PersonaPieceType = 28
	PersonaPieceTypeUnsupported   PersonaPieceType = 29
)

// Marshal reads or writes PersonaPieceType through its uint32 wire encoding.
func (x *PersonaPieceType) Marshal(io IO) { io.Uint32((*uint32)(x)) }

type SkinAnimatedImage struct {
	SkinImage           SerializedSkinImage
	AnimatedTextureType SkinAnimatedTextureType
	Frames              float32
	AnimationExpression SkinAnimationExpression
}

// Marshal reads or writes SkinAnimatedImage using its canonical wire layout.
func (x *SkinAnimatedImage) Marshal(io IO) {
	x.SkinImage.Marshal(io)
	x.AnimatedTextureType.Marshal(io)
	io.Float32(&x.Frames)
	x.AnimationExpression.Marshal(io)
}

type SkinAnimatedTextureType uint32

const (
	SkinAnimatedTextureTypeNone        SkinAnimatedTextureType = 0
	SkinAnimatedTextureTypeFace        SkinAnimatedTextureType = 1
	SkinAnimatedTextureTypeBody32x32   SkinAnimatedTextureType = 2
	SkinAnimatedTextureTypeBody128x128 SkinAnimatedTextureType = 3
)

// Marshal reads or writes SkinAnimatedTextureType through its uint32 wire encoding.
func (x *SkinAnimatedTextureType) Marshal(io IO) { io.Varuint32((*uint32)(x)) }

type SkinAnimationExpression uint32

const (
	SkinAnimationExpressionLinear   SkinAnimationExpression = 0
	SkinAnimationExpressionBlinking SkinAnimationExpression = 1
)

// Marshal reads or writes SkinAnimationExpression through its uint32 wire encoding.
func (x *SkinAnimationExpression) Marshal(io IO) { io.Varuint32((*uint32)(x)) }

type SkinAnimationMode uint8

const (
	SkinAnimationModeNone   SkinAnimationMode = 0
	SkinAnimationModeLayers SkinAnimationMode = 1
	SkinAnimationModeBlocks SkinAnimationMode = 2
)

// Marshal reads or writes SkinAnimationMode through its uint8 wire encoding.
func (x *SkinAnimationMode) Marshal(io IO) { io.Uint8((*uint8)(x)) }

type SkinArmSize uint8

const (
	SkinArmSizeSlim SkinArmSize = 0
	SkinArmSizeWide SkinArmSize = 1
)

// Marshal reads or writes SkinArmSize through its uint8 wire encoding.
func (x *SkinArmSize) Marshal(io IO) { io.Uint8((*uint8)(x)) }

type SkinImage struct {
	Width      uint32
	Height     uint32
	ImageBytes []byte
}

// Marshal reads or writes SkinImage using its canonical wire layout.
func (x *SkinImage) Marshal(io IO) {
	io.Uint32(&x.Width)
	Maximum(io, &x.Width, 4096)
	io.Uint32(&x.Height)
	Maximum(io, &x.Height, 4096)
	io.ByteSliceLimits(&x.ImageBytes, 0, 67108864)
}

type SkinPersonaPiece struct {
	PieceID        string
	PieceType      SkinPieceType
	PackID         uuid.UUID
	IsDefaultPiece bool
	ProductID      string
}

// Marshal reads or writes SkinPersonaPiece using its canonical wire layout.
func (x *SkinPersonaPiece) Marshal(io IO) {
	io.String(&x.PieceID)
	x.PieceType.Marshal(io)
	io.UUID(&x.PackID)
	io.Bool(&x.IsDefaultPiece)
	io.String(&x.ProductID)
}

type SkinPieceType uint32

const (
	SkinPieceTypeUnknown       SkinPieceType = 0
	SkinPieceTypeSkeleton      SkinPieceType = 1
	SkinPieceTypeBody          SkinPieceType = 2
	SkinPieceTypeSkin          SkinPieceType = 3
	SkinPieceTypeBottom        SkinPieceType = 4
	SkinPieceTypeFeet          SkinPieceType = 5
	SkinPieceTypeDress         SkinPieceType = 6
	SkinPieceTypeTop           SkinPieceType = 7
	SkinPieceTypeHighPants     SkinPieceType = 8
	SkinPieceTypeHands         SkinPieceType = 9
	SkinPieceTypeOuterwear     SkinPieceType = 10
	SkinPieceTypeFacialHair    SkinPieceType = 11
	SkinPieceTypeMouth         SkinPieceType = 12
	SkinPieceTypeEyes          SkinPieceType = 13
	SkinPieceTypeHair          SkinPieceType = 14
	SkinPieceTypeHood          SkinPieceType = 15
	SkinPieceTypeBack          SkinPieceType = 16
	SkinPieceTypeFaceAccessory SkinPieceType = 17
	SkinPieceTypeHead          SkinPieceType = 18
	SkinPieceTypeLegs          SkinPieceType = 19
	SkinPieceTypeLeftLeg       SkinPieceType = 20
	SkinPieceTypeRightLeg      SkinPieceType = 21
	SkinPieceTypeArms          SkinPieceType = 22
	SkinPieceTypeLeftArm       SkinPieceType = 23
	SkinPieceTypeRightArm      SkinPieceType = 24
	SkinPieceTypeCapes         SkinPieceType = 25
	SkinPieceTypeClassicSkin   SkinPieceType = 26
	SkinPieceTypeEmote         SkinPieceType = 27
	SkinPieceTypeCoCo          SkinPieceType = 28
	SkinPieceTypeUnsupported   SkinPieceType = 29
)

// Marshal reads or writes SkinPieceType through its uint32 wire encoding.
func (x *SkinPieceType) Marshal(io IO) { io.Uint32((*uint32)(x)) }

type SkinTintColor struct {
	Colors [4]Color
}

// Marshal reads or writes SkinTintColor using its canonical wire layout.
func (x *SkinTintColor) Marshal(io IO) {
	for index1 := range x.Colors {
		x.Colors[index1].Marshal(io)
	}
}
