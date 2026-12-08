// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package protocol

// AttributeModifier temporarily buffs/debuffs a given attribute until the modifier is used. In vanilla, these
// are mainly used for effects.
type AttributeModifier struct {
	// ID is the unique ID of the modifier. It is used to identify the modifier in the packet.
	ID string
	// Name is the name of the attribute that is modified.
	Name string
	// Amount is the amount of difference between the current value of the attribute and the new value.
	Amount float32
	// Operation is the operation that is performed on the attribute. It can be addition, multiply base, multiply
	// total or cap.
	Operation int32
	// Operand ... TODO: Figure out what this field is used for.
	Operand int32
	// IsSerializable ... TODO: Figure out what this field is used for.
	IsSerializable bool
}

// Marshal reads or writes AttributeModifier using its canonical wire layout.
func (x *AttributeModifier) Marshal(io IO) {
	io.String(&x.ID)
	io.String(&x.Name)
	io.Float32(&x.Amount)
	io.Int32(&x.Operation)
	io.Int32(&x.Operand)
	io.Bool(&x.IsSerializable)
}

// AttributeValue holds the value of an attribute, including the min and max.
type AttributeValue interface {
	Marshaler
	tagAttributeValue() uint32
}

// MarshalAttributeValue reads or writes the AttributeValue union using its canonical wire layout.
func MarshalAttributeValue(io IO, x *AttributeValue) {
	Union(io, x, io.Varuint32, AttributeValue.tagAttributeValue, func(tag uint32) AttributeValue {
		switch tag {
		case 0:
			return new(BooleanAttributeValue)
		case 1:
			return new(FloatAttributeValue)
		case 2:
			return new(ColourAttributeValue)
		case 3:
			return new(EASStringAttributeData)
		}
		return nil
	})
}

// AttributeValue holds the value of an attribute, including the min and max.
type EnvironmentAttribute interface {
	Marshaler
	tagEnvironmentAttribute() uint32
}

// MarshalEnvironmentAttribute reads or writes the EnvironmentAttribute union using its canonical wire layout.
func MarshalEnvironmentAttribute(io IO, x *EnvironmentAttribute) {
	Union(io, x, io.Varuint32, EnvironmentAttribute.tagEnvironmentAttribute, func(tag uint32) EnvironmentAttribute {
		switch tag {
		case 0:
			return new(ConstantEnvironmentAttribute)
		case 1:
			return new(TransitionEnvironmentAttribute)
		case 2:
			return new(NoiseTransitionEnvironmentAttribute)
		}
		return nil
	})
}
