//go:build !server

package opennox

import (
	"image"
	"image/color"
	"math"
	"slices"
	"sort"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func (c *Client) Nox_drawable_find(pt image.Point, r int) *client.Drawable {
	xs := (pt.X - r) / client.Nox_drawable_2d_div
	if xs < 0 {
		xs = 0
	}
	ys := (pt.Y - r) / client.Nox_drawable_2d_div
	if ys < 0 {
		ys = 0
	}
	xe := (pt.X + r) / client.Nox_drawable_2d_div
	if xe >= c.Objs.Index2DSize {
		xe = c.Objs.Index2DSize - 1
	}
	ye := (pt.Y + r) / client.Nox_drawable_2d_div
	if ye >= c.Objs.Index2DSize {
		ye = c.Objs.Index2DSize - 1
	}
	var (
		out *client.Drawable
		min = -1
		r2  = r * r
	)
	for y := ys; y <= ye; y++ {
		for x := xs; x <= xe; x++ {
			for dr := c.Objs.Index2D[x][y]; dr != nil; dr = dr.Field100() {
				if !c.DrawableInSight_4984B0(dr) {
					continue
				}
				dp := pt.Sub(dr.Pos())
				d2 := dp.X*dp.X + dp.Y*dp.Y
				if d2 >= r2 {
					continue
				}
				if min < 0 || d2 < min {
					min = d2
					out = dr
				}
			}
		}
	}
	return out
}

func (c *Client) sub4745F0(vp *noxrender.Viewport) {
	for _, dr := range c.DrawableList2 {
		c.drawCreatureBackEffects(vp, dr)
		if !c.DrawableInSight_4984B0(dr) {
			continue
		}
		dr.Field_121 = 1
		legacy.Sub_476AE0(vp, dr)
		if dr.Flags70()&0x40 != 0 {
			legacy.Nox_xxx_drawShinySpot_4C4F40(vp, dr)
		}
		c.drawCreatureFrontEffects(vp, dr)
		legacy.Sub_495BB0(dr, vp)
		if noxflags.HasEngine(noxflags.EngineShowExtents) {
			nox_thing_debug_draw(vp, dr)
		}
		dr.Field_33 = 0
		if dr.Field_120 == 0 && dr.Field_122 == 0 {
			dr.Field_85 = c.srv.Frame()
		}
	}
	c.DrawableList2 = c.DrawableList2[:0]
}

func (c *Client) nox_xxx_client_435F80_draw() bool {
	if c.Inp == nil && noxflags.HasEngine(noxflags.EngineNoRendering) {
		return true
	}
	mpos := c.Inp.GetMousePos()
	if nox_xxx_serverIsClosing446180() {
		sub_446190()
	}
	if c.keyBindingsCheckActive() == 0 && !noxflags.HasGame(noxflags.GameFlag4) {
		nox_xxx_setContinueMenuOrHost_43DDD0(0)
		return false
	}
	legacy.Sub_437100()
	if legacy.Sub_478030() == 0 && nox_xxx_guiCursor_477600() == 0 {
		legacy.Sub_470DE0()
	}
	c.ctrl.nox_xxx_input_42D220(c.Inp)
	if c.inDraw1 {
		c.inDraw1 = false
	}
	legacy.Nox_xxx_clientEnumHover_476FA0()
	if !c.clientSendInput(server.HostPlayerIndex) {
		return true
	}
	vp := c.Viewport()
	ipos := vp.ToWorldPos(mpos)
	if !c.clientSendInputMouse(server.HostPlayerIndex, ipos) {
		return true
	}
	if !noxflags.HasGame(noxflags.GameHost) {
		c.Server.NetXfer.Update(c.Server.FrameTS())
	}
	if noxflags.HasGame(noxflags.GameHost) {
		legacy.Nox_xxx_spriteDeleteSomeList_49C4B0()
		if c.nox_netlist_receiveCli_494E90() == 0 {
			return true
		}
	} else {
		sub_43CCA0()
	}
	c.sub_49BD70(vp)
	legacy.Sub_49BBC0()
	legacy.Nox_xxx_polygonDrawColor_421B80()
	if nox_client_isConnected() {
		legacy.Nox_xxx_cliToggleObsWindow_4357A0()
	}
	c.nox_xxx_clientDrawAll_436100_draw()
	c.sub_49BB40()
	c.sub_49BA70()
	c.maybeScreenshot()
	if memmap.Uint32(0x5D4594, 826068) != 0 {
		legacy.Nox_xxx_motd_4467F0()
	}
	if legacy.Sub_42EBA0() == 1 {
		legacy.Sub_42EB90(0)
		legacy.Nox_xxx_consoleEsc_49B7A0()
	}
	legacy.Sub_49B6E0()
	return !c.Objs.LoadError
}

func (c *Client) nox_xxx_clientDrawAll_436100_draw() {
	c.Debug.DrawCnt++
	v0 := platformTicks()
	isTick := false
	if int(v0-memmap.Uint64(0x5D4594, 814532)) >= int(memmap.Int32(0x587000, 85748)) {
		isTick = true
		nox_ticks_reset_416D40()
	}
	if !c.usesLocalHostPacing() && memmap.Uint32(0x587000, 85724) != 0 && !isTick &&
		noxflags.HasGame(noxflags.GameHost) && nox_ticks_getNext() < 0 && nox_client_gui_flag_815132 == 0 &&
		!nox_xxx_checkGameFlagPause_413A50() && !noxflags.HasEngine(noxflags.EngineNoRendering) {
		noxflags.SetEngine(noxflags.EnginePause)
		return
	}
	noxflags.UnsetEngine(noxflags.EnginePause)
	*memmap.PtrUint64(0x5D4594, 814532) = v0
	*memmap.PtrUint32(0x5D4594, 811916) = c.srv.Frame()
	vp := c.Viewport()
	if memmap.Uint32(0x587000, 85744) != 0 {
		vp.Size.Y = vp.Size.X * nox_win_height / nox_win_width
		sx := (nox_win_width - vp.Size.X) / 2
		sy := (nox_win_height - vp.Size.Y) / 2
		vp.Screen.Min.X = sx
		vp.Screen.Min.Y = sy
		vp.Screen.Max.X = sx + vp.Size.X - 1
		vp.Screen.Max.Y = sy + vp.Size.Y - 1
	}
	legacy.Sub_430B50(vp.Screen.Min.X, vp.Screen.Min.Y, vp.Screen.Max.X, vp.Screen.Max.Y)
	if id := legacy.ClientPlayerNetCode(); id != 0 {
		pu := c.Objs.ByNetCodeDynamic(id)
		if pu != nil {
			c.setClientPlayerUnit(pu)
		} else {
			if c.Debug.DrawCnt%30 == 0 {
				c.Log.Error("cannot get player unit", "connected", nox_client_isConnected(), "netcode", id)
			}
		}
	}
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		legacy.Nox_xxx_clientDrawAll_436100_draw_A()
	} else if c.ClientPlayerUnit() != nil && nox_client_isConnected() {
		c.nox_xxx_drawAllMB_475810_draw(vp)
		legacy.Nox_xxx_drawMinimapAndLines_4738E0()
	} else {
		c.r.ClearScreen(color.Black)
	}
	c.DrawPerfmon(noxPerfmon)
	if legacy.Get_dword_5d4594_811904() != 0 {
		legacy.Sub_436F50()
	}
	if noxflags.HasGame(noxflags.GameFlag4) {
		v13 := platformTicks() - memmap.Uint64(0x5D4594, 811908)
		if v13 > 10000 && !noxflags.HasGame(noxflags.GameHost) {
			noxflags.UnsetGame(noxflags.GameFlag4)
		}
	}
	if noxflags.HasGame(noxflags.GameFlag4) {
		legacy.Nox_xxx_clientDrawAll_436100_draw_B()
	}
	if memmap.Uint32(0x587000, 85744) != 0 {
		legacy.Sub_430B50(0, 0, nox_win_width-1, nox_win_height-1)
		c.r.ClearScreen(color.Black)
		*memmap.PtrUint32(0x587000, 85744) = 0
	}
}

func (c *Client) sub_468F80(vp *noxrender.Viewport) {
	// TODO: values here are similar to lightGridW and lightGridH
	c.tiles.noxTilesGpx = (2*common.GridStep)*((int(vp.World.Min.X)+11)/(2*common.GridStep)-1) - 11
	c.tiles.noxTilesGpy = (2*common.GridStep)*((int(vp.World.Min.Y)+11)/(2*common.GridStep)) - 57
	legacy.Set_dword_5d4594_2650676(c.tiles.noxTilesGpx)
	legacy.Set_dword_5d4594_2650680(c.tiles.noxTilesGpy)
	if noxflags.HasEngine(noxflags.EngineNoSoftLights) {
		c.tiles.resetLightGrid(noxrender.RGB{R: 255 << 16, G: 255 << 16, B: 255 << 16})
		return
	}
	cl := c.r.Data().GetLightColor()
	if legacy.Nox_xxx_get_57AF20() != 0 {
		cl = noxrender.RGB{R: 50, G: 50, B: 50}
	}
	c.tiles.resetLightGrid(noxrender.RGB{R: cl.R << 16, G: cl.G << 16, B: cl.B << 16})
	const add = 100
	padd := image.Pt(add, add)
	rect := image.Rectangle{
		Min: vp.World.Min.Sub(padd),
		Max: vp.World.Min.Add(vp.Size).Add(padd),
	}
	c.Objs.EachInRect(rect, c.nox_xxx_cliLight16_469140)
}

func (c *Client) nox_xxx_drawAllMB_475810_draw(vp *noxrender.Viewport) {
	r := c.r
	c.nox_xxx_drawAllMB_475810_draw_A(vp)
	if vp.Jiggle12 < 0 {
		vp.Jiggle12 = -1 - vp.Jiggle12
	} else if vp.Jiggle12 > 0 {
		vp.Jiggle12 = 1 - vp.Jiggle12
	}
	partViewportOff = vp.ToWorldPos(image.Pt(0, 0))
	xmin := int(vp.World.Min.X) / common.GridStep
	ymin := int(vp.World.Min.Y) / common.GridStep
	c.WallsYyy = c.WallsYyy[:0]
	c.BuildSightPolygon_496150(vp)
	c.drawSightMask_496150()
	disableDraw := false
	if c.ClientPlayerUnit().HasEnchant(server.ENCHANT_BLINDED) || legacy.Get_nox_gameDisableMapDraw_5d4594_2650672() != 0 {
		disableDraw = true
	}
	if legacy.Get_nox_client_gui_flag_1556112() != 0 || disableDraw {
		r.ClearScreen(color.Black)
		r.SetRectFullScreen()
		c.GUI.ValYYY = 1
		return
	}
	if memmap.Uint32(0x5D4594, 1096520) != 0 {
		r.ClearScreen(color.White)
		*memmap.PtrUint32(0x5D4594, 1096520) = 0
		r.SetRectFullScreen()
		c.GUI.ValYYY = 1
		return
	}
	c.sub_468F80(vp)
	v10 := legacy.Nox_xxx_drawAllMB_475810_draw_B(vp) != 0
	c.sub_4765F0(vp)
	c.sub_4754F0(vp)
	if v10 {
		c.nox_xxx_tileDrawMB_481C20(vp)
		c.drawOutsideSightScanlines_4C5500(vp)
	} else {
		r.ClearScreen(color.Black)
	}
	c.sub_475F10(vp)
	c.nox_client_queueWallsDraw(vp, xmin, ymin)
	c.nox_client_drawBackWalls(vp)
	c.sub_475FE0(vp)
	c.drawSelection(vp)
	c.nox_xxx_drawAllMB_475810_draw_E(vp)
	r.partfx.Draw()
	legacy.Sub_4C5060(vp)
	c.nox_client_maybeDrawFrontWalls(vp)
	r.DrawFade(false)
	if noxflags.HasEngine(noxflags.EngineShowAI) {
		drawDebugAI(vp)
	}
	if c.Debug.ShowSight {
		c.DrawDebugSight(vp)
	}
	c.sub_45AB40()
	r.SetRectFullScreen()
	*memmap.PtrUint32(0x973F18, 68) = 1
	c.sub_476680()
}

func (c *Client) sub_4765F0(vp *noxrender.Viewport) {
	c.savedHighResFloors = legacy.Get_nox_client_highResFloors_154952()
	c.savedHighResFrontWalls = legacy.Get_nox_client_highResFrontWalls_80820()
	if dr := c.ClientPlayerUnit(); dr != nil && !nox_client_lockHighResFloors_1193152 {
		v2 := dr.AnimInd
		if (v2 == 3 || v2 == 6 || v2 == 45) && (vp.World.Min.X-c.val1096556 >= 4 || vp.World.Min.Y-c.val1096560 >= 4) {
			legacy.Set_nox_client_highResFloors_154952(0)
			legacy.Set_nox_client_highResFrontWalls_80820(0)
		}
		c.val1096556 = vp.World.Min.X
		c.val1096560 = vp.World.Min.Y
	}
}

func (c *Client) sub_476680() {
	legacy.Set_nox_client_highResFloors_154952(c.savedHighResFloors)
	legacy.Set_nox_client_highResFrontWalls_80820(c.savedHighResFrontWalls)
}

func (c *Client) drawOutsideSightScanlines_4C5500(vp *noxrender.Viewport) {
	screenLeft := vp.Screen.Min.X
	screenTop := vp.Screen.Min.Y
	previousClipFlag := legacy.SwapRenderClipFlag_49F6D0(0)
	c.r.Data().SetColor2(nox_color_black_2650656)

	if ymin := c.tiles.sightFirstScanline_9569EC; screenTop < ymin { // top tile cutoff
		c.r.DrawRectFilledOpaque(screenLeft, screenTop, vp.Size.X, ymin-screenTop, nox_color_black_2650656)
	}

	for row := c.tiles.sightFirstScanline_9569EC; row < c.tiles.sightLastScanline_973A20; row++ {
		scanline := &c.tiles.sightScanlineCrossings_957820[row]
		darkStartX := screenLeft
		darkEndX := scanline.crossings[0]
		crossings := scanline.crossings[1:]
		if crossingCount := c.tiles.sightScanlineCrossingCounts_956A00[row]; crossingCount > 0 {
			for i := 0; i < (crossingCount+1)/2; i++ {
				c.r.DrawLineHorizontal(darkStartX, row, darkEndX, nox_color_black_2650656)
				darkStartX = crossings[0]
				darkEndX = crossings[1]
				crossings = crossings[2:]
			}
		}
		c.r.DrawLineHorizontal(darkStartX, row, screenLeft+vp.Size.X, nox_color_black_2650656)
	}
	if ymax := c.tiles.sightLastScanline_973A20; vp.Size.Y+screenTop > ymax { // bottom tile cutoff
		c.r.DrawRectFilledOpaque(screenLeft, ymax, vp.Size.X, vp.Size.Y+screenTop-ymax, nox_color_black_2650656)
	}
	legacy.SwapRenderClipFlag_49F6D0(previousClipFlag)
	if noxflags.HasEngine(noxflags.EngineSoftShadowEdge) {
		c.DrawSightEdges_498AE0()
	}
}

func (c *Client) nox_client_queueWallsDraw(vp *noxrender.Viewport, xmin, ymin int) { // nox_xxx_drawAllMB_475810_draw_C
	xend := xmin + vp.Size.X/common.GridStep + 3
	yend := ymin + vp.Size.Y/common.GridStep + 5
	c.srv.Walls.EachMapWallInGridRect(image.Rect(xmin, ymin, xend, yend), func(wl *server.Wall) {
		if c.srv.Walls.DefByInd(int(wl.Tile1)).Flags32&4 != 0 {
			return
		}
		if wl.Flags4.Has(wall.FlagFront) {
			c.FrontWalls = append(c.FrontWalls, wl)
		} else {
			c.BackWalls = append(c.BackWalls, wl)
		}
	})
}

func (c *Client) nox_client_drawBackWalls(vp *noxrender.Viewport) {
	for _, v20 := range c.BackWalls {
		legacy.Nox_xxx_drawWalls_473C10(vp, v20)
	}
	c.BackWalls = c.BackWalls[:0]
}

func (c *Client) nox_client_maybeDrawFrontWalls(vp *noxrender.Viewport) { // nox_client_maybeDrawFrontWalls_475810_F
	if nox_client_drawFrontWalls_80812 {
		for _, wl := range c.FrontWalls {
			legacy.Nox_xxx_drawWalls_473C10(vp, wl)
		}
	} else {
		for _, wl := range c.FrontWalls {
			wl.Field3 = 0
			wl.Flags4 &^= wall.Flag1 | wall.FlagFront
		}
	}
	c.FrontWalls = c.FrontWalls[:0]
}

func (c *Client) sub_475F10(vp *noxrender.Viewport) {
	for _, dr := range c.DrawableList3 {
		c.drawCreatureBackEffects(vp, dr)
		if !c.DrawableInSight_4984B0(dr) {
			continue
		}
		dr.Field_121 = 1
		c.callDrawableDraw4B6B80(dr, vp)
		if dr.Flags70()&0x40 != 0 {
			legacy.Nox_xxx_drawShinySpot_4C4F40(vp, dr)
		}
		c.drawCreatureFrontEffects(vp, dr)
		legacy.Sub_495BB0(dr, vp)
		if noxflags.HasEngine(noxflags.EngineShowExtents) {
			nox_thing_debug_draw(vp, dr)
		}
		dr.Field_33 = 0
		if dr.Field_120 == 0 && dr.Field_122 == 0 {
			dr.Field_85 = c.srv.Frame()
		}
	}
	c.DrawableList3 = c.DrawableList3[:0]
}

func (c *Client) sub_475FE0(vp *noxrender.Viewport) {
	for _, dr := range c.DrawableList4 {
		if !c.DrawableInSight_4984B0(dr) {
			continue
		}
		dr.Field_121 = 1
		c.callDrawableDraw4B6B80(dr, vp)
		if noxflags.HasEngine(noxflags.EngineShowExtents) {
			nox_thing_debug_draw(vp, dr)
		}
		dr.Field_33 = 0
		if dr.Field_120 == 0 && dr.Field_122 == 0 {
			dr.Field_85 = c.srv.Frame()
		}
	}
	c.DrawableList4 = c.DrawableList4[:0]
}

func drawableSortKey4761B0(dr, player *client.Drawable) int32 {
	dirOff := uintptr(dr.Field_74_4) * 8
	dirX := memmap.Int32(0x587000, 196184+dirOff)
	dirY := memmap.Int32(0x587000, 196188+dirOff)
	y := int32(dr.PosVec.Y)
	if player == nil {
		return y + dirY/2
	}

	cross := (int32(player.PosVec.Y)-y)*dirX -
		(int32(player.PosVec.X)-int32(dr.PosVec.X))*dirY
	if dirX < 0 {
		cross = -cross
	}
	endY := y + dirY
	if cross < 0 {
		if endY > y {
			return endY
		}
	} else if endY <= y {
		return endY
	}
	return y
}

func drawableSortKey476160(dr, player *client.Drawable) int32 {
	if byte(dr.ObjClass)&0x80 == 0 {
		return int32(dr.PosVec.Y) + int32(int16(dr.ZVal))
	}
	return drawableSortKey4761B0(dr, player)
}

type drawDepthOrder[T any] struct {
	items  []T
	depths []int32
}

func (s drawDepthOrder[T]) Len() int { return len(s.items) }

func (s drawDepthOrder[T]) Less(i, j int) bool {
	// The legacy drawable comparator subtracts using signed 32-bit arithmetic.
	return s.depths[i]-s.depths[j] < 0
}

func (s drawDepthOrder[T]) Swap(i, j int) {
	s.items[i], s.items[j] = s.items[j], s.items[i]
	s.depths[i], s.depths[j] = s.depths[j], s.depths[i]
}

func (c *Client) sortWorldDrawQueues() {
	objects, walls := c.DrawableQueue, c.WallsYyy
	n := max(len(objects), len(walls))
	if n < 2 {
		return
	}
	c.drawDepths = slices.Grow(c.drawDepths[:0], n)[:n]
	if len(objects) > 1 {
		player := c.ClientPlayerUnit()
		for i, obj := range objects {
			c.drawDepths[i] = drawableSortKey476160(obj, player)
		}
		sort.Sort(drawDepthOrder[*client.Drawable]{items: objects, depths: c.drawDepths[:len(objects)]})
	}
	if len(walls) > 1 {
		for i, wall := range walls {
			c.drawDepths[i] = int32(legacy.Sub_476080(wall.C()))
		}
		sort.Sort(drawDepthOrder[*server.Wall]{items: walls, depths: c.drawDepths[:len(walls)]})
	}
}

func (c *Client) nox_xxx_drawAllMB_475810_draw_E(vp *noxrender.Viewport) {
	c.sortWorldDrawQueues()
	objects := c.DrawableQueue
	walls := c.WallsYyy
	sy := math.MaxInt32
	if len(objects) > 0 {
		sy = objects[0].Pos().Y
	}
	wy := math.MaxInt32
	if len(walls) > 0 {
		wy = legacy.Sub_476080(walls[0].C())
	}
LOOP:
	for len(objects) > 0 || len(walls) > 0 {
		if sy >= wy {
			if len(walls) != 0 {
				legacy.Nox_xxx_drawWalls_473C10(vp, walls[0])
				walls = walls[1:]
				if len(walls) != 0 {
					wy = legacy.Sub_476080(walls[0].C())
					continue
				}
			}
			wy = math.MaxInt32
			continue
		}
		if len(objects) == 0 {
			sy = math.MaxInt32
			continue
		}
		dr := objects[0]
		objects = objects[1:]
		if len(objects) > 0 {
			sy = objects[0].Pos().Y
		} else {
			sy = math.MaxInt32
		}
		// Each team has its own crown. GAME.EXE only hides the ground sprite
		// in free-for-all games when a crown is already held.
		if dr.TypeIDVal == memmap.Uint32(0x5D4594, 1096448) && c.srv.Teams.First() == nil {
			for v25 := c.Objs.FirstPlayerList(); v25 != nil; v25 = v25.Field104() {
				if v25.HasEnchant(server.ENCHANT_CROWN) {
					continue LOOP
				}
			}
		}
		v26 := dr.Class()
		if !((v26&6 == 0) || c.srv.Frame()-dr.Field_72 <= 5) {
			if v26&2 != 0 {
				v27 := dr.AnimInd
				if !(v27 == 9 || v27 == 10) {
					continue
				}
			} else if c.ClientPlayerUnit() != dr {
				continue
			}
		}
		c.drawCreatureBackEffects(vp, dr)
		if c.callDrawableDraw4B6B80(dr, vp) == 0 {
			continue
		}
		if noxflags.HasEngine(noxflags.EngineShowExtents) {
			nox_thing_debug_draw(vp, dr)
		}
		dr.Field_33 = 0
		if dr.Flags70()&0x40 != 0 {
			legacy.Nox_xxx_drawShinySpot_4C4F40(vp, dr)
		}
		c.drawCreatureFrontEffects(vp, dr)
		legacy.Sub_495BB0(dr, vp)
		if dr.Field_120 == 0 && dr.Field_122 == 0 {
			dr.Field_85 = c.srv.Frame()
		}
		if legacy.Sub_459DB0(dr) != 0 {
			c.Objs.MinimapAdd(dr, 1)
		}
		if dr.Class()&0x20006 != 0 {
			legacy.Sub_49A6A0(vp, dr)
		}
	}
	c.DrawableQueue = c.DrawableQueue[:0]
}

func (c *Client) sub_4754F0(vp *noxrender.Viewport) {
	rect := image.Rectangle{
		Min: vp.World.Min,
		Max: vp.World.Min.Add(vp.Size).Add(image.Pt(0, 128)),
	}
	c.DrawableQueue = c.DrawableQueue[:0]
	c.DrawableList3 = c.DrawableList3[:0]
	c.DrawableList2 = c.DrawableList2[:0]
	c.DrawableList4 = c.DrawableList4[:0]
	c.BackWalls = c.BackWalls[:0]
	c.FrontWalls = c.FrontWalls[:0]
	c.Objs.EachInRect(rect, c.nox_xxx_spriteAddQueue_475560_draw)
}

func (c *Client) nox_xxx_spriteAddQueue_475560_draw(dr *client.Drawable) {
	if spriteBackWallQueueNative4756E0(dr) {
		c.DrawableList2 = append(c.DrawableList2, dr)
		return
	}
	if spriteFrontQueueNative475740(dr) {
		c.DrawableList3 = append(c.DrawableList3, dr)
		return
	}
	if spriteOverlayQueueNative4757A0(dr) {
		c.DrawableList4 = append(c.DrawableList4, dr)
		return
	}
	if spriteWorldQueueNative4757D0(dr) {
		if legacy.Get_nox_client_fadeObjects_80836() != 0 || dr == c.ClientPlayerUnit() || c.DrawableInSight_4984B0(dr) {
			if dr.Field_122 == 0 {
				if c.DrawableInSight_4984B0(dr) {
					dr.Field_121 = 1
					dr.Field_120 = 0
				} else {
					if dr.Field_121 == 0 || (dr.ObjClass&0x6 != 0) {
						return
					}
					dr.Field_120 = 1
				}
			}
			if (dr.Field_120 != 0 || dr.Field_122 != 0) && (c.srv.Frame()-dr.Field_85) > c.srv.TickRate() {
				dr.Field_120 = 0
			} else {
				c.DrawableQueue = append(c.DrawableQueue, dr)
			}
		}
	}
}

func spriteBackWallQueueNative4756E0(dr *client.Drawable) bool {
	if dr == nil || dr.DrawFuncPtr == nil {
		return false
	}
	staticDraw := dr.DrawFuncPtr == legacy.Get_nox_thing_static_draw() || dr.DrawFuncPtr == legacy.Get_nox_thing_static_random_draw()
	return client.DrawableBackWallQueue(dr, staticDraw)
}

func spriteFrontQueueNative475740(dr *client.Drawable) bool {
	if dr == nil || dr.DrawFuncPtr == nil {
		return false
	}
	flags := uint32(dr.ObjFlags)
	if flags&0x1000 != 0 || flags&1 == 0 {
		return false
	}
	staticDraw := dr.DrawFuncPtr == legacy.Get_nox_thing_static_draw() || dr.DrawFuncPtr == legacy.Get_nox_thing_static_random_draw()
	return client.DrawableFrontQueue(dr, staticDraw)
}

func spriteOverlayQueueNative4757A0(dr *client.Drawable) bool {
	return client.DrawableOverlayQueue(dr)
}

func spriteWorldQueueNative4757D0(dr *client.Drawable) bool {
	return client.DrawableWorldQueue(dr)
}

func (c *Client) nox_xxx_drawAllMB_475810_draw_A(vp *noxrender.Viewport) {
	if *memmap.PtrUint32(0x5D4594, 1096448) == 0 {
		*memmap.PtrUint32(0x5D4594, 1096448) = uint32(c.Things.IndByID("Crown"))
	}
	c.sub_477F80()
	*memmap.PtrUint32(0x973F18, 68) = 0
	r := c.r
	if vp.Screen.Min.X != 0 {
		c.GUI.ValXXX = 1
		x := vp.Screen.Max.X + 1
		y := vp.Screen.Max.Y
		r.SetRectFullScreen()
		if c.GUI.ValYYY != 0 {
			rect := r.PixBufferRect()
			cl := color.Black
			r.DrawRectFilledOpaque(0, 0, rect.Dx(), vp.Screen.Min.Y, cl)
			r.DrawRectFilledOpaque(0, y, rect.Dx(), rect.Dy()-y, cl)
			r.DrawRectFilledOpaque(0, vp.Screen.Min.Y, vp.Screen.Min.X, y-vp.Screen.Min.Y, cl)
			r.DrawRectFilledOpaque(x, vp.Screen.Min.Y, rect.Dx()-x, y-vp.Screen.Min.Y, cl)
			c.GUI.ValYYY = 0
		}
		r.DrawBorder(vp.Screen.Min.X-2, vp.Screen.Min.Y-2, x-vp.Screen.Min.X+4, y-vp.Screen.Min.Y+4, nox_color_gray2)
	} else {
		c.GUI.ValXXX = 0
	}
	r.setClipRects(vp.Screen.Min, vp.Size)
}

const (
	dword_587000_142328 = 0x40000
	dword_587000_142316 = 0x40000
)

func (c *Client) drawableUpdateLight(dr *client.Drawable) bool {
	if dr.HasEnchant(server.ENCHANT_INVULNERABLE) {
		dr.SetLightColor(128, 128, 255)
		dr.SetLightIntensity(300.0)
		return true
	} else if dr.HasEnchant(server.ENCHANT_LIGHT) || dr == c.ClientPlayerUnit() && sub_467430()&8 != 0 {
		dr.SetLightColor(255, 255, 255)
		dr.SetLightIntensity(200.0)
		return true
	} else if dr.Class()&0x2 == 0 || dr.Class()&0x80000 != 0 {
		return false
	} else if dr.AnimInd == 10 {
		dr.SetLightIntensity(0.0)
		return true
	}
	dr.SetLightColor(255, 255, 255)
	if dr.SubClass()&0x1 != 0 {
		dr.SetLightIntensity(25.0)
	} else if dr.SubClass()&0x2 != 0 {
		dr.SetLightIntensity(35.0)
	} else if dr.SubClass()&0x4 != 0 {
		dr.SetLightIntensity(45.0)
	}
	return true
}

func (c *Client) nox_xxx_cliLight16_469140(dr *client.Drawable) {
	if !(c.drawableUpdateLight(dr) || dr.Class()&0x80000 != 0 && dr.Flags()&0x1000000 != 0 && dr.LightIntensityRad > 0 && dr.Flags()&0x4 != 0) {
		return
	}
	if !(legacy.Nox_xxx_get_57AF20() == 0 || dr == c.ClientPlayerUnit() || dr.DrawFuncPtr == legacy.Get_nox_thing_glow_orb_draw()) {
		return
	}
	intens := int(dr.LightIntensityU16)
	rad := int(dr.LightIntensityRad)
	if dr.Flags()&0x20000000 != 0 {
		intens += c.srv.Rand.Other.Int(0, int(dr.LightIntensityU16)>>18) << 16
		rad = client.LightRadius(float32(intens) / 0x10000)
	}
	if intens <= int(lightMinIntensity*0x10000) {
		return
	}
	intens2 := intens
	if max := int(memmap.Int32(0x587000, 142320)); intens2 > max {
		intens2 = max
	}
	pos := dr.Pos()
	xx := pos.X - c.tiles.noxTilesGpx
	yy := pos.Y - c.tiles.noxTilesGpy
	a4 := image.Pt(xx, yy)
	if dr.Field_42 == 0xFFFF {
		dlimit := rad * rad

		xmin := (xx - rad) / common.GridStep
		if xmin < 0 {
			xmin = 0
		}

		xmax := (xx + rad) / common.GridStep
		if xmax > lightGridW-1 {
			xmax = lightGridW - 1
		}

		ymin := (yy - rad) / common.GridStep
		if ymin < 0 {
			ymin = 0
		}

		ymax := (yy + rad) / common.GridStep
		if ymax > lightGridH-1 {
			ymax = lightGridH - 1
		}

		v36 := (intens >> 16) * (intens >> 16)
		for y := ymin; y <= ymax; y++ {
			dy := yy - common.GridStep*y
			dy2 := dy * dy
			for x := xmin; x <= xmax; x++ {
				dx := xx - common.GridStep*x
				dx2 := dx * dx
				if dist := dx2 + dy2; dist <= dlimit {
					intens3 := sub_4C1C70(intens2+dword_587000_142328, 66*dist*int(memmap.Uint32(0x587000, 142324))/v36+0x10000)
					if intens3 > dword_587000_142328 {
						c.sub_4695E0(x, y, dr.LightColor, 8*(intens3-dword_587000_142328), dr.Field_43 != 0)
					}
					xx = a4.X
					yy = a4.Y
				}
			}
		}
	} else {
		a1 := image.Pt(
			(xx<<16)/common.GridStep,
			(yy<<16)/common.GridStep,
		)
		v19 := (rad << 16) / common.GridStep
		v22 := sub_4C1C60(v19, 16*int(memmap.Uint32(0x85B3FC, 12260+4*uintptr(uint16(dr.LightDir+0x4000)>>4))))
		v23 := sub_4C1C60(v19, 16*int(memmap.Uint32(0x85B3FC, 12260+4*uintptr(uint16(dr.LightDir)>>4))))

		v22b := uint16(dr.LightDir) + uint16(dr.LightPenumbra)
		a3 := a1.Add(image.Pt(v22, v23))
		v44 := sub_4C1C60(v19, 16*int(memmap.Uint32(0x85B3FC, 12260+4*uintptr((v22b+0x4000)>>4))))
		v24 := sub_4C1C60(v19, 16*int(memmap.Uint32(0x85B3FC, 12260+4*uintptr(v22b>>4))))

		v22b = uint16(dr.LightDir) + uint16(dr.LightPenumbra)
		a2 := a1.Add(image.Pt(v44, v24))
		v45 := sub_4C1C60(v19, 16*int(memmap.Uint32(0x85B3FC, 12260+4*uintptr((v22b+0x4000)>>4))))
		v25 := sub_4C1C60(v19, 16*int(memmap.Uint32(0x85B3FC, 12260+4*uintptr(v22b>>4))))

		v42 := a1.Add(image.Pt(v45, v25))
		c.sub_4696B0(a1, a2, a3, a4, intens, dr.LightColor)
		c.sub_4696B0(a1, a3, v42, a4, intens, dr.LightColor)
	}
}

func sub_4C1C60(a1, a2 int) int {
	return int((int64(a1) * int64(a2)) >> 16)
}

func (c *Client) sub_4695E0(a1, a2 int, pcl noxrender.RGB, a4 int, flip bool) {
	v5 := a4
	if flip {
		v5 = -a4
	}
	v6 := sub_4C1C60(v5, pcl.R) << 8
	v7 := sub_4C1C60(v5, pcl.G) << 8
	v8 := sub_4C1C60(v5, pcl.B) << 8

	ptr := &c.tiles.nox_arr2_853BC0[a1][a2]

	var res noxrender.RGB
	res.R = v6 + ptr.R
	res.G = v7 + ptr.G
	res.B = v8 + ptr.B

	if res.R <= 0xFF0000 {
		if res.R < 0 {
			res.R = 0
		}
	} else {
		res.R = 0xFF0000
	}
	if res.G <= 0xFF0000 {
		if res.G < 0 {
			res.G = 0
		}
	} else {
		res.G = 0xFF0000
	}
	if res.B <= 0xFF0000 {
		if res.B < 0 {
			res.B = 0
		}
	} else {
		res.B = 0xFF0000
	}
	*ptr = res
	c.tiles.dirtyLightCols[a1] = true
}

func (c *Client) nox_xxx_tileDrawMB_481C20(vp *noxrender.Viewport) {
	legacy.Inc_nox_xxx_waypointCounterMB_587000_154948()
	dp := vp.ToWorldPos(image.Pt(0, 0))
	if !nox_client_texturedFloors_154956 && legacy.Get_dword_5d4594_1193156() == 1 {
		nox_client_texturedFloors2_154960 = false
		nox_client_texturedFloors_154956 = true
		nox_xxx_tileSetDrawFn_481420()
	}
	if legacy.Get_dword_5d4594_1193156() == 1 && !nox_client_texturedFloors2_154960 && c.srv.Frame()%30 == 0 && legacy.Nox_xxx_tileCheckRedrawMB_482570(vp) == 0 {
		legacy.Set_dword_5d4594_1193156(0)
		nox_client_texturedFloors_154956 = nox_client_texturedFloors2_154960
		nox_xxx_tileSetDrawFn_481420()
	}
	legacy.BeginFloorFrame(vp)
	defer legacy.EndFloorFrame()
	if nox_client_texturedFloors_154956 {
		c.nox_xxx_tileDrawMB_481C20_C_textured(vp, dp)
	} else {
		c.nox_xxx_tileDrawMB_481C20_C_solid(vp, dp)
	}
}

func (c *Client) SightScanlineIntersects_4C5630(left int, right int, row int) int {
	if row < 0 || row >= len(c.tiles.sightScanlineCrossingCounts_956A00) { // TODO: figure out why overflow happens on high-res
		return 0
	}
	crossingCount := c.tiles.sightScanlineCrossingCounts_956A00[row]
	if crossingCount <= 0 {
		return 0
	}
	scanline := &c.tiles.sightScanlineCrossings_957820[row]
	for i := 0; i < crossingCount; i += 2 {
		if left <= scanline.crossings[i+1] && right >= scanline.crossings[i+0] {
			return 1
		}
	}
	return 0
}

func (c *Client) insertSightScanlineCrossing_4C5430(x int, row int) {
	if row < 0 || row >= len(c.tiles.sightScanlineCrossingCounts_956A00) {
		return
	}
	crossingCount := c.tiles.sightScanlineCrossingCounts_956A00[row]
	if crossingCount >= 32 {
		return
	}
	insertIndex := 0
	if crossingCount > 0 {
		scanline := &c.tiles.sightScanlineCrossings_957820[row]
		for ; insertIndex < crossingCount; insertIndex++ {
			if x < scanline.crossings[insertIndex] {
				break
			}
		}
	}
	if insertIndex != crossingCount && crossingCount-1 >= insertIndex {
		for shift := crossingCount - insertIndex; shift != 0; shift-- {
			c.tiles.sightScanlineCrossings_957820[row].crossings[shift+insertIndex] = c.tiles.sightScanlineCrossings_957820[row].crossings[shift+insertIndex-1]
		}
	}
	c.tiles.sightScanlineCrossingCounts_956A00[row] = crossingCount + 1
	c.tiles.sightScanlineCrossings_957820[row].crossings[insertIndex] = x
	if row < c.tiles.sightFirstScanline_9569EC {
		c.tiles.sightFirstScanline_9569EC = row
	}
	if row > c.tiles.sightLastScanline_973A20 {
		c.tiles.sightLastScanline_973A20 = row
	}
}

func (c *Client) buildSightScanlines_4C52E0(points []image.Point) {
	c.tiles.sightScanlineCrossingCounts_956A00 = [noxMaxHeight + 150]int{}
	c.tiles.sightFirstScanline_9569EC = nox_win_height
	c.tiles.sightLastScanline_973A20 = 0
	for i := range points {
		startX := points[i].X
		startY := points[i].Y
		var endX, endY int
		if i == len(points)-1 {
			endX = points[0].X
			endY = points[0].Y
		} else {
			endX = points[i+1].X
			endY = points[i+1].Y
		}
		if startY == endY {
			continue
		}
		if startX == endX {
			if endY < startY {
				for ; endY < startY; endY++ {
					c.insertSightScanlineCrossing_4C5430(startX, endY)
				}
			} else if endY > startY {
				for ; startY < endY; startY++ {
					c.insertSightScanlineCrossing_4C5430(startX, startY)
				}
			}
			continue
		}
		var (
			scanX  int
			scanY  int
			finalY int
			xStep  int
		)
		if startY <= endY {
			scanX = startX
			scanY = startY
			finalY = endY
			if endX <= startX {
				xStep = -1
			} else {
				xStep = 1
			}
		} else {
			scanX = endX
			scanY = endY
			finalY = startY
			if endX <= startX {
				xStep = 1
			} else {
				xStep = -1
			}
		}
		if scanY >= finalY {
			continue
		}
		errorAccum := 0
		height := finalY - scanY
		var width int
		if endX-startX >= 0 {
			width = endX - startX
		} else {
			width = startX - endX
		}
		for ; scanY < finalY; scanY++ {
			c.insertSightScanlineCrossing_4C5430(scanX, scanY)
			errorAccum += width
			for ; errorAccum >= height; scanX += xStep {
				errorAccum -= height
			}
		}
	}
}

func (c *Client) ClipWallSegment(from, to image.Point, left, right int) (int, int, bool) {
	visible := c.ClipWallSegmentToSight_4C42A0(from, to, &left, &right) != 0
	return left, right, visible
}

func (c *Client) ClipWallSegmentToSight_4C42A0(start, end image.Point, left *int, right *int) int32 {
	startY := start.Y
	endY := end.Y
	if startY == endY {
		if startY < 0 || startY >= len(c.tiles.sightScanlineCrossingCounts_956A00) || c.tiles.sightScanlineCrossingCounts_956A00[startY] == 0 {
			return 0
		}
		startX := start.X
		endX := end.X
		var (
			segmentLeft      float32
			segmentRightWide float64
		)
		if start.X > endX {
			segmentLeft = float32(float64(endX))
			segmentRightWide = float64(startX)
		} else {
			segmentLeft = float32(float64(startX))
			segmentRightWide = float64(endX)
		}
		segmentRight := float32(segmentRightWide)
		if startY < 0 {
			return 0
		}
		if startY >= nox_win_height {
			startY = nox_win_height - 1
		}
		if float64(segmentLeft) < 0.0 {
			segmentLeft = 0.0
		}
		screenWidth := float64(nox_win_width)
		if float64(segmentLeft) > screenWidth {
			segmentLeft = float32(screenWidth)
		}
		crossingCount := c.tiles.sightScanlineCrossingCounts_956A00[startY]
		for crossingIndex := 0; crossingIndex < crossingCount; crossingIndex += 2 {
			span := c.tiles.sightScanlineCrossings_957820[startY].crossings[crossingIndex : crossingIndex+2]
			spanLeft := span[0]
			spanRight := span[1]
			if float64(span[0]) > float64(segmentLeft) {
				if *left < spanLeft {
					*left = spanLeft
				}
				if float64(spanRight) < float64(segmentRight) && *right > spanRight {
					*right = spanRight
				}
				return 1
			}
			if float64(segmentLeft) <= float64(spanRight) && float64(segmentRight) > float64(spanRight) {
				if *right > spanRight {
					*right = spanRight
				}
				return 1
			}
			if float64(segmentRight) <= float64(spanRight) {
				return 1
			}
		}
		*right = 0
		return 1
	}
	startX := start.X
	endX := end.X
	var (
		entryY         int
		exitY          int
		originalEntryY int
		entryX         float32
		exitXWide      float64
	)
	if start.X > endX {
		entryY = endY
		exitY = start.Y
		originalEntryY = endY
		entryX = float32(float64(endX))
		exitXWide = float64(startX)
	} else {
		entryY = start.Y
		exitY = endY
		originalEntryY = start.Y
		entryX = float32(float64(startX))
		exitXWide = float64(endX)
	}
	exitX := float32(exitXWide)
	height := exitY - entryY
	originalHeight := exitY - entryY
	var yStep int
	if exitY-entryY >= 0 {
		yStep = 1
	} else {
		height = entryY - exitY
		originalHeight = entryY - exitY
		yStep = -1
	}
	xStep := float32(float64(exitX-entryX) / float64(originalHeight))
	screenHeight := nox_win_height
	if entryY < 0 {
		entryY = 0
		entryX = float32(float64(entryX) - float64(originalEntryY)*float64(xStep))
	} else if entryY >= nox_win_height {
		if exitY >= nox_win_height {
			return 0
		}
		rowsBelowScreen := entryY - nox_win_height + 1
		entryY = nox_win_height - 1
		entryX = float32(float64(rowsBelowScreen)*float64(xStep) + float64(entryX))
		if *left < int(entryX) {
			*left = int(entryX)
		}
	}
	if exitY >= 0 {
		if exitY >= screenHeight {
			clippedHeight := screenHeight - exitY + height - 1
			exitX = float32(float64(clippedHeight)*float64(xStep) + float64(entryX))
			if *right > int(exitX) {
				*right = int(exitX)
			}
			height = clippedHeight
		}
	} else {
		height += exitY
	}
	if float64(entryX) < 0.0 {
		entryX = 0.0
		entryY -= int(0.0)
	}
	if float64(exitX) > float64(nox_win_width) {
		height -= int(float32(float64(exitX) - float64(nox_win_width)))
	}
	entryCrossingCount := c.tiles.sightScanlineCrossingCounts_956A00[entryY]

	startsOutsideSight := true
	for i := 0; i < entryCrossingCount; i += 2 {
		entrySpan := c.tiles.sightScanlineCrossings_957820[entryY].crossings[i : i+2]
		if !(float64(entrySpan[0]) > float64(entryX) || float64(entrySpan[1]+2) < float64(entryX)) {
			startsOutsideSight = false
			break
		}
	}
	nextRow := yStep + entryY
	rowsLeft := height - 1
	sampleX := xStep + entryX
	if startsOutsideSight {
		if rowsLeft == 0 {
			return 0
		}
		if rowsLeft > 0 {
		findVisibleStart:
			for {
				if n := c.tiles.sightScanlineCrossingCounts_956A00[nextRow]; n > 0 {
					for j := 0; j < n; j += 2 {
						candidateSpan := c.tiles.sightScanlineCrossings_957820[nextRow].crossings[j : j+2]
						if float64(candidateSpan[0]) <= float64(sampleX) && float64(candidateSpan[1]+2) >= float64(sampleX) {
							if *left < int(sampleX)-1 {
								*left = int(sampleX) - 1
							}
							break findVisibleStart
						}
					}
				}
				nextRow += yStep
				sampleX = xStep + sampleX
				rowsLeft--
				if rowsLeft == 0 {
					return 0
				} else if rowsLeft < 0 {
					break
				}
			}
		}
	}
	if rowsLeft <= 0 {
		return 1
	}
	row := nextRow
	for {
		rowCrossingCount := c.tiles.sightScanlineCrossingCounts_956A00[row]
		if rowCrossingCount <= 0 {
			if *right > int(sampleX) {
				*right = int(sampleX)
			}
			return 1
		}
		remainingCrossings := c.tiles.sightScanlineCrossings_957820[row].crossings[:]
		for crossingOffset := 0; ; {
			if float64(remainingCrossings[0]) <= float64(sampleX) && float64(remainingCrossings[1]+2) >= float64(sampleX) {
				break
			}
			crossingOffset += 2
			remainingCrossings = remainingCrossings[2:]
			if crossingOffset >= rowCrossingCount {
				if *right > int(sampleX) {
					*right = int(sampleX)
				}
				return 1
			}
		}
		rowsLeft--
		row += yStep
		sampleX = xStep + sampleX
		if rowsLeft <= 0 {
			return 1
		}
	}
}

func (c *Client) nox_xxx_tileDrawMB_481C20_C_solid(vp *noxrender.Viewport, dp image.Point) {
	c.sub4745F0(vp)
	y := c.tiles.sightFirstScanline_9569EC
	if y >= c.tiles.sightLastScanline_973A20 {
		return
	}
	v67_4 := dp.Y + y
	v78a := c.tiles.sightScanlineCrossings_957820[y:]
	for y < c.tiles.sightLastScanline_973A20 {
		it := v78a[0].crossings[:]
		v36 := c.tiles.sightScanlineCrossingCounts_956A00[y]
		pixrow := noxPixBuffer.img.Row(y)
		if v36 > 0 {
			for j := (v36 + 1) / 2; j != 0; j-- {
				v37 := it[0]
				sz := it[1] - it[0]
				it = it[2:]
				v39i := (c.tiles.dword_5d4594_3798804/2)*(v67_4+int(legacy.Get_dword_5d4594_3798840())-int(legacy.Get_dword_5d4594_3798824())) + (v37 + dp.X + int(legacy.Get_dword_5d4594_3798836()) - int(legacy.Get_dword_5d4594_3798820()))
				if v39i >= len(c.tiles.noxTileBuf) {
					v39i -= len(c.tiles.noxTileBuf)
				}
				src := c.tiles.noxTileBuf[v39i:]
				dst := pixrow[v37:]
				if sz < len(c.tiles.noxTileBuf) {
					copy(dst[:sz], src[:sz])
				} else {
					n1 := len(c.tiles.noxTileBuf) - v39i
					copy(dst[:n1], src[:n1])
					src = c.tiles.noxTileBuf[:]
					n2 := sz - n1
					copy(dst[n1:n1+n2], src[:n2])
				}
			}
		}
		y++
		v78a = v78a[1:]
		v67_4++
	}
}

func (c *Client) nox_xxx_tileDrawMB_481C20_C_textured(vp *noxrender.Viewport, dp image.Point) {
	r := c.r

	sy := c.tiles.sightFirstScanline_9569EC
	ymax := c.tiles.sightLastScanline_973A20
	gpx := c.tiles.noxTilesGpx
	gpy := c.tiles.noxTilesGpy
	var v67 image.Point
	v67.Y = dp.Y + sy
	c.sub4745F0(vp)
	softLights := !noxflags.HasEngine(noxflags.EngineNoSoftLights)
	if softLights {
		for i := range c.tiles.nox_arr_84EB20 {
			c.tiles.nox_arr_84EB20[i].Y = -1
		}
	}
	var v66 image.Point
	v66.Y = (v67.Y - gpy) / common.GridStep
	v78 := v67.Y - common.GridStep*v66.Y - gpy
	pix := r.PixBuffer()
	highRes := legacy.Get_nox_client_highResFloors_154952() != 0
	for yy := sy; yy < ymax; yy++ {
		src := c.tiles.sightScanlineCrossings_957820[yy:]
		if v78 == common.GridStep {
			v78 = 0
			v66.Y++
		}
		cur := &src[0]
		vv := c.tiles.sightScanlineCrossingCounts_956A00[yy]
		if highRes || v67.Y&1 == 0 || yy == 0 {
			// high-res or each second row on low-res
			if vv > 0 {
				it := cur.crossings[:]
				for jj := 0; jj < (vv+1)/2; jj++ {
					v1 := int(it[0])
					v2 := int(it[1])
					it = it[2:]

					v67.X = v1 + dp.X
					v66.X = (v1 + dp.X - gpx) / common.GridStep
					if softLights {
						for col, x := v66.X, gpx+common.GridStep*v66.X; x < v2+dp.X+common.GridStep; col, x = col+1, x+common.GridStep {
							if c.tiles.nox_arr_84EB20[col].Y != v66.Y {
								c.noxTileUpdateLightXxx(image.Pt(col, v66.Y))
							}
						}
					}
					ind := pix.PixOffset(v1, yy)
					v66.X = c.noxTileDrawTextured(v67, v66.X, v78, v2-v1, pix.Pix[ind:])
				}
			}
		} else {
			// low-res floors basically skip each second row (interlacing) and then duplicate result from the first row
			if vv > 0 {
				it := cur.crossings[:]
				for jj := (vv + 1) / 2; jj != 0; jj-- {
					v1 := it[0]
					v2 := it[1]
					it = it[2:]

					ind := pix.PixOffset(v1, yy)
					ind2 := pix.PixOffset(v1, yy-1)
					copy(pix.Pix[ind:], pix.Pix[ind2:ind2+(v2-v1)])
				}
			}
		}
		v78++
		v67.Y++
	}
}

func (c *Client) noxTileDrawTextured(a1 image.Point, a2 int, a3, sz int, dst []uint16) int {
	buf := c.tiles.noxTileBuf

	bi := (c.tiles.dword_5d4594_3798804/2)*(int(legacy.Get_dword_5d4594_3798840())+a1.Y-int(legacy.Get_dword_5d4594_3798824())) + (int(legacy.Get_dword_5d4594_3798836()) + a1.X - int(legacy.Get_dword_5d4594_3798820()))
	if bi >= len(buf) {
		bi -= len(buf)
	}
	if noxflags.HasEngine(noxflags.EngineNoSoftLights) {
		if bi+sz < len(buf) {
			copy(dst[:sz], buf[bi:bi+sz])
		} else {
			sz1 := len(buf) - bi
			sz2 := sz - sz1
			copy(dst[:sz1], buf[bi:bi+sz1])
			copy(dst[sz1:sz1+sz2], buf[:sz2])
		}
		return a2
	}
	mul := a1.X - common.GridStep*a2 - c.tiles.noxTilesGpx
	c1 := c.tiles.nox_arr_84EB20[a2].Cl[a3]
	c2 := c.tiles.nox_arr_84EB20[a2+1].Cl[a3]
	lr := c.tiles.nox_light_8529A0[255+(c2.R-c1.R)>>8]
	lg := c.tiles.nox_light_8529A0[255+(c2.G-c1.G)>>8]
	lb := c.tiles.nox_light_8529A0[255+(c2.B-c1.B)>>8]
	var csz int
	if mul <= 0 {
		csz = common.GridStep
	} else {
		c1.R += mul * lr
		c1.G += mul * lg
		c1.B += mul * lb
		csz = common.GridStep - mul
	}
	if csz > sz {
		csz = sz
	}
	if uint(bi) >= uint(len(buf)) {
		bi %= len(buf)
	}
	for {
		red, green, blue := uint32(c1.R), uint32(c1.G), uint32(c1.B)
		dr, dg, db := uint32(lr), uint32(lg), uint32(lb)
		// Only split the lit span when the source reaches the end of the
		// tile buffer. Carry the same light gradient through the wrap.
		for span := dst[:csz]; len(span) > 0; {
			width := min(len(span), len(buf)-bi)
			out := span[:width]
			in := buf[bi : bi+width]
			if dr|dg|db == 0 {
				for i, cl := range in {
					out[i] = noxrender.ShadeRGB555(cl, red, green, blue)
				}
			} else {
				for i, cl := range in {
					out[i] = noxrender.ShadeRGB555(cl, red, green, blue)
					red += dr
					green += dg
					blue += db
				}
			}
			span = span[width:]
			bi += width
			if bi == len(buf) {
				bi = 0
			}
		}
		dst = dst[csz:]
		sz -= csz
		if sz <= 0 {
			break
		}
		csz = common.GridStep
		if sz < common.GridStep {
			csz = sz
		}
		a2++
		c1 = c.tiles.nox_arr_84EB20[a2].Cl[a3]
		c2 = c.tiles.nox_arr_84EB20[a2+1].Cl[a3]
		lr = c.tiles.nox_light_8529A0[255+(c2.R-c1.R)>>8]
		lg = c.tiles.nox_light_8529A0[255+(c2.G-c1.G)>>8]
		lb = c.tiles.nox_light_8529A0[255+(c2.B-c1.B)>>8]
	}
	return a2
}

func (c *Client) sub_4696B0(a1, a2, a3, a4 image.Point, a5 int, pcl noxrender.RGB) {
	var v8, v9, v10 image.Point
	if a1.Y > a2.Y {
		if a2.Y <= a3.Y {
			v9 = a2
			v10 = a3
			v8 = a1
		} else {
			v9 = a3
			v10 = a1
			v8 = a2
		}
	} else {
		if a1.Y <= a3.Y {
			v9 = a1
			v10 = a2
			v8 = a3
		} else {
			v9 = a3
			v10 = a1
			v8 = a2
		}
	}
	var v13, v14, v15 [2 * common.GridStep]int
	sub_484DC0(v9, v10, v15[:])
	sub_484DC0(v9, v8, v14[:])
	c.sub_4697C0(v15[:], v14[:], a4, a5, pcl)
	if v10.Y < v8.Y {
		sub_484DC0(v10, v8, v13[:])
		c.sub_4697C0(v13[:], v14[:], a4, a5, pcl)
	} else if v10.Y > v8.Y {
		sub_484DC0(v8, v10, v13[:])
		c.sub_4697C0(v15[:], v13[:], a4, a5, pcl)
	}
}

func (c *Client) sub_4697C0(a1, a2 []int, a3 image.Point, a4 int, pcl noxrender.RGB) {
	v0 := a1[0]
	v7 := a1[0] + a1[1]
	if a1[0] < a2[0] {
		v0 = a2[0]
	}
	if v7 > a2[1]+a2[0] {
		v7 = a2[1] + a2[0]
	}
	if v7-v0 <= 1 {
		return
	}
	v23 := a4
	if max := int(memmap.Int32(0x587000, 142308)); v23 > max {
		v23 = max
	}
	if v0 >= v7 {
		return
	}
	v21 := (a4 >> 16) * (a4 >> 16)
	v8 := common.GridStep*v0 - a3.Y
	v12 := dword_587000_142316
	for ii := v0; ii < v7; ii++ {
		v10 := &a2[ii+2]
		v13 := a1[ii+2]
		v14 := common.GridStep*v13 - a3.X
		if v13 < *v10 {
			v16 := v8 * v8
			for jj := v13; jj < *v10; jj++ {
				v17 := sub_4C1C70(v12+v23, 66*int(memmap.Uint32(0x587000, 142312))*(v16+v14*v14)/v21+0x10000)
				v12 = dword_587000_142316
				if v17 > dword_587000_142316 {
					c.sub_4695E0(jj, ii, pcl, 8*(v17-dword_587000_142316), false)
					v12 = dword_587000_142316
				}
				v14 += common.GridStep
			}
		}
		v0 = v7
		v8 += common.GridStep
	}
}

func sub_484DC0(a1, a2 image.Point, a3 []int) {
	a3[0] = (a1.Y + 0x8000) >> 16
	a3[1] = ((a2.Y + 0x8000) >> 16) - a3[0] + 1
	if a3[1] <= 0 {
		return
	}
	dn := (a2.X - a1.X) / a3[1]
	v6 := a3[0] + a3[1]
	if int(a3[0]) < 0 {
		a3[0] = 0
		a3[1] = v6
	}
	if v6 > 44 {
		a3[1] += 44 - v6
		v6 = 44
	}
	v7 := a3[0]
	if v7 >= v6 {
		return
	}
	v8 := a1.X + 0x8000
	v9 := a3[v7+2:]
	for v10 := v6 - v7; v10 != 0; v10-- {
		v9[0] = v8 >> 16
		if v8>>16 < 0 {
			v9[0] = 0
		}
		if v9[0] >= 56 {
			v9[0] = 55
		}
		v8 += dn
		v9 = v9[1:]
	}
}

func sub_4C1C70(a1, a2 int) int {
	return int((uint64(a1) << 16) / uint64(a2))
}
