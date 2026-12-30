package opennox

import (
	"encoding/json"
	"log/slog"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestNoxWorldViewControlsMatchOriginal439E70(t *testing.T) {
	const child = "OPENNOX_TEST_NOX_WORLD_VIEW_CONTROLS"
	if os.Getenv(child) == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestNoxWorldViewControlsMatchOriginal439E70$")
		cmd.Env = append(os.Environ(), child+"=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("Nox World view comparison failed: %v\n%s", err, output)
		}
		return
	}
	type viewState struct {
		Visible, Enabled, Headers []uint
		Hosting, Selected         bool
		ListMode, Region          int
	}
	type action struct {
		Kind, Heading string
		viewState
	}
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name           string
			Control        uint
			Mode, Response int
			HaveFilter     bool
			Initial, Final viewState
			Deferred       bool
			Actions        []action
		}
	}
	data, err := os.ReadFile("testdata/nox_world_views_original_439e70.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) != 11 {
		t.Fatal("missing original Nox World view cases")
	}
	s := server.New(slog.Default(), nil, strman.New())
	t.Cleanup(s.Close)
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			noxClient = &Client{Client: &client.Client{GUI: g, Server: s, Log: slog.Default()}}
			// Both browsers use the native game transport, including from a signed-in Westwood lobby.
			legacy.SetConnectionMode_43AF50(0)
			legacy.SetLobbyListMode_59C570(tc.Initial.ListMode)
			legacy.SetLobbySelectedRegion_59C574(tc.Initial.Region)
			legacy.SetLobbyHostSelectionActive_69B55C(bool2int(tc.Initial.Hosting))
			legacy.StoreServerBrowserFilter_489FF0(int32(tc.Mode), 2, legacy.WOLServerFilter{MaxLatency: 50})

			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, noxWorldWindowProc)
			root.SetID(10000)
			for _, id := range []uint{10004, 10005, 10006, 10007, 10011, 10020, 10021, 10033, 10037, 10047, 10048, 10049, 10050, 10051} {
				g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 100, 40, nil).SetID(id)
			}
			legacy.Nox_new_window_from_file = func(_ string, proc gui.WindowFunc) *gui.Window {
				filter := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 80, proc)
				filter.SetID(10022)
				panel := g.NewWindowRaw(filter, gui.StatusEnabled, 0, 0, 100, 80, nil)
				panel.SetID(10012)
				for _, id := range []uint{10024, 10025, 10026} {
					g.NewWindowRaw(filter, gui.StatusEnabled, 0, 0, 20, 10, nil).SetID(id)
				}
				for _, id := range []uint{10014, 10015, 10016, 10017, 10018, 10028, 10029, 10030} {
					g.NewWindowRaw(panel, gui.StatusEnabled, 0, 0, 20, 10, nil).SetID(id)
				}
				ping := gui.NewEntryFieldRaw(g, panel, gui.StatusEnabled, 0, 0, 20, 10, &gui.WindowData{Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 5})
				ping.SetID(10031)
				return filter
			}
			st := &noxWorldNativeState{
				root: root, list: root.ChildByID(10037), status: root.ChildByID(10011),
				info: root.ChildByID(10033), selected: -1, online: tc.Mode == 1,
			}
			noxWorldNative = st
			if tc.HaveFilter {
				st.filter = legacy.NewWOLFilter_489B80(root, tc.Mode == 1)
			}
			if tc.Initial.Selected {
				st.selected = 2
			}
			viewIDs := []uint{10037, 10020, 10021, 10022, 10033}
			controlIDs := []uint{10006, 10007}
			headerIDs := []uint{10047, 10048, 10049, 10050, 10051}
			for _, id := range viewIDs {
				root.ChildByID(id).SetHidden(!slices.Contains(tc.Initial.Visible, id))
			}
			for _, id := range controlIDs {
				root.ChildByID(id).SetEnabled(slices.Contains(tc.Initial.Enabled, id))
			}
			for _, id := range headerIDs {
				root.ChildByID(id).SetHidden(!slices.Contains(tc.Initial.Headers, id))
			}
			observe := func() viewState {
				state := viewState{
					Visible: []uint{}, Enabled: []uint{}, Headers: []uint{},
					Hosting: legacy.LobbyHostSelectionActive_69B55C() != 0, Selected: st.selected >= 0,
					ListMode: legacy.LobbyListMode_59C570(), Region: legacy.LobbySelectedRegion_59C574(),
				}
				for _, id := range viewIDs {
					if win := root.ChildByID(id); win != nil && !win.GetFlags().IsHidden() {
						state.Visible = append(state.Visible, id)
					}
				}
				for _, id := range controlIDs {
					if root.ChildByID(id).GetFlags().IsEnabled() {
						state.Enabled = append(state.Enabled, id)
					}
				}
				for _, id := range headerIDs {
					if !root.ChildByID(id).GetFlags().IsHidden() {
						state.Headers = append(state.Headers, id)
					}
				}
				return state
			}
			var actions []action
			record := func(kind, heading string) {
				actions = append(actions, action{kind, heading, observe()})
			}
			if got := observe(); !reflect.DeepEqual(got, tc.Initial) {
				t.Fatalf("initial view=%+v, want %+v", got, tc.Initial)
			}
			legacy.ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				if id != sound.SoundButtonPress || volume != 100 {
					t.Errorf("sound=%v volume=%d, want ButtonPress at 100", id, volume)
				}
				record("sound", "")
			}
			if st.filter != nil {
				ping := st.filter.ChildByID(10031)
				gui.SetEntryFieldValue(ping, "420")
				ping.SetMessageProc(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
					if ev.EventCode() == gui.EventEntryGetData {
						record("save filter", "")
					}
					return gui.EntryFieldProcPre(win, ev)
				})
				t.Cleanup(func() {
					ping.SetMessageProc(gui.EntryFieldProcPre)
					legacy.DestroyWOLFilter_489FB0()
				})
			}
			st.status.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				if text, ok := ev.(*gui.StaticTextSetText); ok {
					for _, key := range []string{"ListJoinServer", "FilterMsg"} {
						if text.Str == noxWorldLocalizedString(key) {
							record("heading", key)
							return nil
						}
					}
					t.Errorf("unexpected view heading %q", text.Str)
				}
				return nil
			})
			activeModalDialog_69F0A4 = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 20, 20, nil)

			response := gui.EventRespInt(root.DispatchWindowMessage(&WindowControlActivated{Control: root.ChildByID(tc.Control)}))
			if st.refreshDeferred {
				record("refresh", "")
			}
			wantState, wantActions := tc.Final, tc.Actions
			if !tc.HaveFilter {
				// Keep the existing fallback for an installation missing filter.wnd.
				wantState, wantActions = tc.Initial, tc.Actions[:1]
			}
			if response != tc.Response || st.refreshDeferred != tc.Deferred || !reflect.DeepEqual(observe(), wantState) {
				t.Errorf("response=%d deferred=%t view=%+v, want %d, %t, %+v", response, st.refreshDeferred, observe(), tc.Response, tc.Deferred, wantState)
			}
			if !reflect.DeepEqual(actions, wantActions) {
				t.Errorf("actions=%+v, want %+v", actions, wantActions)
			}
			wantPing := uint32(50)
			if slices.ContainsFunc(wantActions, func(e action) bool { return e.Kind == "save filter" }) {
				wantPing = 420
			}
			if _, filter := legacy.ServerBrowserFilter_48A020(int32(tc.Mode)); filter.MaxLatency != wantPing {
				t.Errorf("active filter latency=%d, want %d", filter.MaxLatency, wantPing)
			}
			if tc.Name == "show Westwood Filters" {
				actions = nil
				st.applyDiscoveryResult(noxWorldDiscoveryResult{})
				if len(actions) != 0 {
					t.Errorf("discovery changed the visible Filters view: %+v", actions)
				}
			}
		})
	}
}
