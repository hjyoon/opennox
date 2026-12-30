package legacy

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerSpellRowsOriginal453850(t *testing.T) {
	// GAME.EXE performed list setup, spell selection and localization. The GUI
	// and spell services supplied known definitions and recorded list messages.
	var fixture struct {
		GameExeSHA256 string
		Strings       map[string][]string
		Spells        map[int]struct {
			Title string
			Flags things.SpellFlags
		}
		Cases []struct {
			Name, ChangeAt, Missing, Result string
			Game                            noxflags.GameFlag
			Replace, Events                 []string
			Enabled                         map[string][3]bool
			Masks                           [5]uint32
		}
	}
	raw, err := os.ReadFile("testdata/server_spell_rows_original_453850.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original server spell filter list cases")
	}

	dataDir := t.TempDir()
	oldData := datapath.Data("")
	datapath.SetData(dataDir)
	t.Cleanup(func() { datapath.SetData(oldData) })
	defs := make([]things.Spell, 0, len(fixture.Spells))
	for id, row := range fixture.Spells {
		defs = append(defs, things.Spell{ID: spell.ID(id).String(), Title: strman.ID("Title" + strconv.Itoa(id)), Flags: row.Flags})
	}
	slices.SortFunc(defs, func(a, b things.Spell) int { return strings.Compare(a.ID, b.ID) })
	if err := things.WriteSpellsYAML(filepath.Join(dataDir, "spells.yml"), defs); err != nil {
		t.Fatal(err)
	}
	savedWindows, savedClient, savedLoader := *serverWindows, GetClient, Nox_new_window_from_file
	savedSpellTitle, savedProc, savedDraw := Nox_xxx_spellTitle_424930, serverSpellFilterProcC, serverSpellFilterDrawC
	savedFlags := noxflags.GetGame()
	mask := serverSpellAllowanceMask_453F90()
	savedMask := *mask
	t.Cleanup(func() {
		*serverWindows, GetClient, Nox_new_window_from_file = savedWindows, savedClient, savedLoader
		Nox_xxx_spellTitle_424930, serverSpellFilterProcC, serverSpellFilterDrawC = savedSpellTitle, savedProc, savedDraw
		noxflags.ResetGame()
		noxflags.SetGame(savedFlags)
		*mask = savedMask
	})
	serverSpellFilterProcC, serverSpellFilterDrawC = nil, nil

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			catalog := maps.Clone(fixture.Strings)
			delete(catalog, tc.Missing)
			for id, row := range fixture.Spells {
				catalog["speltree.c:Title"+strconv.Itoa(id)] = []string{row.Title}
			}
			world := useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, catalog))
			section, _ := alloc.Make([]byte{}, 4)
			file := binfile.NewMemFile(unsafe.Pointer(&section[0]), len(section))
			defer file.Free()
			if err := world.Spells.Read(file, nil, false); err != nil {
				t.Fatal(err)
			}
			Nox_xxx_spellTitle_424930 = func(id int) (string, bool) {
				row := world.Spells.DefByInd(spell.ID(id))
				if !row.IsValid() {
					return "", false
				}
				return row.Title, true
			}
			noxflags.ResetGame()
			noxflags.SetGame(tc.Game)
			*mask = server.SpellAllowanceMask{}
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			front := &client.Client{GUI: g}
			GetClient = func() Client {
				return clientMeterWindowTestClient{front: front, render: serverOptionModeTestRender{}}
			}
			parent := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
			windows := make(map[string]*gui.Window)
			arrowRoles := make(map[unsafe.Pointer]string)
			buttons := make(map[string][3]*gui.Window)
			var events []string
			var listCleared, arrowsWired bool
			notify := func(event string) {
				events = append(events, event)
				if event != tc.ChangeAt {
					return
				}
				for _, part := range tc.Replace {
					switch part {
					case "panel":
						serverWindows.spellFilter = windows["panel-b"]
					case "names":
						serverWindows.spellNames = windows["names-b"]
					case "classes":
						serverWindows.spellClasses = windows["classes-b"]
					default:
						t.Errorf("unknown fixture window %q", part)
					}
				}
			}
			watchList := func(role string) gui.WindowFunc {
				return func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					first, second := event.EventArgsC()
					switch event.EventCode() {
					case gui.EventListClear:
						if first != 0 || second != 0 {
							t.Error("clear message has arguments")
						}
						listCleared = true
						notify("clear:" + role)
					case gui.EventListAddText:
						if second != ^uintptr(0) {
							t.Errorf("row color = %#x, want the default", second)
						}
						text := alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(first)))
						notify("add:" + role + ":" + text)
					case gui.EventListSetScrollUpButton, gui.EventListSetScrollDownButton:
						if second != 0 {
							t.Error("scroll wiring has an unexpected second argument")
						}
						arrowsWired = true
						notify("wire:" + role + ":" + arrowRoles[alloc.PointerFromNativeWord(first)])
					}
					return nil
				}
			}
			for _, side := range []string{"a", "b"} {
				panel := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
				windows["panel-"+side] = panel
				controls := [...]struct {
					name string
					id   uint
				}{{"names", 1110}, {"classes", 1112}, {"up", 1113}, {"down", 1114}, {"enable", 1115}, {"disable", 1116}, {"check", 1120}}
				for _, control := range controls {
					role := control.name + "-" + side
					var observe gui.WindowFunc
					if control.name == "names" || control.name == "classes" {
						observe = watchList(role)
					}
					child := g.NewWindowRaw(panel, gui.StatusEnabled, 0, 0, 20, 15, observe)
					child.SetID(control.id)
					windows[role] = child
					if control.name == "up" || control.name == "down" {
						arrowRoles[child.C()] = role
					}
				}
				buttons[side] = [3]*gui.Window{windows["enable-"+side], windows["disable-"+side], windows["check-"+side]}
			}
			Nox_new_window_from_file = func(name string, fn gui.WindowFunc) *gui.Window {
				if name != "spelllst.wnd" {
					t.Fatalf("loaded unexpected window %q", name)
				}
				windows["panel-a"].SetMessageProc(fn)
				return windows["panel-a"]
			}
			var expectedLookups []string
			for _, event := range tc.Events {
				if strings.HasPrefix(event, "lookup:") {
					expectedLookups = append(expectedLookups, event)
				}
			}
			var readDefinitions bool
			var lookups int
			service := GetServer()
			GetServer = func() Server {
				if listCleared && !arrowsWired {
					if !readDefinitions {
						readDefinitions = true
					} else if lookups < len(expectedLookups) {
						notify(expectedLookups[lookups])
						lookups++
					} else {
						t.Error("extra localized class lookup while adding spell rows")
					}
				}
				return service
			}

			if got := openServerSpellFilter_453850(parent); got != windows[tc.Result] {
				t.Errorf("opened %p, want %s", got, tc.Result)
			}
			for side, children := range buttons {
				enabled := [3]bool{children[0].Flags.IsEnabled(), children[1].Flags.IsEnabled(), children[2].Flags.IsEnabled()}
				if enabled != tc.Enabled[side] {
					t.Errorf("panel %s controls enabled %v, want %v", side, enabled, tc.Enabled[side])
				}
			}
			if mask.Words != tc.Masks {
				t.Errorf("spell mask = %#x, want %#x", mask.Words, tc.Masks)
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("spell filter messages = %q, want %q", events, tc.Events)
			}
		})
	}
}
