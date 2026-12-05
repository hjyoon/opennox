//go:build !server

package opennox

import (
	"image"
	"image/color"
	"math"
	"slices"
	"sort"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const (
	sceneViewportRefitPendingOffset_59BEF0 = 0x59BEF0 - 0x587000 // GAME.EXE 0043618E refits the viewport and 00436538 clears the request.
	sceneClockResetIntervalMSOffset_59BEF4 = 0x59BEF4 - 0x587000 // GAME.EXE 0043610E compares elapsed milliseconds with this interval.
	lastSceneDrawTicksOffset_69B358        = 0x69B358 - 0x5D4594 // GAME.EXE 00436199 and 004361AD store the two PE32 words.
	crownDrawableTypeIndexOffset_6E0094    = 0x6E0094 - 0x5D4594 // GAME.EXE 0047582F caches the Crown type index.
)

// Nox_drawable_find searches the cells around the world point for a visible
// drawable. GAME.EXE 0049ABF0 starts at PE32 file offset 0x09ABF0.
func (c *Client) Nox_drawable_find(worldPoint image.Point, radius int) *client.Drawable {
	minColumn := (worldPoint.X - radius) / client.DrawableSpatialCellSize
	if minColumn < 0 {
		minColumn = 0
	}
	minRow := (worldPoint.Y - radius) / client.DrawableSpatialCellSize
	if minRow < 0 {
		minRow = 0
	}
	maxColumn := (worldPoint.X + radius) / client.DrawableSpatialCellSize
	if maxColumn >= c.Objs.SpatialGridSide_7122B0 {
		maxColumn = c.Objs.SpatialGridSide_7122B0 - 1
	}
	maxRow := (worldPoint.Y + radius) / client.DrawableSpatialCellSize
	if maxRow >= c.Objs.SpatialGridSide_7122B0 {
		maxRow = c.Objs.SpatialGridSide_7122B0 - 1
	}
	var (
		nearest                *client.Drawable
		nearestDistanceSquared = -1
		radiusSquared          = radius * radius
	)
	for row := minRow; row <= maxRow; row++ {
		for column := minColumn; column <= maxColumn; column++ {
			for drawable := c.Objs.SpatialCells_7122AC[column][row]; drawable != nil; drawable = drawable.NextSpatialDrawable() {
				if !c.DrawableInSight_4984B0(drawable) {
					continue
				}
				delta := worldPoint.Sub(drawable.Pos())
				distanceSquared := delta.X*delta.X + delta.Y*delta.Y
				if distanceSquared >= radiusSquared {
					continue
				}
				if nearestDistanceSquared < 0 || distanceSquared < nearestDistanceSquared {
					nearestDistanceSquared = distanceSquared
					nearest = drawable
				}
			}
		}
	}
	return nearest
}

func (c *Client) drawPreFloorSprites_4745F0(vp *noxrender.Viewport) {
	for _, dr := range c.PreFloorDrawables {
		c.drawCreatureBackEffects_4746C0(vp, dr)
		if !c.DrawableInSight_4984B0(dr) {
			continue
		}
		dr.PreviouslyVisible = 1
		legacy.StampDrawableIntoFloor_476AE0(vp, dr)
		if dr.XStatus()&0x40 != 0 {
			legacy.DrawShinySpot_4C4F40(vp, dr)
		}
		c.drawCreatureFrontEffects_474E60(vp, dr)
		legacy.DrawDrawableTrails_495BB0(dr, vp)
		if noxflags.HasEngine(noxflags.EngineShowExtents) {
			nox_thing_debug_draw(vp, dr)
		}
		dr.OnVisibleSightBoundary = 0
		if dr.FadingFromSight == 0 && dr.HiddenByServer == 0 {
			dr.LastVisibleDrawFrame = c.srv.Frame()
		}
	}
	c.PreFloorDrawables = c.PreFloorDrawables[:0]
}

func (c *Client) runClientFrame_435F80() bool {
	if c.Inp == nil && noxflags.HasEngine(noxflags.EngineNoRendering) {
		return true
	}
	mouseScreenPos := c.Inp.GetMousePos()
	if isShutdownRequested() {
		startShutdown_446190()
	}
	if c.keyBindingsCheckActive() == 0 && !noxflags.HasGame(noxflags.GameRoundEnded) {
		nox_xxx_setContinueMenuOrHost_43DDD0(0)
		return false
	}
	legacy.SyncClientHUDVisibility_437100()
	if legacy.ShopWindowActive_478030() == 0 && inGameHUDHidden_477600() == 0 {
		legacy.PlayLowHealthHeartbeat_470DE0()
	}
	c.ctrl.processControlBindings_42D220(c.Inp)
	if c.frameCallbackActive_699144 {
		c.frameCallbackActive_699144 = false
	}
	legacy.UpdateCursorTargets_476FA0()
	if !c.clientSendInput(server.HostPlayerIndex) {
		return true
	}
	viewport := c.Viewport()
	mouseWorldPos := viewport.ToWorldPos(mouseScreenPos)
	if !c.clientSendInputMouse(server.HostPlayerIndex, mouseWorldPos) {
		return true
	}
	if !noxflags.HasGame(noxflags.GameHost) {
		c.Server.NetXfer.Update(c.Server.FrameTS())
	}
	if noxflags.HasGame(noxflags.GameHost) {
		legacy.ClearTransientRays_49C4B0()
		if c.nox_netlist_receiveCli_494E90() == 0 {
			return true
		}
	} else {
		processClientNetworkFrame_43CCA0()
	}
	c.updateClientDrawables_49BD70(viewport)
	legacy.AdvanceClientSpellGesture_49BBC0()
	legacy.UpdateCameraPolygonLightingAndAudio_421B80()
	if nox_client_isConnected() {
		legacy.Nox_xxx_cliToggleObsWindow_4357A0()
	}
	c.drawClientScene_436100()
	c.deleteOffscreenDrawables_49BB40()
	c.deleteExpiredDrawables_49BA70()
	c.maybeScreenshot()
	if memmap.Uint32(0x5D4594, legacy.ClientMOTDRequestedOffset_69E068) != 0 {
		legacy.ShowClientMOTD_4467F0()
	}
	if legacy.DeferredEscapeRequest_42EBA0() == 1 {
		legacy.SetDeferredEscapeRequest_42EB90(0)
		legacy.Nox_xxx_consoleEsc_49B7A0()
	}
	legacy.UpdateQuestGameOverCountdown_49B6E0()
	return !c.Objs.LoadError
}

func (c *Client) drawClientScene_436100() {
	c.Debug.DrawCnt++
	frameTicks := platformTicks()
	sceneClockReset := false
	if int(frameTicks-memmap.Uint64(0x5D4594, lastSceneDrawTicksOffset_69B358)) >= int(memmap.Int32(0x587000, sceneClockResetIntervalMSOffset_59BEF4)) {
		sceneClockReset = true
		nox_ticks_reset_416D40()
	}
	if !c.usesLocalHostPacing() && memmap.Uint32(0x587000, hostSceneSkipEnabledOffset_59BEDC) != 0 && !sceneClockReset &&
		noxflags.HasGame(noxflags.GameHost) && nox_ticks_getNext() < 0 && menuShellActive_69B5B0 == 0 &&
		!nox_xxx_checkGameFlagPause_413A50() && !noxflags.HasEngine(noxflags.EngineNoRendering) {
		noxflags.SetEngine(noxflags.EnginePause)
		return
	}
	noxflags.UnsetEngine(noxflags.EnginePause)
	*memmap.PtrUint64(0x5D4594, lastSceneDrawTicksOffset_69B358) = frameTicks
	*memmap.PtrUint32(0x5D4594, lastSceneDrawFrameOffset_69A920) = c.srv.Frame()
	viewport := c.Viewport()
	if memmap.Uint32(0x587000, sceneViewportRefitPendingOffset_59BEF0) != 0 {
		viewport.Size.Y = viewport.Size.X * nox_win_height / nox_win_width
		left := (nox_win_width - viewport.Size.X) / 2
		top := (nox_win_height - viewport.Size.Y) / 2
		viewport.Screen.Min.X = left
		viewport.Screen.Min.Y = top
		viewport.Screen.Max.X = left + viewport.Size.X - 1
		viewport.Screen.Max.Y = top + viewport.Size.Y - 1
	}
	legacy.SetViewportClipBounds_430B50(viewport.Screen.Min.X, viewport.Screen.Min.Y, viewport.Screen.Max.X, viewport.Screen.Max.Y)
	if localNetCode := legacy.ClientPlayerNetCode(); localNetCode != 0 {
		localDrawable := c.Objs.ByNetCodeDynamic(localNetCode)
		if localDrawable != nil {
			c.setClientPlayerUnit(localDrawable)
		} else {
			if c.Debug.DrawCnt%30 == 0 {
				c.Log.Error("cannot get player unit", "connected", nox_client_isConnected(), "netcode", localNetCode)
			}
		}
	}
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		legacy.DrawClientProgressOverlay_43625C()
	} else if c.ClientPlayerUnit() != nil && nox_client_isConnected() {
		c.drawWorldScene_475810(viewport)
		legacy.Nox_xxx_drawMinimapAndLines_4738E0()
	} else {
		c.r.ClearScreen(color.Black)
	}
	c.DrawPerfmon(noxPerfmon)
	if legacy.ClientMapDebugOverlayEnabled_69A914() != 0 {
		legacy.DrawClientMapDebugOverlay_436F50()
	}
	if noxflags.HasGame(noxflags.GameRoundEnded) {
		roundEndElapsedMS := platformTicks() - memmap.Uint64(0x5D4594, legacy.RoundEndDisplayStartTicksOffset_69A918)
		if roundEndElapsedMS > 10000 && !noxflags.HasGame(noxflags.GameHost) {
			noxflags.UnsetGame(noxflags.GameRoundEnded)
		}
	}
	if noxflags.HasGame(noxflags.GameRoundEnded) {
		legacy.DrawRoundEndOverlay_4363E8()
	}
	if memmap.Uint32(0x587000, sceneViewportRefitPendingOffset_59BEF0) != 0 {
		legacy.SetViewportClipBounds_430B50(0, 0, nox_win_width-1, nox_win_height-1)
		c.r.ClearScreen(color.Black)
		*memmap.PtrUint32(0x587000, sceneViewportRefitPendingOffset_59BEF0) = 0
	}
}

func (c *Client) updateVisibleLightGrid_468F80(vp *noxrender.Viewport) {
	const (
		originAlignment = 2 * common.GridStep
		originBias      = 11  // GAME.EXE 00468F94 and 00468FC1 align the viewport origin with this bias.
		searchMargin    = 100 // GAME.EXE 00469104 through 0046911D pad the drawable search bounds.
	)
	worldOrigin := vp.World.Min
	c.tiles.lightGridOriginX_85B7C8 = originAlignment*((worldOrigin.X+originBias)/originAlignment-1) - originBias
	c.tiles.lightGridOriginY_85B7CC = originAlignment*((worldOrigin.Y+originBias)/originAlignment-1) - originBias
	legacy.SetLightGridOriginX_85B7C8(c.tiles.lightGridOriginX_85B7C8)
	legacy.SetLightGridOriginY_85B7CC(c.tiles.lightGridOriginY_85B7CC)
	if noxflags.HasEngine(noxflags.EngineNoSoftLights) {
		c.tiles.resetLightGrid(noxrender.RGB{R: 255 << 16, G: 255 << 16, B: 255 << 16})
		return
	}
	cl := c.r.Data().GetLightColor()
	if legacy.PauseFXActive_57AF20() != 0 {
		cl = noxrender.RGB{R: 50, G: 50, B: 50}
	}
	c.tiles.resetLightGrid(noxrender.RGB{R: cl.R << 16, G: cl.G << 16, B: cl.B << 16})
	searchPadding := image.Pt(searchMargin, searchMargin)
	rect := image.Rectangle{
		Min: worldOrigin.Sub(searchPadding),
		Max: worldOrigin.Add(vp.Size).Add(searchPadding),
	}
	c.Objs.ForEachDrawableInRect_49AB00(rect, c.addDrawableLight_469140)
}

func (c *Client) drawWorldScene_475810(viewport *noxrender.Viewport) {
	renderer := c.r
	c.prepareWorldViewport_475810(viewport)
	if viewport.CameraShakeY < 0 {
		viewport.CameraShakeY = -1 - viewport.CameraShakeY
	} else if viewport.CameraShakeY > 0 {
		viewport.CameraShakeY = 1 - viewport.CameraShakeY
	}
	viewportWorldOffset_6E0080 = viewport.ToWorldPos(image.Pt(0, 0))
	firstTileColumn := int(viewport.World.Min.X) / common.GridStep
	firstTileRow := int(viewport.World.Min.Y) / common.GridStep
	c.DepthSortedWalls = c.DepthSortedWalls[:0]
	c.BuildSightPolygon_496150(viewport)
	c.drawSightMask_496150()
	worldDrawSuppressed := false
	if c.ClientPlayerUnit().HasEnchant(server.ENCHANT_BLINDED) || legacy.WorldDrawSuppressed_85B7C4() != 0 {
		worldDrawSuppressed = true
	}
	if legacy.Get_nox_client_gui_flag_1556112() != 0 || worldDrawSuppressed {
		renderer.ClearScreen(color.Black)
		renderer.SetFullRenderClip_437290()
		c.GUI.ViewportMarginsDirty_973F78 = 1
		return
	}
	if memmap.Uint32(0x5D4594, legacy.WorldWhiteFlashPendingOffset_6E00DC) != 0 {
		renderer.ClearScreen(color.White)
		*memmap.PtrUint32(0x5D4594, legacy.WorldWhiteFlashPendingOffset_6E00DC) = 0
		renderer.SetFullRenderClip_437290()
		c.GUI.ViewportMarginsDirty_973F78 = 1
		return
	}
	c.updateVisibleLightGrid_468F80(viewport)
	floorReady := legacy.CanDrawFloorAtViewportCenter_475A67(viewport) != 0
	c.applyMotionDrawQuality_4765F0(viewport)
	c.buildWorldDrawQueues_4754F0(viewport)
	if floorReady {
		c.drawFloor_481C20(viewport)
		c.drawOutsideSightScanlines_4C5500(viewport)
	} else {
		renderer.ClearScreen(color.Black)
	}
	c.drawPreWallSprites_475F10(viewport)
	c.queueWorldWalls_475810(viewport, firstTileColumn, firstTileRow)
	c.nox_client_drawBackWalls(viewport)
	c.drawOverlaySprites_475FE0(viewport)
	c.drawSelection_4773C0(viewport)
	c.drawDepthSortedWorld_475810(viewport)
	renderer.partfx.Draw()
	legacy.DrawSentryRays_4C5060(viewport)
	c.nox_client_maybeDrawFrontWalls(viewport)
	renderer.DrawFade(false)
	if noxflags.HasEngine(noxflags.EngineShowAI) {
		drawDebugAI_476270(viewport)
	}
	if c.Debug.ShowSight {
		c.DrawDebugSight(viewport)
	}
	c.updateAmbientLoopDrawables_45AB40()
	renderer.SetFullRenderClip_437290()
	*memmap.PtrUint32(0x973F18, legacy.RecordImagePositionOffset_973F5C) = 1
	c.restoreDrawQuality_476680()
}

func (c *Client) applyMotionDrawQuality_4765F0(vp *noxrender.Viewport) {
	c.savedHighResFloors_6E008C = legacy.Get_nox_client_highResFloors_154952()
	c.savedHighResFrontWalls_6E0090 = legacy.Get_nox_client_highResFrontWalls_80820()
	if dr := c.ClientPlayerUnit(); dr != nil && !lockHighResFloors_6F7A54 {
		animationIndex := dr.AnimationState
		if (animationIndex == server.PlayerAnimJump || animationIndex == server.PlayerAnimRun || animationIndex == server.PlayerAnimBerserkerCharge) &&
			(vp.World.Min.X-c.previousQualityViewX_6E0100 >= 4 || vp.World.Min.Y-c.previousQualityViewY_6E0104 >= 4) {
			legacy.Set_nox_client_highResFloors_154952(0)
			legacy.Set_nox_client_highResFrontWalls_80820(0)
		}
		c.previousQualityViewX_6E0100 = vp.World.Min.X
		c.previousQualityViewY_6E0104 = vp.World.Min.Y
	}
}

func (c *Client) restoreDrawQuality_476680() {
	legacy.Set_nox_client_highResFloors_154952(c.savedHighResFloors_6E008C)
	legacy.Set_nox_client_highResFrontWalls_80820(c.savedHighResFrontWalls_6E0090)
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

func (c *Client) queueWorldWalls_475810(vp *noxrender.Viewport, xmin, ymin int) { // nox_xxx_drawAllMB_475810_draw_C
	xend := xmin + vp.Size.X/common.GridStep + 3
	yend := ymin + vp.Size.Y/common.GridStep + 5
	c.srv.Walls.EachMapWallInGridRect(image.Rect(xmin, ymin, xend, yend), func(wl *server.Wall) {
		if c.srv.Walls.DefByInd(int(wl.TileIndex)).Flags&server.WallDefOmitFromRenderQueue != 0 {
			return
		}
		if wl.WallFlags.Has(wall.FlagFront) {
			c.FrontWalls = append(c.FrontWalls, wl)
		} else {
			c.BackWalls = append(c.BackWalls, wl)
		}
	})
}

func (c *Client) nox_client_drawBackWalls(vp *noxrender.Viewport) {
	for _, wall := range c.BackWalls {
		legacy.Nox_xxx_drawWalls_473C10(vp, wall)
	}
	c.BackWalls = c.BackWalls[:0]
}

func (c *Client) nox_client_maybeDrawFrontWalls(vp *noxrender.Viewport) { // nox_client_maybeDrawFrontWalls_475810_F
	if drawFrontWalls_59ABAC {
		for _, wl := range c.FrontWalls {
			legacy.Nox_xxx_drawWalls_473C10(vp, wl)
		}
	} else {
		for _, wl := range c.FrontWalls {
			wl.SightSegments = 0
			wl.WallFlags &^= server.WallFlagDrawThisPass | wall.FlagFront
		}
	}
	c.FrontWalls = c.FrontWalls[:0]
}

func (c *Client) drawPreWallSprites_475F10(vp *noxrender.Viewport) {
	for _, dr := range c.PreWallDrawables {
		c.drawCreatureBackEffects_4746C0(vp, dr)
		if !c.DrawableInSight_4984B0(dr) {
			continue
		}
		dr.PreviouslyVisible = 1
		c.callDrawableDraw4B6B80(dr, vp)
		if dr.XStatus()&0x40 != 0 {
			legacy.DrawShinySpot_4C4F40(vp, dr)
		}
		c.drawCreatureFrontEffects_474E60(vp, dr)
		legacy.DrawDrawableTrails_495BB0(dr, vp)
		if noxflags.HasEngine(noxflags.EngineShowExtents) {
			nox_thing_debug_draw(vp, dr)
		}
		dr.OnVisibleSightBoundary = 0
		if dr.FadingFromSight == 0 && dr.HiddenByServer == 0 {
			dr.LastVisibleDrawFrame = c.srv.Frame()
		}
	}
	c.PreWallDrawables = c.PreWallDrawables[:0]
}

func (c *Client) drawOverlaySprites_475FE0(vp *noxrender.Viewport) {
	for _, dr := range c.OverlayDrawables {
		if !c.DrawableInSight_4984B0(dr) {
			continue
		}
		dr.PreviouslyVisible = 1
		c.callDrawableDraw4B6B80(dr, vp)
		if noxflags.HasEngine(noxflags.EngineShowExtents) {
			nox_thing_debug_draw(vp, dr)
		}
		dr.OnVisibleSightBoundary = 0
		if dr.FadingFromSight == 0 && dr.HiddenByServer == 0 {
			dr.LastVisibleDrawFrame = c.srv.Frame()
		}
	}
	c.OverlayDrawables = c.OverlayDrawables[:0]
}

// doorDrawableDepth_4761B0 selects an end of the door according to which
// side the local player occupies. GAME.EXE uses the midpoint with no player.
func doorDrawableDepth_4761B0(door, localPlayer *client.Drawable) int32 {
	directionOffset := uintptr(door.AngleOrIdleState) * 8
	directionX := memmap.Int32(0x587000, client.DoorDirectionVectorsOffset_5B6E58+directionOffset)
	directionY := memmap.Int32(0x587000, client.DoorDirectionVectorsOffset_5B6E58+4+directionOffset)
	doorY := int32(door.PosVec.Y)
	if localPlayer == nil {
		return doorY + directionY/2
	}

	sideOfDoor := (int32(localPlayer.PosVec.Y)-doorY)*directionX -
		(int32(localPlayer.PosVec.X)-int32(door.PosVec.X))*directionY
	if directionX < 0 {
		sideOfDoor = -sideOfDoor
	}
	endY := doorY + directionY
	if sideOfDoor < 0 {
		if endY > doorY {
			return endY
		}
	} else if endY <= doorY {
		return endY
	}
	return doorY
}

// drawableDepthKey_476160 computes the key used by the original comparator
// at PE32 file offset 0x076160. It reads the signed elevation at 0047617A.
func drawableDepthKey_476160(drawable, localPlayer *client.Drawable) int32 {
	if !drawable.Class().Has(object.ClassDoor) {
		return int32(drawable.PosVec.Y) + int32(int16(drawable.Elevation))
	}
	return doorDrawableDepth_4761B0(drawable, localPlayer)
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
	objects, walls := c.DrawableQueue, c.DepthSortedWalls
	n := max(len(objects), len(walls))
	if n < 2 {
		return
	}
	c.drawDepths = slices.Grow(c.drawDepths[:0], n)[:n]
	if len(objects) > 1 {
		player := c.ClientPlayerUnit()
		for i, obj := range objects {
			c.drawDepths[i] = drawableDepthKey_476160(obj, player)
		}
		sort.Sort(drawDepthOrder[*client.Drawable]{items: objects, depths: c.drawDepths[:len(objects)]})
	}
	if len(walls) > 1 {
		for i, wall := range walls {
			c.drawDepths[i] = int32(legacy.WallDepthForPlayer_476080(wall.C()))
		}
		sort.Sort(drawDepthOrder[*server.Wall]{items: walls, depths: c.drawDepths[:len(walls)]})
	}
}

func (c *Client) drawDepthSortedWorld_475810(vp *noxrender.Viewport) {
	const (
		staleCreatureFrames     = 5    // GAME.EXE 00475D21 limits how long to draw remote units without a position update.
		drawableStatusShinySpot = 0x40 // GAME.EXE 00475D89 enables the shiny spot pass.
	)
	c.sortWorldDrawQueues()
	objects := c.DrawableQueue
	walls := c.DepthSortedWalls
	spriteDepthY := math.MaxInt32
	if len(objects) > 0 {
		spriteDepthY = objects[0].Pos().Y
	}
	wallDepthY := math.MaxInt32
	if len(walls) > 0 {
		wallDepthY = legacy.WallDepthForPlayer_476080(walls[0].C())
	}
LOOP:
	for len(objects) > 0 || len(walls) > 0 {
		if spriteDepthY >= wallDepthY {
			if len(walls) != 0 {
				legacy.Nox_xxx_drawWalls_473C10(vp, walls[0])
				walls = walls[1:]
				if len(walls) != 0 {
					wallDepthY = legacy.WallDepthForPlayer_476080(walls[0].C())
					continue
				}
			}
			wallDepthY = math.MaxInt32
			continue
		}
		if len(objects) == 0 {
			spriteDepthY = math.MaxInt32
			continue
		}
		dr := objects[0]
		objects = objects[1:]
		if len(objects) > 0 {
			spriteDepthY = objects[0].Pos().Y
		} else {
			spriteDepthY = math.MaxInt32
		}
		// Each team has its own crown. GAME.EXE only hides the ground sprite
		// in free-for-all games when a crown is already held.
		if dr.TypeIDVal == memmap.Uint32(0x5D4594, crownDrawableTypeIndexOffset_6E0094) && c.srv.Teams.First() == nil {
			for player := c.Objs.FirstPlayerDrawable_45A000(); player != nil; player = player.NextPlayerDrawable_45A010() {
				if player.HasEnchant(server.ENCHANT_CROWN) {
					continue LOOP
				}
			}
		}
		class := dr.Class()
		if class.HasAny(object.MaskUnits) && c.srv.Frame()-dr.LastNetworkUpdateFrame > staleCreatureFrames {
			if class.Has(object.ClassMonster) {
				animation := dr.AnimationState
				if animation != uint32(things.MonsterAnimDie) && animation != uint32(things.MonsterAnimDead) {
					continue
				}
			} else if c.ClientPlayerUnit() != dr {
				continue
			}
		}
		c.drawCreatureBackEffects_4746C0(vp, dr)
		if c.callDrawableDraw4B6B80(dr, vp) == 0 {
			continue
		}
		if noxflags.HasEngine(noxflags.EngineShowExtents) {
			nox_thing_debug_draw(vp, dr)
		}
		dr.OnVisibleSightBoundary = 0
		if dr.XStatus()&drawableStatusShinySpot != 0 {
			legacy.DrawShinySpot_4C4F40(vp, dr)
		}
		c.drawCreatureFrontEffects_474E60(vp, dr)
		legacy.DrawDrawableTrails_495BB0(dr, vp)
		if dr.FadingFromSight == 0 && dr.HiddenByServer == 0 {
			dr.LastVisibleDrawFrame = c.srv.Frame()
		}
		if legacy.DrawableImmobileMinimapMarker_459DB0(dr) != 0 {
			c.Objs.AddMinimapMarkerReasons_459DD0(dr, ntype.MinimapMarkerObject)
		}
		if dr.Class()&0x20006 != 0 {
			legacy.DrawHealthChangeIndicators_49A6A0(vp, dr)
		}
	}
	c.DrawableQueue = c.DrawableQueue[:0]
}

func (c *Client) buildWorldDrawQueues_4754F0(vp *noxrender.Viewport) {
	rect := image.Rectangle{
		Min: vp.World.Min,
		Max: vp.World.Min.Add(vp.Size).Add(image.Pt(0, 128)),
	}
	c.DrawableQueue = c.DrawableQueue[:0]
	c.PreWallDrawables = c.PreWallDrawables[:0]
	c.PreFloorDrawables = c.PreFloorDrawables[:0]
	c.OverlayDrawables = c.OverlayDrawables[:0]
	c.BackWalls = c.BackWalls[:0]
	c.FrontWalls = c.FrontWalls[:0]
	c.Objs.ForEachDrawableInRect_49AB00(rect, c.queueWorldDrawable_475560)
}

// queueWorldDrawable_475560 routes a drawable through the original layer
// predicates and sight fade. GAME.EXE starts at PE32 file offset 0x075560.
func (c *Client) queueWorldDrawable_475560(drawable *client.Drawable) {
	if spriteBackWallQueueNative4756E0(drawable) {
		c.PreFloorDrawables = append(c.PreFloorDrawables, drawable)
		return
	}
	if spriteFrontQueueNative475740(drawable) {
		c.PreWallDrawables = append(c.PreWallDrawables, drawable)
		return
	}
	if spriteOverlayQueueNative4757A0(drawable) {
		c.OverlayDrawables = append(c.OverlayDrawables, drawable)
		return
	}
	if !spriteWorldQueueNative4757D0(drawable) {
		return
	}
	if legacy.FadeObjects_59ABC4() == 0 && drawable != c.ClientPlayerUnit() && !c.DrawableInSight_4984B0(drawable) {
		return
	}
	if drawable.HiddenByServer == 0 {
		if c.DrawableInSight_4984B0(drawable) {
			drawable.PreviouslyVisible = 1
			drawable.FadingFromSight = 0
		} else {
			if drawable.PreviouslyVisible == 0 || drawable.Class().HasAny(object.MaskUnits) {
				return
			}
			drawable.FadingFromSight = 1
		}
	}
	if (drawable.FadingFromSight != 0 || drawable.HiddenByServer != 0) &&
		c.srv.Frame()-drawable.LastVisibleDrawFrame > c.srv.TickRate() {
		drawable.FadingFromSight = 0
		return
	}
	c.DrawableQueue = append(c.DrawableQueue, drawable)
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
	flags := dr.Flags()
	if flags.Has(object.FlagEditVisible) || !flags.Has(object.FlagBelow) {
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

func (c *Client) prepareWorldViewport_475810(vp *noxrender.Viewport) {
	if *memmap.PtrUint32(0x5D4594, crownDrawableTypeIndexOffset_6E0094) == 0 {
		*memmap.PtrUint32(0x5D4594, crownDrawableTypeIndexOffset_6E0094) = uint32(c.Things.IndByID("Crown"))
	}
	c.clearCursorOutsideViewport_477F80()
	*memmap.PtrUint32(0x973F18, legacy.RecordImagePositionOffset_973F5C) = 0
	r := c.r
	if vp.Screen.Min.X != 0 {
		c.GUI.ViewportInset_973F40 = 1
		x := vp.Screen.Max.X + 1
		y := vp.Screen.Max.Y
		r.SetFullRenderClip_437290()
		if c.GUI.ViewportMarginsDirty_973F78 != 0 {
			rect := r.PixBufferRect()
			cl := color.Black
			r.DrawRectFilledOpaque(0, 0, rect.Dx(), vp.Screen.Min.Y, cl)
			r.DrawRectFilledOpaque(0, y, rect.Dx(), rect.Dy()-y, cl)
			r.DrawRectFilledOpaque(0, vp.Screen.Min.Y, vp.Screen.Min.X, y-vp.Screen.Min.Y, cl)
			r.DrawRectFilledOpaque(x, vp.Screen.Min.Y, rect.Dx()-x, y-vp.Screen.Min.Y, cl)
			c.GUI.ViewportMarginsDirty_973F78 = 0
		}
		r.DrawBorder(vp.Screen.Min.X-2, vp.Screen.Min.Y-2, x-vp.Screen.Min.X+4, y-vp.Screen.Min.Y+4, nox_color_gray2)
	} else {
		c.GUI.ViewportInset_973F40 = 0
	}
	r.setRenderClipRect_49F6F0(vp.Screen.Min, vp.Size)
}

const (
	coneLightMaxIntensityOffset_5A9BE4    = 142308
	coneLightDistanceScaleOffset_5A9BE8   = 142312
	coneLightBias_5A9BEC                  = 0x40000
	radialLightMaxIntensityOffset_5A9BF0  = 142320
	radialLightDistanceScaleOffset_5A9BF4 = 142324
	radialLightBias_5A9BF8                = 0x40000
	lightSineTableOffset_85E3E0           = 12260
)

func (c *Client) applyDrawableLightOverrides_45A840(dr *client.Drawable) bool {
	if dr.HasEnchant(server.ENCHANT_INVULNERABLE) {
		dr.SetLightColor(128, 128, 255)
		dr.SetLightIntensity(300.0)
		return true
	} else if dr.HasEnchant(server.ENCHANT_LIGHT) || dr == c.ClientPlayerUnit() && legacy.ClientItemEnchantments_467430()&legacy.ClientItemLightEnchantment != 0 {
		dr.SetLightColor(255, 255, 255)
		dr.SetLightIntensity(200.0)
		return true
	} else if !dr.Class().Has(object.ClassMonster) || dr.Class().Has(object.ClassLight) {
		return false
	} else if dr.AnimationState == uint32(things.MonsterAnimDead) {
		dr.SetLightIntensity(0.0)
		return true
	}
	dr.SetLightColor(255, 255, 255)
	monsterSize := dr.SubClass().AsMonster()
	if monsterSize.Has(object.MonsterSmall) {
		dr.SetLightIntensity(25.0)
	} else if monsterSize.Has(object.MonsterMedium) {
		dr.SetLightIntensity(35.0)
	} else if monsterSize.Has(object.MonsterLarge) {
		dr.SetLightIntensity(45.0)
	}
	return true
}

func (c *Client) addDrawableLight_469140(dr *client.Drawable) {
	if !(c.applyDrawableLightOverrides_45A840(dr) || dr.Class().Has(object.ClassLight) &&
		dr.Flags().Has(object.FlagEnabled) && int32(dr.LightRadius) > 0 && dr.Flags().Has(object.FlagActive)) {
		return
	}
	if !(legacy.PauseFXActive_57AF20() == 0 || dr == c.ClientPlayerUnit() || dr.DrawFuncPtr == legacy.Get_nox_thing_glow_orb_draw()) {
		return
	}
	// The map stores raw DWORDs. GAME.EXE 0046917B and 00469213 compare
	// radius and 16.16 intensity as signed values.
	intensityFixed := int32(dr.LightIntensityFixed16)
	radius := int(int32(dr.LightRadius))
	if dr.Flags().Has(object.FlagFlicker) && intensityFixed >= 0 {
		intensityFixed += int32(c.srv.Rand.Other.Int(0, int(intensityFixed>>18))) << 16
		radius = client.LightRadius(float32(intensityFixed) / 0x10000)
	}
	if intensityFixed <= int32(lightMinIntensity*0x10000) {
		return
	}
	intensity := int(intensityFixed)
	cappedIntensity := intensity
	if max := int(memmap.Int32(0x587000, radialLightMaxIntensityOffset_5A9BF0)); cappedIntensity > max {
		cappedIntensity = max
	}
	pos := dr.Pos()
	offsetX := pos.X - c.tiles.lightGridOriginX_85B7C8
	offsetY := pos.Y - c.tiles.lightGridOriginY_85B7CC
	gridOffset := image.Pt(offsetX, offsetY)
	if dr.LightDirectionMode == client.DrawableLightRadialMode {
		radiusSquared := radius * radius

		xmin := (offsetX - radius) / common.GridStep
		if xmin < 0 {
			xmin = 0
		}

		xmax := (offsetX + radius) / common.GridStep
		if xmax > lightGridW-1 {
			xmax = lightGridW - 1
		}

		ymin := (offsetY - radius) / common.GridStep
		if ymin < 0 {
			ymin = 0
		}

		ymax := (offsetY + radius) / common.GridStep
		if ymax > lightGridH-1 {
			ymax = lightGridH - 1
		}

		intensitySquared := (intensity >> 16) * (intensity >> 16)
		for y := ymin; y <= ymax; y++ {
			dy := offsetY - common.GridStep*y
			dy2 := dy * dy
			for x := xmin; x <= xmax; x++ {
				dx := offsetX - common.GridStep*x
				dx2 := dx * dx
				if distanceSquared := dx2 + dy2; distanceSquared <= radiusSquared {
					// GAME.EXE 0046937E divides the scaled distance as an unsigned DWORD.
					scaledDistance := 66 * uint32(distanceSquared) * memmap.Uint32(0x587000, radialLightDistanceScaleOffset_5A9BF4)
					falloff := int(scaledDistance/uint32(intensitySquared)) + 0x10000
					attenuatedIntensity := divFixed16_4C1C70(cappedIntensity+radialLightBias_5A9BF8, falloff)
					if attenuatedIntensity > radialLightBias_5A9BF8 {
						c.accumulateLightCell_4695E0(x, y, dr.LightColor, 8*(attenuatedIntensity-radialLightBias_5A9BF8), dr.SubtractLight != 0)
					}
					offsetX = gridOffset.X
					offsetY = gridOffset.Y
				}
			}
		}
	} else {
		coneOrigin := image.Pt(
			(offsetX<<16)/common.GridStep,
			(offsetY<<16)/common.GridStep,
		)
		radiusFixed := (radius << 16) / common.GridStep
		axisEnd := coneOrigin.Add(coneLightVector(radiusFixed, dr.LightDir))
		firstEdgeEnd := coneOrigin.Add(coneLightVector(radiusFixed, dr.LightDir+dr.LightPenumbra))
		// GAME.EXE 00469520 subtracts the penumbra angle for the opposite edge.
		secondEdgeEnd := coneOrigin.Add(coneLightVector(radiusFixed, dr.LightDir-dr.LightPenumbra))
		c.rasterizeLightTriangle_4696B0(coneOrigin, firstEdgeEnd, axisEnd, gridOffset, intensity, dr.LightColor)
		c.rasterizeLightTriangle_4696B0(coneOrigin, axisEnd, secondEdgeEnd, gridOffset, intensity, dr.LightColor)
	}
}

func coneLightVector(radiusFixed int, angle uint16) image.Point {
	// GAME.EXE 004C1C60 multiplies signed fixed-point operands.
	cosine := memmap.Int32(0x85B3FC, lightSineTableOffset_85E3E0+4*uintptr((angle+0x4000)>>4))
	sine := memmap.Int32(0x85B3FC, lightSineTableOffset_85E3E0+4*uintptr(angle>>4))
	return image.Pt(
		mulFixed16_4C1C60(radiusFixed, int(cosine)<<4),
		mulFixed16_4C1C60(radiusFixed, int(sine)<<4),
	)
}

func mulFixed16_4C1C60(lhs, rhs int) int {
	return int((int64(lhs) * int64(rhs)) >> 16)
}

func (c *Client) accumulateLightCell_4695E0(column, row int, lightColor noxrender.RGB, intensity int, subtract bool) {
	signedIntensity := intensity
	if subtract {
		signedIntensity = -intensity
	}
	redDelta := mulFixed16_4C1C60(signedIntensity, lightColor.R) << 8
	greenDelta := mulFixed16_4C1C60(signedIntensity, lightColor.G) << 8
	blueDelta := mulFixed16_4C1C60(signedIntensity, lightColor.B) << 8

	cell := &c.tiles.lightGrid_853BC0[column][row]

	var mixed noxrender.RGB
	mixed.R = redDelta + cell.R
	mixed.G = greenDelta + cell.G
	mixed.B = blueDelta + cell.B

	if mixed.R <= 0xFF0000 {
		if mixed.R < 0 {
			mixed.R = 0
		}
	} else {
		mixed.R = 0xFF0000
	}
	if mixed.G <= 0xFF0000 {
		if mixed.G < 0 {
			mixed.G = 0
		}
	} else {
		mixed.G = 0xFF0000
	}
	if mixed.B <= 0xFF0000 {
		if mixed.B < 0 {
			mixed.B = 0
		}
	} else {
		mixed.B = 0xFF0000
	}
	*cell = mixed
	c.tiles.dirtyLightCols[column] = true
}

func (c *Client) drawFloor_481C20(vp *noxrender.Viewport) {
	legacy.AdvanceFloorStampPass_5ACD44()
	worldOrigin := vp.ToWorldPos(image.Pt(0, 0))
	if !texturedFloors_5ACD4C && legacy.FloorTexturesRequired_6F7A58() == 1 {
		texturedFloorPreference_5ACD50 = false
		texturedFloors_5ACD4C = true
		selectFloorDrawFunctions_481420()
	}
	if legacy.FloorTexturesRequired_6F7A58() == 1 && !texturedFloorPreference_5ACD50 && c.srv.Frame()%30 == 0 && legacy.VisibleFloorRequiresTextures_482570(vp) == 0 {
		legacy.SetFloorTexturesRequired_6F7A58(0)
		texturedFloors_5ACD4C = texturedFloorPreference_5ACD50
		selectFloorDrawFunctions_481420()
	}
	legacy.BeginFloorFrame(vp)
	defer legacy.EndFloorFrame()
	if texturedFloors_5ACD4C {
		c.drawTexturedFloor_481C20(vp, worldOrigin)
	} else {
		c.drawSolidFloor_481C20(vp, worldOrigin)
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

func (c *Client) drawSolidFloor_481C20(vp *noxrender.Viewport, worldOrigin image.Point) {
	c.drawPreFloorSprites_4745F0(vp)
	screenY := c.tiles.sightFirstScanline_9569EC
	if screenY >= c.tiles.sightLastScanline_973A20 {
		return
	}
	worldY := worldOrigin.Y + screenY
	scanlines := c.tiles.sightScanlineCrossings_957820[screenY:]
	for screenY < c.tiles.sightLastScanline_973A20 {
		it := scanlines[0].crossings[:]
		crossingCount := c.tiles.sightScanlineCrossingCounts_956A00[screenY]
		pixrow := noxPixBuffer.img.Row(screenY)
		if crossingCount > 0 {
			for j := (crossingCount + 1) / 2; j != 0; j-- {
				spanLeft := it[0]
				sz := it[1] - it[0]
				it = it[2:]
				sourceIndex := (c.tiles.floorBufferByteStride_973CA8/2)*(worldY+int(legacy.FloorBufferWrapY_973CCC())-int(legacy.FloorBufferWorldY_973CBC())) + (spanLeft + worldOrigin.X + int(legacy.FloorBufferWrapX_973CC8()) - int(legacy.FloorBufferWorldX_973CB8()))
				if sourceIndex >= len(c.tiles.floorPixels) {
					sourceIndex -= len(c.tiles.floorPixels)
				}
				src := c.tiles.floorPixels[sourceIndex:]
				dst := pixrow[spanLeft:]
				if sz < len(c.tiles.floorPixels) {
					copy(dst[:sz], src[:sz])
				} else {
					beforeWrap := len(c.tiles.floorPixels) - sourceIndex
					copy(dst[:beforeWrap], src[:beforeWrap])
					src = c.tiles.floorPixels[:]
					afterWrap := sz - beforeWrap
					copy(dst[beforeWrap:beforeWrap+afterWrap], src[:afterWrap])
				}
			}
		}
		screenY++
		scanlines = scanlines[1:]
		worldY++
	}
}

func (c *Client) drawTexturedFloor_481C20(vp *noxrender.Viewport, worldOrigin image.Point) {
	r := c.r

	firstRow := c.tiles.sightFirstScanline_9569EC
	lastRow := c.tiles.sightLastScanline_973A20
	lightOriginX := c.tiles.lightGridOriginX_85B7C8
	lightOriginY := c.tiles.lightGridOriginY_85B7CC
	var worldPixel image.Point
	worldPixel.Y = worldOrigin.Y + firstRow
	c.drawPreFloorSprites_4745F0(vp)
	softLights := !noxflags.HasEngine(noxflags.EngineNoSoftLights)
	lightMask := floorLightCoefficientMask_430D40()
	if softLights {
		for i := range c.tiles.floorLightRamps_84EB20 {
			c.tiles.floorLightRamps_84EB20[i].row = -1
		}
	}
	var lightCell image.Point
	lightCell.Y = (worldPixel.Y - lightOriginY) / common.GridStep
	rowInLightCell := worldPixel.Y - common.GridStep*lightCell.Y - lightOriginY
	pix := r.PixBuffer()
	highRes := legacy.Get_nox_client_highResFloors_154952() != 0
	for screenY := firstRow; screenY < lastRow; screenY++ {
		src := c.tiles.sightScanlineCrossings_957820[screenY:]
		if rowInLightCell == common.GridStep {
			rowInLightCell = 0
			lightCell.Y++
		}
		cur := &src[0]
		crossingCount := c.tiles.sightScanlineCrossingCounts_956A00[screenY]
		if highRes || worldPixel.Y&1 == 0 || screenY == 0 {
			// high-res or each second row on low-res
			if crossingCount > 0 {
				it := cur.crossings[:]
				for jj := 0; jj < (crossingCount+1)/2; jj++ {
					spanLeft := int(it[0])
					spanRight := int(it[1])
					it = it[2:]

					worldPixel.X = spanLeft + worldOrigin.X
					lightCell.X = (spanLeft + worldOrigin.X - lightOriginX) / common.GridStep
					if softLights {
						for col, x := lightCell.X, lightOriginX+common.GridStep*lightCell.X; x < spanRight+worldOrigin.X+common.GridStep; col, x = col+1, x+common.GridStep {
							if c.tiles.floorLightRamps_84EB20[col].row != lightCell.Y {
								c.updateFloorLightRamp(image.Pt(col, lightCell.Y))
							}
						}
					}
					ind := pix.PixOffset(spanLeft, screenY)
					lightCell.X = c.drawTexturedFloorSpan_481C20(worldPixel, lightCell.X, rowInLightCell, spanRight-spanLeft, lightMask, pix.Pix[ind:])
				}
			}
		} else {
			// low-res floors basically skip each second row (interlacing) and then duplicate result from the first row
			if crossingCount > 0 {
				it := cur.crossings[:]
				for jj := (crossingCount + 1) / 2; jj != 0; jj-- {
					spanLeft := it[0]
					spanRight := it[1]
					it = it[2:]

					ind := pix.PixOffset(spanLeft, screenY)
					ind2 := pix.PixOffset(spanLeft, screenY-1)
					copy(pix.Pix[ind:], pix.Pix[ind2:ind2+(spanRight-spanLeft)])
				}
			}
		}
		rowInLightCell++
		worldPixel.Y++
	}
}

func floorLightCoefficientMask_430D40() uint32 {
	if memmap.Uint32(0x5D4594, disableMMXOffset_699164) != 0 {
		return ^uint32(0)
	}
	// GAME.EXE selects 00480950 on MMX-capable CPUs. Its RGB555 span at
	// 00480290 takes the high byte of each light coefficient before shading.
	return 0xff00
}

func (c *Client) drawTexturedFloorSpan_481C20(worldPixel image.Point, lightColumn, rowInLightCell, remainingWidth int, lightMask uint32, destination []uint16) int {
	buf := c.tiles.floorPixels

	sourceIndex := (c.tiles.floorBufferByteStride_973CA8/2)*(int(legacy.FloorBufferWrapY_973CCC())+worldPixel.Y-int(legacy.FloorBufferWorldY_973CBC())) + (int(legacy.FloorBufferWrapX_973CC8()) + worldPixel.X - int(legacy.FloorBufferWorldX_973CB8()))
	if sourceIndex >= len(buf) {
		sourceIndex -= len(buf)
	}
	if noxflags.HasEngine(noxflags.EngineNoSoftLights) {
		if sourceIndex+remainingWidth < len(buf) {
			copy(destination[:remainingWidth], buf[sourceIndex:sourceIndex+remainingWidth])
		} else {
			sz1 := len(buf) - sourceIndex
			sz2 := remainingWidth - sz1
			copy(destination[:sz1], buf[sourceIndex:sourceIndex+sz1])
			copy(destination[sz1:sz1+sz2], buf[:sz2])
		}
		return lightColumn
	}
	columnOffset := worldPixel.X - common.GridStep*lightColumn - c.tiles.lightGridOriginX_85B7C8
	leftColor := c.tiles.floorLightRamps_84EB20[lightColumn].colors[rowInLightCell]
	rightColor := c.tiles.floorLightRamps_84EB20[lightColumn+1].colors[rowInLightCell]
	redStep := c.tiles.floorLightChannelSteps_8529A0[255+(rightColor.R-leftColor.R)>>8]
	greenStep := c.tiles.floorLightChannelSteps_8529A0[255+(rightColor.G-leftColor.G)>>8]
	blueStep := c.tiles.floorLightChannelSteps_8529A0[255+(rightColor.B-leftColor.B)>>8]
	var litWidth int
	if columnOffset <= 0 {
		litWidth = common.GridStep
	} else {
		leftColor.R += columnOffset * redStep
		leftColor.G += columnOffset * greenStep
		leftColor.B += columnOffset * blueStep
		litWidth = common.GridStep - columnOffset
	}
	if litWidth > remainingWidth {
		litWidth = remainingWidth
	}
	if uint(sourceIndex) >= uint(len(buf)) {
		sourceIndex %= len(buf)
	}
	for {
		red, green, blue := uint32(leftColor.R), uint32(leftColor.G), uint32(leftColor.B)
		dr, dg, db := uint32(redStep), uint32(greenStep), uint32(blueStep)
		// Only split the lit span when the source reaches the end of the
		// tile buffer. Carry the same light gradient through the wrap.
		for span := destination[:litWidth]; len(span) > 0; {
			width := min(len(span), len(buf)-sourceIndex)
			out := span[:width]
			in := buf[sourceIndex : sourceIndex+width]
			if dr|dg|db == 0 {
				r, g, b := red&lightMask, green&lightMask, blue&lightMask
				for i, cl := range in {
					out[i] = noxrender.ShadeRGB555(cl, r, g, b)
				}
			} else {
				for i, cl := range in {
					out[i] = noxrender.ShadeRGB555(cl, red&lightMask, green&lightMask, blue&lightMask)
					red += dr
					green += dg
					blue += db
				}
			}
			span = span[width:]
			sourceIndex += width
			if sourceIndex == len(buf) {
				sourceIndex = 0
			}
		}
		destination = destination[litWidth:]
		remainingWidth -= litWidth
		if remainingWidth <= 0 {
			break
		}
		litWidth = common.GridStep
		if remainingWidth < common.GridStep {
			litWidth = remainingWidth
		}
		lightColumn++
		leftColor = c.tiles.floorLightRamps_84EB20[lightColumn].colors[rowInLightCell]
		rightColor = c.tiles.floorLightRamps_84EB20[lightColumn+1].colors[rowInLightCell]
		redStep = c.tiles.floorLightChannelSteps_8529A0[255+(rightColor.R-leftColor.R)>>8]
		greenStep = c.tiles.floorLightChannelSteps_8529A0[255+(rightColor.G-leftColor.G)>>8]
		blueStep = c.tiles.floorLightChannelSteps_8529A0[255+(rightColor.B-leftColor.B)>>8]
	}
	return lightColumn
}

func (c *Client) rasterizeLightTriangle_4696B0(vertexA, vertexB, vertexC, lightOrigin image.Point, intensity int, lightColor noxrender.RGB) {
	var otherEnd, topVertex, firstEnd image.Point
	if vertexA.Y > vertexB.Y {
		if vertexB.Y <= vertexC.Y {
			topVertex = vertexB
			firstEnd = vertexC
			otherEnd = vertexA
		} else {
			topVertex = vertexC
			firstEnd = vertexA
			otherEnd = vertexB
		}
	} else {
		if vertexA.Y <= vertexC.Y {
			topVertex = vertexA
			firstEnd = vertexB
			otherEnd = vertexC
		} else {
			topVertex = vertexC
			firstEnd = vertexA
			otherEnd = vertexB
		}
	}
	var closingEdge, otherSide, firstSide [lightGridH + 2]int
	rasterizeLightEdge_484DC0(topVertex, firstEnd, firstSide[:])
	rasterizeLightEdge_484DC0(topVertex, otherEnd, otherSide[:])
	c.shadeLightTriangleRows_4697C0(firstSide[:], otherSide[:], lightOrigin, intensity, lightColor)
	if firstEnd.Y < otherEnd.Y {
		rasterizeLightEdge_484DC0(firstEnd, otherEnd, closingEdge[:])
		c.shadeLightTriangleRows_4697C0(closingEdge[:], otherSide[:], lightOrigin, intensity, lightColor)
	} else if firstEnd.Y > otherEnd.Y {
		rasterizeLightEdge_484DC0(otherEnd, firstEnd, closingEdge[:])
		c.shadeLightTriangleRows_4697C0(firstSide[:], closingEdge[:], lightOrigin, intensity, lightColor)
	}
}

func (c *Client) shadeLightTriangleRows_4697C0(firstEdge, secondEdge []int, lightOrigin image.Point, intensity int, lightColor noxrender.RGB) {
	firstRow := firstEdge[0]
	rowLimit := firstEdge[0] + firstEdge[1]
	if firstEdge[0] < secondEdge[0] {
		firstRow = secondEdge[0]
	}
	if rowLimit > secondEdge[1]+secondEdge[0] {
		rowLimit = secondEdge[1] + secondEdge[0]
	}
	if rowLimit-firstRow <= 1 {
		return
	}
	cappedIntensity := intensity
	if max := int(memmap.Int32(0x587000, coneLightMaxIntensityOffset_5A9BE4)); cappedIntensity > max {
		cappedIntensity = max
	}
	if firstRow >= rowLimit {
		return
	}
	intensitySquared := (intensity >> 16) * (intensity >> 16)
	dy := common.GridStep*firstRow - lightOrigin.Y
	bias := coneLightBias_5A9BEC
	for row := firstRow; row < rowLimit; row++ {
		rightColumn := &secondEdge[row+2]
		leftColumn := firstEdge[row+2]
		dx := common.GridStep*leftColumn - lightOrigin.X
		if leftColumn < *rightColumn {
			dySquared := dy * dy
			for column := leftColumn; column < *rightColumn; column++ {
				// GAME.EXE 0046989C uses the same unsigned division for cone falloff.
				scaledDistance := 66 * uint32(dySquared+dx*dx) * memmap.Uint32(0x587000, coneLightDistanceScaleOffset_5A9BE8)
				falloff := int(scaledDistance/uint32(intensitySquared)) + 0x10000
				attenuatedIntensity := divFixed16_4C1C70(bias+cappedIntensity, falloff)
				bias = coneLightBias_5A9BEC
				if attenuatedIntensity > coneLightBias_5A9BEC {
					c.accumulateLightCell_4695E0(column, row, lightColor, 8*(attenuatedIntensity-coneLightBias_5A9BEC), false)
					bias = coneLightBias_5A9BEC
				}
				dx += common.GridStep
			}
		}
		firstRow = rowLimit
		dy += common.GridStep
	}
}

func rasterizeLightEdge_484DC0(start, end image.Point, scanlines []int) {
	scanlines[0] = (start.Y + 0x8000) >> 16
	scanlines[1] = ((end.Y + 0x8000) >> 16) - scanlines[0] + 1
	if scanlines[1] <= 0 {
		return
	}
	xStep := (end.X - start.X) / scanlines[1]
	rowLimit := scanlines[0] + scanlines[1]
	if int(scanlines[0]) < 0 {
		scanlines[0] = 0
		scanlines[1] = rowLimit
	}
	// The last row and column are needed to interpolate light at the grid edge.
	if rowLimit > lightGridH-1 {
		scanlines[1] += lightGridH - 1 - rowLimit
		rowLimit = lightGridH - 1
	}
	firstRow := scanlines[0]
	if firstRow >= rowLimit {
		return
	}
	xFixed := start.X + 0x8000
	crossings := scanlines[firstRow+2:]
	for rowsLeft := rowLimit - firstRow; rowsLeft != 0; rowsLeft-- {
		crossings[0] = min(max(xFixed>>16, 0), lightGridW-2)
		xFixed += xStep
		crossings = crossings[1:]
	}
}

func divFixed16_4C1C70(numerator, denominator int) int {
	return int((uint64(numerator) << 16) / uint64(denominator))
}
