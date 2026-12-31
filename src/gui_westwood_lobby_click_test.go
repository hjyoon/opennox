package opennox

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client/gui"
)

func TestWestwoodLobbyChannelClicksMatchOriginal447CC0(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, Join            string
			Joined, Row, Response int
			Blank, Focus, Part    bool
			Modal                 bool
		}
	}
	raw, err := os.ReadFile("testdata/westwood_room_click_original_447cc0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(fixture.Cases) != 6 {
		t.Fatal("missing GAME.EXE channel click cases")
	}

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			cli, expectCommand := startWestwoodLobbyTestRelay(t, ctx)
			g := gui.New(nil)
			defer g.DestroyAll()
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
			list := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 400, 30, 195, 121,
				&gui.WindowData{Window: root, Style: gui.StyleScrollListBox},
				&gui.ScrollListBoxData{Capacity: 16, LineHeight: 10})
			list.SetID(1908)
			entry := gui.NewEntryFieldRaw(g, root, gui.StatusEnabled, 32, 410, 350, 15,
				&gui.WindowData{Window: root, Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 40})
			entry.SetID(westwoodLobbyEntry)
			st := westwoodLobbyScreen{root: root, client: cli, chat: cli.Chat()}
			st.anim = gui.NewAnim(root, image.Point{}, image.Point{}, image.Point{}, image.Point{})
			defer st.anim.Free()
			defer st.cancelRequest()
			st.anim.SetState(gui.AnimInDone)
			root.SetMessageProc(st.handleWestwoodLobbyEvent_447CC0)
			for i := range 8 {
				st.rooms = append(st.rooms, xwis.Room{ID: fmt.Sprintf("#lobby_%d", i), Name: fmt.Sprintf("Room %d", i)})
			}
			st.rebuildWestwoodChannelDirectory_446E60()
			if tc.Blank {
				list.DispatchWindowMessage(&WindowListSetItemText{RowIndex: tc.Row})
			}
			if tc.Joined >= 0 {
				st.channel = st.rooms[tc.Joined].ID
				if err := st.chat.Join(ctx, st.channel); err != nil {
					t.Fatal(err)
				}
				expectCommand("JOIN " + st.channel)
				expectCommand("NAMES " + st.channel)
			}

			got := gui.EventRespInt(root.DispatchWindowMessage(&WindowListSelection{List: list, RowIndex: uintptr(tc.Row)}))
			if got != tc.Response || (g.Focused() == entry) != tc.Focus || (st.request != nil) != tc.Modal {
				t.Fatalf("response %d, entry focused %t, waiting %t; want %d, %t, %t",
					got, g.Focused() == entry, st.request != nil, tc.Response, tc.Focus, tc.Modal)
			}
			if st.request == nil {
				return
			}
			if st.request.wait != "Wolchat.c:UpdatingChannels" {
				t.Fatalf("wait message = %q", st.request.wait)
			}
			target := tc.Join
			if tc.Joined < 0 {
				// OpenNox can join the selected channel when no channel is active.
				target = st.rooms[tc.Row].ID
			}
			if tc.Part {
				expectCommand("PART " + st.channel)
			}
			expectCommand("JOIN " + target)
			expectCommand("NAMES " + target)
			select {
			case result := <-st.request.result:
				if result.err != nil {
					t.Fatal(result.err)
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		})
	}
}

func TestWestwoodLobbyDefaultActivationMatchesOriginal4480A2(t *testing.T) {
	g := gui.New(nil)
	defer g.DestroyAll()
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	control := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 20, nil)
	st := westwoodLobbyScreen{root: root}
	st.anim = gui.NewAnim(root, image.Point{}, image.Point{}, image.Point{}, image.Point{})
	defer st.anim.Free()
	st.anim.SetState(gui.AnimInDone)
	root.SetMessageProc(st.handleWestwoodLobbyEvent_447CC0)
	for _, id := range []uint{1911, 1930} {
		control.SetID(id)
		if got := gui.EventRespInt(root.DispatchWindowMessage(&WindowControlActivated{Control: control})); got != 1 {
			t.Errorf("control %d activation response = %d, want 1", id, got)
		}
	}
}

func startWestwoodLobbyTestRelay(t *testing.T, ctx context.Context, users ...string) (*xwis.Client, func(string)) {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	commands := make(chan string, 8)
	names := strings.Join(append([]string{"TestNox"}, users...), " ")
	go serveWestwoodLobbyTestRelay(listener, ctx, commands, names)
	cli, err := xwis.NewAccountClientWithAddress(ctx, listener.Addr().String(), "TestNox", "akMcGcIk")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })
	return cli, func(want string) {
		t.Helper()
		select {
		case got := <-commands:
			if got != want {
				t.Fatalf("relay received %q, want %q", got, want)
			}
		case <-ctx.Done():
			t.Fatalf("relay did not receive %q: %v", want, ctx.Err())
		}
	}
}

func serveWestwoodLobbyTestRelay(listener net.Listener, ctx context.Context, commands chan<- string, names string) {
	peer, err := listener.Accept()
	if err != nil {
		return
	}
	defer peer.Close()
	deadline, _ := ctx.Deadline()
	if peer.SetDeadline(deadline) != nil {
		return
	}
	scan := bufio.NewScanner(peer)
	for range 5 {
		if !scan.Scan() {
			return
		}
	}
	if _, err := io.WriteString(peer, ":wol 422 TestNox :MOTD missing\r\n"); err != nil {
		return
	}
	for scan.Scan() {
		line := scan.Text()
		verb, target, _ := strings.Cut(line, " ")
		switch verb {
		case "LIST":
			_, err = io.WriteString(peer, ":wol 327 TestNox #Lob_37_0 3 0 388\r\n"+
				":wol 327 TestNox #Lob_37_1 2 0 388\r\n:wol 327 TestNox #Lob_37_2 0 0 388\r\n"+
				":wol 323 TestNox :End of list\r\n")
		case "PART", "JOIN":
			_, err = fmt.Fprintf(peer, ":TestNox!u@h %s :%s\r\n", verb, target)
		case "NAMES":
			_, err = fmt.Fprintf(peer, ":wol 353 TestNox = %s :%s\r\n:wol 366 TestNox %s :End\r\n", target, names, target)
		case "QUIT":
			return
		}
		if err != nil {
			return
		}
		select {
		case commands <- line:
		case <-ctx.Done():
			return
		}
	}
}
