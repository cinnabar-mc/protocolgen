// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package protocol

// EnchantmentInstance represents a single enchantment instance with the type of the enchantment and its
// level.
type EnchantmentInstance struct {
	EnchantType  EnchantmentType
	EnchantLevel uint8
}

// Marshal reads or writes EnchantmentInstance using its canonical wire layout.
func (x *EnchantmentInstance) Marshal(io IO) {
	x.EnchantType.Marshal(io)
	io.Uint8(&x.EnchantLevel)
}
