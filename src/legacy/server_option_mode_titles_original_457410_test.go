package legacy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// GAME.EXE loaded synthetic CSF entries and executed the original title,
// reverse lookup, sizing and list population routines. The render fixture
// measures text at seven pixels per character with a height of eleven.
func TestOriginalServerOptionModeTitles457410(t *testing.T) {
	var vectors struct {
		Catalogs map[string]map[string][]string
		Cases    []struct {
			Name, Catalog string
			Seed          int
			Expected      []struct {
				Op, Input, Title string
				Flags            noxflags.GameFlag
				Mode             uint16
				Next             int
				Row              uintptr
				Rows             []string
				Geometry         [4]int
			}
		}
	}
	data, err := os.ReadFile("testdata/server_option_mode_titles_original_457410.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &vectors); err != nil {
		t.Fatal(err)
	}
	for _, tc := range vectors.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			world := useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, vectors.Catalogs[tc.Catalog]))
			world.Rand.Logic.Reset(tc.Seed)
			_, _, list := newServerOptionModeTestWindow(t)
			for i, want := range tc.Expected {
				switch want.Op {
				case "init":
					loadServerOptionModeTitles_457410()
				case "title":
					if got := Nox_xxx_guiServerOptionsGetGametypeName_4573C0(want.Flags); got != want.Title {
						t.Errorf("operation %d: title %#x = %q, want %q", i, uint32(want.Flags), got, want.Title)
					}
				case "reverse", "reverse_row":
					input := alloc.InternCString16(want.Input)
					if want.Op == "reverse_row" {
						input = serverOptionListRow(list, want.Row)
					}
					if got := serverOptionModeForTitle_459650(input); got != want.Mode {
						t.Errorf("operation %d: mode for %q = %#x, want %#x", i, alloc.GoString16(input), got, want.Mode)
					}
				case "fill":
					fillServerOptionModeList_4596A0()
					data := (*gui.ScrollListBoxData)(list.WidgetData)
					got := make([]string, int(data.ItemCount))
					for row := range got {
						got[row] = alloc.GoString16(serverOptionListRow(list, uintptr(row)))
					}
					if !slices.Equal(got, want.Rows) {
						t.Errorf("operation %d: rows = %q, want %q", i, got, want.Rows)
					}
				case "size":
					sizeServerOptionModeList_457A10()
					got := [4]int{list.SizeVal.X, list.SizeVal.Y, list.Off.X, list.EndPos.Y}
					if got != want.Geometry {
						t.Errorf("operation %d: list geometry = %v, want %v", i, got, want.Geometry)
					}
				default:
					t.Fatalf("unknown original operation %q", want.Op)
				}
				if got := world.Rand.Logic.Index(); got != want.Next {
					t.Errorf("operation %d (%s): next logic sample = %d, want %d", i, want.Op, got, want.Next)
				}
			}
		})
	}
}

func TestServerOptionModeTitlesRefreshInSameCatalogLanguage(t *testing.T) {
	first := serverOptionModeTestCatalog(t, map[string][]string{"guiserv.c:Arena": {"Arena A", "Arena B"}})
	second := serverOptionModeTestCatalog(t, map[string][]string{"guiserv.c:Arena": {"아레나 A", "아레나 B"}})
	if first.Lang() != second.Lang() {
		t.Fatal("test catalogs must use the same language ID")
	}
	world := useLocalizedVariantTestCatalog(t, first)
	world.Rand.Logic.Reset(14)
	g, button, list := newServerOptionModeTestWindow(t)
	setServerOptionModeCaption(button, noxflags.GameModeArena, 0)
	fillServerOptionModeList_4596A0()
	sizeServerOptionModeList_457A10()
	check := func(want string, next int) {
		t.Helper()
		if caption, row := button.DrawData().Text(), alloc.GoString16(serverOptionListRow(list, 1)); caption != want || row != want {
			t.Errorf("mode caption and row = %q and %q, want %q", caption, row, want)
		}
		if got := readServerOptionMode_459C10(); got != uint16(noxflags.GameModeArena) {
			t.Errorf("selected mode = %#x, want Arena", got)
		}
		if got := world.Rand.Logic.Index(); got != next {
			t.Errorf("next logic sample = %d, want %d", got, next)
		}
	}
	check("Arena A", 15)
	first.ReplaceWith(second)
	g.RefreshLocalizedText()
	RefreshLocalizedServerOptionLists()
	check("아레나 B", 16)
}

func serverOptionModeTestCatalog(t *testing.T, catalog map[string][]string) *strman.StringManager {
	t.Helper()
	sm := strman.New()
	if len(catalog) == 0 {
		return sm
	}
	var entries []strman.Entry
	for id, values := range catalog {
		entry := strman.Entry{ID: strman.ID(id)}
		for _, value := range values {
			entry.Vals = append(entry.Vals, strman.Variant{Str: value})
		}
		entries = append(entries, entry)
	}
	data, err := json.Marshal(map[string]any{"entries": entries})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "strings.csf.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := sm.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
	return sm
}

func newServerOptionModeTestWindow(t *testing.T) (*gui.GUI, *gui.Window, *gui.Window) {
	t.Helper()
	previousClient, previousRoot, previousMapList := GetClient, serverWindows.options, serverOptionChildren.mapList_6D3D74
	t.Cleanup(func() {
		GetClient, serverWindows.options, serverOptionChildren.mapList_6D3D74 = previousClient, previousRoot, previousMapList
	})
	GetClient = func() Client { return serverOptionModeTestClient{} }
	serverOptionChildren.mapList_6D3D74 = nil
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 300, 100, nil)
	serverWindows.options = root
	button := gui.NewButtonRaw(g, root, gui.StatusEnabled, 0, 0, 110, 20, &gui.WindowData{Style: gui.StylePushButton})
	button.SetID(serverOptionModeButtonID)
	list := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 20, 8, 110, 33,
		&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: 8, LineHeight: 11})
	list.SetID(serverOptionModeListID)
	return g, button, list
}
