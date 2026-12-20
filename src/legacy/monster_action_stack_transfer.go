package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import (
	"bytes"
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_AssignIfGreater_52A420
func nox_xxx_AssignIfGreater_52A420(value *C.int, delta C.int) C.int {
	shifted := shiftedMonsterActionFrame(uint32(*value), int32(delta))
	*value = C.int(max(shifted, 1))
	return C.int(shifted)
}

func legacyActionTransferBytes(data []byte) C.int {
	ptr := (*C.uchar)(unsafe.Pointer(unsafe.SliceData(data)))
	return C.int(nox_xxx_fileReadWrite_426AC0_file3_fread_impl(ptr, C.size_t(len(data)), nil, 0))
}

//export sub_52A440
func sub_52A440(_ C.int, record unsafe.Pointer, delta C.int) C.int {
	if record == nil {
		return 0
	}
	item := (*server.AIStackItem)(record)
	name, ok := monsterActionNameNative534650(item.Action)
	if !ok {
		return 0
	}
	reading := cryptfile.Global().ReadOnly()
	var nameBytes [256]byte
	length := [1]byte{byte(copy(nameBytes[:], name))}
	legacyActionTransferBytes(length[:])
	storedName := nameBytes[:length[0]]
	legacyActionTransferBytes(storedName)
	if end := bytes.IndexByte(storedName, 0); end >= 0 {
		storedName = storedName[:end]
	}
	item.Action = uint32(monsterActionByName528DB0(string(storedName), monsterSavedActionCount, ai.ACTION_IDLE))
	// As in the PE32 table, unused argument kinds have value zero (point).
	// This compatibility entry uses the count read from the stream.
	var kinds [len(item.Args) / 2]monsterActionArgKind
	args := monsterSavedActionArgs[item.Action]
	copy(kinds[:], args)
	count := [1]byte{byte(len(args))}
	legacyActionTransferBytes(count[:])
	if int(count[0]) > len(kinds) {
		return 0
	}
	for i, kind := range kinds[:count[0]] {
		slot := i * 2
		value := uint32(item.Args[slot])
		width := 4
		switch kind {
		case monsterActionArgPoint:
			width = 8
		case monsterActionArgObject:
			if !reading && item.Args[slot] != 0 {
				value = uint32(item.ArgObj(slot).ScriptIDVal)
			}
		case monsterActionArgWaypoint:
			if !reading && item.Args[slot] != 0 {
				value = legacyActionWaypointIndex(item.Args[slot])
			}
		case monsterActionArgNumber, monsterActionArgDistance, monsterActionArgFrame, monsterActionArgWord32:
		case monsterActionArgByte:
			width = 1
		default:
			return C.int(kind)
		}
		var data [8]byte
		binary.LittleEndian.PutUint32(data[:4], value)
		binary.LittleEndian.PutUint32(data[4:], uint32(item.Args[slot+1]))
		legacyActionTransferBytes(data[:width])
		if !reading {
			continue
		}
		value = binary.LittleEndian.Uint32(data[:4])
		if kind == monsterActionArgFrame {
			value = uint32(max(shiftedMonsterActionFrame(value, int32(delta)), 1))
		}
		item.Args[slot] = uintptr(value)
		if width == 8 {
			item.Args[slot+1] = uintptr(binary.LittleEndian.Uint32(data[4:]))
		}
	}
	var startedWord [4]byte // 0052A5AE transfers action record +0x14 as a DWORD.
	binary.LittleEndian.PutUint32(startedWord[:], item.Started)
	result := legacyActionTransferBytes(startedWord[:])
	item.Started = binary.LittleEndian.Uint32(startedWord[:])
	return result
}
