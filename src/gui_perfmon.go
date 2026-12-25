package opennox

import (
	"fmt"
	"image"
	"image/color"

	"github.com/opennox/libs/platform"

	"github.com/opennox/opennox/v1/server"
)

const perfmonSz = 30

func (c *Client) DrawPerfmon(m *Perfmon) {
	if !m.enabled {
		return
	}
	wsz := videoCanvasSize()
	x := wsz.X - 177
	y := wsz.Y - 80
	m.sampleFPS_4365DF(platform.Ticks)

	c.drawFPS(m)
	c.drawProfile(m)
	c.drawPing()
	y += 10

	frame := c.srv.Frame()
	format := c.Strings().GetStringInFile("Frame", "client.c")
	c.r.Data().SetTextColor(color.White)
	c.r.DrawString(nil, fmt.Sprintf(format, frame), image.Pt(x, y))
	y += 10

	format = c.Strings().GetStringInFile("PacketSize", "client.c")
	packetSize := c.networkPacketSize()
	c.r.Data().SetTextColor(color.White)
	c.r.DrawString(nil, fmt.Sprintf(format, packetSize), image.Pt(x, y))
	c.drawBandwidth(packetSize)
	y += 10

	format = c.Strings().GetStringInFile("DrawCount", "client.c")
	c.r.Data().SetTextColor(color.White)
	c.r.DrawString(nil, fmt.Sprintf(format, c.Objs.Count), image.Pt(x, y))
	y += 10

	format = c.Strings().GetStringInFile("LatePackets", "client.c")
	diagnostics := &c.networkDiagnostics
	c.r.DrawString(nil, fmt.Sprintf(format, diagnostics.serverFrameGapCount_853BA8, diagnostics.rejectedServerTimestamps_85B474), image.Pt(x, y))
	y += 10

	format = c.Strings().GetStringInFile("Latency", "client.c")
	c.r.DrawRectFilledOpaque(x+80, y, 16, 8, color.Black)
	c.r.DrawString(nil, fmt.Sprintf(format, diagnostics.clientRoundTripTime_85298C.Milliseconds(), m.displayedFPS_59BEE4), image.Pt(x, y))

	y = 200
	for _, pl := range c.Server.Players.List() {
		var str string
		if pl.StatusFlags&8 != 0 {
			format = c.Strings().GetStringInFile("Muted", "client.c")
			str = fmt.Sprintf(format, pl.Name())
		} else {
			str = pl.Name()
		}
		c.r.DrawString(nil, str, image.Pt(10, y))
		d := importantBandwidthData(c.srv.ImportantPackets(), pl.PlayerIndex())
		var bps uint32
		if pl.Index() == server.HostPlayerIndex {
			bps = m.TransferStats(c.Server.NetStr.Host())
			format = c.Strings().GetStringInFile("TransferStats", "client.c")
		} else {
			bps = c.Server.NetStr.ByPlayer(pl).TransferStats()
			format = c.Strings().GetStringInFile("TransferStats", "client.c")
		}
		c.r.DrawString(nil, fmt.Sprintf(format, bps, d.th, d.ri, d.rpu), image.Pt(70, y))
		y += 10
	}
	m.renderedFrames_69B34C++
}

func (c *Client) drawBandwidth(packetBytes int) {
	wsz := videoCanvasSize()
	str := c.Strings().GetStringInFile("Bandwidth", "client.c")
	th := wsz.Y - (perfmonSz + 1) - c.r.FontHeight(nil)
	c.r.Data().SetTextColor(nox_color_white_2523948)
	c.r.DrawString(nil, str, image.Pt(0, th))
	c.r.DrawBorder(0, wsz.Y-(perfmonSz+1), wsz.X, perfmonSz+1, nox_color_gray2)
	graphs := &c.networkGraphs
	history := &graphs.bandwidthHistory_69A938
	n := len(history)
	// GAME.EXE 004369EF divides the signed packet size by four and caps the height.
	history[graphs.bandwidthIndex_69AB38] = min(int32(packetBytes)/4, perfmonSz)
	graphs.bandwidthIndex_69AB38 = (graphs.bandwidthIndex_69AB38 + 1) % n

	dx := wsz.X / n
	// GAME.EXE 00436A40 connects the 128 samples with 127 segments.
	for i := 0; i < n-1; i++ {
		j := graphs.bandwidthIndex_69AB38 + i
		p1 := image.Pt(i*dx, wsz.Y-1-int(history[j%n]))
		p2 := image.Pt((i+1)*dx, wsz.Y-1-int(history[(j+1)%n]))
		c.r.DrawLine(p1, p2, nox_color_yellow_2589772)
	}
}

func (c *Client) drawPing() {
	wsz := videoCanvasSize()

	th := wsz.Y - 80 - c.r.FontHeight(nil)
	str := c.Strings().GetStringInFile("Ping", "client.c")
	data := c.r.Data()
	data.SetTextColor(nox_color_white_2523948)
	c.r.DrawString(nil, str, image.Pt(0, th))
	c.r.DrawBorder(0, wsz.Y-80, wsz.X, perfmonSz+1, nox_color_gray2)

	graphs := &c.networkGraphs
	history := &graphs.pingHistory_69B144
	n := len(history)
	// GAME.EXE 00436E65 multiplies the whole milliseconds in a signed DWORD.
	millis := int32(c.networkDiagnostics.clientRoundTripTime_85298C.Milliseconds())
	history[graphs.pingIndex_69B344] = min(perfmonSz*millis/500, perfmonSz)
	graphs.pingIndex_69B344 = (graphs.pingIndex_69B344 + 1) % n

	dx := wsz.X / n
	// GAME.EXE 00436EB9 stops at the newest sample.
	for i := 0; i < n-1; i++ {
		j := graphs.pingIndex_69B344 + i
		v := history[j%n]
		var cl color.Color
		if v < 100 {
			cl = nox_color_green
		} else if v < 350 {
			cl = nox_color_yellow_2589772
		} else {
			cl = nox_color_red
		}
		p1 := image.Pt(i*dx, wsz.Y-80+perfmonSz-int(v))
		p2 := image.Pt((i+1)*dx, wsz.Y-80+perfmonSz-int(history[(j+1)%n]))
		if (p1.Y >= wsz.Y || p2.Y >= wsz.Y) && !data.Clip() {
			// A wrapped sample can extend past the canvas. Clip the segment before rasterizing it.
			data.SetClip(true)
			c.r.DrawLine(p1, p2, cl)
			data.SetClip(false)
			continue
		}
		c.r.DrawLine(p1, p2, cl)
	}
}

func (c *Client) drawProfile(m *Perfmon) {
	wsz := videoCanvasSize()

	th := 2*perfmonSz - c.r.FontHeight(nil)
	str := c.Strings().GetStringInFile("CSTiming", "client.c")
	c.r.Data().SetTextColor(nox_color_white_2523948)
	c.r.DrawString(nil, fmt.Sprintf("%s: %3d / %3d",
		str, m.clientProfileMillis_69A92C, m.serverProfileMillis_69A934), image.Pt(0, th))

	c.r.DrawBorder(0, 2*perfmonSz, wsz.X, perfmonSz+1, nox_color_gray2)
	sample := m.profileHistoryIndex_69B140
	clientHistory, serverHistory := &m.clientProfileHistory_69AD40, &m.serverProfileHistory_69AF40
	n := len(clientHistory)
	// GAME.EXE 00436CB5 and 00436CE9 scale the unsigned millisecond DWORDs.
	clientHistory[sample] = min(perfmonSz*m.clientProfileMillis_69A92C/100, perfmonSz)
	serverHistory[sample] = min(perfmonSz*m.serverProfileMillis_69A934/100, perfmonSz)
	m.profileHistoryIndex_69B140 = (sample + 1) % n

	dx := wsz.X / n
	baseline := 3 * perfmonSz
	// GAME.EXE 00436D28 draws 127 segments from oldest to newest.
	for i := 0; i < n-1; i++ {
		first := (m.profileHistoryIndex_69B140 + i) % n
		second := (first + 1) % n

		p1 := image.Pt(i*dx, baseline-int(clientHistory[first]))
		p2 := image.Pt((i+1)*dx, baseline-int(clientHistory[second]))
		c.r.DrawLine(p1, p2, defaultSkyBlue_85B7D0)

		p1 = image.Pt(i*dx, baseline-int(serverHistory[first]))
		p2 = image.Pt((i+1)*dx, baseline-int(serverHistory[second]))
		c.r.DrawLine(p1, p2, nox_color_red)
	}
}

func (c *Client) drawFPS(m *Perfmon) {
	wsz := videoCanvasSize()

	c.r.Data().SetTextColor(nox_color_white_2523948)
	str := c.Strings().GetStringInFile("FPS", "client.c")
	c.r.DrawString(nil, fmt.Sprintf("%s: %d", str, m.displayedFPS_59BEE4), image.Pt(0, 0))

	th := c.r.FontHeight(nil)
	for i := 0; i < 4; i++ {
		y := th + 10*i
		p1 := image.Pt(0, y)
		p2 := image.Pt(wsz.X, y)
		c.r.DrawLine(p1, p2, nox_color_gray2)
	}
	p1 := image.Pt(0, th)
	p2 := image.Pt(0, th+perfmonSz)
	c.r.DrawLine(p1, p2, nox_color_gray2)

	p1 = image.Pt(wsz.X-1, th)
	p2 = image.Pt(wsz.X-1, th+perfmonSz)
	c.r.DrawLine(p1, p2, nox_color_gray2)

	history := &m.fpsHistory_69AB3C
	n := len(history)
	// GAME.EXE 00436B63 multiplies by ten in a signed DWORD before dividing by ten.
	history[m.fpsHistoryIndex_69AD3C] = 10 * int32(m.displayedFPS_59BEE4) / 10
	m.fpsHistoryIndex_69AD3C = (m.fpsHistoryIndex_69AD3C + 1) % n

	dx := wsz.X / n
	baseline := th + perfmonSz
	// GAME.EXE 00436BA8 stops at the newest sample.
	for i := 0; i < n-1; i++ {
		j := m.fpsHistoryIndex_69AD3C + i
		value := history[j%n]

		var cl color.Color
		if value < 10 {
			cl = nox_color_red
		} else if value < 20 {
			cl = nox_color_yellow_2589772
		} else {
			cl = nox_color_green
		}
		p1 := image.Pt(i*dx, baseline-int(value))
		p2 := image.Pt((i+1)*dx, baseline-int(history[(j+1)%n]))
		c.r.DrawLine(p1, p2, cl)
	}
}
