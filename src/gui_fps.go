package opennox

import (
	"image"
	"image/color"
	"strconv"
	"time"

	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type guiFPS struct {
	win            *gui.Window
	font           font.Face
	enabled_6DE818 bool

	fps                             int
	sampleFrames                    uint64
	sampleStart                     uint64
	networkGraphSampleIndex_6DE85C  int
	receivedPacketsSinceDraw_6DE85A int
	networkGraphDrawCount_6DE860    int
	networkGraphSamples_6DE81C      [32]uint16
}

func (c *guiFPS) noteReceivedPacket_470A80() {
	c.receivedPacketsSinceDraw_6DE85A++
}

func (c *guiFPS) initGuiFPS(r *noxrender.NoxRender, g *gui.GUI) int {
	c.win = newWindowFromFile(g, "GuiFps.wnd", nil)
	if c.win == nil {
		return 0
	}
	c.win.SetDraw(func(win *gui.Window, draw *gui.WindowData) int {
		return c.guiDrawFPS(r, win, draw)
	})
	c.win.SetPos(image.Pt(121, videoGetWindowSize().Y-c.win.Size().Y-5))
	c.win.AnchorToCanvas(gui.CanvasStart, gui.CanvasEnd)
	c.font = r.Fonts.FontByName("numbers")
	c.updateFPSCounterVisibility_4706C0(0)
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

func (c *guiFPS) guiDrawFPS(r *noxrender.NoxRender, win *gui.Window, _ *gui.WindowData) int {
	mon := noxPerfmon
	pos := win.GlobalPos()
	wsz := win.Size()
	c.sample(platformTicks())
	if c.receivedPacketsSinceDraw_6DE85A != 0 {
		c.receivedPacketsSinceDraw_6DE85A = 0
		c.networkGraphSamples_6DE81C[c.networkGraphSampleIndex_6DE85C]++
	}
	c.networkGraphDrawCount_6DE860 = (c.networkGraphDrawCount_6DE860 + 1) % 3
	if c.networkGraphDrawCount_6DE860 == 0 {
		c.networkGraphSampleIndex_6DE85C = (c.networkGraphSampleIndex_6DE85C + 1) % 31
	}
	r.DrawRectFilledAlpha(pos.X, pos.Y, wsz.X, wsz.Y)
	str := strconv.Itoa(c.fps)
	tsz := r.GetStringSizeWrapped(c.font, str, 0)
	r.Data().SetTextColor(nox_color_white_2523948)
	r.DrawString(c.font, str, pos.Add(image.Pt((wsz.X-tsz.X)/2, 3)))
	r.DrawRectFilledOpaque(pos.X+1, pos.Y+14, 30, 3, nox_color_black_2650656)
	for i := 1; i < 31; i++ {
		v := c.networkGraphSamples_6DE81C[(i+c.networkGraphSampleIndex_6DE85C)%31]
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
	var cl color.Color
	if mon.clientRoundTripTime_85298C < 250*time.Millisecond {
		cl = nox_color_green
	} else if mon.clientRoundTripTime_85298C < 500*time.Millisecond {
		cl = nox_color_yellow_2589772
	} else {
		cl = nox_color_red
	}
	str = strconv.Itoa(int(mon.clientRoundTripTime_85298C.Milliseconds()))
	tsz = r.GetStringSizeWrapped(c.font, str, 0)
	r.Data().SetTextColor(cl)
	r.DrawString(c.font, str, pos.Add(image.Pt((wsz.X-tsz.X)/2, 22)))
	r.DrawBorder(pos.X, pos.Y, wsz.X, wsz.Y, nox_color_gray1)
	return 1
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
