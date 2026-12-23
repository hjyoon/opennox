package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestServerOptionsCloseOriginal4597E0(t *testing.T) {
	// GAME.EXE runs the original focus, window destruction, modal stack and
	// intrusive-list routines against fixture windows and a release observer.
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, Focus, Swap, Root, Focused                    string
			Active, Save, TryHide, Performance, Children, Notes bool
			NeedInit, NeedInitAfter                             uint32
			Events, Destroyed                                   []string
			Result                                              int
			NotesAfter, PerformanceAfter, ModalAfter            bool
		}
	}
	raw, err := os.ReadFile("testdata/server_options_close_original_4597e0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing Gameplay Controls close vectors for GAME.EXE")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			oldClient, oldWindows, oldChildren := GetClient, *serverWindows, serverOptionChildren
			oldAccess, oldRoster, oldName := *serverAccessWindows, *serverRoster, serverOptionsNameEntry_6D3D84
			oldGeneral, oldPerformance, oldRelease := serverGeneralWindow, serverPerformanceWindow, game2ServerReleaseService
			noteHead := serverOptionsRuleNotes_6D3B58
			oldNotes, oldNeedInit := *noteHead, legacyWords.serverOptionRulesNeedInit_5A6A78
			t.Cleanup(func() {
				clearMapRuleNotes_57ADF0(noteHead)
				clearServerRosterList(&serverRoster.players)
				clearServerRosterList(&serverRoster.teams)
				GetClient, *serverWindows, serverOptionChildren = oldClient, oldWindows, oldChildren
				*serverAccessWindows, *serverRoster, serverOptionsNameEntry_6D3D84 = oldAccess, oldRoster, oldName
				serverGeneralWindow, serverPerformanceWindow, game2ServerReleaseService = oldGeneral, oldPerformance, oldRelease
				*noteHead, legacyWords.serverOptionRulesNeedInit_5A6A78 = oldNotes, oldNeedInit
			})
			*serverWindows, serverOptionChildren, *serverAccessWindows = serverWindowState{}, serverOptionWindowChildren{}, serverAccessWindowState{}
			serverGeneralWindow, serverPerformanceWindow = nil, nil
			legacyWords.serverOptionRulesNeedInit_5A6A78 = legacyUint32(tc.NeedInit)
			accessListNativeClear416720(&serverRoster.players)
			accessListNativeClear416720(&serverRoster.teams)
			intrusiveListClear425760(noteHead)
			if tc.Notes {
				note, _ := alloc.New(intrusiveListNode425760{})
				intrusiveListBefore4258E0(noteHead, intrusiveListInit425770(note))
			}

			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: g}} }
			makeWindow := func(parent *gui.Window) *gui.Window {
				return g.NewWindowRaw(parent, gui.StatusEnabled, 0, 0, 0, 0, nil)
			}
			a, b, outside := makeWindow(nil), makeWindow(nil), makeWindow(nil)
			entry := makeWindow(a)
			serverOptionsNameEntry_6D3D84 = entry
			if tc.Active {
				serverWindows.options = a
			}
			roles := map[string]*gui.Window{"a": a, "b": b, "entry": entry, "outside": outside}
			allocRoles := make(map[unsafe.Pointer]string)
			if tc.Children {
				roster, access, general := makeWindow(a), makeWindow(a), makeWindow(a)
				serverWindows.players, serverAccessWindows.root, serverGeneralWindow = roster, access, general
				serverOptionChildren.playersTab, serverOptionChildren.accessTab, serverOptionChildren.generalTab = roster, access, general
				roles["roster"], roles["access"], roles["general"] = roster, access, general
				for _, owner := range []struct {
					list *accessListNode416720
					role string
				}{{&serverRoster.players, "player"}, {&serverRoster.teams, "team"}} {
					node, _ := alloc.New(accessListNode416720{})
					accessListNativeInit416720(node)
					accessListNativeAppend416720(owner.list, node)
					allocRoles[unsafe.Pointer(node)] = owner.role
				}
			}
			if tc.Performance {
				perf := makeWindow(nil)
				if perf.StackPush() != 0 {
					t.Fatal("fixture performance window could not be made modal")
				}
				serverPerformanceWindow, roles["performance"] = perf, perf
			}
			windowRole := map[*gui.Window]string{nil: ""}
			for role, window := range roles {
				windowRole[window] = role
			}
			var events []string
			if tc.Focus != "" {
				focused := roles[tc.Focus]
				focused.SetMessageProc(func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					switch event {
					case gui.WindowFocusGained:
						return gui.RawEventResp(1)
					case gui.WindowFocusLost:
						events = append(events, fmt.Sprintf("focus:%s:%s:%d", windowRole[win], windowRole[serverWindows.options], bool2int(win.Flags.Has(gui.StatusDestroyed))))
						switch tc.Swap {
						case "b":
							serverWindows.options = b
						case "clear":
							serverWindows.options = nil
						}
					}
					return nil
				})
				g.Focus(focused)
			}
			game2ServerReleaseService = func(p unsafe.Pointer) {
				modal := serverPerformanceWindow
				alive := modal != nil && !modal.Flags.Has(gui.StatusDestroyed)
				events = append(events, fmt.Sprintf("release:%s:%s:%d", allocRoles[p], windowRole[serverWindows.options], bool2int(alive)))
				alloc.FreeWithCRT(p)
			}
			if tc.TryHide {
				if got := Nox_xxx_guiServerOptionsTryHide_4574D0(); got != tc.Result {
					t.Errorf("try hide returned %d, original %d", got, tc.Result)
				}
			} else {
				closeServerOptionsWindow_4597E0(tc.Save)
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("close events = %v, original %v", events, tc.Events)
			}
			var destroyed []string
			for _, role := range []string{"a", "b", "entry", "outside", "roster", "access", "general", "performance"} {
				if win := roles[role]; win != nil && win.Flags.Has(gui.StatusDestroyed) {
					destroyed = append(destroyed, role)
				}
			}
			if !slices.Equal(destroyed, tc.Destroyed) {
				t.Errorf("destroyed windows = %v, original %v", destroyed, tc.Destroyed)
			}
			if root := windowRole[serverWindows.options]; root != tc.Root {
				t.Errorf("active options = %q, original %q", root, tc.Root)
			}
			if focus := windowRole[g.Focused()]; focus != tc.Focused {
				t.Errorf("focus = %q, original %q", focus, tc.Focused)
			}
			if (serverPerformanceWindow != nil) != tc.PerformanceAfter || (g.StackHead() != nil) != tc.ModalAfter {
				t.Error("modal stack or performance window differs from GAME.EXE")
			}
			haveNotes := intrusiveListFirstSafe425890(noteHead) != nil
			if haveNotes != tc.NotesAfter || uint32(legacyWords.serverOptionRulesNeedInit_5A6A78) != tc.NeedInitAfter {
				t.Errorf("rule notes present = %v, init = %d, original %v/%d", haveNotes, legacyWords.serverOptionRulesNeedInit_5A6A78, tc.NotesAfter, tc.NeedInitAfter)
			}
		})
	}
}
