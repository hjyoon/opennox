package legacy

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/opennox/libs/ifs"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const characterSavePrefixBytes = 6

// GAME.EXE 004A7986 reads the first six name bytes with a narrow %.6s.
func characterSaveRawPrefix(name [25]uint16) string {
	var prefix [characterSavePrefixBytes]byte
	for i, unit := range name[:len(prefix)/2] {
		binary.LittleEndian.PutUint16(prefix[2*i:], unit)
	}
	return alloc.GoStringS(prefix[:])
}

func validCharacterSavePrefix(prefix string) bool {
	for _, char := range prefix {
		if char < ' ' || strings.ContainsRune(`<>:"/\|?*`, char) {
			return false
		}
	}
	return true
}

func findAvailableCharacterSaveSlot_4A7971(dir string, name [25]uint16) string {
	raw := characterSaveRawPrefix(name)
	namePrefix := name[:(len(raw)+1)/2]
	prefix, err := decodeCharacterSavePrefix(raw, namePrefix)
	if err != nil || !validCharacterSavePrefix(prefix) {
		prefix = "~" + hex.EncodeToString([]byte(raw))
	}
	// An earlier build may have written the narrow bytes through the Go file API.
	checkOldName := prefix != raw && validCharacterSavePrefix(raw)
	for index := range 100 {
		suffix := fmt.Sprintf("%02d.plr", index)
		if characterSaveSlotExists(dir, prefix+suffix) {
			continue
		}
		if checkOldName && characterSaveSlotExists(dir, raw+suffix) {
			continue
		}
		return prefix + suffix
	}
	return ""
}

func characterSaveSlotExists(dir, name string) bool {
	file, err := ifs.Open(filepath.Join(dir, name))
	if err != nil {
		return false
	}
	_ = file.Close()
	return true
}
