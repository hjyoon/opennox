package client

import "github.com/opennox/opennox/v1/internal/thingbin"

// TypeByID uses the name match from GAME.EXE 0044D340. Duplicate names
// use the original sorted bucket to select the same type index.
func (c *clientObjTypes) TypeByID(id string) *ObjectType {
	key := thingbin.TypeNameKey(id)
	if c.duplicateNames.Has(key) {
		return c.duplicateNames.Match(key, c.eachTypeName)
	}
	return c.byName[key]
}

func (c *clientObjTypes) indexTypeName(typ *ObjectType, id string) {
	key := thingbin.TypeNameKey(id)
	c.duplicateNames.RecordInsertion(key, c.byName[key] != nil)
	c.byName[key] = typ
}

func (c *clientObjTypes) eachTypeName(yield func(name string, typ *ObjectType)) {
	// GAME.EXE 0044D310 starts at the most recently loaded type.
	for definition := c.definitionHead_69F220; definition != nil; definition = definition.NextDefinition {
		yield(definition.ID(), definition)
	}
}
