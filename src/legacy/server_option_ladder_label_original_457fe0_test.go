package legacy

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestServerLadderLabelOriginal457FE0(t *testing.T) {
	// GAME.EXE ran the flag checks, localized catalog lookup, formatter and
	// child lookup, with an observer at the window message boundary.
	type message struct {
		Window, Text string
		Value        uint32
	}
	var fixture struct {
		GameExeSHA256 string
		Strings       map[string][]string
		Seed          int
		Cases         []struct {
			Name, Missing, Buffer          string
			Flags                          noxflags.GameFlag
			ReplaceRoot, NoLabel, Unloaded bool
			Result                         int32
			NextRNG                        int
			Messages                       []message
			Lookups                        []string
		}
	}
	raw, err := os.ReadFile("testdata/server_option_ladder_label_original_457fe0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Westwood ladder caption cases")
	}
	buffer := memmap.PtrT[[128]uint16](0x5D4594, serverOptionLadderCaptionOffset_6D3A58)
	oldBuffer, oldRoot, oldFlags := *buffer, serverWindows.options, noxflags.GetGame()
	t.Cleanup(func() {
		*buffer, serverWindows.options = oldBuffer, oldRoot
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			catalog := maps.Clone(fixture.Strings)
			delete(catalog, tc.Missing)
			if tc.Unloaded {
				catalog = nil
			}
			world := useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, catalog))
			world.Rand.Logic.Reset(fixture.Seed)
			noxflags.ResetGame()
			noxflags.SetGame(tc.Flags)
			alloc.StrCopyZero16(buffer[:], "Stale label")

			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			roots := make(map[string]*gui.Window)
			var messages []message
			for _, role := range []string{"a", "b"} {
				root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 140, 100, nil)
				roots[role] = root
				label := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 30, 20, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					if caption, ok := event.(*gui.StaticTextSetText); ok {
						messages = append(messages, message{role, caption.Text(), uint32(caption.Val)})
						return gui.RawEventResp(0x81234567)
					}
					return nil
				})
				if !tc.NoLabel {
					label.SetID(serverOptionLadderLabelID)
				}
			}
			serverWindows.options = roots["a"]
			getServer := GetServer
			lookups := 0
			GetServer = func() Server {
				lookups++
				if lookups == 1 && tc.ReplaceRoot {
					serverWindows.options = roots["b"]
				}
				return getServer()
			}
			if result := updateServerLadderLabel_457FE0(); result != tc.Result {
				t.Errorf("label result = %d, want %d", result, tc.Result)
			}
			if !slices.Equal(messages, tc.Messages) {
				t.Errorf("ladder messages = %+v, want %+v", messages, tc.Messages)
			}
			if text := alloc.GoString16S(buffer[:]); text != tc.Buffer {
				t.Errorf("ladder text buffer = %q, want %q", text, tc.Buffer)
			}
			if got := world.Rand.Logic.Index(); got != tc.NextRNG || lookups != len(tc.Lookups) {
				t.Errorf("next logic sample and lookup count = %d, %d, want %d, %d", got, lookups, tc.NextRNG, len(tc.Lookups))
			}
		})
	}
}
