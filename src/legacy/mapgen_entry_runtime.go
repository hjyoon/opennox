package legacy

import (
	"os"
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
	root := datapath.Data()
	return publishMapgenObjectScript_4D4376(root+mapgenObjectScriptSuffix_5B7632, root+mapgenMergedScriptSuffix_5B73C0, allowMissing)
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

func clearGeneratedMapMetadata_4D4357() *MapMetadataRecord {
	metadata := CurrentMapMetadata_974880()
	*metadata = MapMetadataRecord{}
	return metadata
}

func generateServerMap_4D4320(generateAttempt func() int, world *server.Server) int {
	Nox_xxx_mapSwitchLevel_4D12E0(true)
	noxflags.SetGame(noxflags.GameMapGeneration)
	savedWorldObjects := memmap.PtrPtr(0x5D4594, mapgenSavedWorldObjectsOffset_74EFE0)
	*savedWorldObjects = unsafe.Pointer(GetServer().S().Objs.GetAndZeroObjects())
	metadata := clearGeneratedMapMetadata_4D4357()
	if !retryMapGeneration_4D435B(generateAttempt) || !finalizeMapgenObjectScriptInWorld_4D4376(world, true) {
		return 0
	}
	// GAME.EXE 004D441A clears each generated object's PE32 field at +0x2C.
	for object := GetServer().S().Objs.First(); object != nil; object = object.Next() {
		object.ScriptIDVal = 0
	}
	Nox_xxx_mapGenMakeInfo_4D5DB0(unsafe.Pointer(metadata))
	areaName := alloc.GoString(mapgenAreaName_5B74E4())
	// GAME.EXE 004D4446 and 004D4474 use the path formats at 005B764C and 005B7658.
	directory := datapath.Data() + `\Maps\$` + areaName
	_ = ifs.Mkdir(directory)
	if !SaveMapFile_51E010(directory+`\$`+areaName+".map", 1) {
		return 0
	}
	Nox_xxx_mapSwitchLevel_4D12E0(true)
	GetServer().S().Objs.SetObjects((*server.Object)(*savedWorldObjects))
	*savedWorldObjects = nil
	noxflags.UnsetGame(noxflags.GameMapGeneration)
	return 1
}

// generateMapInMemory_4D5F30 leaves the generated objects in the active world.
// GAME.EXE PE32 file offset 0xD5F30.
func generateMapInMemory_4D5F30(generateAttempt func() int) int {
	noxflags.SetGame(noxflags.GameMapGeneration)
	metadata := clearGeneratedMapMetadata_4D4357()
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

// GenerateServerMap_4D4320 generates and saves the requested server area.
// GAME.EXE PE32 file offset 0xD4320.
func GenerateServerMap_4D4320() int {
	world := GetServer().S()
	defer ReleaseMapgenScriptWorkspace_4D3C30(world)
	return generateServerMap_4D4320(func() int { return generateMapAttemptInWorld_4D44E0(world) }, world)
}

// Deprecated: Use GenerateServerMap_4D4320.
func Nox_xxx_mapGenStart_4D4320() int { return GenerateServerMap_4D4320() }
