package opennox

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/noxnet/netxfer"
	"github.com/opennox/libs/strman"
	"github.com/opennox/lobby"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	seatheadless "github.com/opennox/opennox/v1/client/seat/headless"
	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const noxWorldJoinChild = "OPENNOX_TEST_JOIN_OWNER_R181"

// Real loopback datagrams enter the production lobby decoder and join state
// dispatcher through the installed frame hook. Each child has its own legacy
// globals, dialog presentation callbacks and retry sender.
func TestNativeNoxWorldJoin(t *testing.T) {
	if mode := os.Getenv(noxWorldJoinChild); mode != "" {
		testNativeNoxWorldJoinChild(t, mode)
		return
	}
	for _, mode := range []string{
		"pending", "accepted", "password", "password-ime", "error", "duplicate-serial", "timeout", "timeout-rollover", "retry", "retry-rollover", "cancel-retry", "inactive", "foreign", "nonblocking",
		"westwood-success", "westwood-cancel", "westwood-full", "westwood-udp-error",
		"display-limited", "display-unlimited", "display-unknown", "display-extended", "port-word",
		"advertised-quest", "advertised-arena", "advertised-picker-failure",
	} {
		t.Run(mode, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestNativeNoxWorldJoin$", "-test.v")
			cmd.Env = append(os.Environ(), noxWorldJoinChild+"="+mode)
			if strings.HasPrefix(mode, "display-") || mode == "port-word" {
				// Exercise the game draw callback without writing the user's config.
				cmd.Env = append(cmd.Env, "NOX_E2E=1")
			}
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("native join %s failed: %v\n%s", mode, err, out)
			}
			if !bytes.Contains(out, []byte("NATIVE NOXWORLD JOIN PASS: "+mode)) {
				t.Fatalf("missing completed join receipt: %s", out)
			}
		})
	}
}

func TestCloseClientConnectionBeforeStreamExists(t *testing.T) {
	mask := legacy.ImportantRecipientMaskPtr_85B404()
	previous := *mask
	t.Cleanup(func() { *mask = previous })
	*mask = 1 << 31
	c := &Client{Client: &client.Client{}}
	c.closeClientConnection_43CC80()
	if *mask != 0 {
		t.Fatalf("important recipient mask after closing failed join = %#x", *mask)
	}
}

func TestCloseClientConnectionRetiresCharacterTransfers(t *testing.T) {
	mask := legacy.ImportantRecipientMaskPtr_85B404()
	previous := *mask
	t.Cleanup(func() { *mask = previous })
	core := server.New(nil, nil, strman.New())
	t.Cleanup(core.Close)
	core.NetXfer.Reset(1)
	conn, err := core.NetStr.NewClient(&netstr.Options{})
	if err != nil {
		t.Fatal(err)
	}
	c := &Client{Client: &client.Client{Server: core, Conn: conn}}
	peer := server.XferConn{Conn: conn.Conn}
	aborts := 0
	if _, ok := core.NetXfer.StartSend(peer, netxfer.Data{Action: server.NetXferSaveServer, Data: []byte("upload")}, nil, func(netxfer.Error) {
		aborts++
	}); !ok {
		t.Fatal("could not start initial upload")
	}
	core.NetXfer.HandleStart(peer, time.Second, &netxfer.MsgStart{Act: server.NetXferSavedata, Size: 6})
	c.closeClientConnection_43CC80()
	if aborts != 1 {
		t.Fatalf("close aborted %d uploads, want one", aborts)
	}

	next, err := core.NetStr.NewClient(&netstr.Options{})
	if err != nil {
		t.Fatal(err)
	}
	peer = server.XferConn{Conn: next.Conn}
	var received string
	core.NetXfer.OnReceive(func(_ server.XferConn, data netxfer.Data) { received = string(data.Data) })
	core.NetXfer.HandleStart(peer, time.Second, &netxfer.MsgStart{Act: server.NetXferSavedata, Size: 3})
	core.NetXfer.HandleData(peer, time.Second, &netxfer.MsgData{Chunk: 1, Data: []byte("new")})
	if received != "new" {
		t.Fatalf("next connection's download = %q, want new", received)
	}
}

func testNativeNoxWorldJoinChild(t *testing.T, mode string) {
	s := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(s.Close)
	noxServer = &Server{Server: s}
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	noxClient = &Client{Client: &client.Client{Log: slog.Default(), Server: s, GUI: g}}
	gui.MainBg = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	g.NewWindowRaw(gui.MainBg, gui.StatusEnabled, 0, 0, 10, 10, nil).SetID(99)
	var events []string
	legacy.HasModalDialog_44A4A0 = func() int { return 1 }
	legacy.SetModalDialogTitle_449E00 = func(string) int { events = append(events, "title"); return 1 }
	legacy.SetModalDialogText_449E30 = func(string) int { events = append(events, "text"); return 1 }
	legacy.SetModalDialogFlags_449EA0 = func(flags gui.DialogFlags) { events = append(events, fmt.Sprintf("buttons:%d", flags)) }
	legacy.SetModalDialogFont_44A360 = func(size int) { events = append(events, fmt.Sprintf("font:%d", size)) }
	var now uint64 = 5000
	legacy.PlatformTicks = func() uint64 { return now }
	startNoxWorldJoin()
	if legacy.LobbyJoinRequestPending_43B6D0() != 1 || legacy.ClientJoinState_43AF80() != 0 {
		t.Fatal("native join did not arm the original packet gate/state")
	}
	if !s.Update2() || len(events) != 0 || noxClient.DrawFunc != nil {
		t.Fatal("player selection entered the unused C discovery window branch")
	}
	peer, err := net.ListenUDP("udp4", net.UDPAddrFromAddrPort(netip.MustParseAddrPort("127.0.0.1:0")))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = peer.Close() })
	conn, err := net.ListenUDP("udp4", net.UDPAddrFromAddrPort(netip.MustParseAddrPort("127.0.0.1:0")))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	lobbyBroadcast = conn
	endpoint := peer.LocalAddr().(*net.UDPAddr).AddrPort()
	srv := discover.Server{Game: lobby.Game{Address: endpoint.Addr().String(), Port: int(endpoint.Port())}}
	if strings.HasPrefix(mode, "advertised-") {
		testNoxWorldAdvertisedJoinMode(t, g, srv, mode == "advertised-quest", mode == "advertised-picker-failure")
		t.Log("NATIVE NOXWORLD JOIN PASS: " + mode)
		return
	}
	var wantMax image.Point
	display, checkDisplay := map[string]byte{
		"display-limited":   0x81,
		"display-unlimited": 0x01,
		"display-unknown":   0xff,
		"display-extended":  0x84,
	}[mode]
	if checkDisplay {
		srv.FilterInfo = &discover.ServerFilterInfo{Resolution: display}
		wantMax = image.Pt(noxMaxWidth, noxMaxHeight)
		switch mode {
		case "display-limited":
			wantMax = image.Pt(800, 600)
		case "display-extended":
			if noxHighRes {
				wantMax = image.Pt(1920, 1080)
			}
		}
	}
	if err := noxWorldSetSelectedServer(srv); err != nil {
		t.Fatal(err)
	}
	if mode == "port-word" {
		// The legacy selection copies a WORD into this DWORD slot.
		*memmap.PtrUint32(0x5D4594, legacy.LobbySelectedPortOffset_69B3A0) = 0xfedc0000 | uint32(endpoint.Port())
	}
	t.Cleanup(noxWorldClearSelectedServer)
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(noxWorldSelected)) <= 0xffffffff {
		t.Fatal("selected server fixture is not above 4GiB")
	}
	receive := func(op netmsg.Op, extra ...byte) {
		t.Helper()
		packet := append([]byte{0, 0, byte(op)}, extra...)
		if _, err := peer.WriteToUDP(packet, conn.LocalAddr().(*net.UDPAddr)); err != nil {
			t.Fatal(err)
		}
		if err := conn.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
			t.Fatal(err)
		}
		if n, err := waitForLobbyResults(conn, netstr.RecvJustOne); err != nil || n != len(packet) {
			t.Fatalf("actual lobby datagram: n=%d err=%v", n, err)
		}
	}
	if strings.HasPrefix(mode, "westwood-") {
		testWestwoodNoxWorldJoin(t, mode, s, peer, receive)
		t.Log("NATIVE NOXWORLD JOIN PASS: " + mode)
		return
	}
	legacy.SetClientJoinState_43AF90(3)
	legacy.SetLobbyConnectDeadline_69B500(25000)
	switch mode {
	case "pending":
		if !s.Update2() || legacy.ClientJoinState_43AF80() != 3 || len(events) != 0 {
			t.Fatal("pending request advanced")
		}
	case "accepted", "display-limited", "display-unlimited", "display-unknown", "display-extended", "port-word":
		if mode == "accepted" {
			legacy.SetClientJoinState_43AF90(legacy.LobbyJoinBrowsing)
			finishNoxWorldTestPlayerSelection(t, false)
			if err := peer.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
				t.Fatal(err)
			}
			var packet [100]byte
			n, _, err := peer.ReadFromUDP(packet[:])
			if n != len(packet) || err != nil || packet[2] != byte(netmsg.MSG_SERVER_TRY_JOIN) {
				t.Fatalf("Network player selection join: bytes=%d opcode=%d err=%v", n, packet[2], err)
			}
			if got := legacy.ClientJoinState_43AF80(); got != legacy.LobbyJoinWaitingForReply {
				t.Fatalf("Network player selection ended in state %d", got)
			}
		}
		receive(netmsg.MSG_SERVER_JOIN_OK)
		if legacy.ClientJoinState_43AF80() != 7 {
			t.Fatal("join approval was ignored")
		}
		if !s.Update2() || legacy.ClientJoinState_43AF80() != 1 || noxClient.DrawFunc == nil {
			t.Fatal("accepted request did not install connected draw")
		}
		if want := []string{"font:1", "text", "buttons:0"}; !reflect.DeepEqual(events, want) {
			t.Fatalf("accepted service order=%v want=%v", events, want)
		}
		receive(netmsg.MSG_SERVER_JOIN_OK)
		if !s.Update2() || legacy.ClientJoinState_43AF80() != 1 || len(events) != 3 {
			t.Fatal("duplicate approval repeated connection")
		}
		if checkDisplay {
			videoSetMaxSize(image.Pt(640, 480)) // Simulate the preceding room's cap.
			if !noxClient.DrawFunc() {
				t.Fatal("approved join did not finish on the draw callback")
			}
			if got := videoGetMaxSize(); got != wantMax {
				t.Fatalf("server display byte %#02x yielded max %v; want %v", display, got, wantMax)
			}
		}
		if mode == "port-word" {
			if !noxClient.DrawFunc() {
				t.Fatal("approved join did not finish on the draw callback")
			}
			if got := alloc.GoStringS(legacyConfigLastServer_699240()[:]); got != endpoint.String() {
				t.Fatalf("approved room saved %q, want %q", got, endpoint)
			}
		}
	case "password", "password-ime":
		receive(netmsg.MSG_PASSWORD_REQUIRED)
		if !s.Update2() || legacy.ClientJoinState_43AF80() != 6 {
			t.Fatal("password request did not enter state 6")
		}
		if want := []string{"title", "text", "buttons:7", "font:0"}; !reflect.DeepEqual(events, want) {
			t.Fatalf("password service order=%v want=%v", events, want)
		}
		owner := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 60, noxWorldWindowProc)
		root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 60, handleModalDialogEvent_449CA0)
		for _, id := range []uint{4001, 4002, 4009, 4010, 4006, 4007, 4008} {
			g.NewWindowRaw(root, gui.StatusEnabled|gui.StatusHidden, 0, 0, 10, 10, nil).SetID(id)
		}
		entry := gui.NewEntryFieldRaw(g, root, gui.StatusEnabled, 0, 0, 40, 20,
			&gui.WindowData{Window: root, Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 64})
		entry.SetID(4003)
		root.ChildByID(guiDialogOKID).Show()
		root.ChildByID(guiDialogCancelID).Show()
		activeModalDialog_69F0A4, modalDialogOwner_69F0A8 = root, owner
		*memmap.PtrUint32(0x5D4594, modalDialogFlagsOffset_69F0B4) = 7
		wantPassword := "abcdefgh"
		if mode == "password-ime" {
			wantPassword = "abc한"
			// The seat delivers the press, then the committed text, then the
			// release. Only the subsequent plain Return should send a password.
			testNoxWorldPasswordIME(t, g, entry, wantPassword)
		} else {
			text, free := alloc.CString16High("abcdefghXYZ")
			defer free()
			entry.DispatchWindowMessage(gui.AsWindowEvent(gui.EventEntrySetText, uintptr(unsafe.Pointer(text)), 0))
			root.DispatchWindowMessage(&WindowControlActivated{Control: root.ChildByID(guiDialogOKID)})
		}
		if err := peer.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
			t.Fatal(err)
		}
		var wire [64]byte
		n, from, err := peer.ReadFromUDP(wire[:])
		if err != nil || n != 22 || from.Port != conn.LocalAddr().(*net.UDPAddr).Port || wire[2] != byte(netmsg.MSG_SERVER_PASSWORD) {
			t.Fatalf("password datagram n=%d from=%v err=%v", n, from, err)
		}
		if got := alloc.GoString16B(wire[4:22]); got != wantPassword || binary.LittleEndian.Uint16(wire[20:22]) != 0 || legacy.ClientJoinState_43AF80() != 3 {
			t.Fatalf("original eight-unit password/state lost: %q state=%d", got, legacy.ClientJoinState_43AF80())
		}
	case "error", "duplicate-serial":
		code := noxnet.ErrWrongVer
		if mode == "duplicate-serial" {
			code = noxnet.ErrDupSerial
		}
		receive(netmsg.MSG_SERVER_ERROR, byte(code))
		if legacy.ClientJoinState_43AF80() != 2 {
			t.Fatal("server error ignored")
		}
		if !s.Update2() || legacy.ClientJoinState_43AF80() != 1 || legacy.LobbyJoinRequestPending_43B6D0() != 0 {
			t.Fatal("error did not clear join gate")
		}
	case "timeout", "timeout-rollover":
		deadline := uint64(25_000)
		if mode == "timeout-rollover" {
			now = 1<<32 - 9_000
			deadline = now + 20_000
			legacy.SetClientJoinState_43AF90(legacy.LobbyJoinShowConnectionTest)
			if !s.Update2() || legacy.ClientJoinState_43AF80() != legacy.LobbyJoinWaitingForReply {
				t.Fatal("connection test did not start its reply timer")
			}
			if !s.Update2() || legacy.ClientJoinState_43AF80() != legacy.LobbyJoinWaitingForReply {
				t.Fatal("new reply timer expired before the clock rollover")
			}
		}
		now = deadline - 1
		if !s.Update2() || legacy.ClientJoinState_43AF80() != 3 {
			t.Fatal("deadline expired early")
		}
		now = deadline
		if !s.Update2() || legacy.ClientJoinState_43AF80() != 2 {
			t.Fatal("original inclusive timeout boundary lost")
		}
	case "retry", "retry-rollover":
		if mode == "retry-rollover" {
			now = 1<<32 - 500
		}
		receive(netmsg.MSG_SERVER_JOIN_FAIL)
		if !s.Update2() || legacy.ClientJoinState_43AF80() != 9 {
			t.Fatal("join failure did not schedule retry")
		}
		attempts := 0
		legacy.Nox_client_joinGame_438A90 = func() int { attempts++; return 1 }
		now += 1_000
		if !s.Update2() || attempts != 0 {
			t.Fatal("retry ran at inclusive boundary")
		}
		now++
		if !s.Update2() || attempts != 1 {
			t.Fatal("retry did not run after original one-second delay")
		}
	case "cancel-retry":
		legacy.BindLobbyBrowser_69B518(g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 60, nil), nil)
		noxWorldJoinDialogCancel()
		receive(netmsg.MSG_SERVER_JOIN_OK)
		if !s.Update2() || legacy.ClientJoinState_43AF80() != legacy.LobbyJoinBrowsing ||
			legacy.LobbyJoinRequestPending_43B6D0() != 0 || noxClient.DrawFunc != nil {
			t.Fatal("cancelled join accepted a delayed approval")
		}
		startNoxWorldJoin()
		legacy.AwaitLobbyJoinReply()
		receive(netmsg.MSG_SERVER_JOIN_OK)
		if !s.Update2() || legacy.ClientJoinState_43AF80() != legacy.LobbyJoinResultShown || noxClient.DrawFunc == nil {
			t.Fatal("fresh join after cancel did not accept approval")
		}
	case "inactive":
		legacy.SetLobbyJoinPending_69B558(0)
		receive(netmsg.MSG_SERVER_JOIN_OK)
		if legacy.ClientJoinState_43AF80() != 3 || noxClient.DrawFunc != nil {
			t.Fatal("inactive join accepted late approval")
		}
	case "foreign":
		noxWorldSelected.SetAddr("192.0.2.44")
		receive(netmsg.MSG_SERVER_JOIN_OK)
		if legacy.ClientJoinState_43AF80() != 3 {
			t.Fatal("foreign address changed join state")
		}
	case "nonblocking":
		if _, err := peer.WriteToUDP([]byte{0, 0, byte(netmsg.MSG_SERVER_JOIN_OK)}, conn.LocalAddr().(*net.UDPAddr)); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(time.Second)
		for legacy.ClientJoinState_43AF80() == 3 && time.Now().Before(deadline) {
			clientWaitForLobbyResults()
			runtime.Gosched()
		}
		if legacy.ClientJoinState_43AF80() != 7 {
			t.Fatal("production nonblocking frame did not consume actual UDP approval")
		}
	default:
		t.Fatal("unknown child mode")
	}
	t.Log("NATIVE NOXWORLD JOIN PASS: " + mode)
}

func testNoxWorldPasswordIME(t *testing.T, g *gui.GUI, entry *gui.Window, password string) {
	t.Helper()
	screen := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = screen.Close() })
	inp := input.New(slog.Default(), screen, false, 6)
	g.SetInput(inp)
	noxClient.Inp = inp
	inp.OnInputString(func(text string) {
		for _, unit := range utf16.Encode([]rune(text)) {
			gui.EntryFieldOnChar(g.Focused(), unit)
		}
	})
	entry.SetInputProc(handleModalDialogEntry_449C30)
	entry.Focus()
	gui.SetEntryFieldValue(entry, "abc")
	poll := func(events ...seat.InputEvent) {
		screen.QueueInput(events...)
		inp.Tick()
		g.ProcessKeys(inp)
	}
	poll(&seat.TextEditEvent{Text: "ㅎ"}, &seat.KeyboardEvent{Key: keybind.KeyEnter, Pressed: true}, &seat.TextInputEvent{Text: "한"})
	poll(&seat.KeyboardEvent{Key: keybind.KeyEnter})
	if got := legacy.ClientJoinState_43AF80(); got != legacy.LobbyJoinEnteringPassword {
		t.Fatalf("finishing the IME composition submitted the join form (state %d)", got)
	}
	if got := gui.EntryFieldValue(entry); got != password {
		t.Fatalf("committed password = %q, want %q", got, password)
	}
	poll(&seat.KeyboardEvent{Key: keybind.KeyEnter, Pressed: true})
	poll(&seat.KeyboardEvent{Key: keybind.KeyEnter})
}

func finishNoxWorldTestPlayerSelection(t *testing.T, westwood bool) {
	t.Helper()
	browser := noxClient.GUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 60, nil)
	legacy.BindLobbyBrowser_69B518(browser, nil)
	noxWorldNative = &noxWorldNativeState{root: browser, online: westwood}
	noxflags.SetGame(noxflags.GameOnline)
	legacy.SetConnectionMode_43AF50(0)
	shown := 0
	legacy.OpenModalDialogWithText_449A10 = func(owner *gui.Window, title, text *string, flags gui.DialogFlags, confirm, cancel func()) {
		shown++
		want := noxClient.Server.OriginalLocalizedText_40F1D0("AttemptingConn", noxWorldStringsFile)
		if owner != browser || title != nil || text == nil || *text != want || flags != gui.DialogCancelButton|gui.DialogCloseOnResponse {
			t.Fatal("player selection did not open the original connecting dialog")
		}
	}
	finishPlayerSelection_4A5104()
	if shown != 1 {
		t.Fatalf("connection dialog opened %d times", shown)
	}
}

func testNoxWorldAdvertisedJoinMode(t *testing.T, g *gui.GUI, room discover.Server, quest, pickerFailure bool) {
	t.Helper()
	originalData := datapath.Data()
	data := t.TempDir()
	// The save picker changes the working directory to the data directory.
	// Windows needs it restored before TempDir cleanup can remove it.
	t.Chdir(data)
	datapath.SetData(data)
	t.Cleanup(func() { datapath.SetData(originalData) })
	// Begin from the browser, before the join dispatcher has been installed.
	legacy.ResetLobbyJoin()
	noxServer.SetUpdateFunc2(noxWorldPoll)
	questChecks := 0
	legacy.CountQuestCharacterFiles_4DC7D0 = func() int {
		questChecks++
		return 0
	}
	var openedClassPickers int
	legacy.Nox_new_window_from_file = func(name string, proc gui.WindowFunc) *gui.Window {
		if name != "SelClass.wnd" {
			t.Fatalf("unexpected picker window %q", name)
		}
		openedClassPickers++
		if got := legacy.LobbyJoinPending_69B558(); got != 0 {
			t.Fatalf("join became pending while opening the picker: %d", got)
		}
		if pickerFailure {
			return nil
		}
		root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 460, proc)
		for _, id := range []uint{601, 602, 603, 610} {
			g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 20, nil).SetID(id)
		}
		return root
	}
	wantMode := noxflags.GameModeArena
	room.Mode = lobby.ModeQuest
	if quest {
		wantMode = noxflags.GameModeQuest
		room.Mode = lobby.ModeArena
	}
	room.FilterInfo = &discover.ServerFilterInfo{Flags: uint16(wantMode | noxflags.GameOnline)}
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient | noxflags.GameModeChat)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	st := &noxWorldNativeState{root: root}
	noxClient.GameAddStateCode(client.StateServerList)
	legacy.BindLobbyBrowser_69B518(root, nil)
	noxWorldNative = st
	st.startSlideIn()
	err := st.beginNoxWorldJoin(room)
	if pickerFailure {
		if err == nil || openedClassPickers != 1 || legacy.LobbyJoinPending_69B558() != 0 ||
			noxWorldSelected != nil || noxClient.GameGetStateCode() != client.StateServerList {
			t.Fatalf("failed picker did not restore the browser: error=%v, picker calls=%d, join pending=%d",
				err, openedClassPickers, legacy.LobbyJoinPending_69B558())
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if openedClassPickers != 1 || noxClient.GameGetStateCode() != client.StateClassSelect {
		t.Fatal("join did not open the class picker")
	}
	if legacy.LobbyJoinPending_69B558() != 1 || legacy.ClientJoinState_43AF80() != legacy.LobbyJoinBrowsing {
		t.Fatal("the constructed picker must arm the lobby join")
	}
	selected := noxWorldSelected
	other := room
	other.Port = int(uint16(room.Port)%65535) + 1
	if err := st.beginNoxWorldJoin(other); err != nil || noxWorldSelected != selected || openedClassPickers != 1 {
		t.Fatalf("a pending join was replaced: error=%v, picker calls=%d, selection changed=%t",
			err, openedClassPickers, noxWorldSelected != selected)
	}
	if got := noxflags.GetGame() & noxflags.GameModeMask; got != wantMode ||
		noxflags.HasGame(noxflags.GameHost) || !noxflags.HasGame(noxflags.GameClient) {
		t.Errorf("join set flags %v, want client with mode %v", noxflags.GetGame(), wantMode)
	}
	wantQuest := 0
	if quest {
		wantQuest = 1
	}
	if got := memmap.Uint32(0x5D4594, legacy.QuestJoinSelectionOffset_750458); got != uint32(wantQuest) ||
		questChecks != wantQuest {
		t.Errorf("Quest join selection = %d and Quest save scans = %d, want both %d", got, questChecks, wantQuest)
	}
	if _, err := os.Stat(datapath.Save()); quest && !os.IsNotExist(err) || !quest && err != nil {
		t.Errorf("save directory after joining mode %v: %v", wantMode, err)
	}
}
