package legacy

import (
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func preserveMapgenEntryTestState(t *testing.T) *unsafe.Pointer {
	t.Helper()
	previousServer, previousMetadataWriter := GetServer, Nox_xxx_mapGenMakeInfo_4D5DB0
	previousMetadata, previousFlags := *CurrentMapMetadata_974880(), noxflags.GetGame()
	previousRoot := datapath.Data()
	rawSaved := memmap.PtrPtr(0x5D4594, mapgenSavedWorldObjectsOffset_74EFE0)
	previousSaved := *rawSaved
	t.Cleanup(func() {
		GetServer, Nox_xxx_mapGenMakeInfo_4D5DB0 = previousServer, previousMetadataWriter
		*CurrentMapMetadata_974880(), *rawSaved = previousMetadata, previousSaved
		noxflags.ResetGame()
		noxflags.SetGame(previousFlags)
		datapath.SetData(previousRoot)
	})
	return rawSaved
}

func TestGenerateMapDetachesOnlyTheOwningWorld(t *testing.T) {
	rawSaved := preserveMapgenEntryTestState(t)
	var owner, other server.Server
	ownerHead, otherHead, abiHead := new(server.Object), new(server.Object), new(server.Object)
	owner.Objs.SetObjects(ownerHead)
	other.Objs.SetObjects(otherHead)
	*rawSaved = unsafe.Pointer(abiHead)
	activeMetadata := MapMetadataRecord{0: 'L', MapMetadataModeFlagsFieldOffset_4CFFA4: 4}
	*CurrentMapMetadata_974880() = activeMetadata
	GetServer = func() Server { return &mapgenWallTestServer{srv: &other} }
	resets := 0
	services := mapgenServerEntryServices{
		resetMap: func() { resets++ },
	}
	result := generateServerMap_4D4320(func() int {
		if owner.Objs.First() != nil || other.Objs.First() != otherHead {
			t.Error("generation detached an object list from the wrong world")
		}
		if owner.MapgenWorkspace.SavedWorldObjects != ownerHead {
			t.Error("generation lost the owning world's saved list")
		}
		if *rawSaved != unsafe.Pointer(abiHead) {
			t.Error("world generation changed the legacy saved object slot")
		}
		if *CurrentMapMetadata_974880() != activeMetadata {
			t.Error("world generation cleared the active map's metadata")
		}
		return 0
	}, &owner, services)
	if result != 0 || resets != 1 || !noxflags.HasGame(noxflags.GameMapGeneration) {
		t.Errorf("failed attempt returned %d after %d resets with mapgen flag %t",
			result, resets, noxflags.HasGame(noxflags.GameMapGeneration))
	}
}

func TestGeneratedMapPublicationRereadsNameAndRestoresItsWorld(t *testing.T) {
	for _, saved := range []bool{true, false} {
		name := "save success"
		if !saved {
			name = "save failure"
		}
		t.Run(name, func(t *testing.T) {
			rawSaved := preserveMapgenEntryTestState(t)
			root, outputRoot := t.TempDir(), t.TempDir()
			datapath.SetData(root)
			var owner, other server.Server
			owner.MapgenWorkspace.SetAreaName("before")
			other.MapgenWorkspace.SetAreaName("other")
			ownerHead, replacement, generated := new(server.Object), new(server.Object), new(server.Object)
			otherHead := &server.Object{ScriptIDVal: 3917}
			abiHead := new(server.Object)
			owner.Objs.SetObjects(ownerHead)
			other.Objs.SetObjects(otherHead)
			*rawSaved = unsafe.Pointer(abiHead)
			GetServer = func() Server { return &mapgenWallTestServer{srv: &other} }
			for i := range *CurrentMapMetadata_974880() {
				CurrentMapMetadata_974880()[i] = 9
			}
			activeMetadata := *CurrentMapMetadata_974880()
			owner.Map.Metadata[0] = 'O'

			resets, metadataWrites, saves := 0, 0, 0
			Nox_xxx_mapGenMakeInfo_4D5DB0 = func(metadata unsafe.Pointer) {
				metadataWrites++
				if metadata != unsafe.Pointer(&owner.Map.Metadata) || generated.ScriptIDVal != 0 {
					t.Error("map metadata was populated before clearing the generated script ID")
				}
			}
			services := mapgenServerEntryServices{
				resetMap: func() {
					resets++
					if resets == 2 {
						owner.MapgenWorkspace.SavedWorldObjects = replacement
						owner.Objs.SetObjects(nil)
					}
				},
				makeDirectory: func(path string) error {
					if path != root+`\Maps\$before` || metadataWrites != 1 {
						t.Errorf("mkdir called with %q after %d metadata writes", path, metadataWrites)
					}
					owner.MapgenWorkspace.SetAreaName("after")
					datapath.SetData(outputRoot)
					return os.ErrPermission
				},
				saveMap: func(path string, compress int) bool {
					saves++
					if want := outputRoot + `\Maps\$after\$after.map`; path != want || compress != 1 {
						t.Errorf("saved %q with compression %d, want %q with compression 1", path, compress, want)
					}
					return saved
				},
			}
			attempts := 0
			result := generateServerMap_4D4320(func() int {
				attempts++
				if resets != 1 || !noxflags.HasGame(noxflags.GameMapGeneration) ||
					owner.Map.Metadata != (MapMetadataRecord{}) || *CurrentMapMetadata_974880() != activeMetadata {
					t.Error("attempt began before reset, game flag, and metadata initialization")
				}
				if attempts == 1 {
					return 2
				}
				generated.ScriptIDVal = 4829
				owner.Objs.SetObjects(generated)
				return 1
			}, &owner, services)
			if attempts != 2 || saves != 1 || result != bool2int(saved) {
				t.Errorf("result %d with %d attempts and %d saves, want %d with 2 attempts and 1 save",
					result, attempts, saves, bool2int(saved))
			}
			if saved {
				if resets != 2 || owner.Objs.First() != replacement || owner.MapgenWorkspace.SavedWorldObjects != nil ||
					noxflags.HasGame(noxflags.GameMapGeneration) {
					t.Error("successful generation did not restore the saved head after the final reset")
				}
			} else if resets != 1 || owner.Objs.First() != generated || owner.MapgenWorkspace.SavedWorldObjects != ownerHead ||
				!noxflags.HasGame(noxflags.GameMapGeneration) {
				t.Error("failed save changed the generated head, saved list, or generation flag")
			}
			if other.Objs.First() != otherHead || otherHead.ScriptIDVal != 3917 ||
				other.MapgenWorkspace.AreaName() != "other" || *rawSaved != unsafe.Pointer(abiHead) {
				t.Error("generation changed the other world or the legacy saved object slot")
			}
		})
	}
}

func TestMapgenAttemptSelectsItsWorldDebugTheme(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("mapgen", 0o700); err != nil {
		t.Fatal(err)
	}
	rawName := unsafe.Slice(mapgenAreaName_5B74E4(), 32)
	previousName := append([]byte(nil), rawName...)
	previousAllocate, previousSelectName := game4SupportAllocationService, SetRandomMapNameFromDebugValue_57C490
	t.Cleanup(func() {
		copy(rawName, previousName)
		game4SupportAllocationService, SetRandomMapNameFromDebugValue_57C490 = previousAllocate, previousSelectName
	})
	SetMapgenAreaName_4D42E0("legacy")
	SetRandomMapNameFromDebugValue_57C490 = func(string) {
		t.Error("an owned generation attempt used the legacy theme lookup")
	}
	var first, second server.Server
	if got := second.MapgenWorkspace.AreaName(); got != "castle" {
		t.Errorf("initial area name = %q, want castle", got)
	}
	first.MapgenWorkspace.SetAreaName("requested")
	first.Map.Debug.Add("theme", "older")
	first.Map.Debug.Add("theme", "chosen")
	first.Map.Debug.Add("Theme", "different-case")
	second.MapgenWorkspace.SetAreaName("\x00ignored")
	writeMapgenThemeFile(t, filepath.Join("mapgen", "chosen.thm"), "PREFAB AREAMAP Example END UNKNOWN\n")
	allocations := 0
	game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
		allocations++
		return alloc.CallocC(count, size)
	}
	for attempt := 1; attempt <= 2; attempt++ {
		if got := generateMapAttemptInWorld_4D44E0(&first); got != 0 || allocations != attempt {
			t.Errorf("attempt %d returned %d after %d allocations, want 0 after %d", attempt, got, allocations, attempt)
		}
		if got := first.MapgenWorkspace.AreaName(); got != "chosen" {
			t.Errorf("first world's area = %q, want chosen", got)
		}
		first.Map.Debug.Reset()
	}
	if second.MapgenWorkspace.AreaName() != "" || mapgenAreaNameInWorld(nil) != "legacy" {
		t.Error("theme lookup changed another world's explicit empty name or the legacy name")
	}
}

func TestLegacyGeneratedMapRereadsSavedHeadAfterReset(t *testing.T) {
	saved := preserveMapgenEntryTestState(t)
	datapath.SetData(t.TempDir())
	var active server.Server
	head, replacement := new(server.Object), new(server.Object)
	active.Objs.SetObjects(head)
	GetServer = func() Server { return &mapgenWallTestServer{srv: &active} }
	Nox_xxx_mapGenMakeInfo_4D5DB0 = func(unsafe.Pointer) {}
	resets := 0
	services := mapgenServerEntryServices{
		resetMap: func() {
			resets++
			if resets == 2 {
				*saved = unsafe.Pointer(replacement)
			}
		},
		makeDirectory: func(string) error { return nil },
		saveMap:       func(string, int) bool { return true },
	}
	result := generateServerMap_4D4320(func() int {
		if *saved != unsafe.Pointer(head) || active.Objs.First() != nil {
			t.Fatal("legacy generation did not publish the saved head before starting")
		}
		return 1
	}, nil, services)
	if result != 1 || resets != 2 || *saved != nil || active.Objs.First() != replacement {
		t.Fatalf("legacy generation returned %d after %d resets with world head %p and saved head %p",
			result, resets, active.Objs.First(), *saved)
	}
}
