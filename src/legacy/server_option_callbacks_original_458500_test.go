package legacy

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type serverOptionCallbackTestRender struct {
	serverOptionModeTestRender
	dim        func(x, y, width, height int)
	fontHeight int
	tabWidth   *int
}

func (r serverOptionCallbackTestRender) DrawRectFilledAlpha(x, y, width, height int) {
	r.dim(x, y, width, height)
}

func (r serverOptionCallbackTestRender) FontHeight(font.Face) int { return r.fontHeight }
func (r serverOptionCallbackTestRender) SetTabWidth(width int)    { *r.tabWidth = width }

type serverOptionCallbackTestClient struct {
	clientMeterWindowTestClient
	mouse *image.Point
}

func (c serverOptionCallbackTestClient) GetMousePos() image.Point { return *c.mouse }

type serverOptionWindowBindings struct {
	DisplayWidth, FontHeight, TabWidth int
	Resource                           string
	Size, Position                     [2]int
	Panels, TooltipIDs                 []uint
}

type serverOptionWindowTestGUI struct {
	gui      *gui.GUI
	tabWidth int
	dim      [4]int
}

func TestServerOptionCallbacksOriginal458500(t *testing.T) {
	// The original capture executes frame positioning, hit testing, capture
	// release, Escape dispatch and the two cursor tooltip callbacks.
	var fixture struct {
		GameExeSHA256 string
		Frames        []struct {
			Name, Capture, Captured                     string
			Initial, After                              [2]int
			Swap, Hidden, Missing, HiddenOld, HiddenNew bool
			Result                                      int
			Rect                                        [4]int
		}
		Keys []struct {
			Name             string
			Event, Key, Word uint64
			Result           int
			Sound            []int
			Closed           bool
		}
		Catalogs map[string]map[string][]string
		Tooltips []struct {
			Catalog, Control, Text string
			Flags                  uint32
		}
		Bindings serverOptionWindowBindings
	}
	raw, err := os.ReadFile("testdata/server_option_callbacks_original_458500.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Frames) == 0 || len(fixture.Keys) == 0 || len(fixture.Tooltips) == 0 {
		t.Fatal("missing Gameplay Controls callback vectors for GAME.EXE")
	}
	for _, tc := range fixture.Frames {
		t.Run(tc.Name, func(t *testing.T) {
			oldClient, oldOptions := GetClient, serverWindows.options
			t.Cleanup(func() { GetClient, serverWindows.options = oldClient, oldOptions })
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			parent := g.NewWindowRaw(nil, gui.StatusEnabled, 24, 32, 400, 400, nil)
			a := g.NewWindowRaw(parent, gui.StatusEnabled, 11, 9, 210, 132, nil)
			b := g.NewWindowRaw(parent, gui.StatusEnabled, 19, 87, 180, 108, nil)
			listA := g.NewWindowRaw(a, gui.StatusEnabled, 6, 4, 40, 24, nil)
			listB := g.NewWindowRaw(b, gui.StatusEnabled, 6, 4, 40, 24, nil)
			if !tc.Missing {
				listA.SetID(serverOptionModeListID)
				listB.SetID(serverOptionModeListID)
			}
			listA.SetHidden(tc.Hidden)
			listB.SetHidden(tc.Hidden)
			windows := map[string]*gui.Window{"old": listA, "new": listB, "other": parent}
			if !windows[tc.Capture].Capture(true) {
				t.Fatal("fixture could not capture the window")
			}
			serverWindows.options = a
			mouse := image.Pt(tc.Initial[0], tc.Initial[1])
			var rect [4]int
			render := serverOptionCallbackTestRender{dim: func(x, y, w, h int) {
				rect = [4]int{x, y, w, h}
				mouse = image.Pt(tc.After[0], tc.After[1])
				if tc.Swap {
					serverWindows.options = b
				}
			}}
			GetClient = func() Client {
				return serverOptionCallbackTestClient{clientMeterWindowTestClient{render: render}, &mouse}
			}
			if result := drawServerOptionsFrame_458500(a, a.DrawData()); result != tc.Result || rect != tc.Rect {
				t.Errorf("frame result and dim area = %d, %v, want %d, %v", result, rect, tc.Result, tc.Rect)
			}
			if old, next := listA.GetFlags().IsHidden(), listB.GetFlags().IsHidden(); old != tc.HiddenOld || next != tc.HiddenNew {
				t.Errorf("old and new list hidden = %t, %t, want %t, %t", old, next, tc.HiddenOld, tc.HiddenNew)
			}
			if got := g.Captured(); got != windows[tc.Captured] {
				t.Errorf("captured window = %p, want %q (%p)", got, tc.Captured, windows[tc.Captured])
			}
		})
	}
	for _, tc := range fixture.Keys {
		t.Run(tc.Name, func(t *testing.T) {
			oldClient, oldSound, oldWindows := GetClient, ClientPlaySoundSpecial, *serverWindows
			oldChildren, oldName := serverOptionChildren, serverOptionsNameEntry_6D3D84
			t.Cleanup(func() {
				GetClient, ClientPlaySoundSpecial, *serverWindows = oldClient, oldSound, oldWindows
				serverOptionChildren, serverOptionsNameEntry_6D3D84 = oldChildren, oldName
			})
			*serverWindows = serverWindowState{}
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: g}} }
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 200, 150, nil)
			serverWindows.options = root
			var sounds []int
			ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				if serverWindows.options != root {
					t.Error("Escape played sound after closing the window")
				}
				sounds = append(sounds, int(id), volume)
			}
			if got := serverOptionWindowKey_458590(int(tc.Event), uintptr(tc.Key), uintptr(tc.Word)); got != tc.Result {
				t.Errorf("key callback = %d, want %d", got, tc.Result)
			}
			if closed := serverWindows.options == nil; closed != tc.Closed || !slices.Equal(sounds, tc.Sound) {
				t.Errorf("closed = %t, sounds = %v, want %t, %v", closed, sounds, tc.Closed, tc.Sound)
			}
		})
	}
	buffer := cursorTooltipBuffer_6E0178()
	oldTooltip := *buffer
	t.Cleanup(func() { *buffer = oldTooltip })
	for _, tc := range fixture.Tooltips {
		t.Run(tc.Catalog+"/"+tc.Control, func(t *testing.T) {
			useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, fixture.Catalogs[tc.Catalog]))
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			win := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 20, 20, nil)
			win.DrawData().StateFlags = tc.Flags
			if tc.Control == "auto" {
				installServerOptionTooltip(win, showServerAutoAssignTooltip_457AA0)
			} else {
				installServerOptionTooltip(win, showServerTeamDamageTooltip_457B00)
			}
			win.TooltipFunc(0)
			if got := string(utf16.Decode(CursorTooltipUTF16_6E0178())); got != tc.Text {
				t.Errorf("tooltip with flags %#x = %q, want %q", tc.Flags, got, tc.Text)
			}
		})
	}
	t.Run("constructor bindings", func(t *testing.T) {
		testServerOptionWindowBindings(t, fixture.Bindings, fixture.Catalogs["full"])
	})
}

func testServerOptionWindowBindings(t *testing.T, fixture serverOptionWindowBindings, catalog map[string][]string) {
	t.Helper()
	state := setupServerOptionWindowTest(t, fixture, catalog)
	if result := openServerOptionsWindow_457500(); result != 1 || serverWindows.options == nil {
		t.Fatalf("opening Gameplay Controls returned %d without a window", result)
	}
	root := serverWindows.options
	if got, want := root.Offs(), image.Pt(fixture.Position[0], fixture.Position[1]); got != want || state.tabWidth != fixture.TabWidth {
		t.Errorf("window position and tab width = %v, %d, want %v, %d", got, state.tabWidth, want, fixture.TabWidth)
	}
	for _, id := range append([]uint{root.ID()}, fixture.Panels...) {
		win := root
		if id != root.ID() {
			win = root.ChildByID(id)
			if win.DrawData().Window != root {
				t.Errorf("panel %d has the wrong message owner", id)
			}
		}
		if reply := win.DispatchWindowMessage(gui.WindowInit{}); reply == nil || reply.EventRespC() != 1 {
			t.Errorf("control %d did not dispatch its options message", id)
		}
	}
	for _, id := range fixture.TooltipIDs {
		win := root.ChildByID(id)
		if !win.HasTooltip() || win.TooltipFuncPtr != nil {
			t.Errorf("control %d does not have a direct Go tooltip", id)
		}
	}
	root.Draw()
	if want := [4]int{fixture.Position[0], fixture.Position[1] + 25, fixture.Size[0], fixture.Size[1] - 25}; state.dim != want {
		t.Errorf("draw callback dim area = %v, want %v", state.dim, want)
	}
	if reply := root.DispatchInputEvent(gui.AsWindowEvent(gui.EventKeyPress, 1, gui.KeyReleaseWord)); reply == nil || reply.EventRespC() != 1 {
		t.Error("Escape release did not reach the window input callback")
	}
}

func setupServerOptionWindowTest(t *testing.T, fixture serverOptionWindowBindings, catalog map[string][]string) *serverOptionWindowTestGUI {
	t.Helper()
	world := useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, catalog))
	oldClient, oldLoader, oldImage := GetClient, Nox_new_window_from_file, Nox_xxx_gLoadImg
	oldWindows, oldChildren, oldName := *serverWindows, serverOptionChildren, serverOptionsNameEntry_6D3D84
	oldWidth, oldEscape := clientDisplayStorageNative.width, escapeMenuWindow_69DF34
	oldRules, oldGame := legacyWords.serverOptionRulesNeedInit_5A6A78, noxflags.GetGame()
	firstImage := memmap.PtrPtr(0x5D4594, serverOptionsTabImage1Offset_6D3CE4)
	oldFirst, oldSecond, oldThird := *firstImage, serverOptionsTabImage2, serverOptionsTabImage3
	spellMask, weaponMask, armorMask := serverSpellAllowanceMask_453F90(), serverWeaponAllowanceMask_453600(), serverArmorFilterMask_6D3964()
	oldSpells, oldWeapons, oldArmor := *spellMask, *weaponMask, *armorMask
	mapMode := memmap.PtrUint32(0x5D4594, serverOptionMapModeOffset_6D3DAC)
	oldMapMode := *mapMode
	t.Cleanup(func() {
		GetClient, Nox_new_window_from_file, Nox_xxx_gLoadImg = oldClient, oldLoader, oldImage
		*serverWindows, serverOptionChildren, serverOptionsNameEntry_6D3D84 = oldWindows, oldChildren, oldName
		clientDisplayStorageNative.width, escapeMenuWindow_69DF34 = oldWidth, oldEscape
		legacyWords.serverOptionRulesNeedInit_5A6A78 = oldRules
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.SetGame(oldGame)
		*firstImage, serverOptionsTabImage2, serverOptionsTabImage3 = oldFirst, oldSecond, oldThird
		*spellMask, *weaponMask, *armorMask = oldSpells, oldWeapons, oldArmor
		*mapMode = oldMapMode
	})
	*serverWindows, serverOptionChildren = serverWindowState{}, serverOptionWindowChildren{}
	clientDisplayStorageNative.width = int32(fixture.DisplayWidth)
	escapeMenuWindow_69DF34, legacyWords.serverOptionRulesNeedInit_5A6A78 = nil, 0
	noxflags.UnsetGame(oldGame)
	noxflags.SetGame(noxflags.GameModeArena)
	region, free := alloc.MakeHigh([]byte{}, 320)
	t.Cleanup(free)
	t.Cleanup(pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{Region: unsafe.Pointer(&region[0])}))
	settings := (*server.GameSettingsRecord)(indexedGameSettingsRecord_416590(0))
	settings.GameFlags = uint16(noxflags.GameModeArena)
	Nox_xxx_gLoadImg = func(string) *noxrender.Image { return nil }

	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	state := &serverOptionWindowTestGUI{gui: g}
	mouse := image.Point{}
	render := serverOptionCallbackTestRender{fontHeight: fixture.FontHeight, tabWidth: &state.tabWidth, dim: func(x, y, w, h int) {
		state.dim = [4]int{x, y, w, h}
	}}
	GetClient = func() Client {
		return serverOptionCallbackTestClient{clientMeterWindowTestClient{front: &client.Client{GUI: g, Server: world}, render: render}, &mouse}
	}
	Nox_new_window_from_file = func(file string, init gui.WindowFunc) *gui.Window {
		if file != fixture.Resource || init == nil {
			t.Fatalf("loaded %q with callback %t, want %q with callback", file, init != nil, fixture.Resource)
		}
		root := g.NewUserWindow(nil, 10100, gui.StatusEnabled, 0, 0, fixture.Size[0], fixture.Size[1], &gui.WindowData{}, init)
		for _, ids := range [][]uint{fixture.Panels, fixture.TooltipIDs, {10101, 10122, serverOptionGameTabID, serverOptionServerTabID}} {
			for _, id := range ids {
				win := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 20, nil)
				win.SetID(id)
			}
		}
		return root
	}
	return state
}
