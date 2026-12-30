//go:build !server

package opennox

import (
	"image"
	"math"
	"slices"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const (
	sceneViewportRefitPendingOffset_59BEF0 = 0x59BEF0 - 0x587000 // GAME.EXE 0043618E refits the viewport and 00436538 clears the request.
	sceneClockResetIntervalMSOffset_59BEF4 = 0x59BEF4 - 0x587000 // GAME.EXE 0043610E compares elapsed milliseconds with this interval.
	lastSceneDrawTicksOffset_69B358        = 0x69B358 - 0x5D4594 // GAME.EXE 00436199 and 004361AD store the two PE32 words.
	crownDrawableTypeIndexOffset_6E0094    = 0x6E0094 - 0x5D4594 // GAME.EXE 0047582F caches the Crown type index.
)

func (c *Client) Nox_drawable_find(worldPoint image.Point, radius int) *client.Drawable {
	return c.Objs.FindNearestVisibleDrawable_49ABF0(worldPoint, radius, c.DrawableInSight_4984B0)
}

// drawPreFloorSprites_4745F0 stamps the visible pre-floor sprites and draws
// their effects. GAME.EXE PE32 file offset 0x0745F0.
func (c *Client) drawPreFloorSprites_4745F0(viewport *noxrender.Viewport) {
	for _, drawable := range c.PreFloorDrawables {
		c.drawCreatureBackEffects_4746C0(viewport, drawable)
		if !c.DrawableInSight_4984B0(drawable) {
			continue
		}
		drawable.PreviouslyVisible = 1
		legacy.StampDrawableIntoFloor_476AE0(viewport, drawable)
		c.drawVisibleSpriteEffects_474646(viewport, drawable)
		c.finishQueuedSpriteDraw_474681(drawable)
	}
	c.PreFloorDrawables = c.PreFloorDrawables[:0]
}

// drawVisibleSpriteEffects_474646 follows the sprite's stamp or draw call.
// GAME.EXE PE32 file offsets 0x074646 and 0x075F5E.
func (c *Client) drawVisibleSpriteEffects_474646(viewport *noxrender.Viewport, drawable *client.Drawable) {
	drawSpriteShinySpot_47464F(viewport, drawable)
	c.drawCreatureFrontEffects_474E60(viewport, drawable)
	legacy.DrawDrawableTrails_495BB0(drawable, viewport)
	if noxflags.HasEngine(noxflags.EngineShowExtents) {
		nox_thing_debug_draw(viewport, drawable)
	}
}

// GAME.EXE 0047464F, 00475D89 and 00475F67 test bit 0x40 at drawable
// offset +0x118. The same map and network status bit gates each draw pass.
func drawSpriteShinySpot_47464F(viewport *noxrender.Viewport, drawable *client.Drawable) {
	const drawableStatusShinySpot = 0x40
	if drawable.XStatusFlags&drawableStatusShinySpot != 0 {
		legacy.DrawShinySpot_4C4F40(viewport, drawable)
	}
}

// finishQueuedSpriteDraw_474681 clears the sight-boundary marker and records
// the current scene frame for a visible, non-fading sprite. GAME.EXE PE32
// file offsets 0x074681, 0x075F99 and 0x076039.
func (c *Client) finishQueuedSpriteDraw_474681(drawable *client.Drawable) {
	drawable.OnVisibleSightBoundary = 0
	if drawable.FadingFromSight == 0 && drawable.HiddenByServer == 0 {
		drawable.LastVisibleDrawFrame = c.srv.Frame()
	}
}

func (c *Client) runClientFrame_435F80() bool {
	if c.Inp == nil && noxflags.HasEngine(noxflags.EngineNoRendering) {
		return true
	}
	mouseScreenPos := c.Inp.GetMousePos()
	if isShutdownRequested() {
		startShutdown_446190()
	}
	if c.dispatchKeyboardMacros_437060() == 0 && !noxflags.HasGame(noxflags.GameRoundEnded) {
		setMenuOrHostLoopEnabled_43DDD0(0)
		return false
	}
	legacy.SyncClientHUDVisibility_437100()
	if legacy.ShopWindowActive_478030() == 0 && inGameHUDHidden_477600() == 0 {
		legacy.PlayLowHealthHeartbeat_470DE0()
	}
	layout := player.InputWireOpenNox
	if !noxflags.HasGame(noxflags.GameHost) && c.Conn != nil {
		layout = c.Conn.PlayerInputLayout()
	}
	c.ctrl.processControlBindings_42D220(c.Inp, layout)
	if c.frameCallbackActive_699144 {
		c.frameCallbackActive_699144 = false
	}
	legacy.UpdateCursorTargets_476FA0()
	if !c.queuePreparedPlayerControls_43C918(server.HostPlayerIndex) {
		return true
	}
	viewport := c.Viewport()
	mouseWorldPos := viewport.ToWorldPos(mouseScreenPos)
	if !c.queueChangedWorldMousePosition_43C97C(server.HostPlayerIndex, mouseWorldPos) {
		return true
	}
	if !noxflags.HasGame(noxflags.GameHost) {
		c.Server.NetXfer.Update(c.Server.FrameTS())
	}
	if noxflags.HasGame(noxflags.GameHost) {
		legacy.ClearTransientRays_49C4B0()
		if c.receiveLocalHostPackets_494E90() == 0 {
			return true
		}
	} else {
		c.processClientNetworkFrame_43CCA0()
	}
	c.updateClientDrawables_49BD70(viewport)
	legacy.AdvanceClientSpellGesture_49BBC0()
	legacy.UpdateCameraPolygonLightingAndAudioInWorld_421B80(c.srv.Server)
	if c.isConnected_43C700() {
		legacy.Nox_xxx_cliToggleObsWindow_4357A0()
	}
	c.drawClientScene_436100()
	if trace := c.mouseInputTrace; trace != nil {
		trace.drawn = len(trace.results)
	}
	c.deleteOffscreenDrawables_49BB40()
	c.deleteExpiredDrawables_49BA70()
	c.maybeScreenshot()
	if legacy.ClientMOTDRequested_69E068() {
		legacy.ShowClientMOTD_4467F0()
	}
	if legacy.DeferredEscapeRequest_42EBA0() == 1 {
		legacy.SetDeferredEscapeRequest_42EB90(0)
		legacy.Nox_xxx_consoleEsc_49B7A0()
	}
	legacy.UpdateQuestGameOverCountdown_49B6E0()
	return !c.Objs.LoadError
}

// beginSceneDraw_436100 applies the scene clock gate and records the frame
// only when the scene is drawn. GAME.EXE PE32 file offset 0x36100.
func (c *Client) beginSceneDraw_436100() bool {
	frameTicks := platformTicks()
	lastDrawTicks := c.lastSceneDrawTicks_69B358
	if c == noxClient {
		lastDrawTicks = memmap.Uint64(0x5D4594, lastSceneDrawTicksOffset_69B358)
	}
	// 0043611E subtracts the low DWORDs and 00436122 branches unsigned.
	sceneClockReset := uint32(frameTicks-lastDrawTicks) >= memmap.Uint32(0x587000, sceneClockResetIntervalMSOffset_59BEF4)
	if sceneClockReset {
		c.srv.ResetFrameClock_416D40()
	}
	if !c.usesLocalHostPacing() && memmap.Uint32(0x587000, hostSceneSkipEnabledOffset_59BEDC) != 0 && !sceneClockReset &&
		noxflags.HasGame(noxflags.GameHost) && !c.srv.frameOnSchedule_416D70() && menuShellActive_69B5B0 == 0 &&
		!isGamePaused_413A50() && !noxflags.HasEngine(noxflags.EngineNoRendering) {
		c.srv.setFrameDrawSuppressed(true)
		return false
	}
	c.srv.setFrameDrawSuppressed(false)
	if c == noxClient {
		*memmap.PtrUint64(0x5D4594, lastSceneDrawTicksOffset_69B358) = frameTicks
		*memmap.PtrUint32(0x5D4594, lastSceneDrawFrameOffset_69A920) = c.srv.Frame()
	} else {
		c.lastSceneDrawTicks_69B358 = frameTicks
		c.lastSceneDrawFrame_69A920 = c.srv.Frame()
	}
	return true
}

func (c *Client) drawClientScene_436100() {
	c.Debug.DrawCnt++
	if !c.beginSceneDraw_436100() {
		return
	}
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
	c.publishScenePlayerDrawable_436232()
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		legacy.DrawClientProgressOverlay_43625C()
	} else {
		c.drawWorldOrBlank_436339(viewport)
	}
	c.DrawPerfmon(&c.perfmon)
	if legacy.ClientMapInfoOverlayEnabled_69A914() != 0 {
		legacy.DrawClientMapInfoOverlay_436F50()
	}
	expireRoundEndDisplay_43638E()
	if noxflags.HasGame(noxflags.GameRoundEnded) {
		legacy.DrawRoundEndOverlay_4363E8()
	}
	c.finishSceneViewportRefit_43650E()
}

// publishScenePlayerDrawable_436232 follows the local player lookup before
// the original scene selects its world or progress overlay.
func (c *Client) publishScenePlayerDrawable_436232() {
	localNetCode := legacy.ClientPlayerNetCode()
	if localNetCode == 0 {
		return
	}
	localDrawable := c.Objs.ByNetCodeDynamic(localNetCode)
	c.setClientPlayerUnit(localDrawable)
	if localDrawable == nil && c.Debug.DrawCnt%30 == 0 {
		c.Log.Error("cannot get player unit", "connected", c.isConnected_43C700(), "netcode", localNetCode)
	}
}

func (c *Client) drawWorldOrBlank_436339(viewport *noxrender.Viewport) {
	if c.ClientPlayerUnit() == nil || !c.isConnected_43C700() {
		c.r.Data().SetBackgroundColorPacked(legacy.Get_nox_color_black_2650656())
		c.r.ClearPackedScreen_440900()
		return
	}
	c.drawWorldScene_475810(viewport)
	legacy.Nox_xxx_drawMinimapAndLines_4738E0()
}

func (c *Client) finishSceneViewportRefit_43650E() {
	pending := memmap.PtrUint32(0x587000, sceneViewportRefitPendingOffset_59BEF0)
	if *pending == 0 {
		return
	}
	legacy.SetViewportClipBounds_430B50(0, 0, nox_win_width-1, nox_win_height-1)
	c.r.ClearPackedScreen_440900()
	*pending = 0
}

// expireRoundEndDisplay_43638E closes the joined client's round result after
// its display interval. GAME.EXE PE32 file offset 0x3638E.
func expireRoundEndDisplay_43638E() {
	if noxflags.HasGame(noxflags.GameRoundEnded) {
		roundEndElapsedMillis := platformTicks() - memmap.Uint64(0x5D4594, legacy.RoundEndDisplayStartTicksOffset_69A918)
		if roundEndElapsedMillis > roundEndDelayMillis && !noxflags.HasGame(noxflags.GameHost) {
			noxflags.UnsetGame(noxflags.GameRoundEnded)
		}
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
	c.rasterizeSightMask_497103()
	worldDrawSuppressed := c.ClientPlayerUnit().HasEnchant(server.ENCHANT_BLINDED) || legacy.WorldDrawSuppressed_85B7C4() != 0
	if c.drawWorldBackground_4759E5(worldDrawSuppressed) {
		return
	}
	c.updateVisibleLightGrid_468F80(viewport)
	floorReady := legacy.CanDrawFloorAtViewportCenter_475A67(viewport) != 0
	c.applyMotionDrawQuality_4765F0(viewport)
	c.buildWorldDrawQueues_4754F0(viewport)
	c.drawWorldFloor_475AB3(viewport, floorReady)
	c.drawPreWallSprites_475F10(viewport)
	c.queueWorldWalls_475AD3(viewport, firstTileColumn, firstTileRow)
	c.drawBackWalls_475BB8(viewport)
	c.drawOverlaySprites_475FE0(viewport)
	c.drawSelection_4773C0(viewport)
	c.mergeWorldDrawQueues_475BFB(viewport)
	renderer.partfx.Draw()
	legacy.DrawSentryRays_4C5060(viewport)
	c.drawOrClearFrontWalls_475E52(viewport)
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

// drawWorldBackground_4759E5 handles the blackout and one-frame white flash.
func (c *Client) drawWorldBackground_4759E5(worldDrawSuppressed bool) bool {
	renderer := c.r
	data := renderer.Data()
	if legacy.QuestStartOverlayActive_750424() != 0 || worldDrawSuppressed {
		data.SetBackgroundColorPacked(legacy.Get_nox_color_black_2650656())
		renderer.ClearPackedScreen_440900()
	} else {
		pendingFlash := memmap.PtrUint32(0x5D4594, legacy.WorldWhiteFlashPendingOffset_6E00DC)
		if *pendingFlash == 0 {
			return false
		}
		data.SetBackgroundColorPacked(legacy.Get_nox_color_white_2523948())
		renderer.ClearPackedScreen_440900()
		data.SetBackgroundColorPacked(legacy.Get_nox_color_black_2650656())
		*pendingFlash = 0
	}
	renderer.SetFullRenderClip_437290()
	c.GUI.ViewportMarginsDirty_973F78 = 1
	return true
}

func (c *Client) drawWorldFloor_475AB3(viewport *noxrender.Viewport, floorReady bool) {
	if !floorReady {
		c.r.ClearPackedScreen_440900()
		return
	}
	c.drawFloor_481C20(viewport)
	c.drawOutsideSightScanlines_4C5500(viewport)
}

func (c *Client) applyMotionDrawQuality_4765F0(vp *noxrender.Viewport) {
	c.savedHighResFloors_6E008C = legacy.Get_nox_client_highResFloors_154952()
	c.savedHighResFrontWalls_6E0090 = legacy.Get_nox_client_highResFrontWalls_80820()
	player := c.ClientPlayerUnit()
	if player == nil || lockHighResFloors_6F7A54 {
		return
	}
	viewX, viewY := int32(vp.World.Min.X), int32(vp.World.Min.Y)
	// GAME.EXE 00476642 and 00476647 compare the signed DWORD deltas.
	deltaX := viewX - c.previousQualityViewX_6E0100
	deltaY := viewY - c.previousQualityViewY_6E0104
	switch player.AnimationState {
	case server.PlayerAnimJump, server.PlayerAnimRun, server.PlayerAnimBerserkerCharge:
		if deltaX >= 4 || deltaY >= 4 {
			legacy.Set_nox_client_highResFloors_154952(0)
			legacy.Set_nox_client_highResFrontWalls_80820(0)
		}
	}
	c.previousQualityViewX_6E0100, c.previousQualityViewY_6E0104 = viewX, viewY
}

func (c *Client) restoreDrawQuality_476680() {
	legacy.Set_nox_client_highResFloors_154952(c.savedHighResFloors_6E008C)
	legacy.Set_nox_client_highResFrontWalls_80820(c.savedHighResFrontWalls_6E0090)
}

// drawOutsideSightScanlines_4C5500 fills the gaps between visible spans.
// GAME.EXE PE32 offset 0x0C5500.
func (c *Client) drawOutsideSightScanlines_4C5500(viewport *noxrender.Viewport) {
	screenLeft := viewport.Screen.Min.X
	screenTop := viewport.Screen.Min.Y
	screenRight := screenLeft + viewport.Size.X
	screenBottom := screenTop + viewport.Size.Y
	previousClipFlag := legacy.SwapRenderClipFlag_49F6D0(0)
	background := legacy.Get_nox_color_black_2650656()
	c.r.Data().SetColor2Packed(background)

	firstSightRow, lastSightRow := c.tiles.sightFirstScanline_9569EC, c.tiles.sightLastScanline_973A20
	if screenTop < firstSightRow {
		c.r.DrawRectFilledOpaquePacked(screenLeft, screenTop, viewport.Size.X, firstSightRow-screenTop, background)
	}

	for screenRow := firstSightRow; screenRow < lastSightRow; screenRow++ {
		scanline := &c.tiles.sightScanlineCrossings_957820[screenRow]
		crossingCount := c.tiles.sightScanlineCrossingCounts_956A00[screenRow]
		darkStartX := screenLeft
		for crossingIndex := 0; crossingIndex < crossingCount; crossingIndex += 2 {
			visibleLeftX := scanline.crossingX[crossingIndex]
			visibleRightX := scanline.crossingX[crossingIndex+1]
			c.r.DrawLineHorizontalPacked_49F180(darkStartX, screenRow, visibleLeftX, background)
			darkStartX = visibleRightX
		}
		// GAME.EXE 004C55BD draws the last gap to the viewport edge.
		c.r.DrawLineHorizontalPacked_49F180(darkStartX, screenRow, screenRight, background)
	}
	if screenBottom > lastSightRow {
		c.r.DrawRectFilledOpaquePacked(screenLeft, lastSightRow, viewport.Size.X, screenBottom-lastSightRow, background)
	}
	legacy.SwapRenderClipFlag_49F6D0(previousClipFlag)
	if noxflags.HasEngine(noxflags.EngineSoftShadowEdge) {
		c.DrawSightEdges_498AE0()
	}
}

// queueWorldWalls_475AD3 derives the visible wall scan bounds after the pre-wall sprites.
func (c *Client) queueWorldWalls_475AD3(vp *noxrender.Viewport, firstColumn, firstRow int) {
	endColumn := firstColumn + vp.Size.X/common.GridStep + 3
	endRow := firstRow + vp.Size.Y/common.GridStep + 5
	c.srv.Walls.EachMapWallInGridRect(image.Rect(firstColumn, firstRow, endColumn, endRow), func(wl *server.Wall) {
		c.queueWorldWall_475B3D(wl, c.srv.Walls.DefinitionSlot_410D40(int(wl.TileIndex)))
	})
}

// queueWorldWall_475B3D applies the definition and layer checks at GAME.EXE
// 00475B3D. Each wall layer has its own 256-entry limit.
func (c *Client) queueWorldWall_475B3D(wl *server.Wall, definition *server.WallDef) {
	if definition == nil || definition.Flags&server.WallDefDepthSorted != 0 {
		return
	}
	queue := &c.BackWalls
	if wl.WallFlags.Has(wall.FlagFront) {
		queue = &c.FrontWalls
	}
	if len(*queue) < client.WallDrawQueueLimit_4754C5 {
		*queue = append(*queue, wl)
	}
}

// drawBackWalls_475BB8 draws the rear wall queue before the sprite overlay.
func (c *Client) drawBackWalls_475BB8(vp *noxrender.Viewport) {
	for _, wall := range c.BackWalls {
		legacy.DrawWallSprite_473C10(vp, wall)
	}
	c.BackWalls = c.BackWalls[:0]
}

// drawOrClearFrontWalls_475E52 drains the front queue after the sentry rays.
// When front walls are hidden, 00475EAB clears their per-frame visibility.
func (c *Client) drawOrClearFrontWalls_475E52(vp *noxrender.Viewport) {
	if drawFrontWalls_59ABAC {
		for _, wl := range c.FrontWalls {
			legacy.DrawWallSprite_473C10(vp, wl)
		}
	} else {
		for _, wl := range c.FrontWalls {
			wl.ClearDrawPass_4745A5()
		}
	}
	c.FrontWalls = c.FrontWalls[:0]
}

// drawPreWallSprites_475F10 draws visible sprites from the pre-wall queue.
// GAME.EXE PE32 file offset 0x075F10.
func (c *Client) drawPreWallSprites_475F10(viewport *noxrender.Viewport) {
	for _, drawable := range c.PreWallDrawables {
		c.drawCreatureBackEffects_4746C0(viewport, drawable)
		if !c.DrawableInSight_4984B0(drawable) {
			continue
		}
		drawable.PreviouslyVisible = 1
		c.dispatchDrawableDraw(drawable, viewport)
		c.drawVisibleSpriteEffects_474646(viewport, drawable)
		c.finishQueuedSpriteDraw_474681(drawable)
	}
	c.PreWallDrawables = c.PreWallDrawables[:0]
}

// drawOverlaySprites_475FE0 draws visible overlay sprites after the world
// pass. GAME.EXE PE32 file offset 0x075FE0.
func (c *Client) drawOverlaySprites_475FE0(viewport *noxrender.Viewport) {
	for _, drawable := range c.OverlayDrawables {
		if !c.DrawableInSight_4984B0(drawable) {
			continue
		}
		drawable.PreviouslyVisible = 1
		c.dispatchDrawableDraw(drawable, viewport)
		if noxflags.HasEngine(noxflags.EngineShowExtents) {
			nox_thing_debug_draw(viewport, drawable)
		}
		c.finishQueuedSpriteDraw_474681(drawable)
	}
	c.OverlayDrawables = c.OverlayDrawables[:0]
}

// doorDrawableDepth_4761B0 selects an end of the door according to which
// side the local player occupies. GAME.EXE uses the midpoint with no player.
// PE32 file offset 0x0761B0.
func doorDrawableDepth_4761B0(door, localPlayer *client.Drawable) int32 {
	directionX, directionY := client.DoorDirectionVector_5B6E58(uint32(door.AngleOrIdleState))
	doorY := int32(door.WorldPosition.Y)
	if localPlayer == nil {
		return doorY + directionY/2
	}

	sideOfDoor := (int32(localPlayer.WorldPosition.Y)-doorY)*directionX -
		(int32(localPlayer.WorldPosition.X)-int32(door.WorldPosition.X))*directionY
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
		return int32(drawable.WorldPosition.Y) + int32(int16(drawable.Elevation))
	}
	return doorDrawableDepth_4761B0(drawable, localPlayer)
}

// GAME.EXE 00475C0F and 00475C28 (PE32 0x075C0F, 0x075C28) sort
// drawables and walls with the same CRT routine and separate depth keys.
func (c *Client) sortWorldDrawQueues_475C0F() {
	if len(c.DrawableQueue) > 1 {
		player := c.ClientPlayerUnit()
		c.drawableDepths = sortWorldDrawDepths(c.DrawableQueue, c.drawableDepths, func(drawable *client.Drawable) int32 {
			return drawableDepthKey_476160(drawable, player)
		})
	}
	if len(c.DepthSortedWalls) > 1 {
		player := c.ClientPlayerUnit()
		c.wallDepths = sortWorldDrawDepths(c.DepthSortedWalls, c.wallDepths, func(wall *server.Wall) int32 {
			return client.WallDepthForPlayer_476080(wall, player)
		})
	}
}

func sortWorldDrawDepths[T any](items []T, scratch []worldDrawDepth[T], depth func(T) int32) []worldDrawDepth[T] {
	entries := slices.Grow(scratch[:0], len(items))[:len(items)]
	for i, item := range items {
		entries[i] = worldDrawDepth[T]{item: item, depth: depth(item)}
	}
	legacycrt.Sort_56624F(entries, func(left, right *worldDrawDepth[T]) int {
		// Both original comparators subtract as signed 32-bit integers.
		return int(left.depth - right.depth)
	})
	for i, entry := range entries {
		items[i] = entry.item
	}
	clear(entries)
	return entries[:0]
}

// nextSpriteDrawY_475C54 uses the signed PE32 Y coordinate for the merge.
// Sorting within the sprite queue uses the separate key at 00476160.
func nextSpriteDrawY_475C54(sprites []*client.Drawable) int32 {
	if len(sprites) == 0 {
		return math.MaxInt32
	}
	return int32(sprites[0].WorldPosition.Y)
}

func (c *Client) nextWallDrawY_475C6D(walls []*server.Wall) int32 {
	if len(walls) == 0 {
		return math.MaxInt32
	}
	// GAME.EXE 00475E38 recomputes the next wall depth after each wall draw.
	return client.WallDepthForPlayer_476080(walls[0], c.ClientPlayerUnit())
}

// mergeWorldDrawQueues_475BFB sorts the sprite and wall queues before drawing them by depth.
func (c *Client) mergeWorldDrawQueues_475BFB(vp *noxrender.Viewport) {
	c.sortWorldDrawQueues_475C0F()
	sprites := c.DrawableQueue
	walls := c.DepthSortedWalls
	spriteDepthY := nextSpriteDrawY_475C54(sprites)
	wallDepthY := c.nextWallDrawY_475C6D(walls)
	for len(sprites) > 0 || len(walls) > 0 {
		// GAME.EXE 00475C92 chooses the wall on equal depth.
		if spriteDepthY >= wallDepthY {
			if len(walls) != 0 {
				legacy.DrawWallSprite_473C10(vp, walls[0])
				walls = walls[1:]
			}
			wallDepthY = c.nextWallDrawY_475C6D(walls)
			continue
		}
		sprite := sprites[0]
		sprites = sprites[1:]
		spriteDepthY = nextSpriteDrawY_475C54(sprites)
		if c.canDrawDepthSortedSprite_475CC9(sprite) {
			c.drawDepthSortedSprite_475D4C(vp, sprite)
		}
	}
	c.DrawableQueue = c.DrawableQueue[:0]
}

// GAME.EXE 00475CC9–00475D46 (PE32 0x075CC9–0x075D46) filters the
// ground Crown and units without a recent position update.
func (c *Client) canDrawDepthSortedSprite_475CC9(sprite *client.Drawable) bool {
	const staleCreatureFrames = 5 // 00475D21 compares the unsigned frame difference.
	if sprite.TypeIDVal == memmap.Uint32(0x5D4594, crownDrawableTypeIndexOffset_6E0094) && c.srv.Teams.First() == nil {
		for player := c.Objs.FirstPlayerDrawable_45A000(); player != nil; player = player.NextPlayerDrawable_45A010() {
			if player.HasEnchant(server.ENCHANT_CROWN) {
				return false
			}
		}
	}
	class := sprite.Class()
	if !class.HasAny(object.MaskUnits) || c.srv.Frame()-sprite.LastNetworkUpdateFrame <= staleCreatureFrames {
		return true
	}
	if class.Has(object.ClassMonster) {
		animation := sprite.AnimationState
		return animation == uint32(things.MonsterAnimDie) || animation == uint32(things.MonsterAnimDead)
	}
	return c.ClientPlayerUnit() == sprite
}

// GAME.EXE 00475D4C–00475DEF (PE32 0x075D4C–0x075DEF) draws the sprite and
// updates the sight boundary, last visible frame, minimap, and health effects.
func (c *Client) drawDepthSortedSprite_475D4C(vp *noxrender.Viewport, sprite *client.Drawable) {
	c.drawCreatureBackEffects_4746C0(vp, sprite)
	if c.dispatchDrawableDraw(sprite, vp) == 0 {
		return
	}
	if noxflags.HasEngine(noxflags.EngineShowExtents) {
		nox_thing_debug_draw(vp, sprite)
	}
	sprite.OnVisibleSightBoundary = 0
	drawSpriteShinySpot_47464F(vp, sprite)
	c.drawCreatureFrontEffects_474E60(vp, sprite)
	legacy.DrawDrawableTrails_495BB0(sprite, vp)
	if sprite.FadingFromSight == 0 && sprite.HiddenByServer == 0 {
		sprite.LastVisibleDrawFrame = c.srv.Frame()
	}
	if legacy.DrawableImmobileMinimapMarker_459DB0(sprite) != 0 {
		c.Objs.AddMinimapMarkerReasons_459DD0(sprite, ntype.MinimapMarkerObject)
	}
	if sprite.Class().HasAny(object.MaskUnits | object.ClassMonsterGenerator) {
		legacy.DrawHealthChangeIndicators_49A6A0(vp, sprite)
	}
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
	if canQueueBackWallDrawable_4756E0(drawable) {
		if len(c.PreFloorDrawables) < client.LayerDrawableQueueLimit_475577 {
			c.PreFloorDrawables = append(c.PreFloorDrawables, drawable)
		}
		return
	}
	if canQueueFrontLayerDrawable_475740(drawable) {
		if len(c.PreWallDrawables) < client.LayerDrawableQueueLimit_475577 {
			c.PreWallDrawables = append(c.PreWallDrawables, drawable)
		}
		return
	}
	if canQueueOverlayDrawable_4757A0(drawable) {
		if len(c.OverlayDrawables) < client.LayerDrawableQueueLimit_475577 {
			c.OverlayDrawables = append(c.OverlayDrawables, drawable)
		}
		return
	}
	if !canQueueWorldDrawable_4757D0(drawable) {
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
	if len(c.DrawableQueue) < client.WorldDrawableQueueLimit_4756B4 {
		c.DrawableQueue = append(c.DrawableQueue, drawable)
	}
}

func canQueueBackWallDrawable_4756E0(dr *client.Drawable) bool {
	if dr == nil || dr.DrawFuncPtr == nil {
		return false
	}
	staticDraw := dr.DrawFuncPtr == legacy.Get_nox_thing_static_draw() || dr.DrawFuncPtr == legacy.Get_nox_thing_static_random_draw()
	return client.DrawableBackWallQueue(dr, staticDraw)
}

func canQueueFrontLayerDrawable_475740(dr *client.Drawable) bool {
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

func canQueueOverlayDrawable_4757A0(dr *client.Drawable) bool {
	return client.DrawableOverlayQueue(dr)
}

func canQueueWorldDrawable_4757D0(dr *client.Drawable) bool {
	return client.DrawableWorldQueue(dr)
}

func (c *Client) prepareWorldViewport_475810(vp *noxrender.Viewport) {
	if *memmap.PtrUint32(0x5D4594, crownDrawableTypeIndexOffset_6E0094) == 0 {
		*memmap.PtrUint32(0x5D4594, crownDrawableTypeIndexOffset_6E0094) = uint32(c.Things.IndByID("Crown"))
	}
	c.clearCursorOutsideViewport_477F80(vp)
	*memmap.PtrUint32(0x973F18, legacy.RecordImagePositionOffset_973F5C) = 0
	r := c.r
	if left := vp.Screen.Min.X; left != 0 {
		c.GUI.ViewportInset_973F40 = 1
		top := vp.Screen.Min.Y
		right := vp.Screen.Max.X + 1
		bottom := vp.Screen.Max.Y
		r.SetFullRenderClip_437290()
		data := r.Data()
		if c.GUI.ViewportMarginsDirty_973F78 != 0 {
			rect := r.PixBufferRect()
			background := legacy.Get_nox_color_black_2650656()
			data.SetColor2Packed(background)
			r.DrawRectFilledOpaquePacked(0, 0, rect.Dx(), top, background)
			r.DrawRectFilledOpaquePacked(0, bottom, rect.Dx(), rect.Dy()-bottom, background)
			r.DrawRectFilledOpaquePacked(0, top, left, bottom-top, background)
			r.DrawRectFilledOpaquePacked(right, top, rect.Dx()-right, bottom-top, background)
			c.GUI.ViewportMarginsDirty_973F78 = 0
		}
		border := memmap.Uint32(0x85B3FC, legacy.DefaultGrayColorOffset_85B7B8)
		data.SetColor2Packed(border)
		r.DrawBorderPacked(left-2, top-2, right-left+4, bottom-top+4, border)
	} else {
		c.GUI.ViewportInset_973F40 = 0
	}
	r.Data().SetRenderClipRect_49F6F0(vp.Screen.Min, vp.Size)
}

const (
	// GAME.EXE has identical read-only settings for cone and radial lights.
	lightMaxIntensity_5A9BE4  = 0x1f0000 // Radial: 005A9BF0.
	lightDistanceScale_5A9BE8 = 961      // Radial: 005A9BF4.
	lightBias_5A9BEC          = 0x40000  // Radial: 005A9BF8.

	minimumDrawableLightIntensityOffset_5ACD58 = 0x5ACD58 - 0x587000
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
	if dr.Flags().Has(object.FlagFlicker) {
		maximumFlicker := int(intensityFixed >> 18)
		if maximumFlicker == -1 {
			return // A zero divisor at GAME.EXE 00416022 would fault.
		}
		intensityFixed += int32(c.srv.Rand.Other.Int(0, maximumFlicker)) << 16
		// GAME.EXE 004691ED stores this radius argument in binary32 toward zero.
		radius = client.LightRadius(legacycrt.Float32TowardZero(float64(intensityFixed) / 0x10000))
	}
	if intensityFixed <= drawableLightCutoffFixed16_4691FA() {
		return
	}
	gridOrigin := image.Pt(c.tiles.lightGridOriginX_85B7C8, c.tiles.lightGridOriginY_85B7CC)
	gridOffset := dr.Pos().Sub(gridOrigin)
	if dr.LightDirectionMode == client.DrawableLightRadialMode {
		c.accumulateRadialLight_469265(dr, gridOffset, radius, uint32(intensityFixed))
		return
	}
	c.accumulateDirectionalLight_469421(dr, gridOffset, radius, uint32(intensityFixed))
}

// drawableLightCutoffFixed16_4691FA reads the live minimum before converting
// it to a signed 16.16 intensity. Keep the minimum of one for a raw value
// outside that range, so a fractional intensity cannot reach the divisor.
func drawableLightCutoffFixed16_4691FA() int32 {
	minimum := memmap.Float32(0x587000, minimumDrawableLightIntensityOffset_5ACD58)
	return max(legacycrt.TruncateSignedDWORD(minimum*0x10000), 0x10000)
}

// accumulateRadialLight_469265 shades grid cells inside the light's radius.
// GAME.EXE PE32 file offset 0x069265.
func (c *Client) accumulateRadialLight_469265(dr *client.Drawable, gridOffset image.Point, radius int, intensity uint32) {
	biasedIntensity := min(intensity, lightMaxIntensity_5A9BE4) + lightBias_5A9BEC
	minColumn := max(0, (gridOffset.X-radius)/common.GridStep)
	maxColumn := min(lightGridW-1, (gridOffset.X+radius)/common.GridStep)
	minRow := max(0, (gridOffset.Y-radius)/common.GridStep)
	maxRow := min(lightGridH-1, (gridOffset.Y+radius)/common.GridStep)
	// GAME.EXE 00469361 compares the low DWORDs of the squared distances.
	radiusSquared := uint32(radius * radius)
	wholeIntensity := intensity >> 16
	intensitySquared := wholeIntensity * wholeIntensity
	for row := minRow; row <= maxRow; row++ {
		dy := gridOffset.Y - common.GridStep*row
		for column := minColumn; column <= maxColumn; column++ {
			dx := gridOffset.X - common.GridStep*column
			distanceSquared := uint32(dx*dx + dy*dy)
			if distanceSquared > radiusSquared {
				continue
			}
			if contribution, ok := lightCellIntensity_46936A(distanceSquared, intensitySquared, biasedIntensity); ok {
				c.accumulateLightCell_4695E0(column, row, dr.LightColor, contribution, dr.SubtractLight != 0)
			}
		}
	}
}

// accumulateDirectionalLight_469421 rasterizes the cone's two halves in order.
// GAME.EXE PE32 file offset 0x069421.
func (c *Client) accumulateDirectionalLight_469421(dr *client.Drawable, gridOffset image.Point, radius int, intensity uint32) {
	// The PE32 shift keeps the low DWORD before the signed division by GridStep.
	coneOrigin := image.Pt(
		int((int32(gridOffset.X)<<16)/common.GridStep),
		int((int32(gridOffset.Y)<<16)/common.GridStep),
	)
	radiusFixed := int((int32(radius) << 16) / common.GridStep)
	axisEnd := coneOrigin.Add(coneLightVector(radiusFixed, dr.LightDir))
	firstEdgeEnd := coneOrigin.Add(coneLightVector(radiusFixed, dr.LightDir+dr.LightPenumbra))
	// GAME.EXE 00469520 subtracts the penumbra angle for the opposite edge.
	secondEdgeEnd := coneOrigin.Add(coneLightVector(radiusFixed, dr.LightDir-dr.LightPenumbra))
	c.rasterizeLightTriangle_4696B0(coneOrigin, firstEdgeEnd, axisEnd, gridOffset, intensity, dr.LightColor)
	c.rasterizeLightTriangle_4696B0(coneOrigin, axisEnd, secondEdgeEnd, gridOffset, intensity, dr.LightColor)
}

func coneLightVector(radiusFixed int, angle uint16) image.Point {
	// GAME.EXE 004C1C60 multiplies signed fixed-point operands.
	cosine := noxrender.FixedSine_85E3E0(int((angle + 0x4000) >> 4))
	sine := noxrender.FixedSine_85E3E0(int(angle >> 4))
	return image.Pt(
		mulFixed16_4C1C60(radiusFixed, int(cosine)<<4),
		mulFixed16_4C1C60(radiusFixed, int(sine)<<4),
	)
}

func mulFixed16_4C1C60(lhs, rhs int) int {
	product := int64(int32(lhs)) * int64(int32(rhs))
	return int(int32(product >> 16))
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

	// GAME.EXE 00469650 adds the channel deltas as signed DWORDs before clipping.
	*cell = noxrender.RGB{
		R: min(max(int(int32(redDelta+cell.R)), 0), 0xFF0000),
		G: min(max(int(int32(greenDelta+cell.G)), 0), 0xFF0000),
		B: min(max(int(int32(blueDelta+cell.B)), 0), 0xFF0000),
	}
	c.tiles.dirtyLightCols[column] = true
}

// drawFloor_481C20 prepares the terrain cache and stamps drawable pixels
// before compositing the visible floor. GAME.EXE PE32 file offset 0x081C20.
func (c *Client) drawFloor_481C20(viewport *noxrender.Viewport) {
	legacy.AdvanceFloorStampPass_5ACD44()
	worldOrigin := viewport.ToWorldPos(image.Pt(0, 0))
	if !texturedFloors_5ACD4C && legacy.FloorTexturesRequired_6F7A58() == 1 {
		texturedFloorPreference_5ACD50 = false
		texturedFloors_5ACD4C = true
		selectFloorDrawFunctions_481420()
	}
	if legacy.FloorTexturesRequired_6F7A58() == 1 && !texturedFloorPreference_5ACD50 && c.srv.Frame()%30 == 0 && legacy.VisibleFloorRequiresTexturesInWorld_482570(viewport, c.srv.Server) == 0 {
		legacy.SetFloorTexturesRequired_6F7A58(0)
		texturedFloors_5ACD4C = texturedFloorPreference_5ACD50
		selectFloorDrawFunctions_481420()
	}
	legacy.BeginFloorFrameInWorld(viewport, c.srv.Server, c.r.GetBag())
	defer legacy.EndFloorFrame()
	c.drawPreFloorSprites_4745F0(viewport)
	if texturedFloors_5ACD4C {
		c.drawTexturedFloor_482305(worldOrigin)
	} else {
		c.drawSolidFloor_4821A6(worldOrigin)
	}
}

func (t *clientTileData) sightCrossingCount(screenRow int) int {
	// A clipped wall can step beyond the raster while looking for a visible run.
	if screenRow < 0 || screenRow >= len(t.sightScanlineCrossingCounts_956A00) {
		return 0
	}
	return t.sightScanlineCrossingCounts_956A00[screenRow]
}

// SightScanlineIntersects_4C5630 checks both endpoints of each visible span
// inclusively. GAME.EXE PE32 offset 0x0C5630.
func (c *Client) SightScanlineIntersects_4C5630(leftX, rightX, screenRow int) int {
	crossingCount := c.tiles.sightCrossingCount(screenRow)
	if crossingCount <= 0 {
		return 0
	}
	scanline := &c.tiles.sightScanlineCrossings_957820[screenRow]
	for crossingIndex := 0; crossingIndex < crossingCount; crossingIndex += 2 {
		if leftX <= scanline.crossingX[crossingIndex+1] && rightX >= scanline.crossingX[crossingIndex] {
			return 1
		}
	}
	return 0
}

// insertSightScanlineCrossing_4C5430 keeps equal X crossings in insertion order.
// GAME.EXE PE32 offset 0x0C5430.
func (c *Client) insertSightScanlineCrossing_4C5430(crossingX, screenRow int) {
	if screenRow < 0 || screenRow >= len(c.tiles.sightScanlineCrossingCounts_956A00) {
		return
	}
	crossingCount := c.tiles.sightScanlineCrossingCounts_956A00[screenRow]
	if crossingCount >= sightCrossingsPerRow {
		return
	}
	scanline := &c.tiles.sightScanlineCrossings_957820[screenRow]
	insertIndex := 0
	for ; insertIndex < crossingCount; insertIndex++ {
		if crossingX < scanline.crossingX[insertIndex] {
			break
		}
	}
	if insertIndex < crossingCount {
		copy(scanline.crossingX[insertIndex+1:crossingCount+1], scanline.crossingX[insertIndex:crossingCount])
	}
	c.tiles.sightScanlineCrossingCounts_956A00[screenRow] = crossingCount + 1
	scanline.crossingX[insertIndex] = crossingX
	if screenRow < c.tiles.sightFirstScanline_9569EC {
		c.tiles.sightFirstScanline_9569EC = screenRow
	}
	if screenRow > c.tiles.sightLastScanline_973A20 {
		c.tiles.sightLastScanline_973A20 = screenRow
	}
}

// buildSightScanlines_4C52E0 rasterizes each edge from its upper row up to
// its exclusive lower row. GAME.EXE PE32 offset 0x0C52E0.
func (c *Client) buildSightScanlines_4C52E0(vertices []image.Point) {
	clear(c.tiles.sightScanlineCrossingCounts_956A00[:])
	c.tiles.sightFirstScanline_9569EC = nox_win_height
	c.tiles.sightLastScanline_973A20 = 0
	for vertexIndex, edgeStart := range vertices {
		edgeEnd := vertices[0]
		if vertexIndex+1 < len(vertices) {
			edgeEnd = vertices[vertexIndex+1]
		}
		if edgeStart.Y == edgeEnd.Y {
			continue
		}
		upperVertex, lowerVertex := edgeStart, edgeEnd
		if edgeStart.Y > edgeEnd.Y {
			upperVertex, lowerVertex = edgeEnd, edgeStart
		}
		if upperVertex.X == lowerVertex.X {
			for screenRow := upperVertex.Y; screenRow < lowerVertex.Y; screenRow++ {
				c.insertSightScanlineCrossing_4C5430(upperVertex.X, screenRow)
			}
			continue
		}

		horizontalStep := 1
		horizontalExtent := lowerVertex.X - upperVertex.X
		if horizontalExtent < 0 {
			horizontalStep = -1
			horizontalExtent = -horizontalExtent
		}
		verticalExtent := lowerVertex.Y - upperVertex.Y
		// GAME.EXE 004C53E8 subtracts the vertical extent once for each
		// whole X step. Carry only the remainder between scanlines.
		wholeStepPerRow := horizontalStep * (horizontalExtent / verticalExtent)
		remainderPerRow := horizontalExtent % verticalExtent
		crossingX, edgeError := upperVertex.X, 0
		for screenRow := upperVertex.Y; screenRow < lowerVertex.Y; screenRow++ {
			c.insertSightScanlineCrossing_4C5430(crossingX, screenRow)
			crossingX += wholeStepPerRow
			edgeError += remainderPerRow
			if edgeError >= verticalExtent {
				edgeError -= verticalExtent
				crossingX += horizontalStep
			}
		}
	}
}

func (c *Client) ClipWallSegment(segmentStart, segmentEnd image.Point, leftClipX, rightClipX int) (int, int, bool) {
	visible := c.ClipWallSegmentToSight_4C42A0(segmentStart, segmentEnd, &leftClipX, &rightClipX) != 0
	return leftClipX, rightClipX, visible
}

// clipHorizontalWallSegment_4C42BD uses the first qualifying span at the segment
// row. GAME.EXE 004C43BB reports success with right X set to zero after all spans
// are exhausted. The horizontal path begins at PE32 offset 0x0C42BD.
func (c *Client) clipHorizontalWallSegment_4C42BD(segmentStart, segmentEnd image.Point, leftClipX, rightClipX *int) int32 {
	screenRow := int(int32(segmentStart.Y))
	if c.tiles.sightCrossingCount(screenRow) == 0 {
		return 0
	}
	startX, endX := int32(segmentStart.X), int32(segmentEnd.X)
	segmentLeftX := legacycrt.Float32TowardZero(float64(min(startX, endX)))
	segmentRightX := legacycrt.Float32TowardZero(float64(max(startX, endX)))
	if screenRow >= nox_win_height {
		screenRow = nox_win_height - 1
	}
	if segmentLeftX < 0 {
		segmentLeftX = 0
	}
	screenWidth := float64(int32(nox_win_width))
	if float64(segmentLeftX) > screenWidth {
		segmentLeftX = legacycrt.Float32TowardZero(screenWidth)
	}
	crossingCount := c.tiles.sightCrossingCount(screenRow)
	for crossingIndex := 0; crossingIndex < crossingCount; crossingIndex += 2 {
		scanline := &c.tiles.sightScanlineCrossings_957820[screenRow]
		spanLeftX := int32(scanline.crossingX[crossingIndex])
		spanRightX := int32(scanline.crossingX[crossingIndex+1])
		if float64(spanLeftX) > float64(segmentLeftX) {
			if int32(*leftClipX) < spanLeftX {
				*leftClipX = int(spanLeftX)
			}
			if float64(spanRightX) < float64(segmentRightX) && int32(*rightClipX) > spanRightX {
				*rightClipX = int(spanRightX)
			}
			return 1
		}
		if float64(segmentLeftX) <= float64(spanRightX) && float64(segmentRightX) > float64(spanRightX) {
			if int32(*rightClipX) > spanRightX {
				*rightClipX = int(spanRightX)
			}
			return 1
		}
		if float64(segmentRightX) <= float64(spanRightX) {
			return 1
		}
	}
	*rightClipX = 0
	return 1
}

const (
	wallSightRightEdgeTolerance = 2 // GAME.EXE 004C45C0 includes two pixels beyond the span's right crossing.
	wallSightEntryPadding       = 1 // GAME.EXE 004C46B7 backs up one pixel from the first visible sample.
)

// wallSightContainsSample_4C4593 checks the visible spans for the current wall
// sample. GAME.EXE PE32 file offset 0x0C4593.
func (t *clientTileData) wallSightContainsSample_4C4593(screenRow int32, sampleX float32) bool {
	crossingCount := t.sightCrossingCount(int(screenRow))
	if crossingCount <= 0 {
		return false
	}
	scanline := &t.sightScanlineCrossings_957820[screenRow]
	for crossingIndex := 0; crossingIndex < crossingCount; crossingIndex += 2 {
		spanLeftX := int32(scanline.crossingX[crossingIndex])
		spanRightX := int32(scanline.crossingX[crossingIndex+1]) + wallSightRightEdgeTolerance
		if float64(spanLeftX) <= float64(sampleX) && float64(spanRightX) >= float64(sampleX) {
			return true
		}
	}
	return false
}

// wallSightColumnAtRowOffset_4C44D4 advances the column by several rows
// before storing it as binary32. GAME.EXE PE32 file offset 0x0C44D4.
func wallSightColumnAtRowOffset_4C44D4(column, xPerRow float32, rowOffset float64) float32 {
	deltaX := legacycrt.Mul53TowardZero(rowOffset, float64(xPerRow))
	return legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(column), deltaX))
}

// advanceWallSightSample_4C45E4 stores the next column with the original x87
// rounding mode. GAME.EXE PE32 file offset 0x0C45E4.
func advanceWallSightSample_4C45E4(sampleX, xPerRow float32) float32 {
	return legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(sampleX), float64(xPerRow)))
}

// ClipWallSegmentToSight_4C42A0 clips the caller's X bounds to the first visible
// run of a screen-space segment. GAME.EXE PE32 offset 0x0C42A0.
func (c *Client) ClipWallSegmentToSight_4C42A0(segmentStart, segmentEnd image.Point, leftClipX, rightClipX *int) int32 {
	if int32(segmentStart.Y) == int32(segmentEnd.Y) {
		return c.clipHorizontalWallSegment_4C42BD(segmentStart, segmentEnd, leftClipX, rightClipX)
	}
	return c.clipWallSegmentAcrossRows_4C4427(segmentStart, segmentEnd, leftClipX, rightClipX)
}

// clipWallSegmentAcrossRows_4C4427 starts at the endpoint with smaller X and
// steps one row at a time in either direction. GAME.EXE PE32 offset 0x0C4427.
func (c *Client) clipWallSegmentAcrossRows_4C4427(segmentStart, segmentEnd image.Point, leftClipX, rightClipX *int) int32 {
	leftVertex, rightVertex := segmentStart, segmentEnd
	if int32(segmentStart.X) > int32(segmentEnd.X) {
		leftVertex, rightVertex = segmentEnd, segmentStart
	}
	entryRow, exitRow := int32(leftVertex.Y), int32(rightVertex.Y)
	entryX := legacycrt.Float32TowardZero(float64(int32(leftVertex.X)))
	exitX := legacycrt.Float32TowardZero(float64(int32(rightVertex.X)))
	rowsToScan := exitRow - entryRow
	rowStep := int32(1)
	if rowsToScan < 0 {
		rowsToScan = -rowsToScan
		rowStep = -1
	}
	xDelta := legacycrt.Add53TowardZero(float64(exitX), -float64(entryX))
	xPerRow := legacycrt.Float32TowardZero(legacycrt.Div53TowardZero(xDelta, float64(rowsToScan)))
	screenHeight := int32(nox_win_height)
	if entryRow < 0 {
		entryX = wallSightColumnAtRowOffset_4C44D4(entryX, xPerRow, -float64(entryRow))
		entryRow = 0
	} else if entryRow >= screenHeight {
		if exitRow >= screenHeight {
			return 0
		}
		rowsBelowScreen := entryRow - screenHeight + 1
		entryRow = screenHeight - 1
		entryX = wallSightColumnAtRowOffset_4C44D4(entryX, xPerRow, float64(rowsBelowScreen))
		entryClipX := server.X87TruncateSignedDWORD419A70(entryX)
		if int32(*leftClipX) < entryClipX {
			*leftClipX = int(entryClipX)
		}
	}
	if exitRow < 0 {
		rowsToScan += exitRow
	} else if exitRow >= screenHeight {
		clippedRows := screenHeight - exitRow + rowsToScan - 1
		exitX = wallSightColumnAtRowOffset_4C44D4(entryX, xPerRow, float64(clippedRows))
		exitClipX := server.X87TruncateSignedDWORD419A70(exitX)
		if int32(*rightClipX) > exitClipX {
			*rightClipX = int(exitClipX)
		}
		rowsToScan = clippedRows
	}
	if entryX < 0 {
		// GAME.EXE 004C4554 clears the X value before subtracting its integer value from Y.
		entryX = 0
	}
	screenWidth := float64(int32(nox_win_width))
	if float64(exitX) > screenWidth {
		overhang := legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(exitX), -screenWidth))
		rowsToScan -= server.X87TruncateSignedDWORD419A70(overhang)
	}

	entryVisible := c.tiles.wallSightContainsSample_4C4593(entryRow, entryX)
	screenRow := entryRow + rowStep
	remainingRows := rowsToScan - 1
	sampleX := advanceWallSightSample_4C45E4(entryX, xPerRow)
	if !entryVisible {
		for remainingRows > 0 {
			if c.tiles.wallSightContainsSample_4C4593(screenRow, sampleX) {
				firstVisibleX := server.X87TruncateSignedDWORD419A70(sampleX) - wallSightEntryPadding
				if int32(*leftClipX) < firstVisibleX {
					*leftClipX = int(firstVisibleX)
				}
				break
			}
			screenRow += rowStep
			sampleX = advanceWallSightSample_4C45E4(sampleX, xPerRow)
			remainingRows--
		}
		if remainingRows == 0 {
			return 0
		}
	}
	for ; remainingRows > 0; remainingRows-- {
		if !c.tiles.wallSightContainsSample_4C4593(screenRow, sampleX) {
			exitClipX := server.X87TruncateSignedDWORD419A70(sampleX)
			if int32(*rightClipX) > exitClipX {
				*rightClipX = int(exitClipX)
			}
			return 1
		}
		screenRow += rowStep
		sampleX = advanceWallSightSample_4C45E4(sampleX, xPerRow)
	}
	return 1
}

// drawSolidFloor_4821A6 copies the visible spans from the terrain ring.
// GAME.EXE PE32 file offset 0x0821A6.
func (c *Client) drawSolidFloor_4821A6(worldOrigin image.Point) {
	screenToFloorBuffer := worldOrigin.Sub(image.Pt(legacy.FloorBufferWorldX_973CB8(), legacy.FloorBufferWorldY_973CBC()))
	for screenY := c.tiles.sightFirstScanline_9569EC; screenY < c.tiles.sightLastScanline_973A20; screenY++ {
		crossings := &c.tiles.sightScanlineCrossings_957820[screenY].crossingX
		crossingCount := c.tiles.sightScanlineCrossingCounts_956A00[screenY]
		destinationRow := noxPixBuffer.img.Row(screenY)
		for crossing := 0; crossing < crossingCount; crossing += 2 {
			spanLeft, spanRight := crossings[crossing], crossings[crossing+1]
			bufferPosition := screenToFloorBuffer.Add(image.Pt(spanLeft, screenY))
			sourcePixel := c.tiles.floorSpanSourcePixel_482206(bufferPosition)
			c.tiles.copyFloorSpan_48225A(destinationRow[spanLeft:spanRight], sourcePixel)
		}
	}
}

// drawTexturedFloor_482305 composites lit spans and duplicates the preceding
// row on alternate low-resolution rows. GAME.EXE PE32 file offset 0x082305.
func (c *Client) drawTexturedFloor_482305(worldOrigin image.Point) {
	firstRow := c.tiles.sightFirstScanline_9569EC
	lastRow := c.tiles.sightLastScanline_973A20
	lightOriginX := c.tiles.lightGridOriginX_85B7C8
	lightOriginY := c.tiles.lightGridOriginY_85B7CC
	worldPixel := image.Pt(0, worldOrigin.Y+firstRow)
	softLights := !noxflags.HasEngine(noxflags.EngineNoSoftLights)
	lightMask := floorLightCoefficientMask_430D40()
	if softLights {
		for column := range c.tiles.floorLightRamps_84EB20 {
			c.tiles.floorLightRamps_84EB20[column].row = -1
		}
	}
	lightRow := (worldPixel.Y - lightOriginY) / common.GridStep
	rowInLightCell := worldPixel.Y - common.GridStep*lightRow - lightOriginY
	pixels := c.r.PixBuffer()
	highRes := legacy.Get_nox_client_highResFloors_154952() != 0
	for screenY := firstRow; screenY < lastRow; screenY++ {
		if rowInLightCell == common.GridStep {
			rowInLightCell = 0
			lightRow++
		}
		crossings := &c.tiles.sightScanlineCrossings_957820[screenY].crossingX
		crossingCount := c.tiles.sightScanlineCrossingCounts_956A00[screenY]
		if highRes || worldPixel.Y&1 == 0 || screenY == 0 {
			for crossing := 0; crossing < crossingCount; crossing += 2 {
				spanLeft, spanRight := crossings[crossing], crossings[crossing+1]
				spanWidth := spanRight - spanLeft
				if spanWidth == 0 {
					// The PE32 MMX tail at 00480575 can touch pixels even
					// when the two sight crossings enclose no visible floor.
					continue
				}
				worldPixel.X = spanLeft + worldOrigin.X
				lightColumn := (worldPixel.X - lightOriginX) / common.GridStep
				if softLights {
					c.updateFloorSpanLightRamps_482469(lightColumn, lightRow, lightOriginX, spanRight+worldOrigin.X)
				}
				destinationStart := pixels.PixOffset(spanLeft, screenY)
				destination := pixels.Pix[destinationStart : destinationStart+spanWidth]
				c.drawTexturedFloorSpan_480950(worldPixel, lightColumn, rowInLightCell, lightMask, destination)
			}
		} else {
			copyPreviousFloorSpans_4823CC(pixels, screenY, crossings, crossingCount)
		}
		rowInLightCell++
		worldPixel.Y++
	}
}

// GAME.EXE 00482469, PE32 file offset 0x082469. The ramp just past the
// span is needed to interpolate the pixels in the last cell.
func (c *Client) updateFloorSpanLightRamps_482469(firstColumn, lightRow, lightOriginX, worldRight int) {
	rampLimitX := worldRight + common.GridStep
	for column, rampX := firstColumn, lightOriginX+common.GridStep*firstColumn; rampX < rampLimitX; column, rampX = column+1, rampX+common.GridStep {
		if c.tiles.floorLightRamps_84EB20[column].row != lightRow {
			c.updateFloorLightRamp_4814F0(image.Pt(column, lightRow))
		}
	}
}

// GAME.EXE 004823CC, PE32 file offset 0x0823CC. Alternate low-resolution
// rows reuse the preceding row only inside the current visible spans.
func copyPreviousFloorSpans_4823CC(pixels *noximage.Image16, screenY int, crossings *[sightCrossingsPerRow]int, crossingCount int) {
	for crossing := 0; crossing < crossingCount; crossing += 2 {
		spanLeft, spanRight := crossings[crossing], crossings[crossing+1]
		spanWidth := spanRight - spanLeft
		destinationStart := pixels.PixOffset(spanLeft, screenY)
		previousRowStart := pixels.PixOffset(spanLeft, screenY-1)
		copy(pixels.Pix[destinationStart:destinationStart+spanWidth], pixels.Pix[previousRowStart:previousRowStart+spanWidth])
	}
}

// floorSpanSourcePixel_482206 applies the physical wrap to a position
// relative to the floor buffer origin. GAME.EXE PE32 file offset 0x082206.
func (t *clientTileData) floorSpanSourcePixel_482206(bufferPosition image.Point) int {
	bufferRow := bufferPosition.Y + legacy.FloorBufferWrapY_973CCC()
	bufferColumn := bufferPosition.X + legacy.FloorBufferWrapX_973CC8()
	sourcePixel := bufferRow*(t.floorBufferByteStride_973CA8/2) + bufferColumn
	if sourcePixel >= len(t.floorPixels) {
		sourcePixel -= len(t.floorPixels)
	}
	return sourcePixel
}

// copyFloorSpan_48225A copies an unshaded span and resumes at the start of
// the buffer when the source reaches its end. GAME.EXE PE32 offset 0x08225A.
func (t *clientTileData) copyFloorSpan_48225A(destination []uint16, sourcePixel int) {
	if len(t.floorPixels) == 0 {
		return
	}
	source := t.floorPixels[sourcePixel:]
	for len(destination) > 0 {
		copied := copy(destination, source)
		destination = destination[copied:]
		source = t.floorPixels
	}
}

const floorMMXCoefficientMask = 0xff00

func floorLightCoefficientMask_430D40() uint32 {
	if memmap.Uint32(0x5D4594, disableMMXOffset_699164) != 0 {
		return ^uint32(0)
	}
	// GAME.EXE selects 00480950 on MMX-capable CPUs. Its RGB555 span at
	// 00480290 takes the high byte of each light coefficient before shading.
	return floorMMXCoefficientMask
}

// drawTexturedFloorSpan_480950 shades a floor span while carrying the light
// gradient through a source wrap. GAME.EXE PE32 offsets 0x080950 and 0x080BE0.
func (c *Client) drawTexturedFloorSpan_480950(worldPixel image.Point, lightColumn, rowInLightCell int, lightMask uint32, destination []uint16) {
	if len(destination) == 0 {
		return
	}
	bufferOrigin := image.Pt(legacy.FloorBufferWorldX_973CB8(), legacy.FloorBufferWorldY_973CBC())
	bufferPosition := worldPixel.Sub(bufferOrigin)
	// The MMX entry at 00480970 rejects a span whose start is outside the
	// logical bounds, before applying the physical ring offsets.
	if lightMask == floorMMXCoefficientMask &&
		(uint(bufferPosition.X) >= uint(c.tiles.floorBufferPixelWidth_973CA4) ||
			uint(bufferPosition.Y) >= uint(c.tiles.floorBufferPixelHeight_973CAC)) {
		return
	}
	materialPixels := c.tiles.floorPixels
	sourcePixel := c.tiles.floorSpanSourcePixel_482206(bufferPosition)
	if noxflags.HasEngine(noxflags.EngineNoSoftLights) {
		c.tiles.copyFloorSpan_48225A(destination, sourcePixel)
		return
	}
	if uint(sourcePixel) >= uint(len(materialPixels)) {
		sourcePixel %= len(materialPixels)
	}

	columnOffset := max(0, worldPixel.X-common.GridStep*lightColumn-c.tiles.lightGridOriginX_85B7C8)
	for len(destination) > 0 {
		leftColor := c.tiles.floorLightRamps_84EB20[lightColumn].colors[rowInLightCell]
		rightColor := c.tiles.floorLightRamps_84EB20[lightColumn+1].colors[rowInLightCell]
		redStep := c.tiles.floorLightChannelSteps_8529A0[255+(rightColor.R-leftColor.R)>>8]
		greenStep := c.tiles.floorLightChannelSteps_8529A0[255+(rightColor.G-leftColor.G)>>8]
		blueStep := c.tiles.floorLightChannelSteps_8529A0[255+(rightColor.B-leftColor.B)>>8]
		red := uint32(leftColor.R + columnOffset*redStep)
		green := uint32(leftColor.G + columnOffset*greenStep)
		blue := uint32(leftColor.B + columnOffset*blueStep)
		redDelta, greenDelta, blueDelta := uint32(redStep), uint32(greenStep), uint32(blueStep)
		litWidth := min(len(destination), common.GridStep-columnOffset)
		// Split the source at the ring boundary to keep all reads inside
		// the buffer and carry the light gradient into the next chunk.
		for span := destination[:litWidth]; len(span) > 0; {
			width := min(len(span), len(materialPixels)-sourcePixel)
			outputPixels := span[:width]
			inputPixels := materialPixels[sourcePixel : sourcePixel+width]
			if redDelta|greenDelta|blueDelta == 0 {
				lightRed, lightGreen, lightBlue := red&lightMask, green&lightMask, blue&lightMask
				for i, pixel := range inputPixels {
					outputPixels[i] = noxrender.ShadeRGB555(pixel, lightRed, lightGreen, lightBlue)
				}
			} else {
				for i, pixel := range inputPixels {
					outputPixels[i] = noxrender.ShadeRGB555(pixel, red&lightMask, green&lightMask, blue&lightMask)
					red += redDelta
					green += greenDelta
					blue += blueDelta
				}
			}
			span = span[width:]
			sourcePixel += width
			if sourcePixel == len(materialPixels) {
				sourcePixel = 0
			}
		}
		destination = destination[litWidth:]
		lightColumn++
		columnOffset = 0
	}
}

func (c *Client) rasterizeLightTriangle_4696B0(vertexA, vertexB, vertexC, lightOrigin image.Point, intensity uint32, lightColor noxrender.RGB) {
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

func (c *Client) shadeLightTriangleRows_4697C0(firstEdge, secondEdge []int, lightOrigin image.Point, intensity uint32, lightColor noxrender.RGB) {
	firstRow := max(firstEdge[0], secondEdge[0])
	rowLimit := min(firstEdge[0]+firstEdge[1], secondEdge[0]+secondEdge[1])
	if rowLimit-firstRow <= 1 {
		return
	}
	biasedIntensity := min(intensity, lightMaxIntensity_5A9BE4) + lightBias_5A9BEC
	wholeIntensity := intensity >> 16
	intensitySquared := wholeIntensity * wholeIntensity
	dy := common.GridStep*firstRow - lightOrigin.Y
	for row := firstRow; row < rowLimit; row++ {
		rightColumn := secondEdge[row+2]
		leftColumn := firstEdge[row+2]
		dx := common.GridStep*leftColumn - lightOrigin.X
		dySquared := dy * dy
		for column := leftColumn; column < rightColumn; column++ {
			distanceSquared := uint32(dySquared + dx*dx)
			if contribution, ok := lightCellIntensity_46936A(distanceSquared, intensitySquared, biasedIntensity); ok {
				c.accumulateLightCell_4695E0(column, row, lightColor, contribution, false)
			}
			dx += common.GridStep
		}
		dy += common.GridStep
	}
}

// lightCellIntensity_46936A starts with the radial distance scaling at
// 0046936A. The cone uses the same scale at 0046988C. Both divide the
// scaled DWORD distance unsigned before the signed 16.16 division.
func lightCellIntensity_46936A(distanceSquared, intensitySquared, biasedIntensity uint32) (int, bool) {
	scaledDistance := 66 * distanceSquared * lightDistanceScale_5A9BE8
	falloff := int32(scaledDistance/intensitySquared + 0x10000)
	attenuated := uint32(divFixed16_4C1C70(int32(biasedIntensity), falloff))
	if attenuated <= lightBias_5A9BEC { // GAME.EXE uses JA after the signed division.
		return 0, false
	}
	return int(int32((attenuated - lightBias_5A9BEC) << 3)), true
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

func divFixed16_4C1C70(numerator, denominator int32) int32 {
	if denominator == 0 {
		return 0
	}
	quotient := (int64(numerator) << 16) / int64(denominator)
	if quotient < math.MinInt32 || quotient > math.MaxInt32 {
		// Keep the cell unchanged if the original IDIV would fault.
		return 0
	}
	return int32(quotient)
}
