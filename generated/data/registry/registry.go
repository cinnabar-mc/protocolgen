// Package registry provides authenticated vanilla registry payloads in their consumer encodings.
package registry

import (
	"bytes"
	"slices"
)

// BlockStatesNBT returns a private copy of concatenated NetworkLittleEndian NBT
// compounds with name, states, and version fields, in source palette order.
func BlockStatesNBT() []byte { return bytes.Clone(blockStates) }

// DataDrivenBlocksNBT returns a private copy of the LittleEndian NBT compound
// containing a blocks list of name and complete components compounds.
func DataDrivenBlocksNBT() []byte { return bytes.Clone(dataDrivenBlocks) }

// ItemsNBT returns a private copy of the NetworkLittleEndian NBT name dictionary.
// Each entry contains runtime_id, component_based, version, and complete data.
func ItemsNBT() []byte { return bytes.Clone(items) }

// DefinitionOnly reports whether name is a vanilla data-driven block that a remote client's
// palette contains only when the server advertises its definition. A behavior definition
// without a menu category only adds components to a natively registered block, so that
// block reports false and stays in every remote palette.
func DefinitionOnly(name string) bool {
	_, found := slices.BinarySearch(definitionOnlyBlocks[:], name)
	return found
}
