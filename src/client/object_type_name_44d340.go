package client

import (
	"strings"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

// TypeByID uses the name match from GAME.EXE 0044D340. Unique names can
// be looked up directly. Duplicate names use the original sorted bucket
// and search order to select the same type index.
func (c *clientObjTypes) TypeByID(id string) *ObjectType {
	key := thingTypeNameKey(id)
	if _, duplicate := c.duplicateNames[key]; duplicate {
		resolved := c.resolvedDuplicateNames.Load()
		if resolved == nil {
			resolved = c.resolveDuplicateTypeNames_44CDB0()
		}
		return (*resolved)[key]
	}
	return c.byName[key]
}

func (c *clientObjTypes) indexTypeName(typ *ObjectType, id string) {
	key := thingTypeNameKey(id)
	if c.byName[key] != nil {
		if c.duplicateNames == nil {
			c.duplicateNames = make(map[string]struct{})
		}
		c.duplicateNames[key] = struct{}{}
	}
	c.byName[key] = typ
	if len(c.duplicateNames) != 0 {
		c.resolvedDuplicateNames.Store(nil)
	}
}

// thingTypeNameKey folds the ASCII letters compared at GAME.EXE 00407B00.
func thingTypeNameKey(name string) string {
	name, _, _ = strings.Cut(name, "\x00")
	const uppercase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	first := strings.IndexAny(name, uppercase)
	if first < 0 {
		return name
	}
	key := []byte(name)
	for i := first; i < len(key); i++ {
		if key[i]-'A' < 26 {
			key[i] += 'a' - 'A'
		}
	}
	return string(key)
}

func thingNameBucket_44CD30(key string) int {
	if len(key) != 0 && key[0]-'a' < 26 {
		return int(key[0] - 'a')
	}
	return 26
}

type thingTypeNameEntry struct {
	key string
	typ *ObjectType
}

func (c *clientObjTypes) resolveDuplicateTypeNames_44CDB0() *map[string]*ObjectType {
	var needed [27]bool
	for key := range c.duplicateNames {
		needed[thingNameBucket_44CD30(key)] = true
	}
	// GAME.EXE 0044CAF5 inserts the most recently loaded type first.
	var buckets [27][]thingTypeNameEntry
	for typ := c.first; typ != nil; typ = typ.ObjNext {
		key := thingTypeNameKey(typ.ID())
		bucket := thingNameBucket_44CD30(key)
		if needed[bucket] {
			buckets[bucket] = append(buckets[bucket], thingTypeNameEntry{key: key, typ: typ})
		}
	}
	for _, entries := range buckets {
		legacycrt.Sort_56624F(entries, func(left, right *thingTypeNameEntry) int {
			return strings.Compare(left.key, right.key)
		})
	}
	resolved := make(map[string]*ObjectType, len(c.duplicateNames))
	for key := range c.duplicateNames {
		resolved[key] = findThingNameInBucket_56641D(buckets[thingNameBucket_44CD30(key)], key)
	}
	c.resolvedDuplicateNames.Store(&resolved)
	return &resolved
}

// GAME.EXE 0056641D starts at the lower middle entry for an even count
// and returns immediately when the probe compares equal.
func findThingNameInBucket_56641D(entries []thingTypeNameEntry, key string) *ObjectType {
	for len(entries) != 0 {
		middle := (len(entries) - 1) / 2
		switch strings.Compare(key, entries[middle].key) {
		case -1:
			entries = entries[:middle]
		case 1:
			entries = entries[middle+1:]
		default:
			return entries[middle].typ
		}
	}
	return nil
}
