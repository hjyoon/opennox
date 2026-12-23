package legacy

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerOptionResetMapOriginal459700(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Rows          map[string][]string
		Cases         []struct {
			Name, SwitchOn, Settings0, Settings1 string
			Selected                             uintptr
			Result, Active                       int32
			Dirty                                int
			SwitchRecord                         bool
			Events, Removed                      []string
		}
	}
	data, err := os.ReadFile("testdata/server_option_reset_map_original_459700.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original map rule reset fixtures")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			g, root, first := newServerOptionResetTestWindow(t)
			second := (*server.GameSettingsRecord)(indexedGameSettingsRecord_416590(1))
			copy(first.MapAndServerName[:], "castle\x00XY")
			copy(second.MapAndServerName[:], "duel\x00GHJK")
			first.GameFlags, second.GameFlags = uint16(noxflags.GameModeArena), uint16(noxflags.GameModeCTF)
			names := []string{first.MapName(), second.MapName()}
			paths := []string{writeTestMapRuleOverride(t, names[0]), writeTestMapRuleOverride(t, names[1])}
			var events []string
			root.ChildByID(serverOptionMapCaptionID).SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				if event.EventCode() == gui.EventStaticTextSetText {
					if ServerOptionsDirty_459D60() != 0 {
						t.Error("the dirty flag was set before the label refresh")
					}
					events = append(events, "labels")
				}
				return nil
			})
			text, releaseText := alloc.MakeHigh([]uint16{}, 256)
			t.Cleanup(releaseText)
			lists := make(map[string]*gui.Window)
			for _, role := range []string{"a", "b"} {
				lists[role] = g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 50, 40, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					word, detail := event.EventArgsC()
					action, eventDetails := "", ""
					var reply uintptr
					switch event.EventCode() {
					case gui.EventListGetSelection:
						action, reply = "selection", tc.Selected
						if tc.SwitchRecord {
							selectGameSettingsRecord_4165D0(1)
						}
					case gui.EventListGetItemText:
						action = "row"
						alloc.StrCopy16(text, fixture.Rows[role][word])
						reply = uintptr(unsafe.Pointer(&text[0]))
					case gui.EventListDeleteItem:
						action = "delete"
						alloc.StrCopy16(text, "changed after the row was copied")
					case gui.EventListSetInsertIndex:
						action = "insert"
					case gui.EventListAddText:
						if uint32(detail) != 0xffffffff {
							t.Errorf("reset row used color %#x, want default", detail)
						}
						action, eventDetails = "add", ":"+alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(word)))
					case gui.EventListSetSelection:
						action = "select"
					default:
						return nil
					}
					if action == "row" || action == "delete" || action == "insert" || action == "select" {
						eventDetails = fmt.Sprintf(":%d", word)
					}
					phase := role + ":" + action
					events = append(events, phase+eventDetails)
					if phase == tc.SwitchOn {
						serverOptionChildren.mapList_6D3D74 = lists["b"]
					}
					return gui.RawEventResp(reply)
				})
			}
			serverOptionChildren.mapList_6D3D74 = lists["a"]
			if got := resetSelectedServerMapRules_459700(); got != tc.Result {
				t.Errorf("reset returned %d, want %d", got, tc.Result)
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("list events = %q, want %q", events, tc.Events)
			}
			var removed []string
			for i, path := range paths {
				if _, err := os.Stat(path); os.IsNotExist(err) {
					removed = append(removed, names[i])
				} else if err != nil {
					t.Fatal(err)
				}
			}
			if !slices.Equal(removed, tc.Removed) {
				t.Errorf("overrides removed = %q, want %q", removed, tc.Removed)
			}
			firstBytes, secondBytes := first.PE32Bytes(), second.PE32Bytes()
			if got0, got1 := hex.EncodeToString(firstBytes[:]), hex.EncodeToString(secondBytes[:]); got0 != tc.Settings0 || got1 != tc.Settings1 {
				t.Errorf("settings records = %s and %s, want %s and %s", got0, got1, tc.Settings0, tc.Settings1)
			}
			if active, dirty := activeGameSettingsIndex_416580(), ServerOptionsDirty_459D60(); active != tc.Active || dirty != tc.Dirty {
				t.Errorf("active record and dirty flag = %d, %d, want %d, %d", active, dirty, tc.Active, tc.Dirty)
			}
		})
	}
}
