package opennox

import (
	"encoding/json"
	"image"
	"log/slog"
	"os"
	"os/exec"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
)

func TestWestwoodDirectShutdownRestoresMenuHistory(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   []gui.StateID
		want []gui.StateID
	}{
		{name: "empty stack"},
		{
			name: "nearest login",
			in:   []gui.StateID{client.StateMainMenu, westwoodOnlineState, westwoodLobbyState, westwoodOnlineState, client.StateServerList},
			want: []gui.StateID{client.StateMainMenu, westwoodOnlineState, westwoodLobbyState, westwoodOnlineState},
		},
		{
			name: "missing login",
			in:   []gui.StateID{client.StateMainMenu, connectionState4AA270, client.StateServerList},
			want: []gui.StateID{client.StateMainMenu, westwoodOnlineState},
		},
		{
			name: "missing main menu",
			in:   []gui.StateID{client.StateServerList},
			want: []gui.StateID{client.StateMainMenu, westwoodOnlineState},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &Client{Client: &client.Client{Log: slog.Default()}}
			for _, state := range tc.in {
				c.GameAddStateCode(state)
			}
			c.returnToWestwoodLogin_43C260()
			for i := len(tc.want) - 1; i >= 0; i-- {
				if got := c.GameGetStateCode(); got != tc.want[i] {
					t.Fatalf("history entry %d = %v, want %v", i, got, tc.want[i])
				}
				c.GamePopState()
			}
			if got := c.GameGetStateCode(); got != gui.StateNone {
				t.Fatalf("unexpected bottom history entry %v", got)
			}
		})
	}
}

func TestWestwoodDirectShutdownOverridesConnectionSlide(t *testing.T) {
	f := newConnectionFixture4AA270(t)
	c := &Client{Client: &client.Client{Log: slog.Default(), GUI: f.g}}
	c.GameAddStateCode(client.StateMainMenu)
	c.GameAddStateCode(westwoodOnlineState)
	f.services.pushState = c.GameAddStateCode
	noxflags.SetGame(noxflags.GameWOLDirectLaunch)
	if showConnection4AA270(f.services) == 0 || !winConnection4AA270.openOnline {
		t.Fatal("selector did not start its automatic Online transition")
	}
	st := winConnection4AA270
	c.returnToWestwoodLogin_43C260()
	if c.GameGetStateCode() != westwoodOnlineState || st.top.AfterSlideOutCallback != showWestwoodLoginCallback_44A560 {
		t.Fatal("shutdown did not install the login continuation and trim the history")
	}
	if f.next != 0 || st.top.State() != gui.AnimOut || st.bottom.State() != gui.AnimOut {
		t.Fatal("shutdown did not leave both panels sliding out")
	}
	// The fixture observes this callback without opening the asset-backed login.
	st.top.AfterSlideOutCallback = legacy.ShowServerBrowserCallback_4379F0()
	gui.AnimTick()
	if f.next != 1 || len(f.routes) != 0 || winConnection4AA270 != nil {
		t.Fatal("the implicit selector route overrode the explicit continuation")
	}
}

func TestWestwoodBrowserPhasesMatchOriginal(t *testing.T) {
	if isDedicatedServer {
		t.Skip("requires the client window loader")
	}
	const child = "OPENNOX_TEST_WESTWOOD_BROWSER_PHASES"
	if os.Getenv(child) == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestWestwoodBrowserPhasesMatchOriginal$")
		cmd.Env = append(os.Environ(), child+"=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("Westwood phase comparison failed: %v\n%s", err, output)
		}
		return
	}
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name           string
			Initial, State int
		}
	}
	data, err := os.ReadFile("testdata/westwood_browser_phases_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) != 5 {
		t.Fatal("missing original Westwood browser phase cases")
	}
	t.Chdir(t.TempDir())
	t.Run("release chat before continuation", testWestwoodChatExit)
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			noxClient = &Client{Client: &client.Client{GUI: g, Log: slog.Default()}}
			legacy.SetConnectionMode_43AF50(0)
			legacy.SetWOLStateWord_655408(tc.Initial)
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
			anim := gui.NewAnim(root, image.Point{}, image.Pt(0, -480), image.Pt(0, 20), image.Pt(0, -40))
			anim.SetState(gui.AnimInDone)
			t.Cleanup(anim.Free)
			switch tc.Name {
			case "login after Disconnect":
				// The original changes phase before attempting to load the login window.
				if showWestwoodOnline() {
					t.Fatal("unexpected Westwood login resource in the test directory")
				}
			case "successful sign-in":
				if openWestwoodLobby(westwoodProfile{}, westwoodProfiles{}, "", westwoodLoginResult{}) {
					t.Fatal("unexpected lobby resource in the test directory")
				}
			case "Games from Westwood chat":
				screen := &westwoodLobbyScreen{root: root, anim: anim}
				games := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 40, 20, nil)
				games.SetID(westwoodLobbyGames)
				screen.handleWestwoodLobbyEvent_447CC0(root, &WindowControlActivated{Control: games})
				if anim.State() != gui.AnimOut {
					t.Error("Games did not start the lobby slide out")
				}
			case "Back to Westwood chat", "Back from Network":
				noxClient.GameAddStateCode(client.StateServerList)
				st := &noxWorldNativeState{root: root, anim: anim, online: tc.Name == "Back to Westwood chat"}
				st.backFromList_4373A0()
				if anim.State() != gui.AnimOut {
					t.Error("Back did not start the game browser slide out")
				}
			default:
				t.Fatalf("unexpected original case %q", tc.Name)
			}
			if got := legacy.WOLState_41E2F0(); got != tc.State {
				t.Errorf("Westwood phase = %d, want %d", got, tc.State)
			}
		})
	}
}

func testWestwoodChatExit(t *testing.T) {
	render := noxrender.NewRender(slog.Default(), nil)
	render.SetTabWidth(120)
	g := gui.New(render)
	t.Cleanup(g.DestroyAll)
	noxClient = &Client{Client: &client.Client{GUI: g, Log: slog.Default()}}
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	anim := gui.NewAnim(root, image.Point{}, image.Pt(0, -480), image.Pt(0, 20), image.Pt(0, -40))
	root.SetPos(image.Point{})
	anim.SetState(gui.AnimInDone)
	canceled := 0
	st := &westwoodLobbyScreen{
		root: root, anim: anim, previousTabWidth: 24,
		request: &westwoodLobbyRequest{cancel: func() { canceled++ }},
	}
	winWestwoodLobby = st
	continued := 0
	st.slideOut(func() {
		if st.root != nil || st.anim != nil || render.TabWidth() != 24 {
			t.Error("chat window and text state were not released before the next screen")
		}
		continued++
	})
	if continued != 0 || render.TabWidth() != 120 {
		t.Fatal("chat exited before the slide completed")
	}
	for range 20 {
		gui.AnimTick()
	}
	if continued != 1 || canceled != 0 {
		t.Fatal("expected one screen transition with the lobby session intact")
	}
	closeWestwoodLobby()
	closeWestwoodLobby()
	if winWestwoodLobby != nil || st.request != nil || canceled != 1 {
		t.Fatal("closing the lobby did not cancel the request exactly once")
	}
}
