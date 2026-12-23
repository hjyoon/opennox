package legacy

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestServerOptionLabelsOriginal4580E0(t *testing.T) {
	// GAME.EXE runs the original localized lookup, mode-title cache and wide
	// formatter. Message observers can replace the root or change game state.
	type notice struct {
		Window string
		ID     uint
		Text   string
	}
	var fixture struct {
		GameExeSHA256 string
		Catalog       map[string][]string
		Cases         []struct {
			Name, Missing string
			Flags         noxflags.GameFlag
			ChangeAt      uint
			NewFlags      *noxflags.GameFlag
			NewRoot       *string
			Overwrite     map[uint]string
			Notices       []notice
			Result        int32
			Next          int
		}
	}
	data, err := os.ReadFile("testdata/server_option_labels_original_4580e0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Gameplay Controls label fixtures")
	}
	buffers := map[uint]*[64]uint16{
		10121: memmap.PtrT[[64]uint16](0x5D4594, serverOptionMapCaptionOffset_6D3B64),
		10118: memmap.PtrT[[64]uint16](0x5D4594, serverOptionGameTypeCaptionOffset_6D3BE4),
		10117: memmap.PtrT[[64]uint16](0x5D4594, serverOptionCommandHintOffset_6D3C64),
	}
	for _, buffer := range buffers {
		original := *buffer
		t.Cleanup(func() { *buffer = original })
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			catalog := maps.Clone(fixture.Catalog)
			delete(catalog, tc.Missing)
			world := useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, catalog))
			world.Rand.Logic.Reset(14)
			oldClient, oldRoot, oldFlags := GetClient, serverWindows.options, noxflags.GetGame()
			setFlags := func(flags noxflags.GameFlag) {
				noxflags.UnsetGame(noxflags.GetGame())
				noxflags.SetGame(flags)
			}
			t.Cleanup(func() {
				GetClient, serverWindows.options = oldClient, oldRoot
				setFlags(oldFlags)
			})
			setFlags(tc.Flags)
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: g}} }
			roots := make(map[string]*gui.Window)
			var notices []notice
			for _, role := range []string{"a", "b"} {
				root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 200, 200, nil)
				roots[role] = root
				for _, id := range []uint{10121, 10118, 10117} {
					win := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 20, nil)
					win.SetID(id)
					win.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
						ev, ok := event.(*gui.StaticTextSetText)
						if !ok {
							return nil
						}
						if ev.Val != -1 {
							t.Errorf("caption update argument = %d, want -1", ev.Val)
						}
						notices = append(notices, notice{Window: role, ID: id, Text: ev.Text()})
						if id == tc.ChangeAt {
							if tc.NewFlags != nil {
								setFlags(*tc.NewFlags)
							}
							if tc.NewRoot != nil {
								serverWindows.options = roots[*tc.NewRoot]
							}
							for target, text := range tc.Overwrite {
								alloc.StrCopy16(buffers[target][:], text)
							}
						}
						return gui.RawEventResp(id + 77)
					})
				}
			}
			serverWindows.options = roots["a"]
			if got := updateServerSettingsLabels_4580E0(alloc.InternCString("castle")); got != tc.Result {
				t.Errorf("result = %d, want %d", got, tc.Result)
			}
			if !slices.Equal(notices, tc.Notices) {
				t.Errorf("caption messages = %+v, want %+v", notices, tc.Notices)
			}
			if got := world.Rand.Logic.Index(); got != tc.Next {
				t.Errorf("next logic sample = %d, want %d", got, tc.Next)
			}
		})
	}
}
