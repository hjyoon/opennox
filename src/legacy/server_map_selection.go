package legacy

import (
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func PendingMapStem_409B80() string {
	return alloc.GoString((*byte)(pendingMapStemPointer_409B80()))
}

func PendingMapStemInWorld_409B80(world *server.Server) string {
	if usesSharedMapState(world) {
		return PendingMapStem_409B80()
	}
	return world.Map.PendingRoundStem_5D5310
}

func setPendingMapStemInWorld_409B50(world *server.Server, name string) {
	if usesSharedMapState(world) {
		copyPendingMapStem_409B50(unsafe.Pointer(alloc.InternCString(name)))
		return
	}
	world.Map.PendingRoundStem_5D5310, _, _ = strings.Cut(name, "\x00")
}

// SelectMapFilenameInWorld_409D70 keeps the normal game's ABI buffers.
func SelectMapFilenameInWorld_409D70(world *server.Server, filename string) {
	if usesSharedMapState(world) {
		SetCurrentMapFilename_409D70(filename)
		return
	}
	filename, _, _ = strings.Cut(filename, "\x00")
	if legacycrt.ASCIINameKey_407B00(filename) == legacycrt.ASCIINameKey_407B00(selectedMapFilename(world)) {
		return
	}
	stored := filename[:min(len(filename), currentMapFilenameBufferBytes_409D88-1)]
	basename := stored
	if slash := strings.LastIndexByte(filename, '\\'); slash >= 0 {
		basename = filename[slash+1:]
	}
	world.MapSelection = server.MapSelection{
		Filename: stored,
		Name:     mapSelectionName_409D70(basename),
		Set:      true,
	}
	setServerSettingsDirtyInWorld_5D5360(world, 1)
}

func SelectedMapFilenameInWorld_409B30(world *server.Server) string {
	if usesSharedMapState(world) {
		return CurrentMapFilename_409B30()
	}
	return selectedMapFilename(world)
}

func selectedMapFilename(world *server.Server) string {
	if world.MapSelection.Set {
		return world.MapSelection.Filename
	}
	return world.Map.SourceFilename
}

func SelectedMapNameInWorld_409B40(world *server.Server) string {
	if usesSharedMapState(world) {
		return CurrentMapName_409B40()
	}
	if world.MapSelection.Set {
		return world.MapSelection.Name
	}
	return mapSelectionName_409D70(world.Map.SourceFilename)
}

func mapSelectionName_409D70(basename string) string {
	length := min(max(len(basename)-mapFilenameExtensionBytes_409DBC, 0), currentMapNameBufferBytes_85B420-1)
	return basename[:length]
}
