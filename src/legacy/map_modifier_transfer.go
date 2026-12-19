package legacy

import (
	"bytes"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

// The weapon, armor, ammo and team records transfer four modifier names.
// The name length is a byte. The lookup receives the text up to its first NUL.
func readMapModifierSlots[M any](
	transferByte func(uint8) uint8,
	readName func(uint8) string,
	idByName func(string) int32,
	modifierByID func(int32) M,
) [4]M {
	var modifiers [4]M
	for index := range modifiers {
		size := transferByte(0)
		name := readName(size)
		id := idByName(name)
		modifiers[index] = modifierByID(id)
	}
	return modifiers
}

func writeMapModifierSlots[I any, S comparable](
	data I,
	loadSlot func(I, int) S,
	nameLength func(S) uint32,
	transferByte func(uint8) uint8,
	writeName func(S, uint8),
) {
	var empty S
	for index := range 4 {
		slot := loadSlot(data, index)
		if slot == empty {
			transferByte(0)
			continue
		}
		size := transferByte(uint8(nameLength(slot)))
		// GAME.EXE reloads the slot after writing the length byte.
		writeName(loadSlot(data, index), size)
	}
}

func readMapModifierName_426AC0(cf *cryptfile.CryptFile, size uint8) string {
	if size == 0 {
		_, _ = cf.ReadWrite(nil)
		return ""
	}
	var buffer [256]byte
	name := buffer[:size]
	_, _ = cf.ReadWrite(name)
	first, _, _ := bytes.Cut(name, []byte{0})
	return string(first)
}

func writeMapModifierName_426AC0(cf *cryptfile.CryptFile, modifier *server.ModifierEff, size uint8) {
	if size == 0 {
		_, _ = cf.ReadWrite(nil)
		return
	}
	name := []byte(modifier.Name())
	_, _ = cf.ReadWrite(name[:size])
}
