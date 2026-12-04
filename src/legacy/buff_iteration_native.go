package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	buffIterationTableOffset_5971D0    = 66000 // GAME.EXE 00424CC5 selects the first entry in the buff iteration table.
	buffIterationNextWordOffset_5971D4 = 66004 // GAME.EXE 00424D50 reads the ID after the matched entry.
)

func buffIterationCountNative424CB0(unit *server.Object) byte {
	var count byte
	for i := int32(0); i < buffIterationCountScalar424CB0(); i++ {
		buff := int32(*memmap.PtrUint32(0x587000, buffIterationTableOffset_5971D0+4*uintptr(i)))
		if unitBuffTestLegacy4FF350(unit, buff) != 0 {
			count++
		}
	}
	return count
}

func buffIterationFirstNative424D00() int32 {
	if buffIterationCountScalar424CB0() <= 0 {
		return -1
	}
	return int32(*memmap.PtrUint32(0x587000, buffIterationTableOffset_5971D0))
}

func buffIterationNextNative424D20(buff int32) int32 {
	count := buffIterationCountScalar424CB0()
	for i := int32(0); i < count; i++ {
		if int32(*memmap.PtrUint32(0x587000, buffIterationTableOffset_5971D0+4*uintptr(i))) == buff && i < count-1 {
			return int32(*memmap.PtrUint32(0x587000, buffIterationNextWordOffset_5971D4+4*uintptr(i)))
		}
	}
	return -1
}

// The extracted C scalar is independent of the raw blob at the same PE32
// address. Keep its live owner while the table retains packed DWORD stride.
func buffIterationCountScalar424CB0() int32 {
	return int32(worldWordStorage.buffIterationTableCount_597244)
}

func unitBuffTestLegacy4FF350(unit *server.Object, buff int32) int32 {
	return unit.UnitBuffTest4FF350(buff)
}
