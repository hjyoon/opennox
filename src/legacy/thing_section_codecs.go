package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func thingTileFacade4117E0(tile *server.TileDef) int32 {
	if tile == nil {
		return 0
	}
	want := alloc.GoString(&tile.NameBuf[0])
	for off := uintptr(26488); ; off += 4 {
		p := *memmap.PtrPtr(0x587000, off)
		if p == nil {
			return 0
		}
		if alloc.GoString((*byte)(p)) == want {
			return 1
		}
	}
}

func Nox_thing_skip_spells_415100(f *binfile.MemFile) {
	thingSkipSpellsNative415100(f)
}

func Nox_thing_read_ability_415320(f *binfile.MemFile) {
	thingReadAbilityNative415320(f)
}

func Nox_thing_skip_AUD_414D40(f *binfile.MemFile) {
	thingSkipAudioNative414D40(f)
}

func Nox_thing_read_image_415240(f *binfile.MemFile) {
	thingReadImageNative415240(f)
}

func Nox_thing_read_WALL_414F60(f *binfile.MemFile, buf []byte) int {
	if cap(buf) < 256*1024 {
		panic(cap(buf))
	}
	return int(thingReadWallNative414F60(f, unsafe.Pointer(&buf[0])))
}

func Nox_thing_read_FLOR_414DB0(f *binfile.MemFile) int {
	return int(thingReadFloorNative414DB0(f))
}

func Nox_thing_read_EDGE_414E70(f *binfile.MemFile, buf []byte) int {
	if cap(buf) < 256*1024 {
		panic(cap(buf))
	}
	return int(thingReadEdgeNative414E70(f, unsafe.Pointer(&buf[0])))
}

func Nox_thing_read_audio_415660(f *binfile.MemFile, buf []byte) int {
	if cap(buf) < 256*1024 {
		panic(cap(buf))
	}
	return int(thingReadAudioNative415660(f, unsafe.Pointer(&buf[0])))
}

func Nox_thing_read_FLOR_411540(f *binfile.MemFile, buf []byte) int {
	if cap(buf) < 256*1024 {
		panic(cap(buf))
	}
	return int(readFloorDefinition_411540(f, unsafe.Pointer(&buf[0])))
}

func Nox_thing_read_EDGE_411850(f *binfile.MemFile, buf []byte) int {
	if cap(buf) < 256*1024 {
		panic(cap(buf))
	}
	return int(thingReadEdgeNative411850(f, unsafe.Pointer(&buf[0])))
}

func Nox_thing_skip_AVNT_452B00(f *binfile.MemFile) {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	game2AudioSkip452B00(f)
}

func Nox_thing_read_AVNT_452890(f *binfile.MemFile, buf []byte) int {
	if cap(buf) < 256*1024 {
		panic(cap(buf))
	}
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	return int(game2AudioParseAVNT452890(f, unsafe.Pointer(&buf[0])))
}

func LoadAllBinFileSectionsResetCounters() {
	floorTileStorage.count = 0
	clientDisplayStorageNative.edgeCount = 0
}
