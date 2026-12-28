package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func floorNeedsTexture_4117E0(tile *server.TileDef) int32 {
	if tile == nil {
		return 0
	}
	floorName := tile.Name()
	const texturedFloorNames_58D778 = 0x58D778 - 0x587000
	for nameOffset := uintptr(texturedFloorNames_58D778); ; nameOffset += 4 {
		name := *memmap.PtrPtr(0x587000, nameOffset)
		if name == nil {
			return 0
		}
		if alloc.GoString((*byte)(name)) == floorName {
			return 1
		}
	}
}

func Nox_thing_skip_spells_415100(file *binfile.MemFile) {
	skipSpellDefinitions_415100(file)
}

func Nox_thing_read_ability_415320(file *binfile.MemFile) {
	skipAbilityDefinitions_415320(file)
}

func Nox_thing_skip_AUD_414D40(file *binfile.MemFile) {
	skipAudioDefinitions_414D40(file)
}

func Nox_thing_read_image_415240(file *binfile.MemFile) {
	skipImageResources_415240(file)
}

func Nox_thing_read_WALL_414F60(file *binfile.MemFile, scratch []byte) int {
	if cap(scratch) < 256*1024 {
		panic(cap(scratch))
	}
	return int(skipWallDefinition_414F60(file, unsafe.Pointer(&scratch[0])))
}

func Nox_thing_read_FLOR_414DB0(file *binfile.MemFile) int {
	return int(skipFloorDefinition_414DB0(file))
}

func Nox_thing_read_EDGE_414E70(file *binfile.MemFile, scratch []byte) int {
	if cap(scratch) < 256*1024 {
		panic(cap(scratch))
	}
	return int(skipFloorEdgeDefinition_414E70(file, unsafe.Pointer(&scratch[0])))
}

func Nox_thing_read_audio_415660(file *binfile.MemFile, scratch []byte) int {
	if cap(scratch) < 256*1024 {
		panic(cap(scratch))
	}
	return int(readAudioDefinitions_415660(file, unsafe.Pointer(&scratch[0])))
}

func Nox_thing_read_FLOR_411540(file *binfile.MemFile, scratch []byte) int {
	return ReadFloorDefinitionInWorld_411540(nil, file, scratch)
}

func ReadFloorDefinitionInWorld_411540(world *server.Server, file *binfile.MemFile, scratch []byte) int {
	if cap(scratch) < 256*1024 {
		panic(cap(scratch))
	}
	return int(readFloorDefinition(file, unsafe.Pointer(&scratch[0]), floorTileDefinitionsInWorld(world)))
}

func Nox_thing_read_EDGE_411850(file *binfile.MemFile, scratch []byte) int {
	return ReadFloorEdgeDefinitionInWorld_411850(nil, file, scratch)
}

func ReadFloorEdgeDefinitionInWorld_411850(world *server.Server, file *binfile.MemFile, scratch []byte) int {
	if cap(scratch) < 256*1024 {
		panic(cap(scratch))
	}
	return int(readFloorEdgeDefinition(file, unsafe.Pointer(&scratch[0]), floorEdgeCatalogInWorld(world)))
}

func Nox_thing_skip_AVNT_452B00(file *binfile.MemFile) {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	game2AudioSkip452B00(file)
}

func Nox_thing_read_AVNT_452890(file *binfile.MemFile, scratch []byte) int {
	if cap(scratch) < 256*1024 {
		panic(cap(scratch))
	}
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	return int(readClientAVNTDefinition_452890(file, unsafe.Pointer(&scratch[0])))
}

func LoadAllBinFileSectionsResetCounters() {
	floorTileStorage.Count = 0
	ResetFloorEdgeDefinitionCount_611C48()
}

func ResetFloorEdgeDefinitionCount_611C48() {
	clientDisplayStorageNative.floorEdgeDefinitionCount_611C48 = 0
}
