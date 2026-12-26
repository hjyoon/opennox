//go:build cgo

package legacy

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestMapCycleNativePreservesFirstLineAndPerModeChecks(t *testing.T) {
	dir := t.TempDir()
	oldRoot := datapath.Data()
	datapath.SetData(dir)
	t.Cleanup(func() { datapath.SetData(oldRoot) })
	p := filepath.Join(dir, "mapcycle.txt")
	wire := "unchecked.map\r\nGood.map\r\nWrong.map\r\n[CAPTURE THE FLAG]\r\nMissing.map\r\nOther.map\r\nFinal.map"
	if err := os.WriteFile(p, []byte(wire), 0o600); err != nil {
		t.Fatal(err)
	}

	metadata := CurrentMapMetadata_974880()
	mapFlags := metadata[MapMetadataModeFlagsFieldOffset_4CFFA4:]
	cycle := sharedMapCycle_74E620
	oldCycle, oldMapFlags, oldEnabled := *cycle, metadata.ModeFlags(), standaloneMapCycleEnabled_74E658
	oldGameFlags := noxflags.GetGame()
	t.Cleanup(func() {
		*cycle, standaloneMapCycleEnabled_74E658 = oldCycle, oldEnabled
		binary.LittleEndian.PutUint32(mapFlags, oldMapFlags)
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
	})
	standaloneMapCycleEnabled_74E658 = 1

	oldCheck, oldFlags := ReadNamedMapMetadata_4CFE10, Nox_mapToGameFlags
	t.Cleanup(func() { ReadNamedMapMetadata_4CFE10, Nox_mapToGameFlags = oldCheck, oldFlags })
	var visits []string
	ReadNamedMapMetadata_4CFE10 = func(name string, dst *MapMetadataRecord, legacyStream bool) error {
		if !legacyStream {
			t.Fatal("C map cycle did not use the legacy metadata stream")
		}
		if dst != metadata {
			t.Fatal("C map cycle did not use the shared metadata record")
		}
		visits = append(visits, name)
		switch name {
		case "Good":
			binary.LittleEndian.PutUint32(mapFlags, uint32(noxflags.GameModeArena))
		case "Wrong", "Other", "Final":
			binary.LittleEndian.PutUint32(mapFlags, uint32(noxflags.GameModeCTF))
		default:
			return os.ErrNotExist
		}
		return nil
	}
	Nox_mapToGameFlags = func(mask int) noxflags.GameFlag { return noxflags.GameFlag(mask) }

	if ret := nox_xxx_loadMapCycle_4D0A30(); ret != nil || standaloneMapCycleEnabled_74E658 != 1 {
		t.Fatalf("mapcycle returned %p, enable word %d", ret, standaloneMapCycleEnabled_74E658)
	}
	if !slices.Equal(visits, []string{"Good", "Wrong", "Missing", "Other", "Final"}) {
		t.Fatalf("validated map names = %q", visits)
	}
	for _, tc := range []struct {
		mode int32
		want []string
	}{
		{1, []string{"unchecked.map", "Good.map"}},
		{2, []string{"Other.map", "Final.map"}},
	} {
		if count := cycle.Counts[tc.mode]; int(count) != len(tc.want) {
			t.Fatalf("mode %d count = %d, want %d", tc.mode, count, len(tc.want))
		}
		for n, name := range tc.want {
			entry := mapCycleSlot_749B20(cycle, tc.mode, int32(n))
			if got := alloc.GoStringS(entry[:]); got != name {
				t.Fatalf("mode %d map %d = %q, want %q", tc.mode, n, got, name)
			}
		}
	}
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeArena)
	cycle.NextIndices[1] = 0
	entry := mapCycleSlot_749B20(cycle, 1, 0)
	if got := nox_xxx_getSomeMapName_4D0CF0(); unsafe.Pointer(got) != unsafe.Pointer(entry) || GoString(got) != "unchecked.map" {
		t.Fatalf("native entry = %p, want the first name at %p", got, entry)
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	nox_xxx_loadMapCycle_4D0A30()
	if standaloneMapCycleEnabled_74E658 != 0 || cycle.Counts[1] != 0 || cycle.Counts[2] != 0 || cycle.NextIndices[1] != 1 {
		t.Fatalf("missing cycle retained enable %d, counts %v, indices %v", standaloneMapCycleEnabled_74E658, cycle.Counts, cycle.NextIndices)
	}
}

func TestQuestMapPoolNativePreservesSortedNamesGroupsAndHistory(t *testing.T) {
	head := (*intrusiveListNode425760)(Get_nox_common_maplist())
	previous := *head
	intrusiveListClear425760(head)
	t.Cleanup(func() { *head = previous })
	count, clock := questMapHistoryWords_4D0F60()
	oldCount, oldClock, oldLast := *count, *clock, questMapHistoryLastIndex_5B5D88
	oldFlags := Nox_mapToGameFlags
	Nox_mapToGameFlags = func(mask int) noxflags.GameFlag { return noxflags.GameFlag(mask) }
	questMapHistoryLastIndex_5B5D88 = 0xffffffff
	for i := int32(0); i < 3; i++ {
		entry := questMapHistoryEntry_748B20(i)
		before := *entry
		t.Cleanup(func() { *entry = before })
		entry.Uses, entry.LastUsed = uint32(i)+1, uint32(i)+1001
	}
	t.Cleanup(func() {
		Nox_mapToGameFlags = oldFlags
		*count, *clock, questMapHistoryLastIndex_5B5D88 = oldCount, oldClock, oldLast
	})
	for _, tc := range []struct {
		name  string
		flags noxflags.GameFlag
		show  int32
	}{
		{"g_Root02", noxflags.GameModeQuest, 1},
		{"G_Root01", noxflags.GameModeQuest, 1},
		{"Hidden", noxflags.GameModeQuest, 0},
		{"Arena", noxflags.GameModeArena, 1},
		{"Zeta", noxflags.GameModeQuest, 1},
	} {
		item, free := alloc.NewHigh(Nox_map_list_item{})
		t.Cleanup(free)
		copy(item.Name[:], tc.name)
		item.Available, item.MapModeFlags = tc.show, uint32(tc.flags)
		Nox_common_maplist_add_4D0760(item)
	}
	if got := ConsoleMapNames4D09B0(); !slices.Equal(got, []string{"Arena", "G_Root01", "Hidden", "Zeta", "g_Root02"}) {
		t.Fatalf("sorted map list = %q", got)
	}
	if n := nox_xxx_mapSelectFirst_4D0E00(); n != 3 {
		t.Fatalf("quest pool has %d maps", n)
	}
	for i, want := range []string{"G_Root01.map", "Zeta.map", "g_Root02.map"} {
		entry := questMapHistoryEntry_748B20(int32(i))
		group := []uint32{1, 2, 1}[i]
		if name := alloc.GoStringS(entry.Name[:]); name != want || entry.Group != group ||
			entry.Uses != uint32(i)+1 || entry.LastUsed != uint32(i)+1001 {
			t.Fatalf("quest pool entry %d = %+v", i, entry)
		}
	}
	sub_4D0F30()
	if *clock != 1000 || questMapHistoryLastIndex_5B5D88 != 0xffffffff {
		t.Fatalf("quest clock = %d, last index = %d", *clock, questMapHistoryLastIndex_5B5D88)
	}
	for i := int32(0); i < 3; i++ {
		entry := questMapHistoryEntry_748B20(i)
		if entry.Uses != 0 || entry.LastUsed != 0 {
			t.Fatalf("quest history %d = %+v", i, entry)
		}
	}
	RecordQuestMapUse_4D10F0("g_rOoT01.MAP")
	RecordQuestMapUse_4D10F0("missing.map")
	if *clock != 1001 || questMapHistoryLastIndex_5B5D88 != 0 {
		t.Fatalf("quest usage left clock = %d, last index = %d", *clock, questMapHistoryLastIndex_5B5D88)
	}
	for _, index := range []int32{0, 2} {
		if entry := questMapHistoryEntry_748B20(index); entry.Uses != 1 || entry.LastUsed != 1000 {
			t.Fatalf("quest group member %d = %+v", index, entry)
		}
	}
	if entry := questMapHistoryEntry_748B20(1); entry.Uses != 0 || entry.LastUsed != 0 {
		t.Fatalf("unrelated quest group = %+v", entry)
	}
	*clock = 0xffffffff
	questMapHistoryEntry_748B20(0).Uses = 0xffffffff
	RecordQuestMapUse_4D10F0("G_ROOT02.map")
	if *clock != 0 || questMapHistoryLastIndex_5B5D88 != 2 {
		t.Fatalf("wrapped quest clock = %d, last index = %d", *clock, questMapHistoryLastIndex_5B5D88)
	}
	if entry := questMapHistoryEntry_748B20(0); entry.Uses != 0 || entry.LastUsed != 0xffffffff {
		t.Fatalf("wrapped quest usage = %+v", entry)
	}
}
