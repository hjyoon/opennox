package legacy

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerOptionRuleLabelsOriginal459880(t *testing.T) {
	// The original applies the real rules record and GUI state. The observers
	// replace controls or update the record at its lookup and message boundaries.
	type limitState struct {
		Label                     string
		ScoreEnabled, TimeEnabled bool
	}
	var fixture struct {
		GameExeSHA256, InitialMasks, RecordMasks, EditedMasks string
		Strings                                               map[string][]string
		Cases                                                 []struct {
			Name, Missing, ReplaceMap, MapName, PublishedMasks  string
			Flags                                               noxflags.GameFlag
			Mode                                                uint16
			NewGame                                             uint8
			SwapAtLimit, EditNameCallback                       bool
			MapPanelEnabled, MatchPanelEnabled, NewGameSelected bool
			Result                                              int32
			State                                               map[string]limitState
			Events                                              []string
		}
	}
	raw, err := os.ReadFile("testdata/server_option_rule_labels_original_459880.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Gameplay Controls rule label cases")
	}
	decodeMasks := func(text string) server.GameSettingsRecord {
		t.Helper()
		bytes, err := hex.DecodeString(text)
		if err != nil || len(bytes) != server.SettingsModeFlagsOffset-server.SettingsSpellMaskOffset {
			t.Fatalf("invalid mask fixture %q: %v", text, err)
		}
		var settings server.GameSettingsRecord
		for i := range settings.AllowedSpellMask.Words {
			settings.AllowedSpellMask.Words[i] = binary.LittleEndian.Uint32(bytes[i*4:])
		}
		copy(settings.AllowedWeaponMask[:], bytes[20:24])
		settings.AllowedArmorMask = binary.LittleEndian.Uint32(bytes[24:])
		return settings
	}
	initial, record, edited := decodeMasks(fixture.InitialMasks), decodeMasks(fixture.RecordMasks), decodeMasks(fixture.EditedMasks)
	readMasks := func() server.GameSettingsRecord {
		return server.GameSettingsRecord{
			AllowedSpellMask:  *serverSpellAllowanceMask_453F90(),
			AllowedWeaponMask: *serverWeaponAllowanceMask_453600(),
			AllowedArmorMask:  *serverArmorFilterMask_6D3964(),
		}
	}
	oldMasks, oldRoot, oldChildren, oldName := readMasks(), serverWindows.options, serverOptionChildren, serverOptionsNameEntry_6D3D84
	oldFlags := noxflags.GetGame()
	t.Cleanup(func() {
		applyServerFilterSettings(&oldMasks)
		serverWindows.options, serverOptionChildren, serverOptionsNameEntry_6D3D84 = oldRoot, oldChildren, oldName
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			catalog := maps.Clone(fixture.Strings)
			delete(catalog, tc.Missing)
			useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, catalog))
			loadServerOptionModeTitles_457410()
			noxflags.ResetGame()
			noxflags.SetGame(tc.Flags)
			settings := record
			settings.GameFlags, settings.ScoreLimit, settings.TimeLimitMinutes, settings.NewGame = tc.Mode, 45, 5, tc.NewGame
			settings.SetMapName("castle")
			alloc.StrCopy(settings.MapAndServerName[server.SettingsMapNameSize:], "Game Host")
			applyServerFilterSettings(&initial)

			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 140, 100, nil)
			mapPanel := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 30, 20, nil)
			matchPanel := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 30, 20, nil)
			newGame := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 30, 20, nil)
			newGame.SetID(10122)
			score := g.NewWindowRaw(matchPanel, 0, 0, 0, 25, 20, nil)
			time := g.NewWindowRaw(matchPanel, 0, 0, 0, 25, 20, nil)
			replacementScore := g.NewWindowRaw(root, 0, 0, 0, 25, 20, nil)
			replacementTime := g.NewWindowRaw(root, 0, 0, 0, 25, 20, nil)
			score.DrawData().SetText("Old limit")
			replacementScore.DrawData().SetText("Old limit")
			var events []string
			observeApply := true
			observe := func(name, text string) {
				if !observeApply {
					return
				}
				events = append(events, "a:"+name+":"+text)
				if readMasks() != initial {
					t.Errorf("published the rules before finishing the %s message", name)
				}
			}
			var mapCaption *gui.StaticTextData
			for _, field := range []struct {
				id    uint
				phase string
			}{{serverOptionMapCaptionID, "map"}, {serverOptionGameTypeCaptionID, "type"}, {serverOptionCommandHintID, "hint"}} {
				data := new(gui.StaticTextData)
				label := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 25, 20, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					if message, ok := event.(*gui.StaticTextSetText); ok {
						data.Text = alloc.InternCString16(message.Text())
						observe(field.phase, message.Text())
					}
					return nil
				})
				label.SetID(field.id)
				label.DrawData().Style = gui.StyleStaticText
				label.WidgetData = unsafe.Pointer(data)
				if field.id == serverOptionMapCaptionID {
					mapCaption = data
				}
			}
			name := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 25, 20, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				if event.EventCode() == gui.EventEntrySetText {
					text, _ := event.EventArgsC()
					observe("name", alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(text))))
					if tc.EditNameCallback {
						settings.AllowedSpellMask, settings.AllowedWeaponMask, settings.AllowedArmorMask = edited.AllowedSpellMask, edited.AllowedWeaponMask, edited.AllowedArmorMask
						settings.NewGame = 2
					}
				}
				return nil
			})

			serverWindows.options, serverOptionsNameEntry_6D3D84 = root, name
			serverOptionChildren = serverOptionWindowChildren{
				mapListPanel_6D3D78: mapPanel, matchSettingsPanel_6D3D7C: matchPanel,
				scoreLimitEntry_6D3D88: score, timeLimitEntry_6D3D8C: time,
			}
			getServer := GetServer
			lookups := 0
			GetServer = func() Server {
				lookups++
				if lookups == 1 && tc.SwapAtLimit {
					serverOptionChildren.scoreLimitEntry_6D3D88 = replacementScore
				}
				if lookups == 2 && tc.ReplaceMap != "" {
					settings.SetMapName(tc.ReplaceMap)
				}
				return getServer()
			}

			if got := applyServerOptionLabels_459880(&settings); got != tc.Result {
				t.Errorf("rules label result = %d, want %d", got, tc.Result)
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("messages = %q, want %q", events, tc.Events)
			}
			state := func(score, time *gui.Window) limitState {
				return limitState{score.DrawData().Text(), score.GetFlags().IsEnabled(), time.GetFlags().IsEnabled()}
			}
			if got := state(score, time); got != tc.State["a"] {
				t.Errorf("initial limit entries = %+v, want %+v", got, tc.State["a"])
			}
			if got := state(replacementScore, replacementTime); got != tc.State["b"] {
				t.Errorf("replacement limit entries = %+v, want %+v", got, tc.State["b"])
			}
			if mapPanel.GetFlags().IsEnabled() != tc.MapPanelEnabled || matchPanel.GetFlags().IsEnabled() != tc.MatchPanelEnabled || (newGame.DrawData().StateFlags&4 != 0) != tc.NewGameSelected {
				t.Errorf("panel states and New Game = %t, %t, %t, want %t, %t, %t",
					mapPanel.GetFlags().IsEnabled(), matchPanel.GetFlags().IsEnabled(), newGame.DrawData().StateFlags&4 != 0,
					tc.MapPanelEnabled, tc.MatchPanelEnabled, tc.NewGameSelected)
			}
			if got := readMasks(); got != decodeMasks(tc.PublishedMasks) {
				t.Errorf("published masks = %+v, want %s", got, tc.PublishedMasks)
			}
			if got := settings.MapName(); got != tc.MapName {
				t.Errorf("map name = %q, want %q", got, tc.MapName)
			}

			if tc.ReplaceMap != "" {
				// OpenNox localizes the currently displayed map again on a language
				// change, even if the settings record has changed since publication.
				observeApply = false
				settings.SetMapName("grove")
				catalog["guiserv.c:SettingsMsg"] = []string{"Level %S"}
				catalog["Servopts.wnd:KillLimit"] = []string{"Elimination cap"}
				useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, catalog))
				g.RefreshLocalizedText()
				if got := alloc.GoString16(mapCaption.Text); got != "Level "+tc.MapName {
					t.Errorf("localized map name = %q, want %q", got, "Level "+tc.MapName)
				}
				if got := score.DrawData().Text(); got != "Elimination cap" {
					t.Errorf("localized score label = %q, want Elimination cap", got)
				}
			}
		})
	}
}
