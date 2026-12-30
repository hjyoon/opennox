package legacy

import (
	"bytes"
	"io"
	"strings"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/log"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var gameLog = log.New("game")

const (
	mapCycleLineLimit                   = 126 // GAME.EXE 004D0ACD supplies a 127-byte fgets buffer.
	mapCyclePathSize                    = 1024
	mapCycleFilenameSuffixOffset_5A037C = 0x5A037C - 0x587000
)

// GAME.EXE 005B5D58 stores six name and mode pairs in this order.
var mapCycleSections_5B5D58 = [server.MapCycleModes]struct {
	header string
	flags  int32
}{
	{"[ELIMINATION]", int32(noxflags.GameModeElimination)},
	{"[DEATHMATCH]", int32(noxflags.GameModeArena)},
	{"[CAPTURE THE FLAG]", int32(noxflags.GameModeCTF)},
	{"[KING OF THE REALM]", int32(noxflags.GameModeKOTR)},
	{"[FLAGBALL]", int32(noxflags.GameModeFlagBall)},
	{"[QUEST]", int32(noxflags.GameModeQuest)},
}

// GAME.EXE 004D0C92 (PE32 0x0D0C92) compares each header in the C locale.
func mapCycleSectionMode_4D0C80(line string) int32 {
	headerKey := legacycrt.ASCIINameKey_407B00(line)
	for mode, section := range mapCycleSections_5B5D58 {
		if legacycrt.ASCIINameKey_407B00(section.header) == headerKey {
			return int32(mode)
		}
	}
	return -1
}

// The compatibility export returns a writable slot with process lifetime.
var sharedMapCycle_74E620, _ = alloc.New(server.MapCycle{})

var standaloneMapCycleEnabled_74E658 int32

func mapCycleInWorld(world *server.Server) *server.MapCycle {
	if usesSharedMapState(world) {
		return sharedMapCycle_74E620
	}
	return &world.Map.Cycle
}

func mapCycleSlot_749B20(cycle *server.MapCycle, mode, index int32) *server.MapCycleEntry {
	// 004D0D44 forms the byte offset with PE32 wraparound.
	offset := uint32(mode*server.MapCycleMapLimit+index) * server.MapCycleEntryBytes
	if offset >= uint32(len(cycle.Entries)*server.MapCycleEntryBytes) {
		return nil
	}
	return &cycle.Entries[offset/server.MapCycleEntryBytes]
}

func appendMapCycleEntry(cycle *server.MapCycle, mode int32, name string) {
	count := &cycle.Counts[mode]
	slot := &cycle.Entries[mode*server.MapCycleMapLimit+*count]
	alloc.StrCopyZero(slot[:], name)
	*count++
}

func appendMapCycleFilename_4417E0(dst *uint16, name *byte) {
	if dst == nil || name == nil {
		return
	}
	suffix := unsafe.Slice((*byte)(memmap.PtrOff(0x587000, mapCycleFilenameSuffixOffset_5A037C)), 5)
	text, _, _ := strings.Cut(alloc.GoString(name)+string(suffix), "\x00")
	// The original %S formatter widens bytes and ignores string width and precision.
	wide, free := game1ByteWide(text + "\t\t")
	defer free()
	appendLegacyWide(dst, &wide[0])
}

func trimMapCycleLineEnd_4D0CC0(raw []byte) []byte {
	if end := bytes.IndexAny(raw, "\x00\r\n"); end >= 0 {
		return raw[:end]
	}
	return raw
}

func readMapCycleLine(file *binfile.File) (string, bool) {
	raw, err := file.ReadStringLimit(mapCycleLineLimit)
	// GAME.EXE's fgets returns the final chunk when EOF follows its bytes.
	if err != nil && (err != io.EOF || len(raw) == 0) {
		return "", false
	}
	return string(trimMapCycleLineEnd_4D0CC0(raw)), true
}

func LoadMapCycle_4D0A30() {
	LoadMapCycleInWorld_4D0A30(activeGameSettingsWorld())
}

func LoadMapCycleInWorld_4D0A30(world *server.Server) {
	loadMapCycle_4D0A30(world, false)
}

func loadMapCycle_4D0A30(world *server.Server, legacyStream bool) {
	cycle := mapCycleInWorld(world)
	clear(cycle.Counts[:])
	var localPath [mapCyclePathSize]byte
	path := localPath[:]
	if usesSharedMapState(world) {
		path = mapCyclePath_748720()[:]
	}
	alloc.StrCopyZero(path, datapath.Data()+"\\mapcycle.txt")
	input, err := ifs.Open(alloc.GoStringS(path))
	if err != nil {
		SetMapCycleEnabledInWorld_4D0D90(world, 0)
		return
	}
	file := binfile.NewTextFile(input)
	defer file.Close()

	mode := int32(1)
	if line, ok := readMapCycleLine(file); ok {
		if next := mapCycleSectionMode_4D0C80(line); next >= 0 {
			mode = next
		} else {
			appendMapCycleEntry(cycle, mode, line)
		}
	}
	metadata := MapMetadataInWorld_974880(world)
	for line, ok := readMapCycleLine(file); ok; line, ok = readMapCycleLine(file) {
		if next := mapCycleSectionMode_4D0C80(line); next >= 0 {
			mode = next
			continue
		}
		if line == "" || cycle.Counts[mode] >= server.MapCycleMapLimit {
			continue
		}
		gameModeFlags := mapCycleModeFlags_4D0C70(mode)
		name, _, _ := strings.Cut(strings.TrimLeft(line, "."), ".")
		if checkNamedMapMetadata_4CFE10(name, metadata, legacyStream) &&
			mapMetadataGameModeFlags_4CFFA0(metadata)&gameModeFlags != 0 {
			appendMapCycleEntry(cycle, mode, line)
		}
	}
}

func mapCycleModeFlags_4D0C70(mode int32) int32 {
	if uint32(mode) >= server.MapCycleModes {
		return 0
	}
	return mapCycleSections_5B5D58[mode].flags
}

func mapCycleModeByFlags_4D0D50(gameFlags int32) int32 {
	for mode, section := range mapCycleSections_5B5D58 {
		if gameFlags&section.flags != 0 {
			return int32(mode)
		}
	}
	return 0
}

func setMapCycleEnabled_4D0D90(value int32) int32 {
	SetMapCycleEnabledInWorld_4D0D90(activeGameSettingsWorld(), value)
	return value
}

func mapCycleEnabledWord_74E658(world *server.Server) *int32 {
	if world == nil {
		return &standaloneMapCycleEnabled_74E658
	}
	return &world.Map.CycleEnabled_74E658
}

func SetMapCycleEnabledInWorld_4D0D90(world *server.Server, value int32) {
	*mapCycleEnabledWord_74E658(world) = value
}

func ClearMapCycle_4D0DA0() {
	cycle := mapCycleInWorld(activeGameSettingsWorld())
	clear(cycle.NextIndices[:])
	clear(cycle.Counts[:])
}

func setMapCycleIndex_4D0DC0(gameFlags, nextMapIndex int32) int32 {
	mode := mapCycleModeByFlags_4D0D50(gameFlags)
	mapCycleInWorld(activeGameSettingsWorld()).NextIndices[mode] = nextMapIndex
	return mode
}

func mapCycleIndex_4D0DE0(gameFlags int32) int32 {
	mode := mapCycleModeByFlags_4D0D50(gameFlags)
	return mapCycleInWorld(activeGameSettingsWorld()).NextIndices[mode]
}

func nextMapCycleEntry_4D0CF0(world *server.Server) *server.MapCycleEntry {
	cycle := mapCycleInWorld(world)
	mode := mapCycleModeByFlags_4D0D50(int32(GameFlagsInWorld_40A5B0(world)))
	count := cycle.Counts[mode]
	if count == 0 {
		return nil
	}
	index := &cycle.NextIndices[mode]
	// GAME.EXE 004D0D1A accepts equality and 004D0D32 uses signed IDIV.
	if *index > count {
		*index = 0
	}
	selected := *index
	*index = (*index + 1) % count
	return mapCycleSlot_749B20(cycle, mode, selected)
}

func checkNamedMapMetadata_4CFE10(name string, dst *MapMetadataRecord, legacyStream bool) bool {
	if err := ReadNamedMapMetadata_4CFE10(name, dst, legacyStream); err != nil {
		gameLog.Println("check map file:", err)
		return false
	}
	return true
}

// NextMapCycleName_4D0CF0 distinguishes an empty name from an absent entry.
func NextMapCycleName_4D0CF0() (string, bool) {
	return NextMapCycleNameInWorld_4D0CF0(activeGameSettingsWorld())
}

func NextMapCycleNameInWorld_4D0CF0(world *server.Server) (string, bool) {
	entry := nextMapCycleEntry_4D0CF0(world)
	if entry == nil {
		return "", false
	}
	return alloc.GoStringS(entry[:]), true
}

func MapCycleEnabled_4D0D70() int {
	return MapCycleEnabledInWorld_4D0D70(activeGameSettingsWorld())
}

func MapCycleEnabledInWorld_4D0D70(world *server.Server) int {
	return bool2int(*mapCycleEnabledWord_74E658(world) != 0 || noxflags.HasEngine(noxflags.EngineNoRendering))
}

func SetMapCycleEnabled_4D0D90(value int) { setMapCycleEnabled_4D0D90(int32(value)) }

func SetMapCycleIndex_4D0DC0(gameFlags uint32, nextMapIndex int) {
	setMapCycleIndex_4D0DC0(int32(gameFlags), int32(nextMapIndex))
}

func MapCycleIndex_4D0DE0(gameFlags uint32) int { return int(mapCycleIndex_4D0DE0(int32(gameFlags))) }
