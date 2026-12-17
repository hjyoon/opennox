package opennox

import (
	"fmt"
	"image"
	"image/color"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	// GAME.EXE 004692A0 and 004692DD cap the grid at column 56 and row 44.
	originalLightGridColumns = 57
	originalLightGridRows    = 45
	// OpenNox extends the grid to cover its larger render targets.
	lightGridW = originalLightGridColumns * 4
	lightGridH = originalLightGridRows * 4
	lightGrid  = common.GridStep
)

var (
	nox_video_renderTargetFlags    = 0
	texturedFloors_5ACD4C          = true      // PE32 file offset 0x1ACD4C. GAME.EXE 00444729 enables floor textures.
	texturedFloorPreference_5ACD50 = true      // PE32 file offset 0x1ACD50. GAME.EXE 004CB722 saves the selected preference.
	lockHighResFloors_6F7A54       = false     // GAME.EXE 00444723 sets this PE32 zero-initialized flag.
	showTooltips_59ABC8            = true      // PE32 file offset 0x19ABC8. GAME.EXE 00444652 enables tooltips.
	drawFrontWalls_59ABAC          = true      // PE32 file offset 0x19ABAC. GAME.EXE 0044470B enables front walls.
	viewportWorldOffset_6E0080     image.Point // PE32 X at 006E0080 and Y at 006E0084.
)

const (
	sightCrossingsPerRow = 32 // GAME.EXE 004C543D caps each row at 32 signed DWORDs.
	sightRasterRows      = noxMaxHeight + 150
)

type sightScanline struct {
	crossingX [sightCrossingsPerRow]int // PE32 4 bytes per crossing and 0x80 bytes per row.
}

type floorLightRamp struct {
	row         int                            // PE32 offset 0x00.
	colors      [common.GridStep]noxrender.RGB // PE32 offset 0x04.
	top, bottom noxrender.RGB
	valid       bool
}

type clientTileData struct {
	lightGridOriginX_85B7C8            int
	lightGridOriginY_85B7CC            int
	floorPixels                        []uint16
	freeFloorPixels                    func()
	sightScanlineCrossingCounts_956A00 [sightRasterRows]int           // GAME.EXE 004C52F4 clears one DWORD per screen row.
	sightScanlineCrossings_957820      [sightRasterRows]sightScanline // GAME.EXE 004C5452 indexes the original row table.

	sightFirstScanline_9569EC     int // GAME.EXE 004C54AC stores the smallest row with a crossing.
	sightLastScanline_973A20      int // GAME.EXE 004C54BA stores the greatest row. Floor and mask drawing stop before it.
	floorBufferCellColumns_973CB0 int
	floorBufferPixelWidth_973CA4  int
	floorBufferCellRows_973CB4    int
	floorBufferPixelHeight_973CAC int
	floorBufferByteStride_973CA8  int

	lightGrid_853BC0              [lightGridW][lightGridH]noxrender.RGB
	ambientLight                  [lightGridH]noxrender.RGB
	dirtyLightCols                [lightGridW]bool
	floorLightRamps_84EB20        [lightGridW]floorLightRamp
	lightsOutBuf                  []uint32
	floorLightChannelSteps_8529A0 [512]int
}

func (t *clientTileData) resetLightGrid(ambient noxrender.RGB) {
	if t.ambientLight[0] != ambient {
		for i := range t.ambientLight {
			t.ambientLight[i] = ambient
		}
		for i := range t.lightGrid_853BC0 {
			t.lightGrid_853BC0[i] = t.ambientLight
		}
		clear(t.dirtyLightCols[:])
		return
	}
	// Only columns reached by a dynamic light can differ from ambient.
	for i, dirty := range t.dirtyLightCols {
		if dirty {
			t.lightGrid_853BC0[i] = t.ambientLight
			t.dirtyLightCols[i] = false
		}
	}
}

func viewportScreenToWorld_473970(screenPos image.Point) image.Point {
	return viewportWorldOffset_6E0080.Add(screenPos)
}

func viewportWorldToScreen_4739A0(worldPos image.Point) image.Point {
	return worldPos.Sub(viewportWorldOffset_6E0080)
}

func viewportWorldToScreenY_4739D0(worldY int) int { return worldY - viewportWorldOffset_6E0080.Y }

func get_nox_client_texturedFloors_154956() bool {
	return texturedFloors_5ACD4C
}

func applyViewportRenderClip_437260() {
	vp := noxClient.Viewport()
	noxClient.r.Data().SetRenderClipRect_49F6F0(vp.Screen.Min, vp.Size)
}

func drawViewportChatBubbles_437180() {
	legacy.DrawViewportChatBubbles_437180()
}

func updateCameraCenter_435600(centerX, centerY int) {
	vp := noxClient.Viewport()
	*memmap.PtrInt32(0x5D4594, legacy.PreviousCameraCenterXOffset_69A6F8) = int32(vp.World.Max.X)
	*memmap.PtrInt32(0x5D4594, legacy.PreviousCameraCenterYOffset_69A6FC) = int32(vp.World.Max.Y)
	// GAME.EXE 00435624–0043565A uses signed DWORDs for the center and origin.
	worldCenterX := int32(centerX)
	worldCenterY := int32(centerY) + int32(vp.CameraShakeY)
	halfWidth := int32(vp.Size.X) / 2
	halfHeight := int32(vp.Size.Y) / 2
	vp.World.Min = image.Pt(int(worldCenterX-halfWidth), int(worldCenterY-halfHeight))
	vp.World.Max = image.Pt(int(worldCenterX), int(worldCenterY))
}

// applyBestVideoSettings_4445C0 applies the renderer settings of the highest
// GAME.EXE CPU profile. The original selector starts at PE32 file offset 0x0445C0.
func applyBestVideoSettings_4445C0() {
	const processorPresetMHz = 450
	viewportSizePercent := 0
	*memmap.PtrUint32(0x587000, legacy.WallAndDoorSightClippingOffset_59ABA8) = 1
	*memmap.PtrUint32(0x587000, legacy.WallGradientLightingOffset_59ABB0) = 1
	showTooltips_59ABC8 = true
	renderGUIEnabled_59ABBC = true
	renderGUIPreference_59ABC0 = true
	if processorPresetMHz == 0 {
		viewportSizePercent = 75
		drawFrontWalls_59ABAC = false
		legacy.Set_nox_client_translucentFrontWalls_805844(0)
		legacy.Set_nox_client_highResFrontWalls_80820(0)
		legacy.Set_nox_client_highResFloors_154952(0)
		lockHighResFloors_6F7A54 = false
		texturedFloors_5ACD4C = true
		guiCon.translucent = false
		noxClient.r.Part.RenderGlow = false
		legacy.SetFadeObjects_59ABC4(0)
		noxflags.UnsetEngine(noxflags.EngineSoftShadowEdge)
		legacy.Set_nox_client_renderBubbles_80844(0)
	} else if processorPresetMHz == 200 {
		viewportSizePercent = 85
		drawFrontWalls_59ABAC = true
		legacy.Set_nox_client_translucentFrontWalls_805844(0)
		legacy.Set_nox_client_highResFrontWalls_80820(0)
		legacy.Set_nox_client_highResFloors_154952(0)
		lockHighResFloors_6F7A54 = false
		texturedFloors_5ACD4C = true
		guiCon.translucent = false
		noxClient.r.Part.RenderGlow = false
		legacy.SetFadeObjects_59ABC4(0)
		noxflags.UnsetEngine(noxflags.EngineSoftShadowEdge)
		legacy.Set_nox_client_renderBubbles_80844(0)
	} else if processorPresetMHz == 266 {
		viewportSizePercent = 100
		drawFrontWalls_59ABAC = true
		legacy.Set_nox_client_translucentFrontWalls_805844(1)
		legacy.Set_nox_client_highResFrontWalls_80820(1)
		legacy.Set_nox_client_highResFloors_154952(1)
		lockHighResFloors_6F7A54 = false
		texturedFloors_5ACD4C = true
		guiCon.translucent = false
		noxClient.r.Part.RenderGlow = true
		legacy.SetFadeObjects_59ABC4(1)
		noxflags.SetEngine(noxflags.EngineSoftShadowEdge)
		legacy.Set_nox_client_renderBubbles_80844(1)
	} else if processorPresetMHz == 300 {
		viewportSizePercent = 100
		drawFrontWalls_59ABAC = true
		legacy.Set_nox_client_translucentFrontWalls_805844(1)
		legacy.Set_nox_client_highResFrontWalls_80820(1)
		legacy.Set_nox_client_highResFloors_154952(1)
		lockHighResFloors_6F7A54 = false
		texturedFloors_5ACD4C = true
		guiCon.translucent = false
		noxClient.r.Part.RenderGlow = true
		legacy.SetFadeObjects_59ABC4(1)
		noxflags.SetEngine(noxflags.EngineSoftShadowEdge)
		legacy.Set_nox_client_renderBubbles_80844(1)
	} else if processorPresetMHz == 450 {
		viewportSizePercent = 100
		drawFrontWalls_59ABAC = true
		legacy.Set_nox_client_translucentFrontWalls_805844(1)
		legacy.Set_nox_client_highResFrontWalls_80820(1)
		legacy.Set_nox_client_highResFloors_154952(1)
		lockHighResFloors_6F7A54 = true
		texturedFloors_5ACD4C = true
		guiCon.translucent = true
		noxClient.r.Part.RenderGlow = true
		legacy.SetFadeObjects_59ABC4(1)
		noxflags.SetEngine(noxflags.EngineSoftShadowEdge)
		legacy.Set_nox_client_renderBubbles_80844(1)
	}
	selectFloorDrawFunctions_481420()
	if !noxflags.HasEngine(noxflags.EngineWindowed) {
		videoUpdateGameMode(image.Point{
			X: noxDefaultWidth,
			Y: noxDefaultHeight,
		})
	}
	nox_video_setCutSize(viewportSizePercent)
	if noxflags.HasGame(noxflags.GameSessionLoopActive) {
		noxClient.nox_draw_setCutSize(viewportSizePercent, 0)
	}
	videoHardwareProfiled_699174 = true
}

const (
	displayPaletteAppliedFlagOffset_975388 = 0x975388 - 0x973F18 // GAME.EXE 00434908 marks a successful palette update.
	gdiPaletteHandleOffset_69A010          = 0x69A010 - 0x5D4594 // GAME.EXE 004354DE stores the CreatePalette handle.
	defaultRenderPaletteOffset_583524      = 0x583524 - 0x581450 // GAME.EXE 00433A9B loads the default packed palette.
)

func clearDisplayPaletteApplied_433C20() {
	*memmap.PtrUint32(0x973F18, displayPaletteAppliedFlagOffset_975388) = 0
}

func loadRenderPalette_4347F0(packedRGB unsafe.Pointer, entryCount int) {
	if entryCount <= 256 {
		legacy.ExpandRenderPaletteRGB_435120(memmap.PtrOff(0x973F18, legacy.RenderPaletteOffset_974E40), packedRGB)
		legacy.RebuildSortedRenderPalette_435040()
	}
	setDisplayTransparencyKeyColor_48BDE0()
}

func resetRenderStateAndPalette_4338D0() int {
	renderState := noxClient.r.Data()
	renderState.Reset()
	*memmap.PtrUint32(0x5D4594, gdiPaletteHandleOffset_69A010) = 0
	if videoInitDone {
		packedRGB, freePackedRGB := alloc.Malloc(256 * 3)
		defer freePackedRGB()
		legacy.PackRenderPaletteRGB_435150(packedRGB, memmap.PtrOff(0x973F18, legacy.RenderPaletteOffset_974E40))
		loadRenderPalette_4347F0(packedRGB, 256)
	} else {
		loadRenderPalette_4347F0(memmap.PtrOff(0x581450, defaultRenderPaletteOffset_583524), 256)
	}
	renderState.SetMaterialRGB(0, 0, 0, 255)
	renderState.SetMaterialRGB(1, 0, 255, 0)
	renderState.SetMaterialRGB(2, 0, 255, 255)
	renderState.SetMaterialRGB(3, 255, 0, 0)
	renderState.SetMaterialRGB(4, 255, 0, 255)
	renderState.SetMaterialRGB(5, 255, 255, 0)
	renderState.SetMaterialRGB(6, 255, 255, 255)
	renderState.SetMaterialRGB(7, 0, 0, 0)
	renderState.SetMaterialRGB(8, 0, 0, 128)
	renderState.SetMaterialRGB(9, 0, 128, 0)
	renderState.SetMaterialRGB(10, 0, 128, 128)
	renderState.SetMaterialRGB(11, 128, 0, 0)
	renderState.SetMaterialRGB(12, 128, 0, 128)
	renderState.SetMaterialRGB(13, 128, 128, 0)
	renderState.SetMaterialRGB(14, 128, 128, 128)
	renderState.SetMaterialRGB(15, 0, 0, 0)
	*memmap.PtrUint32(0x973F18, displayPaletteAppliedFlagOffset_975388) = 0
	return 1
}

func setPackedColorMultiplierAndIntensity_433E40(cl noxcolor.Color) int {
	c := noxrender.SplitColor(noxcolor.ToRGBA5551Color(cl))
	return int(noxClient.r.SetColorMultAndIntensityRGB(byte(c.R), byte(c.G), byte(c.B)))
}

func (r *NoxRender) SetColorMultAndIntensity(cl color.Color) {
	// Original 433E40 uses the raster unpacker, not display-white expansion.
	c := noxrender.SplitColor(noxcolor.ToRGBA5551Color(cl))
	r.SetColorMultAndIntensityRGB(byte(c.R), byte(c.G), byte(c.B))
}

func (r *NoxRender) SetColorMultAndIntensityRGB(cr, cg, cb byte) byte {
	d := r.Data()
	d.SetColorMultiplierIsWhite(cr == 0xFF && cg == 0xFF && cb == 0xFF)
	d.SetSpriteColorMultiplier(noxrender.Color16{R: uint16(cr), G: uint16(cg), B: uint16(cb)})
	v := r.ColorIntensity(cr, cg, cb)
	d.ColorMultiplierIntensity = uint32(v)
	return v
}

func (r *NoxRender) ClipToCroppedSpriteBottom_49F7C0() {
	data := r.Data()
	clipBounds := data.ImageClipBounds()
	bottom := min(r.CroppedSpriteBottom_973F48(), clipBounds.Max.Y)
	data.SetRenderClipRect_49F6F0(clipBounds.Min, image.Pt(clipBounds.Dx(), bottom-clipBounds.Min.Y))
}

func (r *NoxRender) SetFullRenderClip_437290() {
	size := r.PixBufferRect().Size()
	r.Data().SetRenderClipRect_49F6F0(image.Point{}, size)
}

type NoxRender struct {
	*noxrender.NoxRender

	colors struct {
		R [256]uint16
		G [256]uint16
		B [256]uint16
	}

	sectorEdges circleSectorEdges
	partfx      partFXes
}

func NewNoxRender(cr *noxrender.NoxRender) *NoxRender {
	r := &NoxRender{
		NoxRender: cr,
	}
	r.initColorTables()
	return r
}

func (c *Client) Nox_video_drawAnimatedImageOrCursorAt(ref *legacy.ImageRef, pos image.Point) {
	if fr := c.currentImageAnimationFrame_4BE640(ref, 0); fr != nil {
		if c.drawingCursor_973C5C {
			c.r.drawSoftwareCursor_48B3F0(fr, pos)
		} else {
			c.r.DrawImageAt(fr, pos)
		}
	}
}

const (
	lightMinIntensity = 1.0
)

func (c *Client) SampleWorldLight_469920(p image.Point) []uint32 {
	if noxflags.HasEngine(noxflags.EngineNoSoftLights) {
		return c.tiles.lightsOutBuf
	}

	x := int32(p.X) - int32(c.tiles.lightGridOriginX_85B7C8)
	y := int32(p.Y) - int32(c.tiles.lightGridOriginY_85B7CC)

	column := x / lightGrid
	row := y / lightGrid
	if column < 0 || row < 0 || column+1 >= lightGridW || row+1 >= lightGridH {
		return c.tiles.lightsOutBuf
	}

	offsetX := x % lightGrid
	offsetY := y % lightGrid

	topLeft := c.tiles.lightGrid_853BC0[column][row]
	topRight := c.tiles.lightGrid_853BC0[column+1][row]
	bottomLeft := c.tiles.lightGrid_853BC0[column][row+1]
	bottomRight := c.tiles.lightGrid_853BC0[column+1][row+1]

	dst := c.tiles.lightsOutBuf[3:]
	dst[0] = interpolateWorldLightChannel_469920(topLeft.R, topRight.R, bottomLeft.R, bottomRight.R, offsetX, offsetY)
	dst[1] = interpolateWorldLightChannel_469920(topLeft.G, topRight.G, bottomLeft.G, bottomRight.G, offsetX, offsetY)
	dst[2] = interpolateWorldLightChannel_469920(topLeft.B, topRight.B, bottomLeft.B, bottomRight.B, offsetX, offsetY)
	return dst
}

// interpolateWorldLightChannel_469920 keeps the original signed DWORD
// subtraction, multiplication, division, and channel shift.
func interpolateWorldLightChannel_469920(topLeft, topRight, bottomLeft, bottomRight int, offsetX, offsetY int32) uint32 {
	top := int32(topLeft) + offsetX*(int32(topRight)-int32(topLeft))/lightGrid
	bottom := int32(bottomLeft) + offsetX*(int32(bottomRight)-int32(bottomLeft))/lightGrid
	return uint32((top + offsetY*(bottom-top)/lightGrid) >> 16)
}

// updateFloorLightRamp_4814F0 interpolates the 23 RGB values between adjacent
// grid rows. GAME.EXE PE32 file offset 0x0814F0.
func (c *Client) updateFloorLightRamp_4814F0(cell image.Point) {
	topLight := c.tiles.lightGrid_853BC0[cell.X][cell.Y]
	bottomLight := c.tiles.lightGrid_853BC0[cell.X][cell.Y+1]
	ramp := &c.tiles.floorLightRamps_84EB20[cell.X]
	ramp.row = cell.Y
	// The endpoints fully determine the ramp. Keep matching ramps when
	// moving to another grid row or starting the next frame.
	if ramp.valid && ramp.top == topLight && ramp.bottom == bottomLight {
		return
	}
	ramp.top, ramp.bottom, ramp.valid = topLight, bottomLight, true
	red := topLight.R >> 8
	green := topLight.G >> 8
	blue := topLight.B >> 8

	bottomRed := bottomLight.R >> 8
	bottomGreen := bottomLight.G >> 8
	bottomBlue := bottomLight.B >> 8

	redStep := c.tiles.floorLightChannelSteps_8529A0[255+(bottomRed-red)>>8]
	greenStep := c.tiles.floorLightChannelSteps_8529A0[255+(bottomGreen-green)>>8]
	blueStep := c.tiles.floorLightChannelSteps_8529A0[255+(bottomBlue-blue)>>8]

	for row := 0; row < lightGrid; row++ {
		ramp.colors[row] = noxrender.RGB{R: red, G: green, B: blue}
		red += redStep
		green += greenStep
		blue += blueStep
	}
}

// initFloorRasterTables_485F80 builds the diamond scanlines and the light interpolation table.
func (c *Client) initFloorRasterTables_485F80() {
	const tileRows = 2 * common.GridStep
	sourceStarts := memmap.PtrT[[tileRows]uint32](legacy.FloorTileRowTablesBase_973CE0, legacy.FloorTileRowSourceStartsOffset_973CE0)
	rowStarts := memmap.PtrT[[tileRows]uint32](legacy.FloorTileRowTablesBase_973CE0, legacy.FloorTileRowStartXOffset_973DA0)
	rowWidths := memmap.PtrT[[tileRows]uint32](legacy.FloorTileRowTablesBase_973CE0, legacy.FloorTileRowWidthOffset_973E60)

	sourcePixelOffset := 0
	tileRow := 0
	rowPixelCount := 1
	for rowStartX := common.GridStep; rowStartX > 0; rowStartX-- {
		sourceStarts[tileRow] = uint32(sourcePixelOffset)
		rowStarts[tileRow] = uint32(rowStartX)
		rowWidths[tileRow] = uint32(rowPixelCount)
		sourcePixelOffset += rowPixelCount
		tileRow++
		rowPixelCount += 2
	}
	rowPixelCount = 91 - 2*tileRow
	rowStartX := tileRow - 22
	for ; tileRow < tileRows; tileRow++ {
		sourceStarts[tileRow] = uint32(sourcePixelOffset)
		rowStarts[tileRow] = uint32(rowStartX)
		rowWidths[tileRow] = uint32(rowPixelCount)
		sourcePixelOffset += rowPixelCount
		rowStartX++
		rowPixelCount -= 2
	}

	for i := 0; i < 253; i++ {
		c.tiles.floorLightChannelSteps_8529A0[i] = ((i - 253) * 256) / 22
	}
	c.tiles.floorLightChannelSteps_8529A0[254] = 0 // GAME.EXE writes zero to 0x852D98 at PE32 file offset 0x08601C.
	for i := 0; i < 256; i++ {
		c.tiles.floorLightChannelSteps_8529A0[255+i] = (i * 256) / 22
	}
	for i := range c.tiles.floorLightRamps_84EB20 {
		c.tiles.floorLightRamps_84EB20[i].valid = false
	}
}

func (c *Client) allocateFloorBuffer_430DB0(viewportWidth, viewportHeight int) {
	c.tiles.floorBufferCellColumns_973CB0 = viewportWidth/(2*common.GridStep) + 4
	c.tiles.floorBufferPixelWidth_973CA4 = (2 * common.GridStep) * c.tiles.floorBufferCellColumns_973CB0
	c.tiles.floorBufferCellRows_973CB4 = viewportHeight/(2*common.GridStep) + 3
	c.tiles.floorBufferPixelHeight_973CAC = (2 * common.GridStep) * c.tiles.floorBufferCellRows_973CB4
	c.tiles.floorBufferByteStride_973CA8 = ((2 * common.GridStep) * c.tiles.floorBufferCellColumns_973CB0) * 2
	legacy.SetFloorBufferCellColumns_973CB0(c.tiles.floorBufferCellColumns_973CB0)
	legacy.SetFloorBufferPixelWidth_973CA4(c.tiles.floorBufferPixelWidth_973CA4)
	legacy.SetFloorBufferCellRows_973CB4(c.tiles.floorBufferCellRows_973CB4)
	legacy.SetFloorBufferPixelHeight_973CAC(c.tiles.floorBufferPixelHeight_973CAC)
	legacy.SetFloorBufferByteStride_973CA8(c.tiles.floorBufferByteStride_973CA8)
	legacy.SetFloorBufferWorldX_973CB8(0)
	legacy.SetFloorBufferWorldY_973CBC(0)
	legacy.SetFloorBufferCellLeft_973CC0(0)
	legacy.SetFloorBufferCellTop_973CC4(0)
	legacy.SetFloorBufferWrapX_973CC8(0)
	legacy.SetFloorBufferWrapY_973CCC(0)

	bufferBytes := c.tiles.floorBufferByteStride_973CA8 * (2 * common.GridStep) * c.tiles.floorBufferCellRows_973CB4
	c.tiles.floorPixels, c.tiles.freeFloorPixels = alloc.Make([]uint16{}, bufferBytes/2)
	legacy.SetFloorBufferStart_973CA0(unsafe.Pointer(&c.tiles.floorPixels[0]))
	legacy.SetFloorBufferEnd_973CD0(unsafe.Add(unsafe.Pointer(&c.tiles.floorPixels[0]), bufferBytes))

	if c.tiles.lightsOutBuf == nil {
		c.tiles.lightsOutBuf, _ = alloc.Make([]uint32{}, 6)
		c.tiles.lightsOutBuf[0] = 255
		c.tiles.lightsOutBuf[1] = 255
		c.tiles.lightsOutBuf[2] = 255
	}
}

func (c *Client) releaseFloorBuffer_430EC0() {
	if c.tiles.floorPixels != nil {
		legacy.SetFloorBufferStart_973CA0(nil)
		legacy.SetFloorBufferEnd_973CD0(nil)
		c.tiles.freeFloorPixels()
		c.tiles.floorPixels = nil
		c.tiles.freeFloorPixels = nil
	}
	c.freeClientRenderResources_444C50()
}

// setFloorTexturePreference_4CB722 selects the preferred renderer and clears
// the map's temporary texture requirement. GAME.EXE 00432308 applies the
// same settings when reading nox.cfg.
func setFloorTexturePreference_4CB722(enabled bool) {
	texturedFloorPreference_5ACD50 = enabled
	texturedFloors_5ACD4C = enabled
	selectFloorDrawFunctions_481420()
	legacy.SetFloorTexturesRequired_6F7A58(0)
}

// selectFloorDrawFunctions_481420 selects the tile and edge callbacks and
// marks the cache dirty. GAME.EXE PE32 file offset 0x081420.
func selectFloorDrawFunctions_481420() {
	if texturedFloors_5ACD4C {
		legacy.SetFloorTileDraw_5ACD3C(legacy.TexturedFloorTileDrawAddress_4815E0())
		legacy.SetFloorEdgeDraw_5ACD40(legacy.TexturedFloorEdgeDrawAddress_481900())
	} else {
		legacy.SetFloorTileDraw_5ACD3C(legacy.SolidFloorTileDrawAddress_481770())
		legacy.SetFloorEdgeDraw_5ACD40(legacy.NoFloorEdgeDrawAddress_481BE0())
	}
	legacy.SetFloorBufferDirty_6F7A78(1)
}

func (r *NoxRender) DrawImageAt(img *noxrender.Image, pos image.Point) {
	defer func() {
		if r := recover(); r != nil {
			panic(fmt.Errorf("panic drawing image %v: %v", img, r))
		}
	}()
	if legacy.HorizontalSpriteClipPending_973F30() != 0 {
		legacy.SaveRenderClip_49F7F0()
		legacy.ClipRenderHorizontally_49F780(int(memmap.Int32(0x973F18, legacy.SpriteClipLeftOffset_973F4C)), int(memmap.Int32(0x973F18, legacy.SpriteClipRightOffset_973F24)))
		r.Data().SetClip(true)
	}
	r.OnImageDrawBounds = func(pos image.Point, sz image.Point) {
		*memmap.PtrInt32(0x973F18, legacy.DrawnImageXOffset_973F74) = int32(pos.X)
		*memmap.PtrInt32(0x973F18, legacy.DrawnImageYOffset_973F6C) = int32(pos.Y)
		*memmap.PtrUint32(0x973F18, legacy.DrawnImageWidthOffset_973F70) = uint32(sz.X)
		*memmap.PtrUint32(0x973F18, legacy.DrawnImageHeightOffset_973F64) = uint32(sz.Y)
	}
	if img != nil {
		r.DrawImage16(img, pos)
	}
	if legacy.HorizontalSpriteClipPending_973F30() != 0 {
		legacy.RestoreRenderClip_49F860()
		legacy.SetHorizontalSpriteClipPending_973F30(0)
	}
	recordPosition := memmap.Uint32(0x973F18, legacy.RecordImagePositionOffset_973F5C) != 0
	r.SetSpriteBottomCrop_47D370(0)
	legacy.ClearSpriteFixedParametersPending_973F90()
	if recordPosition && img != nil {
		// GAME.EXE 0047D33C and 0047D349 sign-extend the saved WORDs.
		x := memmap.Int32(0x973F18, legacy.DrawnImageXOffset_973F74)
		if x != int32(int16(img.LastDrawnX)) ||
			memmap.Int32(0x973F18, legacy.DrawnImageYOffset_973F6C) != int32(int16(img.LastDrawnY)) {
			noxClient.GUI.ViewportMarginsDirty_973F78 = 1
		}
		img.LastDrawnX = uint16(x)
		img.LastDrawnY = uint16(memmap.Int32(0x973F18, legacy.DrawnImageYOffset_973F6C))
	}
}

func resetSpriteRenderState_47D200() {
	noxClient.r.SetSpriteBottomCrop_47D370(0)
	*memmap.PtrUint32(0x973F18, legacy.SpriteClipLeftOffset_973F4C) = 0
	*memmap.PtrUint32(0x973F18, legacy.SpriteClipRightOffset_973F24) = 0
	noxClient.r.ResetCroppedSpriteBottom_973F48()
	legacy.SetHorizontalSpriteClipPending_973F30(0)
	legacy.ResetSpriteDrawParameters_47D200()
	*memmap.PtrUint32(0x973F18, legacy.RecordImagePositionOffset_973F5C) = 0
	noxClient.GUI.ViewportMarginsDirty_973F78 = 0
	noxClient.GUI.ViewportInset_973F40 = 0
	noxClient.r.SetInterlacing(false, 0)
}

func (r *NoxRender) initColorTables() {
	for i := 0; i < 256; i++ {
		r.colors.R[i] = noxcolor.RGB5551Color(byte(i), 0, 0).Color16()
		r.colors.G[i] = noxcolor.RGB5551Color(0, byte(i), 0).Color16()
		r.colors.B[i] = noxcolor.RGB5551Color(0, 0, byte(i)).Color16()
	}
}

// canSeeInvisibleCreatureEffects_474B40 permits the local drawable, team
// members and observers with Infravision. GAME.EXE PE32 file offset 0x074B40.
func canSeeInvisibleCreatureEffects_474B40(drawable, localDrawable *client.Drawable, localNetCode int, teamByNetCode func(int) *server.ObjectTeam) bool {
	if drawable == nil {
		return false
	}
	if teamByNetCode != nil {
		if localTeam := teamByNetCode(localNetCode); localTeam != nil {
			targetNetCode := int(drawable.RawNetCode())
			if targetTeam := teamByNetCode(targetNetCode); targetTeam != nil &&
				(localNetCode == targetNetCode || localTeam.SameAs(targetTeam)) {
				return true
			}
		}
	}
	return drawable == localDrawable || localDrawable.HasEnchant(server.ENCHANT_INFRAVISION)
}

func (c *Client) canSeeInvisibleCreatureEffects_474B40(drawable *client.Drawable) bool {
	return canSeeInvisibleCreatureEffects_474B40(
		drawable,
		c.ClientPlayerUnit(),
		legacy.ClientPlayerNetCode(),
		teamMembershipByNetCode_418C80,
	)
}

var (
	hasteWhiteBubbleType_6E00E0       int // GAME.EXE 0047475C caches WhiteBubbleParticle.
	hasteBlueBubbleType_6E00E4        int // GAME.EXE 00474769 caches LightBlueBubbleParticle.
	runRedBubbleType_6E00E8           int // GAME.EXE 00474901 caches RedBubbleParticle.
	runOrangeBubbleType_6E00EC        int // GAME.EXE 0047490E caches OrangeBubbleParticle.
	shockSparkType_6E00F0             int // GAME.EXE 00474EAE caches WhiteSpark.
	slowYellowBubbleType_6E00F4       int // GAME.EXE 00475028 caches YellowBubbleParticle.
	infravisionGreenBubbleType_6E00F8 int // GAME.EXE 0047511F caches GreenBubbleParticle.
)

var (
	vampirismGlowColor_6E0098  = noxcolor.RGB5551Color(255, 0, 255)   // GAME.EXE 00475232 stores the glow color.
	vampirismSparkColor_6E0088 = noxcolor.RGB5551Color(255, 180, 255) // GAME.EXE 0047523F stores the spark color.
)

// drawCreatureBackEffects_4746C0 renders anchoring, movement and the parts of
// the protection effects behind the creature. GAME.EXE PE32 file offset 0x0746C0.
func (c *Client) drawCreatureBackEffects_4746C0(viewport *noxrender.Viewport, drawable *client.Drawable) {
	if drawable.HasEnchant(server.ENCHANT_INVISIBLE) && !c.canSeeInvisibleCreatureEffects_474B40(drawable) {
		return
	}
	if drawable.HasEnchant(server.ENCHANT_ANCHORED) {
		c.r.DrawGlow_4B6720(viewport.ToScreenPos(drawable.Pos()), defaultSkyBlue_85B7D0, 30, 31)
	}
	if drawable.HasEnchant(server.ENCHANT_HASTED) && !isGamePaused_413A50() {
		c.spawnHasteBubbles_474744(drawable)
	}
	if drawable.HasEnchant(server.ENCHANT_RUN) && !isGamePaused_413A50() {
		c.spawnRunBubbles_4748E9(drawable)
	}
	c.drawProtectionEnchantments_474A6E(viewport, drawable, true)
	if drawable.HasEnchant(server.ENCHANT_REFLECTIVE_SHIELD) && drawable.AnimationDirection <= 2 {
		legacy.DrawReflectiveShield_499810(viewport, drawable)
	}
}

// drawCreatureFrontEffects_474E60 draws the visible status effects and shields
// in front of the creature. GAME.EXE PE32 file offset 0x074E60.
func (c *Client) drawCreatureFrontEffects_474E60(viewport *noxrender.Viewport, drawable *client.Drawable) {
	if drawable.HasEnchant(server.ENCHANT_INVISIBLE) && !c.canSeeInvisibleCreatureEffects_474B40(drawable) {
		return
	}
	if drawable.HasEnchant(server.ENCHANT_SHOCK) {
		if shockSparkType_6E00F0 == 0 {
			shockSparkType_6E00F0 = c.Things.IndByID("WhiteSpark")
		}
		worldPosition := drawable.Pos()
		legacy.Nox_xxx_drawEnergyBolt_499710(worldPosition.X, worldPosition.Y, drawable.Z(), shockSparkType_6E00F0)
	}
	if drawable.HasEnchant(server.ENCHANT_CONFUSED) || drawable.HasEnchant(server.ENCHANT_HELD) ||
		drawable.HasEnchant(server.ENCHANT_ANTI_MAGIC) || drawable.HasEnchant(server.ENCHANT_CHARMING) {
		c.drawOverheadStatus_474F0B(viewport, drawable)
	}
	if drawable.HasEnchant(server.ENCHANT_SLOWED) && !isGamePaused_413A50() {
		c.spawnSlowBubbles_474FEF(drawable)
	}
	if drawable.HasEnchant(server.ENCHANT_INFRAVISION) && !isGamePaused_413A50() {
		c.spawnInfravisionBubble_475109(drawable)
	}
	if drawable.HasEnchant(server.ENCHANT_VAMPIRISM) && !isGamePaused_413A50() {
		c.drawVampirismSparks_47524E(viewport, drawable)
	}
	c.drawProtectionEnchantments_474A6E(viewport, drawable, false)
	if drawable.HasEnchant(server.ENCHANT_SHIELD) {
		c.drawSphericalShield_4753E6(viewport, drawable)
	}
	if drawable.HasEnchant(server.ENCHANT_REFLECTIVE_SHIELD) && drawable.AnimationDirection > 2 {
		legacy.DrawReflectiveShield_499810(viewport, drawable)
	}
}

// drawableMoved_47476E compares the packed current and previous coordinates.
// GAME.EXE PE32 file offsets 0x07476E and 0x074913.
func drawableMoved_47476E(drawable *client.Drawable) bool {
	position := drawable.Pos()
	return uint32(position.X) != drawable.PreviousPositionX || uint32(position.Y) != drawable.PreviousPositionY
}

// spawnHasteBubbles_474744 emits two white and blue pairs while moving.
// GAME.EXE PE32 file offset 0x074744.
func (c *Client) spawnHasteBubbles_474744(drawable *client.Drawable) {
	if hasteWhiteBubbleType_6E00E0 == 0 {
		hasteWhiteBubbleType_6E00E0 = c.Things.IndByID("WhiteBubbleParticle")
		hasteBlueBubbleType_6E00E4 = c.Things.IndByID("LightBlueBubbleParticle")
	}
	if !drawableMoved_47476E(drawable) {
		return
	}
	for range 2 {
		c.spawnMovementBubble_474793(drawable, hasteWhiteBubbleType_6E00E0)
		c.spawnMovementBubble_474793(drawable, hasteBlueBubbleType_6E00E4)
	}
}

// spawnRunBubbles_4748E9 emits one red and orange pair at rest and two in motion.
// GAME.EXE PE32 file offset 0x0748E9.
func (c *Client) spawnRunBubbles_4748E9(drawable *client.Drawable) {
	if runRedBubbleType_6E00E8 == 0 {
		runRedBubbleType_6E00E8 = c.Things.IndByID("RedBubbleParticle")
		runOrangeBubbleType_6E00EC = c.Things.IndByID("OrangeBubbleParticle")
	}
	pairs := 1
	if drawableMoved_47476E(drawable) {
		pairs = 2
	}
	for range pairs {
		c.spawnMovementBubble_474793(drawable, runRedBubbleType_6E00E8)
		c.spawnMovementBubble_474793(drawable, runOrangeBubbleType_6E00EC)
	}
}

// spawnMovementBubble_474793 samples the lifetime, interval, radius and position
// for Haste and Run. GAME.EXE PE32 file offsets 0x074793 and 0x074939.
func (c *Client) spawnMovementBubble_474793(drawable *client.Drawable, bubbleType int) {
	lifetime := c.srv.Rand.Other.Int(3, 5)
	interval := c.srv.Rand.Other.Int(3, 6)
	radius := c.srv.Rand.Other.Int(2, 4)
	origin := drawable.Pos()
	origin.Y += drawable.Z()
	position := c.bubbleSpawnPosition_4747EE(origin, 10, 10)
	legacy.SpawnBubbleParticle_499F60(bubbleType, position, 1, radius, interval, 0, 0, 0, lifetime)
}

// bubbleSpawnPosition_4747EE samples Y before X as GAME.EXE does at 004747EE,
// 004750A7 and 004751B0, then adds both offsets to the packed world position.
func (c *Client) bubbleSpawnPosition_4747EE(origin image.Point, horizontalSpread, verticalSpread int) image.Point {
	yOffset := c.srv.Rand.Other.Int(-verticalSpread, verticalSpread)
	xOffset := c.srv.Rand.Other.Int(-horizontalSpread, horizontalSpread)
	return image.Pt(int(int32(origin.X)+int32(xOffset)), int(int32(origin.Y)+int32(yOffset)))
}

// drawProtectionEnchantments_474A6E dispatches the fire, poison and electricity
// orbits in order. GAME.EXE PE32 file offsets 0x074A6E and 0x075340.
func (c *Client) drawProtectionEnchantments_474A6E(viewport *noxrender.Viewport, drawable *client.Drawable, back bool) {
	if drawable.HasEnchant(server.ENCHANT_PROTECT_FROM_FIRE) {
		c.DrawProtectEffectDefault(viewport, drawable.Pos(), drawable, 0, 0, nox_color_red, defaultLightRed_84C9E4, back)
	}
	if drawable.HasEnchant(server.ENCHANT_PROTECT_FROM_POISON) {
		c.DrawProtectEffectDefault(viewport, drawable.Pos(), drawable, 85, 1, nox_color_green, defaultLightGreen_852990, back)
	}
	if drawable.HasEnchant(server.ENCHANT_PROTECT_FROM_ELECTRICITY) {
		c.DrawProtectEffectDefault(viewport, drawable.Pos(), drawable, 170, 2, defaultSkyBlue_85B7D0, nox_color_white_2523948, back)
	}
}

const (
	statusPoseXOffset_5AB7B8 = 0x5AB7B8 - 0x587000 // GAME.EXE 00474F66 reads the overhead animation's directional X offset.
	statusPoseYOffset_5AB7BC = 0x5AB7BC - 0x587000 // GAME.EXE 00474F6C reads the directional Y offset.
	shieldPoseXOffset_5AB800 = 0x5AB800 - 0x587000 // GAME.EXE 00475430 reads the shield animation's directional X offset.
	shieldPoseYOffset_5AB804 = 0x5AB804 - 0x587000 // GAME.EXE 0047543C reads the directional Y offset.
)

// drawOverheadStatus_474F0B positions the status animation above the sprite
// and applies the blue Antimagic tint. GAME.EXE PE32 file offset 0x074F0B.
func (c *Client) drawOverheadStatus_474F0B(viewport *noxrender.Viewport, drawable *client.Drawable) {
	position := viewport.ToScreenPos(drawable.Pos())
	creatureHeight := int(server.X87TruncateSignedDWORD419A70(drawable.GetZSizeMax()))
	position.Y += 5 - int(int16(drawable.SpriteZOffset)) - drawable.Z() - creatureHeight
	if drawable.Class().Has(object.ClassPlayer) && drawable.AnimationState == server.PlayerAnimRun {
		directionOffset := 8 * uintptr(drawable.AnimationDirection)
		position.X += int(memmap.Int32(0x587000, statusPoseXOffset_5AB7B8+directionOffset))
		position.Y += int(memmap.Int32(0x587000, statusPoseYOffset_5AB7BC+directionOffset))
	}
	if drawable.HasEnchant(server.ENCHANT_ANTI_MAGIC) {
		c.r.Data().SetColorization_434600(1)
		setPackedColorMultiplierAndIntensity_433E40(defaultSkyBlue_85B7D0)
	}
	c.Nox_video_drawAnimatedImageOrCursorAt(legacy.AsImageRefP(*memmap.PtrPtr(0x5D4594, legacy.ConfusionStatusAnimationOffset_6E009C)), position.Add(image.Pt(-64, -64)))
	c.r.Data().SetColorization_434600(0)
}

// spawnSlowBubbles_474FEF emits two bubbles within the lower half of the
// creature's height. GAME.EXE PE32 file offset 0x074FEF.
func (c *Client) spawnSlowBubbles_474FEF(drawable *client.Drawable) {
	spread := int(server.X87TruncateSignedDWORD419A70(drawable.Shape.Circle.Radius))
	halfHeight := legacycrt.Float32TowardZero(float64(drawable.GetZSizeMax()) * 0.5)
	maxSpawnHeight := int(server.X87TruncateSignedDWORD419A70(halfHeight))
	if slowYellowBubbleType_6E00F4 == 0 {
		slowYellowBubbleType_6E00F4 = c.Things.IndByID("YellowBubbleParticle")
	}
	for range 2 {
		lifetime := c.srv.Rand.Other.Int(3, 5)
		interval := c.srv.Rand.Other.Int(3, 6)
		radius := c.srv.Rand.Other.Int(1, 2)
		spawnHeight := c.srv.Rand.Other.Int(0, maxSpawnHeight)
		position := c.bubbleSpawnPosition_4747EE(drawable.Pos(), spread, spread)
		legacy.SpawnBubbleParticle_499F60(slowYellowBubbleType_6E00F4, position, spawnHeight, radius, interval, -5, 0, 0, lifetime)
	}
}

// spawnInfravisionBubble_475109 emits a green bubble above the creature.
// GAME.EXE PE32 file offset 0x075109.
func (c *Client) spawnInfravisionBubble_475109(drawable *client.Drawable) {
	if infravisionGreenBubbleType_6E00F8 == 0 {
		infravisionGreenBubbleType_6E00F8 = c.Things.IndByID("GreenBubbleParticle")
	}
	lifetime := c.srv.Rand.Other.Int(2, 3)
	interval := c.srv.Rand.Other.Int(3, 6)
	radius := c.srv.Rand.Other.Int(2, 4)
	creatureHeight := server.X87TruncateSignedDWORD419A70(drawable.GetZSizeMax())
	spawnHeight := c.srv.Rand.Other.Int(int(creatureHeight+8), int(creatureHeight+12))
	position := c.bubbleSpawnPosition_4747EE(drawable.Pos(), 6, 10)
	legacy.SpawnBubbleParticle_499F60(infravisionGreenBubbleType_6E00F8, position, spawnHeight, radius, interval, 1, 0, 0, lifetime)
}

// drawVampirismSparks_47524E draws ten magenta glows and points around the
// creature's screen position. GAME.EXE PE32 file offset 0x07524E.
func (c *Client) drawVampirismSparks_47524E(viewport *noxrender.Viewport, drawable *client.Drawable) {
	screen := viewport.ToScreenPos(drawable.Pos())
	spread := int(server.X87TruncateSignedDWORD419A70(drawable.Shape.Circle.Radius))
	creatureHeight := int(server.X87TruncateSignedDWORD419A70(drawable.GetZSizeMax()))
	for range 10 {
		pointSize := c.srv.Rand.Other.Int(1, 2)
		xOffset := c.srv.Rand.Other.Int(-spread, spread)
		yOffset := c.srv.Rand.Other.Int(-10-creatureHeight, 0)
		position := screen.Add(image.Pt(xOffset, yOffset+drawable.Z()))
		glowSpread := c.srv.Rand.Other.Int(3, 4)
		c.r.DrawGlow_4B6720(position, vampirismGlowColor_6E0098, pointSize+glowSpread, pointSize+2)
		c.r.DrawPoint(position, pointSize, vampirismSparkColor_6E0088)
	}
}

// drawSphericalShield_4753E6 draws the half-opacity shield with the original
// directional running offsets. GAME.EXE PE32 file offset 0x0753E6.
func (c *Client) drawSphericalShield_4753E6(viewport *noxrender.Viewport, drawable *client.Drawable) {
	position := viewport.ToScreenPos(drawable.Pos())
	position.X -= 64
	position.Y -= 90 + drawable.Z()
	if drawable.AnimationState == server.PlayerAnimRun {
		directionOffset := 8 * uintptr(drawable.AnimationDirection)
		position.X += int(memmap.Int32(0x587000, shieldPoseXOffset_5AB800+directionOffset))
		position.Y += int(memmap.Int32(0x587000, shieldPoseYOffset_5AB804+directionOffset))
	}
	c.r.Data().SetAlphaEnabled(true)
	c.r.Data().SetAlpha(0x80)
	c.Nox_video_drawAnimatedImageOrCursorAt(legacy.AsImageRefP(*memmap.PtrPtr(0x5D4594, legacy.SphericalShieldAnimationOffset_6E00A0)), position)
	c.r.Data().SetAlphaEnabled(false)
}

type circleEdgeIntersection struct {
	x    int                     // PE32 +0x00. GAME.EXE 004AED20 stores a 16-bit X coordinate.
	next *circleEdgeIntersection // PE32 +0x04. GAME.EXE 004AED29 links the next intersection.
}

type circleSectorEdges struct {
	rowHeads            []*circleEdgeIntersection // GAME.EXE 004AED01 reads the row list pointer from 00973BFC.
	firstRow            int                       // GAME.EXE 004AECC0 updates the first row at 00973C00.
	lastRow             int                       // GAME.EXE 004AECCE updates the last row at 00973C04.
	intersections       []circleEdgeIntersection  // GAME.EXE 004AEBD0 reads the node pool pointer from 00973C08.
	unusedIntersections []circleEdgeIntersection  // GAME.EXE 004AED39 advances the next node pointer at 00973C0C.
}

func (c *circleSectorEdges) Init(r *NoxRender) {
	height := r.PixBufferRect().Dy()
	c.rowHeads = make([]*circleEdgeIntersection, height)
	c.intersections = make([]circleEdgeIntersection, height*8)
}

func (c *circleSectorEdges) Free() {
	if c.rowHeads != nil {
		c.rowHeads = nil
	}
	if c.intersections != nil {
		c.intersections = nil
		c.unusedIntersections = nil
	}
}

func (c *circleSectorEdges) Reset() {
	c.unusedIntersections = c.intersections
	c.lastRow = 0
	c.firstRow = len(c.rowHeads) - 1
	for i := range c.rowHeads {
		c.rowHeads[i] = nil
	}
}

func (r *NoxRender) clipCircleEdgeRows_49FC20(start, end *image.Point) bool {
	var topY, bottomY int
	if p := r.Data(); p.Clip() {
		clipBounds := p.PrimitiveClipBounds()
		topY = clipBounds.Min.Y
		bottomY = clipBounds.Max.Y
	} else {
		topY = 0
		bottomY = r.PixBufferRect().Dy() - 1
	}
	startClip := 0
	startX := start.X
	endX := end.X
	startY := start.Y
	endY := end.Y
	if startY >= topY {
		if startY > bottomY {
			startClip = 4
		}
	} else {
		startClip = 8
	}
	endClip := 0
	if endY >= topY {
		if endY > bottomY {
			endClip = 4
		}
	} else {
		endClip = 8
	}
	if endClip&startClip != 0 {
		return false
	}
	if startClip != 0 {
		if startClip&8 != 0 {
			if endY == startY {
				return false
			}
			xAdjustment := (topY - startY) * (endX - startX) / (endY - startY)
			startY = topY
			startX += xAdjustment
		} else if startClip&4 != 0 {
			if endY == startY {
				return false
			}
			xAdjustment := (bottomY - startY) * (endX - startX) / (endY - startY)
			startY = bottomY
			startX += xAdjustment
		}
	}
	if endClip != 0 {
		if endClip&8 != 0 {
			if endY == startY {
				return false
			}
			xAdjustment := (endX - startX) * (topY - endY) / (endY - startY)
			endY = topY
			endX += xAdjustment
		} else if endClip&4 != 0 {
			if endY == startY {
				return false
			}
			xAdjustment := (endX - startX) * (bottomY - endY) / (endY - startY)
			endY = bottomY
			endX += xAdjustment
		}
	}
	start.X = startX
	start.Y = startY
	end.X = endX
	end.Y = endY
	return true
}

func (r *NoxRender) addCircleEdgeIntersections_4AEC20(start, end image.Point, includeEnd bool) {
	if !r.clipCircleEdgeRows_49FC20(&start, &end) {
		return
	}
	deltaX := end.X - start.X
	start.X <<= 16
	row := start.Y
	stepXFixed := deltaX << 16
	var stepY, rowsRemaining int
	if start.Y > end.Y {
		stepY = -1
		rowsRemaining = start.Y - end.Y
		stepXFixed /= start.Y - end.Y
		if end.Y < r.sectorEdges.firstRow {
			r.sectorEdges.firstRow = end.Y
		}
		if start.Y > r.sectorEdges.lastRow {
			r.sectorEdges.lastRow = start.Y
		}
	} else {
		stepY = 1
		rowsRemaining = end.Y - start.Y
		if end.Y != start.Y {
			stepXFixed /= rowsRemaining
		}
		if start.Y < r.sectorEdges.firstRow {
			r.sectorEdges.firstRow = start.Y
		}
		if end.Y > r.sectorEdges.lastRow {
			r.sectorEdges.lastRow = end.Y
		}
	}
	for ; rowsRemaining > 0; rowsRemaining-- {
		previousHead := r.sectorEdges.rowHeads[row]
		intersection := &r.sectorEdges.unusedIntersections[0]
		r.sectorEdges.rowHeads[row] = intersection
		intersection.x = start.X >> 16
		intersection.next = previousHead
		r.sectorEdges.unusedIntersections = r.sectorEdges.unusedIntersections[1:]
		row = stepY + start.Y
		start.X += stepXFixed
		start.Y += stepY
	}
	if includeEnd {
		previousHead := r.sectorEdges.rowHeads[row]
		intersection := &r.sectorEdges.unusedIntersections[0]
		r.sectorEdges.rowHeads[row] = intersection
		intersection.x = int(uint16(end.X))
		intersection.next = previousHead
		r.sectorEdges.unusedIntersections = r.sectorEdges.unusedIntersections[1:]
	}
}

// DrawCircleSegment rasterizes the weapon meter sector from GAME.EXE 004AE6F0.
func (r *NoxRender) DrawCircleSegment(centerX, centerY, radius, angle int, fill color.Color) {
	r.Data().SetColor2(fill)
	if angle < 0 {
		angle = 0
	}
	if angle >= 256 {
		return
	}
	endOffsetX := radius * int(memmap.Int32(0x5D4594, legacy.VideoAngleXTableOffset_714324+4*uintptr(256-angle))) >> 16
	endOffsetY := radius * int(memmap.Int32(0x5D4594, legacy.VideoAngleYTableOffset_714224+4*uintptr(256-angle))) >> 16
	r.sectorEdges.Reset()
	r.addCircleEdgeIntersections_4AEC20(image.Pt(centerX, centerY-radius), image.Pt(centerX, centerY), false)
	r.addCircleEdgeIntersections_4AEC20(image.Pt(centerX, centerY), image.Pt(centerX+endOffsetX, centerY+endOffsetY), true)
	drawRow := func(left, row, right, spanY, intersectionY, lastRowAdjustment int) {
		if row < r.sectorEdges.firstRow || row > r.sectorEdges.lastRow+lastRowAdjustment {
			if endOffsetX <= 0 {
				r.DrawLineHorizontal(left, row, right, fill)
			}
		} else {
			firstIntersection := r.sectorEdges.rowHeads[intersectionY]
			if secondIntersection := firstIntersection.next; secondIntersection != nil {
				if firstIntersection.x > secondIntersection.x {
					firstIntersection.x, secondIntersection.x = secondIntersection.x, firstIntersection.x
				}
				if endOffsetX > 0 {
					r.DrawLineHorizontal(firstIntersection.x, spanY, secondIntersection.x, fill)
				} else {
					r.DrawLineHorizontal(left, spanY, firstIntersection.x, fill)
					r.DrawLineHorizontal(secondIntersection.x, spanY, right, fill)
				}
			} else {
				r.DrawLineHorizontal(firstIntersection.x, row, right, fill)
			}
		}
	}
	diagonalStep := 5 - 2*radius
	drawOuterRows := false
	radiusInset := 0
	decision := 1 - radius
	for rowOffset := 0; rowOffset <= radius-radiusInset; rowOffset++ {
		if drawOuterRows {
			drawRow(centerX-rowOffset, centerY-radius+radiusInset, centerX+rowOffset, centerY-radius+radiusInset, centerY-radius+radiusInset, 0)
		}
		if rowOffset != 0 {
			drawRow(centerX-radius+radiusInset, centerY-rowOffset, centerX+radius-radiusInset, centerY-rowOffset, centerY-rowOffset, -1)
		}
		drawRow(centerX-radius+radiusInset, centerY+rowOffset, centerX+radius-radiusInset, centerY+rowOffset, centerY+rowOffset, -1)
		if drawOuterRows {
			drawRow(centerX-rowOffset, centerY+radius-radiusInset, centerX+rowOffset, centerY+radius-radiusInset, centerY+radius-radiusInset, 0)
		}
		if int(decision) >= 0 {
			drawOuterRows = true
			radiusInset++
			decision += diagonalStep
			diagonalStep += 4
		} else {
			drawOuterRows = false
			decision += 3 + 2*rowOffset
			diagonalStep += 2
		}
	}
}

// GAME.EXE 0043C700 reads the client connection flag set at 0043C733.
const clientConnectedFlagOffset_69B828 = 0x69B828 - 0x5D4594

func nox_client_isConnected_43C700() int {
	return bool2int(nox_client_isConnected())
}

func nox_client_isConnected() bool {
	return memmap.Uint32(0x5D4594, clientConnectedFlagOffset_69B828) != 0
}

func setClientConnected_43C720(connected bool) {
	connectionUnchanged := nox_client_isConnected() == connected
	callerName := caller(1)
	if connected {
		gameLog.Printf("client connected: %s", callerName)
	} else {
		gameLog.Printf("client not connected: %s", callerName)
	}
	*memmap.PtrUint32(0x5D4594, clientConnectedFlagOffset_69B828) = uint32(bool2int(connected))
	if !connectionUnchanged && !connected {
		legacy.Nox_xxx_guiServerOptionsHide_4597E0(0)
		legacy.Nox_xxx_cliSetSettingsAcquired_4169D0(0)
	}
}
