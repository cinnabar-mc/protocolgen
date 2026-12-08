// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package packet

import (
	"protocolgen/generated/1.26.70/go/protocol"
)

// ServerboundCursorItemDrag is sent by the client to signal the start and end of a cursor item drag
// operation, in which the item held by the cursor is split over multiple slots.
type ServerboundCursorItemDrag struct {
	// State is the state of the drag. It is either CursorItemDragStart or CursorItemDragStop.
	State protocol.CursorItemDragState
}

// ID ...
func (*ServerboundCursorItemDrag) ID() uint32 {
	return IDServerboundCursorItemDrag
}

func (pk *ServerboundCursorItemDrag) Marshal(io protocol.IO) {
	pk.State.Marshal(io)
}
