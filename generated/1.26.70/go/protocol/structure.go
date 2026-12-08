// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package protocol

type StructureBlockType int32

const (
	StructureBlockTypeData    StructureBlockType = 0
	StructureBlockTypeSave    StructureBlockType = 1
	StructureBlockTypeLoad    StructureBlockType = 2
	StructureBlockTypeCorner  StructureBlockType = 3
	StructureBlockTypeInvalid StructureBlockType = 4
	StructureBlockTypeExport  StructureBlockType = 5
)

// Marshal reads or writes StructureBlockType through its int32 wire encoding.
func (x *StructureBlockType) Marshal(io IO) { io.Varint32((*int32)(x)) }

type StructureEditorData struct {
	StructureName         StructureRedactableName
	DataField             string
	ShouldIncludePlayers  bool
	ShouldShowBoundingBox bool
	StructureBlockType    StructureBlockType
	StructureSettings     StructurePlacementSettings
	RedstoneSaveMode      StructureRedstoneSaveMode
}

// Marshal reads or writes StructureEditorData using its canonical wire layout.
func (x *StructureEditorData) Marshal(io IO) {
	x.StructureName.Marshal(io)
	io.String(&x.DataField)
	io.Bool(&x.ShouldIncludePlayers)
	io.Bool(&x.ShouldShowBoundingBox)
	x.StructureBlockType.Marshal(io)
	x.StructureSettings.Marshal(io)
	x.RedstoneSaveMode.Marshal(io)
}

type StructureMirror uint8

const (
	StructureMirrorNone StructureMirror = 0
	StructureMirrorX    StructureMirror = 1
	StructureMirrorZ    StructureMirror = 2
	StructureMirrorXZ   StructureMirror = 3
)

// Marshal reads or writes StructureMirror through its uint8 wire encoding.
func (x *StructureMirror) Marshal(io IO) { io.Uint8((*uint8)(x)) }

type StructurePlacementSettings struct {
	StructurePaletteName                            string
	ShouldIgnoreEntities                            bool
	ShouldIgnoreBlocks                              bool
	ShouldAllowNonTickingPlayerAndTickingAreaChunks bool
	StructureSize                                   BlockPosition
	StructureOffset                                 BlockPosition
	LastEditPlayer                                  ActorUniqueIdentifier
	Rotation                                        StructureRotation
	Mirror                                          StructureMirror
	AnimationMode                                   SkinAnimationMode
	AnimationSeconds                                float32
	IntegrityValue                                  float32
	IntegritySeed                                   uint32
	RotationPivot                                   Vector3
}

// Marshal reads or writes StructurePlacementSettings using its canonical wire layout.
func (x *StructurePlacementSettings) Marshal(io IO) {
	io.StringLimits(&x.StructurePaletteName, 0, 256)
	io.Bool(&x.ShouldIgnoreEntities)
	io.Bool(&x.ShouldIgnoreBlocks)
	io.Bool(&x.ShouldAllowNonTickingPlayerAndTickingAreaChunks)
	x.StructureSize.Marshal(io)
	x.StructureOffset.Marshal(io)
	x.LastEditPlayer.Marshal(io)
	x.Rotation.Marshal(io)
	x.Mirror.Marshal(io)
	x.AnimationMode.Marshal(io)
	io.Float32(&x.AnimationSeconds)
	io.Float32(&x.IntegrityValue)
	io.Uint32(&x.IntegritySeed)
	x.RotationPivot.Marshal(io)
}

type StructureRedactableName struct {
	Unredacted string
	Redacted   Optional[string]
}

// Marshal reads or writes StructureRedactableName using its canonical wire layout.
func (x *StructureRedactableName) Marshal(io IO) {
	io.String(&x.Unredacted)
	OptionalFunc(io, &x.Redacted, io.String)
}

type StructureRedstoneSaveMode uint8

const (
	StructureRedstoneSaveModeSavesToMemory StructureRedstoneSaveMode = 0
	StructureRedstoneSaveModeSavesToDisk   StructureRedstoneSaveMode = 1
)

// Marshal reads or writes StructureRedstoneSaveMode through its uint8 wire encoding.
func (x *StructureRedstoneSaveMode) Marshal(io IO) { io.Uint8((*uint8)(x)) }

type StructureRotation uint8

const (
	StructureRotationNone               StructureRotation = 0
	StructureRotationRotate90           StructureRotation = 1
	StructureRotationClockwise90        StructureRotation = 1
	StructureRotationRotate180          StructureRotation = 2
	StructureRotationClockwise180       StructureRotation = 2
	StructureRotationRotate270          StructureRotation = 3
	StructureRotationCounterClockwise90 StructureRotation = 3
)

// Marshal reads or writes StructureRotation through its uint8 wire encoding.
func (x *StructureRotation) Marshal(io IO) { io.Uint8((*uint8)(x)) }

type StructureTemplateRequestOperation uint8

const (
	StructureTemplateRequestOperationNone                StructureTemplateRequestOperation = 0
	StructureTemplateRequestOperationExportFromSaveMode  StructureTemplateRequestOperation = 1
	StructureTemplateRequestOperationExportFromLoadMode  StructureTemplateRequestOperation = 2
	StructureTemplateRequestOperationQuerySavedStructure StructureTemplateRequestOperation = 3
)

// Marshal reads or writes StructureTemplateRequestOperation through its uint8 wire encoding.
func (x *StructureTemplateRequestOperation) Marshal(io IO) { io.Uint8((*uint8)(x)) }

type StructureTemplateResponseType uint8

const (
	StructureTemplateResponseTypeNone   StructureTemplateResponseType = 0
	StructureTemplateResponseTypeExport StructureTemplateResponseType = 1
	StructureTemplateResponseTypeQuery  StructureTemplateResponseType = 2
)

// Marshal reads or writes StructureTemplateResponseType through its uint8 wire encoding.
func (x *StructureTemplateResponseType) Marshal(io IO) { io.Uint8((*uint8)(x)) }
