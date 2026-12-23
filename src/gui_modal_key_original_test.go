package opennox

import (
	"encoding/json"
	"image"
	"log/slog"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	seatheadless "github.com/opennox/opennox/v1/client/seat/headless"
)

func TestModalKeysMatchOriginal449C30(t *testing.T) {
	type call struct {
		Kind string
		X, Y int
	}
	var original struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, Target    string
			Code, Ret       int
			Arg, Transition uintptr
			OKFlags         gui.StatusFlags
			Calls           []call
		}
	}
	raw, err := os.ReadFile("testdata/modal_key_original_449c30.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &original))
	require.Equal(t, "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a", original.GameExeSHA256)
	require.Len(t, original.Cases, 13)

	previousClient, previousDialog := noxClient, activeModalDialog_69F0A4
	t.Cleanup(func() { noxClient, activeModalDialog_69F0A4 = previousClient, previousDialog })
	screen := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = screen.Close() })
	inp := input.New(slog.Default(), screen, false, 0)
	inp.SetMouseBounds(image.Rect(0, 0, 639, 479))
	inp.ChangeMousePos(image.Pt(412, 220), true)
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	g.SetInput(inp)
	noxClient = &Client{Client: &client.Client{GUI: g, Inp: inp}}
	var calls []call
	dialog := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 150, 155,
		func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
			switch ev.EventCode() {
			case gui.EventControlActivated:
				require.Equal(t, uint(guiDialogOKID), ev.(*WindowControlActivated).Control.ID())
				calls = append(calls, call{Kind: "activate OK"})
			case gui.EventEntryCommit:
				calls = append(calls, call{Kind: "commit entry"})
			}
			return gui.RawEventResp(1)
		})
	dialog.SetInputProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if mouse, ok := ev.(*gui.WindowMouseState); ok && mouse.State == input.NOX_MOUSE_LEFT_DOWN {
			calls = append(calls, call{Kind: "left down", X: mouse.Pos.X, Y: mouse.Pos.Y})
		}
		return gui.RawEventResp(1)
	})
	ok := g.NewWindowRaw(dialog, gui.StatusEnabled, 0, 0, 20, 10, nil)
	ok.SetID(guiDialogOKID)
	entry := gui.NewEntryFieldRaw(g, dialog, gui.StatusEnabled, 0, 0, 30, 12,
		&gui.WindowData{Window: dialog, Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 24})
	entry.SetInputProc(handleModalDialogEntry_449C30)
	activeModalDialog_69F0A4 = dialog

	for _, tc := range original.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			calls = []call{}
			ok.Flags = tc.OKFlags
			event := gui.AsWindowEvent(tc.Code, tc.Arg, tc.Transition)
			var result gui.WindowEventResp
			if tc.Target == "root" {
				result = handleModalDialogKey_449BE0(dialog, event)
			} else {
				result = entry.DispatchInputEvent(event)
			}
			require.Equal(t, tc.Ret, gui.EventRespInt(result))
			require.Equal(t, tc.Calls, calls)
		})
	}
}
