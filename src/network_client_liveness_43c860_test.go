package opennox

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/platform"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type clientLinkTestClock struct {
	platform.Platform
	tick time.Duration
}

type disconnectLivenessTestClient struct {
	legacy.Client
	front     *client.Client
	fadeStops int
}

func (c *disconnectLivenessTestClient) Cli() *client.Client { return c.front }
func (c *disconnectLivenessTestClient) Nox_video_stopAllFades44E040() {
	c.fadeStops++
}

func TestDisconnectLivenessOriginal43CDD8(t *testing.T) {
	var original struct {
		ExecutableSHA256 string
		States           []struct {
			Name, Action                            string
			Tick                                    uint64
			IndicatorFlags, DialogFlags, ChildFlags gui.StatusFlags
			Focused, Modal, Responsive              bool
			FocusEvents                             [][3]bool
			FadeStops                               int
		}
	}
	data, err := os.ReadFile("testdata/client_disconnect_original_43cdd8.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(original.States) != 14 {
		t.Fatal("unexpected GAME.EXE reference")
	}

	windows := gui.NewHigh(nil)
	c := &disconnectLivenessTestClient{front: &client.Client{GUI: windows}}
	receiver := &Client{}
	oldClient, oldWindow, oldImage := legacy.GetClient, legacy.Nox_new_window_from_file, legacy.Nox_xxx_gLoadImg
	oldClock, oldPlayer := platform.Get(), legacy.LocalClientPlayer_853BB0()
	oldActive := noxClient
	t.Cleanup(func() {
		legacy.DestroyDisconnectWindows_4AB470()
		windows.DestroyAll()
		legacy.GetClient, legacy.Nox_new_window_from_file, legacy.Nox_xxx_gLoadImg = oldClient, oldWindow, oldImage
		legacy.SetLocalClientPlayer_853BB0(oldPlayer)
		platform.Set(oldClock)
		noxClient = oldActive
	})
	noxClient = receiver
	legacy.GetClient = func() legacy.Client { return c }
	legacy.SetLocalClientPlayer_853BB0(nil)
	legacy.Nox_xxx_gLoadImg = func(string) *noxrender.Image { return nil }
	var indicator, dialog, wait, exit *gui.Window
	var focusEvents [][3]bool
	legacy.Nox_new_window_from_file = func(name string, proc gui.WindowFunc) *gui.Window {
		if name != "discon.wnd" {
			t.Fatalf("opened %q, want discon.wnd", name)
		}
		indicator = windows.Last()
		dialog = windows.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusAbove|gui.StatusBorder, 0, 0, 150, 140,
			func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				if event, ok := ev.(gui.WindowFocus); ok {
					focusEvents = append(focusEvents, [3]bool{event.Focused(), win.GetFlags().IsEnabled(), windows.StackHead() == win})
				}
				return proc(win, ev)
			})
		flags := gui.StatusEnabled | gui.StatusImage
		wait = gui.NewButtonRaw(windows, dialog, flags, 15, 110, 55, 20, &gui.WindowData{Window: dialog})
		wait.SetID(576)
		exit = gui.NewButtonRaw(windows, dialog, flags, 80, 110, 55, 20, &gui.WindowData{Window: dialog})
		exit.SetID(577)
		return dialog
	}
	legacy.CreateDisconnectWindows_4AB260()
	legacy.ShowDisconnectIndicator_4AB4A0(0)
	legacy.ShowDisconnectDialog_4AB4D0(0)

	for _, tc := range original.States {
		t.Run(tc.Name, func(t *testing.T) {
			focusEvents = focusEvents[:0]
			platform.Set(clientLinkTestClock{Platform: oldClock, tick: time.Duration(tc.Tick) * time.Millisecond})
			switch tc.Action {
			case "poll":
				receiver.pollClientDisconnectState_43CDD8()
			case "ping":
				report := []byte{byte(netmsg.MSG_PING), 77, 0, 0, 0}
				if got := receiver.receiveServerStreamDatagram_43C860(nil, report); got != 1 {
					t.Fatalf("valid ping report returned %d", got)
				}
			case "wait":
				pos := wait.GlobalPos().Add(image.Pt(1, 1))
				wait.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_DOWN, Pos: pos})
				wait.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_UP, Pos: pos})
			default:
				t.Fatalf("unknown disconnect action %q", tc.Action)
			}
			if indicator.GetFlags() != tc.IndicatorFlags || dialog.GetFlags() != tc.DialogFlags ||
				wait.GetFlags() != tc.ChildFlags || exit.GetFlags() != tc.ChildFlags {
				t.Fatalf("indicator %v, dialog %v, buttons %v/%v, want %v, %v, %v",
					indicator.GetFlags(), dialog.GetFlags(), wait.GetFlags(), exit.GetFlags(), tc.IndicatorFlags, tc.DialogFlags, tc.ChildFlags)
			}
			focused, modal := windows.Focused() == dialog, windows.StackHead() == dialog
			if focused != tc.Focused || modal != tc.Modal || c.fadeStops != tc.FadeStops ||
				!slices.Equal(focusEvents, tc.FocusEvents) || (clientConnectionResponsive_43C6E0() != 0) != tc.Responsive {
				t.Fatalf("focused=%t modal=%t fade stops=%d focus events=%v responsive=%d, GAME.EXE %+v",
					focused, modal, c.fadeStops, focusEvents, clientConnectionResponsive_43C6E0(), tc)
			}
		})
	}

	t.Run("traffic from another connection leaves the warning and dialog active", func(t *testing.T) {
		const start = 4_300_000_000
		unrelated := &Client{}
		report := []byte{byte(netmsg.MSG_PING), 77, 0, 0, 0}
		advance := func(offset int) {
			platform.Set(clientLinkTestClock{Platform: oldClock, tick: (start + time.Duration(offset)) * time.Millisecond})
		}
		receive := func(target *Client) {
			t.Helper()
			if got := target.receiveServerStreamDatagram_43C860(nil, report); got != 1 {
				t.Fatalf("valid ping report returned %d", got)
			}
		}

		advance(0)
		receive(receiver)
		advance(1999)
		receive(unrelated)
		advance(2001)
		receiver.pollClientDisconnectState_43CDD8()
		if indicator.GetFlags().IsHidden() {
			t.Error("traffic on another connection postponed the warning")
		}
		advance(4000)
		receiver.pollClientDisconnectState_43CDD8()
		if indicator.GetFlags().IsHidden() {
			t.Fatal("the active connection never opened its warning")
		}
		advance(4001)
		receive(unrelated)
		if indicator.GetFlags().IsHidden() {
			t.Error("traffic on another connection cleared the warning")
		}
		advance(6002)
		receiver.pollClientDisconnectState_43CDD8()
		advance(26003)
		receiver.pollClientDisconnectState_43CDD8()
		if dialog.GetFlags().IsHidden() || windows.StackHead() != dialog {
			t.Fatal("the active connection did not open its timeout dialog")
		}
		advance(26004)
		receive(unrelated)
		if dialog.GetFlags().IsHidden() || windows.StackHead() != dialog {
			t.Error("traffic on another connection dismissed the timeout dialog")
		}
		advance(26005)
		receive(receiver)
		if !indicator.GetFlags().IsHidden() || !dialog.GetFlags().IsHidden() || windows.StackHead() == dialog {
			t.Error("traffic on the active connection did not clear the warning and dialog")
		}
	})
}

func (clock clientLinkTestClock) Ticks() time.Duration { return clock.tick }

func TestClientNetworkDiagnosticsFollowTheirConnection(t *testing.T) {
	oldClock := platform.Get()
	oldHost := noxflags.GetGame() & noxflags.GameHost
	oldPlayer := getCurPlayer()
	t.Cleanup(func() {
		platform.Set(oldClock)
		noxflags.SetGame(oldHost)
		setCurPlayer(oldPlayer)
	})
	platform.Set(clientLinkTestClock{Platform: oldClock, tick: 100 * time.Millisecond})
	noxflags.UnsetGame(noxflags.GameHost)
	setCurPlayer(nil)

	first := &Client{srv: &Server{Server: new(server.Server)}}
	second := &Client{srv: &Server{Server: new(server.Server)}}
	first.srv.SetFrame(100)
	second.srv.SetFrame(200)
	var timestamps clientDatagramTimestamps48EA70
	if got := first.receiveShortServerTimestamp_48EB1E([]byte{byte(netmsg.MSG_TIMESTAMP), 105, 0}, &timestamps); got != 3 {
		t.Fatalf("accepted timestamp consumed %d bytes, want 3", got)
	}
	if got := second.receiveShortServerTimestamp_48EB1E([]byte{byte(netmsg.MSG_TIMESTAMP), 199, 0}, &timestamps); got != 0 {
		t.Fatalf("rejected timestamp consumed %d bytes, want 0", got)
	}

	ping := func(receiver *Client, millis uint32) {
		t.Helper()
		packet := [serverPingReportSize]byte{byte(netmsg.MSG_PING)}
		binary.LittleEndian.PutUint32(packet[1:], millis)
		if got := receiver.receiveServerStreamDatagram_43C860(nil, packet[:]); got != 1 {
			t.Fatalf("valid ping report returned %d, want 1", got)
		}
	}
	ping(first, 77)
	ping(second, 200)
	if got := second.receiveServerStreamDatagram_43C860(nil, []byte{0, 0, 0}); got != 1 {
		t.Fatalf("ordinary datagram returned %d, want 1", got)
	}

	for i, check := range []struct {
		receiver *Client
		want     clientNetworkDiagnostics
	}{
		{first, clientNetworkDiagnostics{
			serverFrameGapCount_853BA8: 5, lastServerDatagramBytes_69B7F4: 5, clientRoundTripTime_85298C: 77 * time.Millisecond,
		}},
		{second, clientNetworkDiagnostics{
			serverFrameGapCount_853BA8: -1, rejectedServerTimestamps_85B474: 1,
			lastServerDatagramBytes_69B7F4: 3, clientRoundTripTime_85298C: 200 * time.Millisecond,
		}},
	} {
		if got := check.receiver.networkDiagnostics; got != check.want {
			t.Errorf("client %d diagnostics = %+v, want %+v", i+1, got, check.want)
		}
		if got := check.receiver.networkPacketSize(); got != check.want.lastServerDatagramBytes_69B7F4 {
			t.Errorf("client %d displayed packet size = %d, want %d", i+1, got, check.want.lastServerDatagramBytes_69B7F4)
		}
	}
}

func TestReceiveServerStreamPing43C860(t *testing.T) {
	previousClock := platform.Get()
	platform.Set(clientLinkTestClock{Platform: previousClock, tick: 2345 * time.Millisecond})
	t.Cleanup(func() { platform.Set(previousClock) })

	receiver := &Client{networkDiagnostics: clientNetworkDiagnostics{
		lastServerDatagramBytes_69B7F4: 14, clientRoundTripTime_85298C: 18 * time.Millisecond,
	}}
	receiver.connectionLiveness.lastServerDatagramTick_69B7F8 = 1234

	pingReport := []byte{byte(netmsg.MSG_PING), 77, 0, 0, 0}
	for length := 0; length < len(pingReport); length++ {
		if got := receiver.receiveServerStreamDatagram_43C860(nil, pingReport[:length]); got != 0 {
			t.Fatalf("truncated ping length %d returned %d, want 0", length, got)
		}
		if receiver.connectionLiveness.lastServerDatagramTick_69B7F8 != 1234 || receiver.networkDiagnostics.lastServerDatagramBytes_69B7F4 != 14 ||
			receiver.networkDiagnostics.clientRoundTripTime_85298C != 18*time.Millisecond {
			t.Fatalf("truncated ping length %d changed liveness, datagram size or ping", length)
		}
	}

	if got := receiver.receiveServerStreamDatagram_43C860(nil, pingReport); got != 1 {
		t.Fatalf("complete ping report returned %d, want 1", got)
	}
	lastArrival := receiver.connectionLiveness.lastServerDatagramTick_69B7F8
	if lastArrival != platformTicks() || receiver.networkDiagnostics.lastServerDatagramBytes_69B7F4 != len(pingReport) ||
		receiver.networkDiagnostics.clientRoundTripTime_85298C != 77*time.Millisecond {
		t.Fatalf("complete ping report: last arrival %d, datagram size %d, ping %v",
			lastArrival, receiver.networkDiagnostics.lastServerDatagramBytes_69B7F4, receiver.networkDiagnostics.clientRoundTripTime_85298C)
	}
}
