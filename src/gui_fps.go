package opennox

import (
	"image"
	"image/color"
	"strconv"
	"time"

	"github.com/opennox/libs/noxfont"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

const fpsPacketGraphSlots = 31 // GAME.EXE 0047081A is the graph cursor modulus.

type guiFPS struct {
	win            *gui.Window
	enabled_6DE818 bool

	fps                             int
	sampleFrames                    uint64
	sampleStart                     uint64
	networkGraphSampleIndex_6DE85C  byte
	receivedPacketsSinceDraw_6DE85A uint16
	networkGraphDrawCount_6DE860    uint32
	networkGraphSamples_6DE81C      [fpsPacketGraphSlots]uint16
}

func (c *guiFPS) noteReceivedPacket_470A80() {
	c.receivedPacketsSinceDraw_6DE85A++
}

func (c *Client) initGuiFPS() int {
	r := c.Render()
	fps := &c.guiFPS
	fps.win = newWindowFromFile(c.GUI, "GuiFps.wnd", nil)
	if fps.win == nil {
		return 0
	}
	fps.win.SetDraw(func(win *gui.Window, _ *gui.WindowData) int {
		return fps.guiDrawFPS(r, win, c.networkDiagnostics.clientRoundTripTime_85298C)
	})
	fps.win.SetPos(image.Pt(121, videoCanvasSize().Y-fps.win.Size().Y-5))
	fps.win.AnchorToCanvas(gui.CanvasStart, gui.CanvasEnd)
	fps.updateFPSCounterVisibility_4706C0(0)
	return 1
}

func (c *guiFPS) sample(now uint64) {
	if c.sampleFrames >= 10 && now > c.sampleStart {
		elapsed := now - c.sampleStart
		c.fps = int((1000*c.sampleFrames + elapsed/2) / elapsed)
		c.sampleFrames = 0
	}
	if c.sampleFrames == 0 {
		c.sampleStart = now
	}
	c.sampleFrames++
}

func (c *guiFPS) guiDrawFPS(r *noxrender.NoxRender, win *gui.Window, roundTrip time.Duration) int {
	pos := win.GlobalPos()
	wsz := win.Size()
	c.sample(platformTicks())
	if c.receivedPacketsSinceDraw_6DE85A != 0 {
		c.receivedPacketsSinceDraw_6DE85A = 0
		c.networkGraphSamples_6DE81C[c.networkGraphSampleIndex_6DE85C]++
	}
	c.networkGraphDrawCount_6DE860 = (c.networkGraphDrawCount_6DE860 + 1) % 3
	if c.networkGraphDrawCount_6DE860 == 0 {
		c.networkGraphSampleIndex_6DE85C = byte((int(c.networkGraphSampleIndex_6DE85C) + 1) % fpsPacketGraphSlots)
	}
	r.DrawRectFilledAlpha(pos.X, pos.Y, wsz.X, wsz.Y)
	numbers := r.Fonts.FontByName(noxfont.NumbersName)
	str := strconv.Itoa(c.fps)
	tsz := r.GetStringSizeWrapped(numbers, str, 0)
	r.Data().SetTextColor(nox_color_white_2523948)
	r.DrawString(numbers, str, pos.Add(image.Pt((wsz.X-tsz.X)/2, 3)))
	r.DrawRectFilledOpaque(pos.X+1, pos.Y+14, 30, 3, nox_color_black_2650656)
	for i := 1; i < fpsPacketGraphSlots; i++ {
		v := c.networkGraphSamples_6DE81C[(i+int(c.networkGraphSampleIndex_6DE85C))%fpsPacketGraphSlots]
		var (
			f  int
			cl color.Color
		)
		if v == 1 {
			f = 1
			cl = nox_color_red
		} else if v == 2 {
			f = 2
			cl = nox_color_yellow_2589772
		} else if v != 0 {
			f = 3
			cl = nox_color_green
		}
		if f != 0 {
			r.DrawBorder(pos.X+i, pos.Y+14-f+3, 1, f, cl)
		}
	}
	str, pingColor := formatFPSCounterPing_470945(roundTrip)
	tsz = r.GetStringSizeWrapped(numbers, str, 0)
	r.Data().SetTextColor(pingColor)
	r.DrawString(numbers, str, pos.Add(image.Pt((wsz.X-tsz.X)/2, 22)))
	r.DrawBorder(pos.X, pos.Y, wsz.X, wsz.Y, nox_color_gray1)
	return 1
}

// GAME.EXE 0047094B chooses the color from an unsigned RTT. 004709B7 prints
// the same DWORD as signed decimal.
func formatFPSCounterPing_470945(roundTrip time.Duration) (string, color.Color) {
	millis := uint32(roundTrip.Milliseconds())
	ink := nox_color_red
	if millis < 250 {
		ink = nox_color_green
	} else if millis < 500 {
		ink = nox_color_yellow_2589772
	}
	return strconv.FormatInt(int64(int32(millis)), 10), ink
}

func (c *guiFPS) updateFPSCounterVisibility_4706C0(requestShow int) {
	win := c.win
	if requestShow != 0 && c.enabled_6DE818 && win.GetFlags().IsHidden() {
		c.fps = 0
		c.sampleFrames = 0
		win.ShowModal()
	} else {
		win.Hide()
	}
}

func (c *guiFPS) toggleFPSCounter_470A60() {
	c.enabled_6DE818 = !c.enabled_6DE818
	c.updateFPSCounterVisibility_4706C0(1)
}
