package legacy

import (
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	mapgenSavedWorldObjectsOffset_74EFE0 = 0x74EFE0 - 0x5D4594
	mapgenMaxAttempts                    = 100       // GAME.EXE 004D432A and 004D5F3D.
	mapgenObjectScriptSuffix_5B7632      = `\nc.obj` // Suffix of the format at 005B7630.
)

// retryMapGeneration_4D435B follows the same attempt loop as 004D5F58.
// GAME.EXE PE32 file offset 0xD435B.
func retryMapGeneration_4D435B(generateAttempt func() int) bool {
	for range mapgenMaxAttempts {
		switch generateAttempt() {
		case 0:
			return false
		case 1:
			return true
		}
	}
	return false
}

func mapgenFileAbsent(path string) bool {
	_, err := ifs.Stat(path)
	return os.IsNotExist(err)
}

// finalizeMapgenObjectScript_4D4376 moves the merged script into nc.obj.
// The in-memory entry at 004D5F6B requires both files.
func finalizeMapgenObjectScript_4D4376(allowMissing bool) bool {
	objectScript := datapath.Data() + mapgenObjectScriptSuffix_5B7632
	mergedScript := datapath.Data() + mapgenMergedScriptSuffix_5B73C0
	return publishMapgenObjectScript_4D4376(objectScript, mergedScript, allowMissing)
}

func publishMapgenObjectScript_4D4376(objectScript, mergedScript string, allowMissing bool) bool {
	if (!allowMissing || !mapgenFileAbsent(objectScript)) && ifs.Remove(objectScript) != nil {
		return false
	}
	if allowMissing && mapgenFileAbsent(mergedScript) {
		return true
	}
	return ifs.Rename(mergedScript, objectScript) == nil
}

func finalizeMapgenObjectScriptInWorld_4D4376(world *server.Server, allowMissing bool) bool {
	if world == nil {
		return finalizeMapgenObjectScript_4D4376(allowMissing)
	}
	script := &world.MapgenWorkspace.Script
	if script.Directory == "" {
		script.ObjectPath, script.ReadyToSave = "", allowMissing
		return allowMissing
	}
	paths := mapgenScriptFilesInDirectory(script.Directory)
	if !publishMapgenObjectScript_4D4376(paths.current, paths.merged, allowMissing) {
		return false
	}
	script.ObjectPath, script.ReadyToSave = paths.current, true
	return true
}

func clearGeneratedMapMetadata_4D4357(world *server.Server) *MapMetadataRecord {
	metadata := MapMetadataInWorld_974880(world)
	*metadata = MapMetadataRecord{}
	return metadata
}

type mapgenServerEntryServices struct {
	resetMap      func()
	makeDirectory func(string) error
	saveMap       func(string, int) bool
}

func mapgenSavedWorldObjectsInWorld(world *server.Server) **server.Object {
	if world != nil {
		return &world.MapgenWorkspace.SavedWorldObjects
	}
	slot := memmap.PtrPtr(0x5D4594, mapgenSavedWorldObjectsOffset_74EFE0)
	return (**server.Object)(unsafe.Pointer(slot))
}

func generateServerMap_4D4320(generateAttempt func() int, world *server.Server, services mapgenServerEntryServices) int {
	services.resetMap()
	noxflags.SetGame(noxflags.GameMapGeneration)
	savedWorldObjects := mapgenSavedWorldObjectsInWorld(world)
	*savedWorldObjects = mapgenServerInWorld(world).Objs.GetAndZeroObjects()
	metadata := clearGeneratedMapMetadata_4D4357(world)
	if !retryMapGeneration_4D435B(generateAttempt) || !finalizeMapgenObjectScriptInWorld_4D4376(world, true) {
		return 0
	}
	// GAME.EXE 004D441A clears each generated object's PE32 field at +0x2C.
	for object := mapgenServerInWorld(world).Objs.First(); object != nil; object = object.Next() {
		object.ScriptIDVal = 0
	}
	Nox_xxx_mapGenMakeInfo_4D5DB0(unsafe.Pointer(metadata))
	// GAME.EXE 004D445E–004D447A rereads the area name and root after mkdir.
	directory := datapath.Data() + `\Maps\$` + mapgenAreaNameInWorld(world)
	_ = services.makeDirectory(directory)
	root := datapath.Data()
	areaName := mapgenAreaNameInWorld(world)
	if !services.saveMap(root+`\Maps\$`+areaName+`\$`+areaName+".map", 1) {
		return 0
	}
	services.resetMap()
	mapgenServerInWorld(world).Objs.SetObjects(*savedWorldObjects)
	*savedWorldObjects = nil
	noxflags.UnsetGame(noxflags.GameMapGeneration)
	return 1
}

// generateMapInMemory_4D5F30 leaves the generated objects in the active world.
// GAME.EXE PE32 file offset 0xD5F30.
func generateMapInMemory_4D5F30(generateAttempt func() int) int {
	noxflags.SetGame(noxflags.GameMapGeneration)
	metadata := clearGeneratedMapMetadata_4D4357(nil)
	if !retryMapGeneration_4D435B(generateAttempt) || !finalizeMapgenObjectScript_4D4376(false) {
		return 0
	}
	Nox_xxx_mapGenMakeInfo_4D5DB0(unsafe.Pointer(metadata))
	noxflags.UnsetGame(noxflags.GameMapGeneration)
	return 1
}

func mapgenAreaName_5B74E4() *byte {
	return memmap.PtrUint8(0x587000, mapgenAreaNameOffset_5B74E4)
}

func mapgenAreaNameInWorld(world *server.Server) string {
	if world != nil {
		return world.MapgenWorkspace.AreaName()
	}
	return alloc.GoString(mapgenAreaName_5B74E4())
}

// GenerateServerMapInWorld_4D4320 generates and saves the world's selected area.
// GAME.EXE PE32 file offset 0xD4320.
func GenerateServerMapInWorld_4D4320(world *server.Server, resetMap func(int32)) int {
	defer ReleaseMapgenScriptWorkspace_4D3C30(world)
	services := mapgenServerEntryServices{
		resetMap:      func() { resetMap(MapCleanupPreservePlayerState) },
		makeDirectory: ifs.Mkdir,
		saveMap: func(path string, compress int) bool {
			previousSource := world.Map.SourceFilename
			world.Map.SourceFilename = filepath.Base(strings.ReplaceAll(path, "\\", "/"))
			defer func() { world.Map.SourceFilename = previousSource }()
			return SaveMapFileInWorld_51E010(world, path, compress)
		},
	}
	return generateServerMap_4D4320(func() int { return generateMapAttemptInWorld_4D44E0(world) }, world, services)
}

// GenerateServerMap_4D4320 bridges the legacy name slot for existing Go callers.
func GenerateServerMap_4D4320() int {
	world := GetServer().S()
	world.MapgenWorkspace.SetAreaName(mapgenAreaNameInWorld(nil))
	result := GenerateServerMapInWorld_4D4320(world, func(mode int32) {
		Nox_xxx_mapSwitchLevel_4D12E0(mode == MapCleanupPreservePlayerState)
	})
	SetMapgenAreaName_4D42E0(world.MapgenWorkspace.AreaName())
	return result
}

// Deprecated: Use GenerateServerMap_4D4320.
func Nox_xxx_mapGenStart_4D4320() int { return GenerateServerMap_4D4320() }
