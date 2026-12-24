package blobdata

import (
	_ "embed"
	"encoding/binary"

	"github.com/opennox/opennox/v1/common/memmap"
	_ "github.com/opennox/opennox/v1/common/memmap/nox"
)

//go:embed blob_581450.dat
var data581450 []byte

//go:embed blob_587000.dat
var data587000 []byte

// Direction16_5B5E58 reads the original signed direction pair scaled by 16.
func Direction16_5B5E58(angle byte) (x, y int32) {
	const tableOffset = 0x5B5E58 - 0x587000
	index := tableOffset + 8*int(angle)
	pair := data587000[index : index+8]
	return int32(binary.LittleEndian.Uint32(pair)), int32(binary.LittleEndian.Uint32(pair[4:]))
}

// SightWallSegmentMask_5AE7E4 reads the static byte indexed at GAME.EXE 00496375.
func SightWallSegmentMask_5AE7E4(orientation byte) byte {
	const tableOffset = 0x5AE7E4 - 0x587000
	return data587000[tableOffset+int(orientation)]
}

// OverheadStatusRunningOffset_5AB7B8 reads the running offset used by 00474F66.
func OverheadStatusRunningOffset_5AB7B8(direction byte) (x, y int32) {
	return statusRunningOffset(0x5AB7B8-0x587000, direction)
}

// SphericalShieldRunningOffset_5AB800 reads the running offset used by 00475430.
func SphericalShieldRunningOffset_5AB800(direction byte) (x, y int32) {
	return statusRunningOffset(0x5AB800-0x587000, direction)
}

func statusRunningOffset(table int, direction byte) (x, y int32) {
	index := table + 8*int(direction)
	pair := data587000[index : index+8]
	if direction >= 9 {
		// The unchecked PE32 lookup can reach neighboring mutable fields.
		pair = memmap.Slice(0x587000, uintptr(index))
	}
	return int32(binary.LittleEndian.Uint32(pair)), int32(binary.LittleEndian.Uint32(pair[4:]))
}

func InitData() {
	memmap.ResetPointerSlots()
	if n := copy(memmap.BlobByAddr(0x581450).Data, data581450); n != len(data581450) {
		panic("cannot init blob")
	}
	if n := copy(memmap.BlobByAddr(0x587000).Data, data587000); n != len(data587000) {
		panic("cannot init blob")
	}
}
