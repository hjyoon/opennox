package opennox

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"unicode/utf16"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

type consoleEntryTestInput struct{}

func (*consoleEntryTestInput) InputTick()                                        {}
func (*consoleEntryTestInput) ReplaceInputs(c seat.InputConfig) seat.InputConfig { return nil }
func (*consoleEntryTestInput) OnInput(func(seat.InputEvent))                     {}
func (*consoleEntryTestInput) SetTextInput(bool)                                 {}

func TestConsoleClear4435C0(t *testing.T) {
	g := gui.NewHigh(nil)
	defer g.DestroyAll()
	var clears int
	con := guiConsole{scrollbox: g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if event.EventCode() == gui.EventListClear {
			clears++
		}
		return nil
	})}
	c, _ := consoleCommandTestConsole(t)
	consoleCommandAt(c, "clear").Func = con.consoleClearScrollback_4435C0
	for i, cmd := range []string{"clear", "clear extra", "clear a b c d"} {
		if !consoleCommandTestExec(c, cmd) || clears != i+1 {
			t.Fatalf("%q: %d clears", cmd, clears)
		}
	}
}

func TestConsoleEnterAfterCommittedTextInput(t *testing.T) {
	consoleCommandTestFlags(t)
	noxflags.SetGame(noxflags.GameHost)
	oldClient, oldConsole := noxClient, noxConsole
	t.Cleanup(func() { noxClient, noxConsole = oldClient, oldConsole })
	g := gui.NewHigh(nil)
	defer g.DestroyAll()
	inp := input.New(slog.Default(), &consoleEntryTestInput{}, false, 6)
	noxClient = &Client{Client: &client.Client{Inp: inp, GUI: g}, ctrl: new(CtrlEventHandler)}
	g.SetInput(inp)
	draw := gui.WindowData{Style: gui.StyleEntryField}
	win := gui.NewEntryFieldRaw(g, nil, gui.StatusEnabled, 0, 0, 240, 20, &draw, &gui.EntryFieldData{TextCapacity: 128})
	if win == nil {
		t.Fatal("native console entry allocation failed")
	}
	c, _ := consoleCommandTestConsole(t)
	noxConsole = c
	con := &guiConsole{c: c, input: win}
	var calls []string
	c.Register(&console.Command{Token: "probe", Flags: console.ClientServer, Func: func(_ context.Context, _ *console.Console, args []string) bool {
		if len(args) != 1 {
			t.Fatalf("unexpected parsed arguments: %q", args)
		}
		calls = append(calls, args[0])
		return true
	}})
	inp.OnInputString(func(text string) {
		for _, ch := range utf16.Encode([]rune(text)) {
			gui.EntryFieldOnChar(win, ch)
		}
	})
	win.SetInputProc(con.handleConsoleEntry_450F40)
	g.Focus(win)

	for _, key := range []keybind.Key{keybind.KeyEnter, keybind.KeyKpEnter} {
		inp.InputEvent(&seat.TextInputEvent{Text: `PROBE "한글 Name"`})
		data := (*gui.EntryFieldData)(win.WidgetData)
		if data.CharacterInputPending != 1 {
			t.Fatal("fixture did not reproduce the committed-character latch")
		}
		before := len(calls)
		win.DispatchInputEvent(gui.WindowKeyPress{Key: key, Pressed: false})
		if len(calls) != before {
			t.Fatal("released Enter executed the command")
		}
		win.DispatchInputEvent(gui.WindowKeyPress{Key: key, Pressed: true})
		if len(calls) != before+1 || calls[before] != "한글 Name" || eventRespStr(win.DispatchWindowMessage(gui.AsWindowEvent(0x401d, 0, 0))) != "" {
			t.Fatalf("committed SDL text did not execute/clear through Enter %v: calls=%q latch=%d", key, calls, data.CharacterInputPending)
		}
	}

	inp.InputEvent(&seat.TextInputEvent{Text: `PROBE "IME commit"`})
	inp.InputEvent(&seat.TextEditEvent{Text: "한"})
	before := len(calls)
	win.DispatchInputEvent(gui.WindowKeyPress{Key: keybind.KeyEnter, Pressed: true})
	if len(calls) != before || eventRespStr(win.DispatchWindowMessage(gui.AsWindowEvent(0x401d, 0, 0))) != `PROBE "IME commit"` {
		t.Fatal("Enter executed or cleared a command while IME composition was active")
	}
	inp.InputEvent(&seat.TextInputEvent{Text: ""}) // ordinary SDL composition completion
	win.DispatchInputEvent(gui.WindowKeyPress{Key: keybind.KeyEnter, Pressed: true})
	if len(calls) != before+1 || calls[before] != "IME commit" {
		t.Fatal("completed IME composition did not permit the next Enter")
	}

	con.setConsoleLockPassword_450B20("FiXtUrEÄ한")
	con.wantsPass = true
	for _, test := range []struct {
		text   string
		locked bool
	}{
		{text: "fixtureä한", locked: true},
		{text: "fixtureÄ한", locked: false},
	} {
		inp.InputEvent(&seat.TextInputEvent{Text: test.text})
		win.DispatchInputEvent(gui.WindowKeyPress{Key: keybind.KeyEnter, Pressed: true})
		if con.wantsPass != test.locked || eventRespStr(win.DispatchWindowMessage(gui.AsWindowEvent(gui.EventEntryGetData, 0, 0))) != "" {
			t.Fatalf("local console submission for %q had locked=%v or left text in the field", test.text, con.wantsPass)
		}
	}

	previousReplay, previousServer := replay, noxServer
	t.Cleanup(func() { replay, noxServer = previousReplay, previousServer })
	noxServer = &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(noxServer.Server.Close)
	noxServer.SetFrame(41)
	noxflags.SetEngine(noxflags.EngineReplayWrite)
	var recording bytes.Buffer
	replay.recordingWriter = &recording
	win.DispatchInputEvent(gui.WindowKeyPress{Key: keybind.KeyEnter, Pressed: true})
	if want := []byte{41, 0, 0, 0, replayOpConsoleCommand, 1, 0, 0, 0, 0, 0}; !bytes.Equal(recording.Bytes(), want) {
		t.Fatalf("empty submission wrote replay data %x, want %x", recording.Bytes(), want)
	}
}
