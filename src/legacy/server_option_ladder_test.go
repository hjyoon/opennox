package legacy

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestWestwoodServerOptionLadderLabel(t *testing.T) {
	const stringsJSON = `{"entries":[
		{"id":"Servopts.wnd:Ladder","vals":[{"str":"Ladder"}]},
		{"id":"Servopts.wnd:Individual","vals":[{"str":"Individual"}]},
		{"id":"Servopts.wnd:Clan","vals":[{"str":"Clan"}]},
		{"id":"WindowDir:Empty","vals":[{"str":""}]}
	]}`
	file := filepath.Join(t.TempDir(), "strings.json")
	if err := os.WriteFile(file, []byte(stringsJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	sm := strman.New()
	if err := sm.ReadJSON(file); err != nil {
		t.Fatal(err)
	}
	useServerOptionEditTestStrings(t, sm)

	settings := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(server.GameSettingsOptionsRecordIndex))
	savedSettings := *settings
	spells, weapons, armor := serverSpellAllowanceMask_453F90(), serverWeaponAllowanceMask_453600(), serverArmorFilterMask_6D3964()
	savedSpells, savedWeapons, savedArmor := *spells, *weapons, *armor
	mapMode := memmap.PtrUint32(0x5D4594, serverOptionMapModeOffset_6D3DAC)
	savedMapMode := *mapMode
	mode, internet := ConnectionMode_43AF70(), InternetGameFlag_85B7B0()
	flags, gamePlay := noxflags.GetGame(), noxflags.GetGamePlay()
	t.Cleanup(func() {
		*settings = savedSettings
		*spells, *weapons, *armor = savedSpells, savedWeapons, savedArmor
		*mapMode = savedMapMode
		SetConnectionMode_43AF50(int(mode))
		SetInternetGameFlag_85B7B0(internet)
		noxflags.ResetGame()
		noxflags.SetGame(flags)
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(gamePlay)
	})
	*settings = server.GameSettingsRecord{GameFlags: uint16(noxflags.GameModeArena), ScoreLimit: 25, TimeLimitMinutes: 3}
	noxflags.UnsetGamePlay(gamePlay)

	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	savedRoot, savedName, savedChildren := serverWindows.options, serverOptionsNameEntry_6D3D84, serverOptionChildren
	t.Cleanup(func() {
		serverWindows.options, serverOptionsNameEntry_6D3D84, serverOptionChildren = savedRoot, savedName, savedChildren
	})
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 300, 100, nil)
	newWindow := func(parent *gui.Window, id uint) *gui.Window {
		win := g.NewWindowRaw(parent, gui.StatusEnabled, 0, 0, 10, 10, nil)
		win.SetID(id)
		return win
	}
	for _, id := range []uint{10110, 10117, 10118, 10121, 10122, 10161, 10183, serverOptionResetRulesButtonID} {
		newWindow(root, id)
	}
	serverWindows.options = root
	serverOptionsNameEntry_6D3D84 = newWindow(root, serverOptionNameEntryID)
	serverOptionChildren = serverOptionWindowChildren{
		mapList_6D3D74:                 newWindow(root, serverOptionMapListID),
		matchSettingsPanel_6D3D7C:      newWindow(root, 10197),
		teamSettingsPanel_6D3D80:       newWindow(root, 10199),
		generalGameOptionsPanel_6D3D9C: newWindow(root, 10153),
	}
	panel := serverOptionChildren.matchSettingsPanel_6D3D7C
	serverOptionChildren.scoreLimitEntry_6D3D88 = newWindow(panel, serverOptionScoreLimitID)
	timeLimit := newWindow(panel, serverOptionTimeLimitID)
	serverOptionChildren.timeLimitEntry_6D3D8C = timeLimit
	newWindow(panel, 10152)
	ladder := newWindow(root, serverOptionLadderLabelID)
	modeButton := newWindow(root, serverOptionModeButtonID)

	var trace []string
	var text string
	timeLimit.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if event.EventCode() == gui.EventEntrySetText {
			trace = append(trace, "time limit")
		}
		return nil
	})
	ladder.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if event.EventCode() == gui.EventStaticTextSetText {
			word, _ := event.EventArgsC()
			text = alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(word)))
			trace = append(trace, "ladder")
		}
		return nil
	})
	modeButton.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if event.EventCode() == gui.EventStaticTextSetText {
			trace = append(trace, "mode")
		}
		return nil
	})

	for _, tc := range []struct {
		name       string
		mode       int
		internet   int
		ladderType noxflags.GameFlag
		open       bool
		wantText   string
	}{
		{"LAN opening preserves hidden label", 2, 1, noxflags.GameIndividualLadder, true, "old label"},
		{"Westwood opening shows individual ladder", 1, 0, noxflags.GameIndividualLadder, true, "Ladder Individual"},
		{"Westwood refresh updates clan ladder", 1, 0, noxflags.GameClanLadder, false, "Ladder Clan"},
		{"Westwood refresh clears ladder label", 1, 0, 0, false, ""},
		{"mode zero refresh leaves label alone", 0, 1, noxflags.GameClanLadder, false, "old label"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			SetConnectionMode_43AF50(tc.mode)
			SetInternetGameFlag_85B7B0(tc.internet)
			noxflags.ResetGame()
			noxflags.SetGame(noxflags.GameModeChat | tc.ladderType)
			ladder.Hide()
			trace, text = nil, "old label"
			if tc.open {
				refreshServerOptionControls_457B60(settings)
			} else {
				refreshServerOptionsFromRecord_459C30()
			}
			wantTrace := []string{"time limit", "mode"}
			if tc.mode == 1 {
				wantTrace = []string{"time limit", "ladder", "mode"}
			}
			if text != tc.wantText || !slices.Equal(trace, wantTrace) {
				t.Errorf("text %q, order %v, want %q and %v", text, trace, tc.wantText, wantTrace)
			}
			if wantHidden := !tc.open || tc.mode != 1; ladder.GetFlags().IsHidden() != wantHidden {
				t.Errorf("label hidden=%v, want %v", ladder.GetFlags().IsHidden(), wantHidden)
			}
		})
	}
}
