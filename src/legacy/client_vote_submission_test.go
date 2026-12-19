package legacy

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestClientVoteSubmission_48D120_48D340(t *testing.T) {
	type namedVoteCase struct {
		Before, After []string
		Rows          []uint32
		Relink        bool
		Result        int32
		Packets       []string
		Boundary      []uint32
	}
	type resetVoteCase struct {
		Row                        int32
		Result                     int32
		Previous, Selected, Stored uint32
		Packets                    []string
	}
	cases := struct {
		Selection []namedVoteCase
		Reset     []resetVoteCase
	}{
		Selection: []namedVoteCase{{
			Before: []string{"Åsa"}, After: []string{"별"}, Rows: []uint32{0}, Relink: true, Result: 1,
			Packets: []string{"ee02c500730061000000", "ee00c4bc0000"}, Boundary: []uint32{0x00520052},
		}},
		Reset: []resetVoteCase{
			{Row: 0, Result: 1, Selected: 1, Stored: 1, Packets: []string{"ee04"}},
			{Row: 1, Previous: 1, Result: 1, Packets: []string{"ee05"}},
			{Row: -1, Previous: 2},
		},
	}
	if path := os.Getenv("NOX_CLIENT_VOTE_SUBMISSION_ORACLE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &cases); err != nil {
			t.Fatal(err)
		}
	}
	world := server.NewHigh(nil, nil, strman.New())
	world.NetList.Init()
	windows := gui.NewHigh(nil)
	oldClient, oldServer, oldWindow, oldFlags := GetClient, GetServer, voteWindow, noxflags.GetGame()
	live := selectedVoteTargetNames_6F7C8C()
	previous := memmap.PtrT[voteTargetNameList](0x5D4594, priorVoteTargetNamesOffset_6F838C)
	oldLive, oldPrevious := *live, *previous
	oldCount, oldPreviousCount := legacyWords.selectedVotePlayerCount_6F8AA0, legacyWords.previousVotePlayerCount_6F8AA4
	oldReset, oldPreviousReset := legacyWords.questResetVoteSelected_6F8AA8, legacyWords.previousQuestResetVote_6F8AAC
	t.Cleanup(func() {
		windows.DestroyAll()
		world.NetList.Free()
		world.Close()
		GetClient, GetServer, voteWindow = oldClient, oldServer, oldWindow
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		*live, *previous = oldLive, oldPrevious
		legacyWords.selectedVotePlayerCount_6F8AA0, legacyWords.previousVotePlayerCount_6F8AA4 = oldCount, oldPreviousCount
		legacyWords.questResetVoteSelected_6F8AA8, legacyWords.previousQuestResetVote_6F8AAC = oldReset, oldPreviousReset
	})
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: windows}} }
	GetServer = func() Server { return &clientStringsTestServer{game: world} }
	names := [...]string{"Åsa", "별", "ᄀ𝄞"}
	for index, name := range names {
		player := world.Players.ByIndRaw(ntype.PlayerInd(index))
		*player = server.Player{Active: 1, PlayerInd: byte(index)}
		alloc.StrCopyZero16(player.NameFinal[:], name)
	}
	checkPackets := func(size int, prefixes []string) {
		t.Helper()
		want := make([]byte, size*len(prefixes))
		for i, prefix := range prefixes {
			if _, err := hex.Decode(want[i*size:], []byte(prefix)); err != nil {
				t.Fatal(err)
			}
		}
		if got := world.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0); !bytes.Equal(got, want) {
			t.Fatalf("queued vote packets = %x, want %x", got, want)
		}
		world.NetList.ResetByInd(server.HostPlayerIndex, netlist.Kind0)
	}
	var selection [6]uint32
	var relink bool
	roster := func(order [2]string, replacement *gui.Window) *gui.Window {
		return windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 20, 20, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
			switch event.EventCode() {
			case gui.EventListGetSelection:
				if relink && replacement != nil {
					voteWindow.playerList_6F8A98 = replacement
				}
				return gui.RawEventResp(uintptr(unsafe.Pointer(&selection[0])))
			case gui.EventListGetItemText:
				row, _ := event.EventArgsC()
				if row < uintptr(len(order)) {
					return gui.RawEventResp(uintptr(unsafe.Pointer(alloc.InternCString16(order[row]))))
				}
			}
			return nil
		})
	}
	replacement := roster([2]string{names[1], names[2]}, nil)
	original := roster([2]string{names[0], names[1]}, replacement)
	list := &gui.ScrollListBoxData{Capacity: uint16(len(selection)), MultiSelect: 1}
	original.WidgetData = unsafe.Pointer(list)
	for _, tc := range cases.Selection {
		for i := range live {
			for j := range live[i] {
				live[i][j] = 'R'
			}
		}
		for i, name := range tc.Before {
			alloc.StrCopyZero16(live[i][:], name)
		}
		for i := range selection {
			selection[i] = ^uint32(0)
		}
		copy(selection[:], tc.Rows)
		legacyWords.selectedVotePlayerCount_6F8AA0 = legacyUint32(len(tc.Before))
		voteWindow.playerList_6F8A98, relink = original, tc.Relink
		if got := submitPlayerVoteSelection_48D120(); got != tc.Result || int(legacyWords.previousVotePlayerCount_6F8AA4) != len(tc.Before) {
			t.Fatalf("previous=%q rows=%v relink=%t: selected %d, want %d", tc.Before, tc.Rows, tc.Relink, got, tc.Result)
		}
		for i, name := range tc.Before {
			if got := alloc.GoString16S(previous[i][:]); got != name {
				t.Fatalf("previous vote %d is %q, want %q", i, got, name)
			}
		}
		for i, name := range tc.After {
			boundary := uint32(live[i][26]) | uint32(live[i][27])<<16
			if got := alloc.GoString16S(live[i][:]); got != name || boundary != tc.Boundary[i] {
				t.Fatalf("selected vote %d is %q with tail %08x, want %q with tail %08x", i, got, boundary, name, tc.Boundary[i])
			}
		}
		checkPackets(server.NetworkVoteNamedPacketSize51BAD0, tc.Packets)
	}
	var row int32
	voteWindow.topicList_6F8A9C = windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 20, 20,
		func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
			if event.EventCode() == gui.EventListGetSelection {
				return gui.RawEventResp(row)
			}
			return nil
		})
	for _, tc := range cases.Reset {
		row = tc.Row
		legacyWords.questResetVoteSelected_6F8AA8, legacyWords.previousQuestResetVote_6F8AAC = 0xd38, legacyUint32(tc.Previous)
		if got := submitClientResetVote_48D340(); got != tc.Result || uint32(legacyWords.questResetVoteSelected_6F8AA8) != tc.Selected ||
			uint32(legacyWords.previousQuestResetVote_6F8AAC) != tc.Stored {
			t.Fatalf("row=%d previous=%d: result=%d selected=%d stored=%d, want %d %d %d", row, tc.Previous,
				got, legacyWords.questResetVoteSelected_6F8AA8, legacyWords.previousQuestResetVote_6F8AAC, tc.Result, tc.Selected, tc.Stored)
		}
		checkPackets(server.NetworkVoteControlPacketSize51BAD0, tc.Packets)
	}
	t.Logf("checked %d named vote and %d Quest reset cases", len(cases.Selection), len(cases.Reset))
}
