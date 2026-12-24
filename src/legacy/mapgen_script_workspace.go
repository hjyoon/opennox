package legacy

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type mapgenScriptPaths struct {
	current, previous, merged string
}

func legacyMapgenScriptPaths() mapgenScriptPaths {
	return mapgenScriptPaths{
		current:  alloc.GoString((*byte)(memmap.PtrOff(0x973F18, mapgenCurrentScriptPathOffset_97B740))),
		previous: alloc.GoString((*byte)(memmap.PtrOff(0x973F18, mapgenPreviousScriptPathOffset_97CBC0))),
		merged:   alloc.GoString((*byte)(memmap.PtrOff(0x973F18, mapgenMergedScriptPathOffset_97D3C0))),
	}
}

func mapgenScriptFilesInDirectory(directory string) mapgenScriptPaths {
	return mapgenScriptPaths{
		current:  filepath.Join(directory, asm.NCobjName),
		previous: filepath.Join(directory, "oldObj.obj"),
		merged:   filepath.Join(directory, "blend.obj"),
	}
}

func prepareMapgenScriptDirectory(workspace *server.MapgenWorkspace) error {
	if workspace.Script.Directory != "" {
		return nil
	}
	root := workspace.Directory
	if root == "" {
		root = datapath.Data()
	}
	directory, err := os.MkdirTemp(ifs.Normalize(root), ".opennox-mapgen-")
	if err != nil {
		return err
	}
	workspace.Script.Directory = directory
	return nil
}

// ReleaseMapgenScriptWorkspace_4D3C30 removes the files owned by one generation.
func ReleaseMapgenScriptWorkspace_4D3C30(world *server.Server) {
	script := &world.MapgenWorkspace.Script
	if script.Directory != "" {
		if err := os.RemoveAll(script.Directory); err != nil {
			mapLog.Printf("cannot remove generated map script workspace: %v", err)
		}
	}
	*script = server.MapgenScriptWorkspace{}
}

type mapgenPlaceScriptOps503B30 struct {
	qualify func(int32, int32, int32)
	rewrite func(string, [2]int32) bool
	remove  func(string) error
	rename  func(string, string) error
	merge   func(previous, current, merged string) int
}

func mapgenFinishScriptPayload503B30(delta [2]int32, ops mapgenPlaceScriptOps503B30) {
	finishPlacedMapgenScript_503E11(delta, legacyMapgenScriptPaths, int32(legacyWords.mapgenPlacementOrdinal_97CB44),
		memmap.PtrUint32(0x973F18, mapgenPlacedScriptCountOffset_97CB40),
		memmap.PtrUint32(0x5D4594, mapgenScriptMergeStartedOffset_75ADF0), ops)
}

func finishPlacedMapgenScript_503E11(delta [2]int32, paths func() mapgenScriptPaths, ordinal int32, count, mergeStarted *uint32, ops mapgenPlaceScriptOps503B30) {
	*count++
	ops.qualify(ordinal, delta[0], delta[1])
	ops.rewrite(paths().current, delta)
	files := paths()
	if *mergeStarted == 0 {
		*mergeStarted = 1
		_ = ops.rename(files.current, files.merged)
		return
	}
	_ = ops.remove(files.previous)
	_ = ops.rename(files.merged, files.previous)
	ops.merge(files.previous, files.current, files.merged)
}

func restorePrefabScriptForPlacement(stage *server.MapgenStaging, path string) error {
	if uint64(len(stage.ScriptPayload)) != uint64(stage.ScriptSize) {
		return fmt.Errorf("incomplete prefab script: %d of %d bytes", len(stage.ScriptPayload), stage.ScriptSize)
	}
	file, err := ifs.Create(path)
	if err != nil {
		return err
	}
	n, err := file.Write(stage.ScriptPayload)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if n != len(stage.ScriptPayload) {
		return io.ErrShortWrite
	}
	return closeErr
}

func mapgenFinishScriptPayloadInWorld_503B30(delta [2]int32, world *server.Server) {
	if world == nil {
		mapgenFinishScriptPayload503B30(delta, mapgenPlaceScriptOps503B30{
			qualify: scriptCallbackQualifyCall542BF0,
			rewrite: qualifyMapgenScriptFile,
			remove:  ifs.Remove,
			rename:  ifs.Rename,
			merge:   MergeMapScriptPaths_541670,
		})
		return
	}
	workspace := &world.MapgenWorkspace
	if err := prepareMapgenScriptDirectory(workspace); err != nil {
		mapLog.Printf("cannot prepare generated map script workspace: %v", err)
		return
	}
	script := &workspace.Script
	paths := mapgenScriptFilesInDirectory(script.Directory)
	if err := restorePrefabScriptForPlacement(&world.MapgenStaging, paths.current); err != nil {
		mapLog.Printf("cannot restore prefab script: %v", err)
		return
	}
	qualify := func(ordinal, x, y int32) { scriptCallbackQualifyInWorld_542BF0(ordinal, x, y, world) }
	finishPlacedMapgenScript_503E11(delta, func() mapgenScriptPaths { return paths }, int32(script.PlacementOrdinal),
		&script.PlacedCount, &script.MergeStarted, mapgenPlaceScriptOps503B30{
			qualify: qualify,
			rewrite: func(current string, offset [2]int32) bool {
				// GAME.EXE 00543132 repeats callback qualification before rewriting the file.
				ordinal := int32(script.PlacementOrdinal)
				qualify(ordinal, offset[0], offset[1])
				return rewriteMapgenScriptFile_543110(current, filepath.Join(script.Directory, "qualify.obj"), ordinal, offset[0], offset[1])
			},
			remove: ifs.Remove,
			rename: ifs.Rename,
			merge:  mergePrefabScriptPaths_541670,
		})
}
