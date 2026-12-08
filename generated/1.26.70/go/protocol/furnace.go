// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package protocol

// FurnaceOptions holds the options that a player has selected in a furnace-like container's UI.
type FurnaceOptions struct {
	// LeftFurnaceTab is the tab that is selected on the left side of the furnace UI. It is one of the
	// FurnaceLeftTab constants above.
	LeftFurnaceTab FurnaceLeftTabIndex
	// Filtering is whether the player has enabled the filtering between recipes they have unlocked or not.
	Filtering bool
	// Layout is the layout of the furnace UI. It is one of the FurnaceLayout constants above.
	Layout FurnaceLayout
}

// Marshal reads or writes FurnaceOptions using its canonical wire layout.
func (x *FurnaceOptions) Marshal(io IO) {
	x.LeftFurnaceTab.Marshal(io)
	io.Bool(&x.Filtering)
	x.Layout.Marshal(io)
}
