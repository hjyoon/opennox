package opennox

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"image"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

// Constants and ordering below come from identity-checked GAME.EXE
// 4AA270..4AA64C, 43AF50..43AF76 and stock window/ArnaMain.wnd.
// These tests execute real native-width windows/animations/C callbacks;
// only external GUI, audio and network services are observed by fixtures.
type connectionFixture4AA270 struct {
	g        *gui.GUI
	root     *gui.Window
	services connectionServices4AA270
	request  uint32
	solo     bool
	events   []string
	sounds   []sound.ID
	routes   []string
	back     int
	next     int
}

func newConnectionFixture4AA270(t *testing.T) *connectionFixture4AA270 {
	t.Helper()
	oldOwner, oldBG := winConnection4AA270, gui.MainBg
	oldAnim, oldSpeed := gui.AnimGlobalState(), gui.AnimSpeed
	oldFlags := noxflags.GetGame()
	oldMode, oldWOL := legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	oldNext := legacy.ShowServerBrowser_4379F0
	if oldOwner != nil || gui.FindAnimForStateID(connectionState4AA270) != nil {
		t.Fatal("connection fixture must not replace a live owner")
	}
	noxflags.UnsetGame(oldFlags)
	gui.AnimSpeed = 1
	f := &connectionFixture4AA270{g: gui.NewHigh(nil)}
	f.root = f.g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusNoFocus, 0, 0, 640, 480, nil)
	f.root.SetID(400)
	top := f.g.NewWindowRaw(f.root, gui.StatusEnabled|gui.StatusNoFocus, 0, 0, 640, 240, nil)
	top.SetID(410)
	f.g.NewWindowRaw(top, gui.StatusEnabled|gui.StatusNoFocus, 237, 182, 166, 35, nil).SetID(411)
	bottom := f.g.NewWindowRaw(f.root, gui.StatusEnabled, 0, 240, 640, 240, nil)
	bottom.SetID(420)
	f.g.NewWindowRaw(bottom, gui.StatusEnabled|gui.StatusNoFocus, 237, 16, 166, 35, nil).SetID(421)
	gui.MainBg = f.g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if _, ok := ev.(gui.WindowFocus); ok {
			return gui.RawEventResp(1)
		}
		return nil
	})
	f.services = connectionServices4AA270{
		closeDialog:   func() { f.events = append(f.events, "close-dialog") },
		pushState:     func(id gui.StateID) { f.events = append(f.events, fmt.Sprintf("state:%d", id)) },
		enableOptions: func(v int) { f.events = append(f.events, fmt.Sprintf("options:%d", v)) },
		setMode: func(v int) {
			f.events = append(f.events, fmt.Sprintf("mode:%d", v))
			legacy.SetConnectionMode_43AF50(v)
		},
		newWindow:    func() *gui.Window { f.events = append(f.events, "window"); return f.root },
		setBackLabel: func() { f.events = append(f.events, "back-label") },
		back:         func() { f.back++ },
		sharedProc: func(_ *gui.Window, _ gui.WindowEvent) gui.WindowEventResp {
			return gui.RawEventResp(123)
		},
		flags: noxflags.GetGame,
		solo:  func() bool { return f.solo },
		request: func() uint32 {
			return f.request
		},
		playSound: func(id sound.ID, volume int) {
			f.sounds = append(f.sounds, id)
			if volume != 100 {
				t.Errorf("volume=%d, want 100", volume)
			}
		},
		selectLAN: func() { f.routes = append(f.routes, "LAN") },
		showOnline: func() {
			f.routes = append(f.routes, "WOL")
			f.next++
			if winConnection4AA270 != nil || gui.FindAnimForStateID(connectionState4AA270) != nil || !f.root.Flags.Has(gui.StatusDestroyed) {
				t.Error("Westwood Online opened before the selector was released")
			}
		},
	}
	legacy.ShowServerBrowser_4379F0 = func() int {
		f.next++
		if winConnection4AA270 != nil || gui.FindAnimForStateID(connectionState4AA270) != nil || !f.root.Flags.Has(gui.StatusDestroyed) {
			t.Error("next C callback ran before both animations and root were released")
		}
		return 1
	}
	t.Cleanup(func() {
		if winConnection4AA270 != nil {
			winConnection4AA270.free()
			winConnection4AA270 = nil
		}
		f.g.DestroyAll()
		legacy.ShowServerBrowser_4379F0 = oldNext
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldWOL)
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.SetGame(oldFlags)
		gui.SetAnimGlobalState(oldAnim)
		gui.AnimSpeed = oldSpeed
		gui.MainBg, winConnection4AA270 = oldBG, oldOwner
	})
	return f
}

func TestConnectionSelector4AA270MainMenuRoute(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "gui_main_menu.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var body *ast.BlockStmt
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "handleMainMenuEvent_4A1DC0" {
			body = fn.Body
		}
	}
	if body == nil {
		t.Fatal("main-menu callback absent")
	}
	for _, tc := range []struct{ name, id, want string }{
		{"Solo Quest retains original connection stage", "131", "GetNoxGameShowConnection4AA270"},
		{"multiplayer opens the connection selector", "112", "GetNoxGameShowConnection4AA270"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ""
			ast.Inspect(body, func(n ast.Node) bool {
				clause, ok := n.(*ast.CaseClause)
				if !ok || len(clause.List) != 1 {
					return true
				}
				id, ok := clause.List[0].(*ast.BasicLit)
				if !ok || id.Value != tc.id {
					return true
				}
				ast.Inspect(clause, func(n ast.Node) bool {
					a, ok := n.(*ast.AssignStmt)
					if !ok || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
						return true
					}
					lhs, ok := a.Lhs[0].(*ast.SelectorExpr)
					if !ok || lhs.Sel.Name != "AfterSlideOutCallback" {
						return true
					}
					call, ok := a.Rhs[0].(*ast.CallExpr)
					if !ok {
						return true
					}
					if target, ok := call.Fun.(*ast.SelectorExpr); ok {
						got = target.Sel.Name
					}
					return true
				})
				return false
			})
			if got != tc.want {
				t.Errorf("next callback=%s, want %s", got, tc.want)
			}
		})
	}
}

func TestConnectionSelector4AA270Construction(t *testing.T) {
	f := newConnectionFixture4AA270(t)
	if showConnection4AA270(f.services) != 1 {
		t.Fatal("entry failed")
	}
	// Both original animation constructor calls submit ShellSlideIn.
	slideIn := []sound.ID{sound.SoundShellSlideIn, sound.SoundShellSlideIn}
	if !reflect.DeepEqual(f.sounds, slideIn) {
		t.Fatalf("opening sounds=%v, want %v", f.sounds, slideIn)
	}
	if want := []string{"close-dialog", "state:400", "options:1", "mode:2", "window", "back-label"}; !reflect.DeepEqual(f.events, want) {
		t.Fatalf("service order=%v, want %v", f.events, want)
	}
	st := winConnection4AA270
	if st == nil || st.root != f.root || st.top.StateID != gui.StateID(400) || st.bottom.StateID != 0 {
		t.Fatal("original native owner/state IDs not retained")
	}
	if st.top.Window().Offs() != image.Pt(0, -240) || st.bottom.Window().Offs() != image.Pt(0, 480) || st.top.State() != gui.AnimIn || st.bottom.State() != gui.AnimIn {
		t.Fatal("original off-screen positions and slide-in states not retained")
	}
	if st.top.SlideOutStartCallback != legacy.GetConnectionOutStart4AA450() || st.top.SlideOutDoneCallback != legacy.GetConnectionOutDone4AA490() || st.top.AfterSlideOutCallback != nil {
		t.Fatal("animation C callback wiring differs")
	}
	if gui.EventRespInt(f.root.DispatchInputEvent(gui.WindowFocusGained)) != 123 {
		t.Error("shared key handler not installed")
	}
	if !f.root.GetFlags().Has(gui.StatusActive) {
		t.Error("connection window was not shown modal")
	}
	for _, p := range []unsafe.Pointer{unsafe.Pointer(f.root), unsafe.Pointer(st.top), unsafe.Pointer(st.bottom)} {
		if unsafe.Sizeof(p) > 4 && uintptr(p) <= uintptr(^uint32(0)) {
			t.Fatalf("fixture pointer %p does not exercise >4GiB native ownership", p)
		}
	}
	for i := 1; i <= 12; i++ {
		gui.AnimTick()
		if got, want := st.top.Window().Offs(), image.Pt(0, -240+20*i); got != want {
			t.Fatalf("top tick %d=%v, want %v", i, got, want)
		}
		if got, want := st.bottom.Window().Offs(), image.Pt(0, 480-20*i); got != want {
			t.Fatalf("bottom tick %d=%v, want %v", i, got, want)
		}
	}
	if st.top.State() != gui.AnimInDone || st.bottom.State() != gui.AnimInDone || !reflect.DeepEqual(f.sounds, slideIn) || f.next != 0 {
		t.Fatal("slide-in changed sound/callback/state behavior")
	}
}

func TestConnectionSelector4AA270Modes(t *testing.T) {
	for _, mode := range []int{0, 1, 2} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			newConnectionFixture4AA270(t)
			legacy.SetConnectionMode_43AF50(mode)
			if legacy.ConnectionMode_43AF70() != uint32(mode) || legacy.InternetGameFlag_85B7B0() != bool2int(mode == 1) {
				t.Fatal("primary mode and WOL predicate were conflated")
			}
		})
	}
}

func TestConnectionSelector4AA270AutomaticBranches(t *testing.T) {
	for _, tc := range []struct {
		name    string
		request uint32
		flags   noxflags.GameFlag
		solo    bool
		want    string
	}{
		{"ordinary waits for selection", 0, 0, false, "wait"},
		{"Solo request1 selects LAN during slide-in", 1, noxflags.GameWOLOfficialSession, true, "LAN"},
		{"request2 selects shared Back", 2, noxflags.GameWOLOfficialSession, true, "Back"},
		{"direct WOL launch wins over request1", 1, noxflags.GameWOLOfficialSession | noxflags.GameWOLDirectLaunch, true, "WOL"},
		{"direct WOL launch wins over request2", 2, noxflags.GameWOLOfficialSession | noxflags.GameWOLDirectLaunch, true, "WOL"},
		{"unknown request is not auto LAN", 3, noxflags.GameWOLOfficialSession, true, "wait"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newConnectionFixture4AA270(t)
			f.request, f.solo = tc.request, tc.solo
			noxflags.SetGame(tc.flags)
			if showConnection4AA270(f.services) != 1 {
				t.Fatal("entry failed")
			}
			st := winConnection4AA270
			wantSounds := []sound.ID{sound.SoundShellSlideIn, sound.SoundShellSlideIn}
			switch tc.want {
			case "LAN", "WOL":
				wantSounds = append(wantSounds, sound.SoundShellSlideOut, sound.SoundShellClick)
				if st.top.State() != gui.AnimOut || st.bottom.State() != gui.AnimOut {
					t.Fatal("automatic route did not start the transition during slide-in")
				}
				mode := uint32(2)
				if tc.want == "WOL" {
					if !st.openOnline || st.top.AfterSlideOutCallback != nil || len(f.routes) != 0 {
						t.Fatal("WOL should queue the login screen without starting server discovery")
					}
				} else {
					mode = 0
					if st.openOnline || st.top.AfterSlideOutCallback != legacy.ShowServerBrowserCallback_4379F0() || !reflect.DeepEqual(f.routes, []string{"LAN"}) {
						t.Fatal("LAN should queue the native browser")
					}
				}
				if legacy.ConnectionMode_43AF70() != mode || legacy.InternetGameFlag_85B7B0() != 0 || noxflags.HasGame(noxflags.GameWOLOfficialSession) {
					t.Fatal("browser transport mode or flag cleanup differs")
				}
				if f.next != 0 {
					t.Fatal("network entry ran before animation completion")
				}
				gui.AnimTick()
				if f.next != 1 || winConnection4AA270 != nil {
					t.Fatal("animation completion did not invoke the selected screen once")
				}
				if !reflect.DeepEqual(f.routes, []string{tc.want}) {
					t.Fatalf("completed routes=%v, want %s", f.routes, tc.want)
				}
				gui.AnimTick()
				if f.next != 1 {
					t.Fatal("network entry repeated after released animation")
				}
			case "Back":
				if f.back != 1 || len(f.routes) != 0 || st.top.AfterSlideOutCallback != nil {
					t.Fatal("request2 did not dispatch only shared Back")
				}
			case "wait":
				if f.back != 0 || len(f.routes) != 0 || st.top.AfterSlideOutCallback != nil || st.top.State() != gui.AnimIn {
					t.Fatal("ordinary selection was not left pending")
				}
			}
			if !reflect.DeepEqual(f.sounds, wantSounds) {
				t.Fatalf("sounds=%v, want %v", f.sounds, wantSounds)
			}
		})
	}
}

func TestConnectionSelector4AA270ClickGuard(t *testing.T) {
	for _, tc := range []struct {
		name    string
		state   gui.AnimState
		solo    bool
		allowed bool
	}{
		{"ordinary slide-in blocked", gui.AnimIn, false, false},
		{"ordinary slide-out blocked", gui.AnimOut, false, false},
		{"ordinary completed selection allowed", gui.AnimInDone, false, true},
		{"Solo slide-in allowed", gui.AnimIn, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newConnectionFixture4AA270(t)
			f.solo = tc.solo
			noxflags.SetGame(noxflags.GameWOLOfficialSession)
			if showConnection4AA270(f.services) != 1 {
				t.Fatal("entry failed")
			}
			st := winConnection4AA270
			st.top.SetState(tc.state)
			if gui.EventRespInt(f.root.DispatchWindowMessage(&WindowControlActivated{Control: f.root.ChildByID(421)})) != 1 {
				t.Fatal("click result differs")
			}
			if tc.allowed {
				if st.top.AfterSlideOutCallback == nil || noxflags.HasGame(noxflags.GameWOLOfficialSession) {
					t.Fatal("eligible LAN click was not handled")
				}
			} else if st.top.State() != tc.state || st.top.AfterSlideOutCallback != nil || !noxflags.HasGame(noxflags.GameWOLOfficialSession) {
				t.Fatal("blocked click changed mode/animation")
			}
			if f.sounds[len(f.sounds)-1] != sound.SoundShellClick {
				t.Fatal("click feedback missing")
			}
		})
	}
}

func TestConnectionSelector4AA270WestwoodOnlineClick(t *testing.T) {
	f := newConnectionFixture4AA270(t)
	if showConnection4AA270(f.services) != 1 {
		t.Fatal("entry failed")
	}
	wol := &WindowControlActivated{Control: f.root.ChildByID(411)}
	f.root.DispatchWindowMessage(wol)
	if winConnection4AA270.openOnline {
		t.Fatal("Westwood Online click was accepted during slide-in")
	}
	for range 12 {
		gui.AnimTick()
	}
	f.root.DispatchWindowMessage(wol)
	f.root.DispatchWindowMessage(&WindowControlActivated{Control: f.root.ChildByID(421)})
	if !winConnection4AA270.openOnline || f.next != 0 || len(f.routes) != 0 {
		t.Fatal("Westwood Online should wait for the selector to finish sliding out")
	}
	for range 6 {
		gui.AnimTick()
	}
	if winConnection4AA270 != nil || f.next != 1 || !reflect.DeepEqual(f.routes, []string{"WOL"}) {
		t.Fatalf("Westwood Online click opened the wrong route: %v", f.routes)
	}
}

func TestConnectionSelector4AA270NativeStartAndBackCallbacks(t *testing.T) {
	f := newConnectionFixture4AA270(t)
	if showConnection4AA270(f.services) != 1 {
		t.Fatal("entry failed")
	}
	st := winConnection4AA270
	for range 12 {
		gui.AnimTick()
	}
	st.top.AfterSlideOutCallback = legacy.ShowServerBrowserCallback_4379F0()
	if st.top.StartSlideOut() != 1 {
		t.Fatal("native out-start C callback failed")
	}
	for i := 1; i <= 5; i++ {
		gui.AnimTick()
		if st.top.Window().Offs() != image.Pt(0, -40*i) || st.bottom.Window().Offs() != image.Pt(0, 240+40*i) || f.next != 0 {
			t.Fatalf("out tick %d differs from original", i)
		}
	}
	gui.AnimTick()
	if f.next != 1 || winConnection4AA270 != nil || gui.FindAnimForStateID(connectionState4AA270) != nil {
		t.Fatal("native done-out retained owner/animations")
	}
	if gui.CallAnimationProc(legacy.GetConnectionOutStart4AA450()) != 0 || gui.CallAnimationProc(legacy.GetConnectionOutDone4AA490()) != 0 {
		t.Fatal("stale completion callback was not rejected")
	}
}

func TestConnectionSelector4AA270WindowFaults(t *testing.T) {
	for _, missing := range []uint{400, 410, 411, 420, 421} {
		t.Run(fmt.Sprint(missing), func(t *testing.T) {
			f := newConnectionFixture4AA270(t)
			if missing == 400 {
				f.services.newWindow = func() *gui.Window { return nil }
			} else {
				f.root.ChildByID(missing).SetID(9999)
			}
			if showConnection4AA270(f.services) != 0 || winConnection4AA270 != nil || gui.FindAnimForStateID(connectionState4AA270) != nil || f.next != 0 {
				t.Fatal("bad stock window leaked into animation/network callbacks")
			}
			if missing != 400 && !f.root.Flags.Has(gui.StatusDestroyed) {
				t.Error("partial root was not released")
			}
		})
	}
}

func TestConnectionSelector4AA270HoverAndUnknownEvents(t *testing.T) {
	f := newConnectionFixture4AA270(t)
	if showConnection4AA270(f.services) != 1 {
		t.Fatal("entry failed")
	}
	f.sounds = nil
	if gui.EventRespInt(f.root.DispatchWindowMessage(&WindowControlMouseEnter{Control: f.root.ChildByID(421)})) != 1 || !reflect.DeepEqual(f.sounds, []sound.ID{sound.SoundShellSelect}) {
		t.Fatal("hover feedback differs")
	}
	if f.root.DispatchWindowMessage(gui.WindowFocusGained) != nil || f.next != 0 || len(f.routes) != 0 {
		t.Fatal("unknown event was handled as a click")
	}
}
