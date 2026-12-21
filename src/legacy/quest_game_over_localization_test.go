package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/questwire"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

type localizedScreenText struct {
	ID    int
	Color uintptr
	Text  string
}

func loadOriginalScreenCatalogs[T any](t *testing.T, file string, caseCount int) (map[string]*strman.StringManager, []T) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", file))
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		ExecutableSHA256 string
		Catalogs         map[string][]byte
		Cases            []T
	}
	if err := json.Unmarshal(raw, &original); err != nil {
		t.Fatal(err)
	}
	if original.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(original.Cases) != caseCount {
		t.Fatalf("expected %d observations from GAME.EXE in %s", caseCount, file)
	}
	catalogs := map[string]*strman.StringManager{"unloaded": strman.New()}
	path := filepath.Join(t.TempDir(), "reference.csf")
	for name, payload := range original.Catalogs {
		if err := os.WriteFile(path, payload, 0o600); err != nil {
			t.Fatal(err)
		}
		catalog := strman.New()
		if err := catalog.ReadCSF(path); err != nil {
			t.Fatal(err)
		}
		catalogs[name] = catalog
	}
	return catalogs, original.Cases
}

func TestQuestGameOverLocalizationAgainstGAMEEXE(t *testing.T) {
	type originalCase struct {
		Name, Catalog                         string
		Seed, NextRNG, Player                 int
		FPS, Start, Frame, ShownFrame, Result uint32
		Hidden                                bool
		Counts                                [4]uint16
		Position                              [2]int
		Text                                  []localizedScreenText
		Sound                                 [][2]int
	}
	catalogs, cases := loadOriginalScreenCatalogs[originalCase](t, "quest_game_over_localization_original.json", 11)
	world := useLocalizedVariantTestCatalog(t, strman.New())
	handles.InitHigh()
	t.Cleanup(handles.Release)
	buffer := memmap.Slice(questStateBase_5D4594, questGameOverCountdownTextOffset_7122F0)[:0x650]
	oldBuffer := bytes.Clone(buffer)
	oldRoot, oldPlayer := questGameOverWindow_712930, LocalClientPlayer_853BB0()
	oldSound, oldFPS, oldFrame := ClientPlaySoundSpecial, gameFPSHook, gameFrameHook
	oldClient := GetClient
	display := clientDisplayStorageNative
	oldWidth, oldHeight := display.width, display.height
	t.Cleanup(func() {
		copy(buffer, oldBuffer)
		questGameOverWindow_712930 = oldRoot
		SetLocalClientPlayer_853BB0(oldPlayer)
		ClientPlaySoundSpecial, gameFPSHook, gameFrameHook = oldSound, oldFPS, oldFrame
		GetClient = oldClient
		display.width, display.height = oldWidth, oldHeight
	})
	display.width, display.height = 672, 521
	other := world.Rand.Other.Index()
	for index, tc := range cases {
		t.Run(fmt.Sprintf("%s/%s/%d", tc.Name, tc.Catalog, index), func(t *testing.T) {
			world.Strings().ReplaceWith(catalogs[tc.Catalog])
			world.Rand.Logic.Reset(tc.Seed)
			gameFPSHook = func() uint32 { return tc.FPS }
			gameFrameHook = func() uint32 { return tc.Frame }
			windows := gui.NewHigh(nil)
			t.Cleanup(windows.DestroyAll)
			GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: windows}} }
			root := windows.NewWindowRaw(nil, 0, 19, 29, 421, 251, nil)
			questGameOverWindow_712930 = root
			var got []localizedScreenText
			for _, event := range tc.Text {
				child := windows.NewWindowRaw(root, 0, 0, 0, 1, 1, func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
					if text, ok := ev.(*gui.StaticTextSetText); ok {
						got = append(got, localizedScreenText{ID: event.ID, Text: text.Text()})
					}
					return gui.RawEventResp(42)
				})
				child.SetID(uint(event.ID))
			}
			var result uint32
			switch tc.Name {
			case "results":
				root.Hide()
				root.SetEnabled(false)
				for offset, text := range map[uintptr]string{
					questGameOverConsecutiveStagesTextOffset_712730: "Current",
					questGameOverHighStageTextOffset_712630:         "Record",
					questGameOverTotalScoreFormatOffset_712938:      "%%",
				} {
					copyLegacyWide(memmap.PtrUint16(questStateBase_5D4594, offset), alloc.InternCString16(text))
				}
				var sounds [][2]int
				ClientPlaySoundSpecial = func(id sound.ID, volume int) {
					sounds = append(sounds, [2]int{int(id), volume})
				}
				packet := [questwire.GameOverSize]byte{byte(netmsg.MSG_GAUNTLET), questwire.GameOver}
				for i, count := range tc.Counts {
					binary.LittleEndian.PutUint16(packet[2+i*2:], count)
				}
				result = uint32(showQuestGameOverResults_49B4B0(&packet[0]))
				if pos := root.GlobalPos(); pos != image.Pt(tc.Position[0], tc.Position[1]) || root.GetFlags().IsHidden() || !root.GetFlags().IsEnabled() {
					t.Errorf("result root position = %v, flags = %v, want %v and visible/enabled", pos, root.GetFlags(), tc.Position)
				}
				if shown := memmap.Uint32(questStateBase_5D4594, questGameOverShownFrameOffset_712934); shown != tc.ShownFrame || !slices.Equal(sounds, tc.Sound) {
					t.Errorf("shown frame and sounds = %d %v, want %d %v", shown, sounds, tc.ShownFrame, tc.Sound)
				}
			case "timer":
				root.SetHidden(tc.Hidden)
				SetLocalClientPlayer_853BB0(nil)
				if tc.Player >= 0 {
					player := &server.Player{PlayerInd: byte(tc.Player)}
					SetLocalClientPlayer_853BB0(player)
				}
				*legacyQuestStateWord(questGameOverShownFrameOffset_712934) = tc.Start
				*memmap.PtrUint16(questStateBase_5D4594, questGameOverEmptyCountdownOffset_71293C) = 0
				result = uint32(questGameOverTimer49B6E0(questGameOverTimerNativeHooks49B6E0()))
			default:
				t.Fatalf("unknown test path %q", tc.Name)
			}
			if result != tc.Result || !slices.Equal(got, tc.Text) {
				t.Errorf("return %d, text %v, want %d %v", result, got, tc.Result, tc.Text)
			}
			if world.Rand.Logic.Index() != tc.NextRNG || world.Rand.Other.Index() != other {
				t.Errorf("game RNG = %d, want %d with the other stream unchanged", world.Rand.Logic.Index(), tc.NextRNG)
			}
		})
	}
}
