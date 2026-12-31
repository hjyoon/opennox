package opennox

import (
	"context"
	"image"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/log"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy"
)

var (
	guiLog                     = log.New("gui")
	renderGUIEnabled_59ABBC    = true // GAME.EXE 004737EF reads the current HUD state.
	renderGUIPreference_59ABC0 = true // GAME.EXE 004738B8 restores the saved HUD setting.
	menuShellActive_69B5B0     int    // Set when GAME.EXE 004A2210 loads the shell background.
)

func init() {
	noxCmdShow.Register(&console.Command{
		Token: "gui", HelpID: "showguihelp",
		Flags: console.ClientServer,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			enableGUIDrawing(!renderGUIEnabled_59ABBC)
			return true
		},
	})
}

// GAME.EXE 004483CF and 00450E90 paint the normal image at the window
// origin, ignoring the default widget's image offset and highlight state.
func drawWindowBackgroundAtOrigin(r *NoxRender, win *gui.Window, draw *gui.WindowData, translucent bool) int {
	pos := win.GlobalPos()
	if win.GetFlags().Has(gui.StatusImage) {
		r.DrawImageAt(draw.BackgroundImage(), pos)
		return 1
	}
	background := draw.BgColorVal
	if background == noxcolor.Transparent32RGBA5551 {
		return 1
	}
	size := win.Size()
	if translucent {
		r.DrawRectFilledAlpha(pos.X, pos.Y, size.X, size.Y)
		return 1
	}
	r.Data().SetColor2Packed(background)
	r.DrawRectFilledOpaquePacked(pos.X, pos.Y, size.X, size.Y, background)
	return 1
}

func enableGUIDrawing(enable bool) {
	renderGUIEnabled_59ABBC = enable
	renderGUIPreference_59ABC0 = enable
}

func setMenuShellActive_69B5B0(active int) {
	menuShellActive_69B5B0 = active
}

func nox_client_onClientStatusA(v int) {
	if v&1 != 0 {
		renderGUIEnabled_59ABBC = false
	} else if renderGUIPreference_59ABC0 {
		renderGUIEnabled_59ABBC = true
	}
}

func nox_client_setRenderGUI(v int) {
	renderGUIEnabled_59ABBC = v != 0
}

func nox_client_getRenderGUI() int {
	return bool2int(renderGUIEnabled_59ABBC)
}

func nox_color_rgb_4344A0(r, g, b int) uint32 {
	return noxcolor.RGB5551Color(byte(r), byte(g), byte(b)).Color32()
}

func (c *Client) dispatchKeyboardMacros_437060() int {
	if legacy.ChatInputActive_46A4A0() != 0 {
		return 1
	}
	for ev := range c.Inp.KeyboardEvents {
		if ev.Pressed() || inGameHUDHidden_477600() != 0 {
			continue
		}
		if submitted, _ := noxConsole.ExecBoundMacro(context.Background(), ev.Key()); submitted {
			ev.SetHandled(true)
		}
	}
	return 1
}

// GAME.EXE VA 0x4281F0, PE32 file offset 0x0281F0.
func pointInRect_4281F0(point image.Point, bounds image.Rectangle) bool {
	return point.In(bounds)
}

func setWindowText_46AEE0(window *gui.Window, text string) {
	window.DispatchWindowMessage(&gui.StaticTextSetText{Str: text})
}
