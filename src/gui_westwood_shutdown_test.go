package opennox

import (
	"log/slog"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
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
