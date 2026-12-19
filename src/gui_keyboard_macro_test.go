package opennox

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/console"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func newKeyboardMacroFixture(t *testing.T, hidden bool) (*Client, *console.Console) {
	t.Helper()
	oldConsole := noxConsole
	visibility := memmap.PtrUint32(0x5D4594, legacy.InGameHUDHiddenOffset_6E0174)
	savedVisibility := *visibility
	t.Cleanup(func() {
		noxConsole = oldConsole
		*visibility = savedVisibility
	})
	*visibility = uint32(bool2int(hidden))
	noxConsole = console.New(&consoleCapture{})
	inp := input.New(slog.Default(), &consoleEntryTestInput{}, false, 0)
	return &Client{Client: &client.Client{Inp: inp}}, noxConsole
}

func TestKeyboardMacroRunsOncePerRelease(t *testing.T) {
	c, con := newKeyboardMacroFixture(t, false)
	con.BindKey(keybind.KeyF2, "function")
	con.BindKey(keybind.KeyA, "custom")
	var calls []string
	con.SetExec(func(_ context.Context, cmd string) bool {
		calls = append(calls, cmd)
		return cmd == "custom"
	})
	for _, key := range []keybind.Key{keybind.KeyF2, keybind.KeyF2, keybind.KeyA} {
		c.Inp.InputEvent(&seat.KeyboardEvent{Key: key, Pressed: true})
		c.Inp.InputEvent(&seat.KeyboardEvent{Key: key})
	}
	c.Inp.Tick()
	c.dispatchKeyboardMacros_437060()
	c.dispatchKeyboardMacros_437060()
	if want := []string{"function", "function", "custom"}; !slices.Equal(calls, want) {
		t.Fatalf("macro calls = %q, want %q", calls, want)
	}
	if !c.Inp.GetKeyFlag(keybind.KeyF2) {
		t.Fatal("a release that submitted a command was left active after the command returned false")
	}
	if con.ExecMacros(context.Background(), keybind.KeyF2) {
		t.Fatal("the existing console API must still report a failed command")
	}
}

func TestKeyboardMacroDispatchOriginal(t *testing.T) {
	fixture := os.Getenv("NOX_ORIGINAL_GUI_MACROS")
	if fixture == "" {
		t.Skip("set NOX_ORIGINAL_GUI_MACROS to compare against GAME.EXE")
	}
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name    string
		Raw     [][2]uint32
		Blocked []int
		Bound   []uint32
		Enabled bool
		Hidden  bool
		Calls   []uint32
		Flags   [][2]uint32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE console macro fixture")
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			c, con := newKeyboardMacroFixture(t, tc.Hidden)
			con.SetMacros(tc.Enabled)
			for _, key := range tc.Bound {
				con.BindKey(keybind.Key(key), fmt.Sprintf("macro%02x", key))
			}
			var calls []string
			con.SetExec(func(_ context.Context, cmd string) bool {
				calls = append(calls, cmd)
				return false
			})
			for _, row := range tc.Raw {
				c.Inp.InputEvent(&seat.KeyboardEvent{Key: keybind.Key(row[0]), Pressed: row[1] != 0})
			}
			c.Inp.Tick()
			index := 0
			for ev := range c.Inp.KeyboardEvents {
				if slices.Contains(tc.Blocked, index) {
					ev.SetHandled(true)
				}
				index++
			}
			if c.dispatchKeyboardMacros_437060() != 1 {
				t.Fatal("console dispatch interrupted the gameplay frame")
			}
			var want []string
			for _, key := range tc.Calls {
				want = append(want, fmt.Sprintf("macro%02x", key))
			}
			if !slices.Equal(calls, want) {
				t.Fatalf("macro calls = %q, GAME.EXE %q", calls, want)
			}
			for _, result := range tc.Flags {
				if got := c.Inp.GetKeyFlag(keybind.Key(result[0])); got != (result[1] != 0) {
					t.Fatalf("scan code %#x suppressed = %v, GAME.EXE %d", result[0], got, result[1])
				}
			}
		})
	}
}
