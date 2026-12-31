package opennox

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestFailedMapTransitionReportsToItsOwnMatch(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	oldServer, oldLoop, oldData := noxServer, menuOrHostLoopEnabled_59DC10, datapath.Data()
	oldMap, oldDirty := legacy.CurrentMapFilename_409B30(), legacy.ServerSettingsDirty_40A680()
	journalMapName := memmap.Slice(0x5D4594, 1570008)[:132]
	oldJournalMapName := bytes.Clone(journalMapName)
	t.Cleanup(func() {
		noxServer, menuOrHostLoopEnabled_59DC10 = oldServer, oldLoop
		datapath.SetData(oldData)
		legacy.SetCurrentMapFilename_409D70(oldMap)
		if oldDirty == 0 {
			legacy.ClearServerSettingsDirty_40A690()
		}
		copy(journalMapName, oldJournalMapName)
	})
	dir := t.TempDir()
	datapath.SetData(dir)
	t.Chdir(dir)
	recipients := []ntype.PlayerInd{4, 11, 31}
	newWorld := func(catalogName, format string) *Server {
		t.Helper()
		catalog := struct {
			Entries []strman.Entry `json:"entries"`
		}{[]strman.Entry{
			{ID: "server.c:MapAccessError", Vals: []strman.Variant{{Str: format}, {Str: format}}},
			{ID: "server.c:Error", Vals: []strman.Variant{{Str: "First title"}, {Str: "Second title"}}},
			{ID: "server.c:MapCorrupt", Vals: []strman.Variant{{Str: "First body"}, {Str: "Second body"}}},
		}}
		data, err := json.Marshal(catalog)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, catalogName+".json")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		sm := strman.New()
		if err := sm.ReadJSON(path); err != nil {
			t.Fatal(err)
		}
		s := NewServer(nil, nil, sm)
		t.Cleanup(s.Close)
		s.spells.Init(s)
		s.Map.Init()
		t.Cleanup(s.Map.Free)
		if s.Walls.Init() == 0 {
			t.Fatal("could not initialize the wall grid")
		}
		t.Cleanup(s.Walls.Free)
		s.NetList.Init()
		t.Cleanup(s.NetList.Free)
		s.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int { return 1 }
		s.GameFlags.Flags_5D53A4 = noxflags.GameModeCoopTeam
		for _, index := range recipients {
			player := s.Players.ResetInd(index)
			// The player list is outside the Go heap and does not keep Go
			// objects alive. Allocate the fixture like a game player unit.
			update, freeUpdate := alloc.New(server.PlayerUpdateData{})
			unit, freeUnit := alloc.New(server.Object{})
			t.Cleanup(func() {
				player.PlayerUnit = nil
				freeUnit()
				freeUpdate()
			})
			update.Player = player
			unit.ObjClass, unit.UpdateData = object.ClassPlayer, unsafe.Pointer(update)
			player.Active, player.PlayerInd = 1, uint8(index)
			player.PlayerUnit = unit
		}
		return s
	}
	active := newWorld("active", "Map <%S> could not be loaded.")
	loading := newWorld("loading", "맵 <%S> 열기 실패")
	noxServer = active
	t.Cleanup(noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360))
	active.setCurrentMapFilename_409D70("50%raw.map")
	loading.setCurrentMapFilename_409D70("capflag.map")

	for _, tc := range []struct {
		name     string
		world    *Server
		other    *Server
		text     string
		textFlag byte
		keepLoop bool
	}{
		{"secondary match", loading, active, "맵 <capflag> 열기 실패", 4, true},
		{"active match", active, loading, "Map <50%raw> could not be loaded.", 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			menuOrHostLoopEnabled_59DC10 = true
			tc.world.Rand.Logic.Reset(11)
			otherIndex := tc.other.Rand.Logic.Index()
			if tc.world.performPendingMapTransition_4D2877() || tc.world.mapFileLoadFailed_74E67C != 1 ||
				legacy.GameFlagsInWorld_40A5B0(tc.world.Server).Has(noxflags.GameMapIOInProgress) {
				t.Fatal("map load failure must clear the I/O flag and return false")
			}
			if menuOrHostLoopEnabled_59DC10 != tc.keepLoop {
				t.Errorf("active host loop still enabled = %t, want %t", menuOrHostLoopEnabled_59DC10, tc.keepLoop)
			}
			if got := tc.world.Rand.Logic.Index(); got != 14 || tc.other.Rand.Logic.Index() != otherIndex {
				t.Errorf("localization lookup RNG = %d, other index = %d, want 14 and %d", got, tc.other.Rand.Logic.Index(), otherIndex)
			}

			words := append(utf16.Encode([]rune(tc.text)), 0)
			want := []byte{byte(netmsg.MSG_TEXT_MESSAGE), 0, 0, tc.textFlag, 0, 0, 0, 0, byte(len(words)), 0, 0}
			for _, word := range words {
				if tc.textFlag == 4 {
					want = binary.LittleEndian.AppendUint16(want, word)
				} else {
					want = append(want, byte(word))
				}
			}
			for _, index := range recipients {
				if got := tc.world.NetList.CopyPacketsA(index, netlist.Kind1); !bytes.Equal(got, want) {
					t.Errorf("slot %d received %x, want %x", index, got, want)
				}
				if got := tc.other.NetList.CopyPacketsA(index, netlist.Kind1); len(got) != 0 {
					t.Errorf("another match's slot %d received %x", index, got)
				}
			}
		})
	}
}
