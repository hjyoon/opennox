package opennox

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type videoPixelBuffer struct {
	img      *noximage.Image16
	free     func()
	rows     []*uint16
	freeRows func()
}

type videoPixelBuffers struct {
	videoPixelBuffer
	back     videoPixelBuffer
	onResize []func(sz image.Point)
}

type videoBackBufferCopyMode uint8

// GAME.EXE 004AD113 resets the DWORD, and 004AD292 and 004AD30F advance it.
const backBufferCopyCounterOffset_973C10 = 0x973C10 - 0x973A20

const (
	videoCopyLocked videoBackBufferCopyMode = iota
	videoCopyDirect
	videoCopyBlit
)

var (
	nox_win_width                  int = noxDefaultWidth  // PE32 009756CC, current canvas width.
	nox_win_height                 int = noxDefaultHeight // PE32 00975D24, current canvas height.
	smallWindowMode_699178         bool
	nox_enable_threads             = true
	noxPixBuffer                   videoPixelBuffers
	videoCopyMode                  videoBackBufferCopyMode
	moviePlaybackActive_714A54     bool
	movieCompletionCallback_714A48 func()
	softwareCursorVisible_6F7C5C   bool

	configuredGameWidth_59D684  = noxDefaultWidth  // Read by GAME.EXE 0043BEB8.
	configuredGameHeight_59D688 = noxDefaultHeight // Read by GAME.EXE 0043BEC8.

	nox_color_black_2650656  = noxcolor.RGB5551Color(0, 0, 0)
	nox_color_white_2523948  = noxcolor.RGB5551Color(255, 255, 255)
	nox_color_violet_2598268 = noxcolor.RGB5551Color(100, 0, 0)
	nox_color_red_2589776    = noxcolor.RGB5551Color(255, 128, 128)
	nox_color_green_2614268  = noxcolor.RGB5551Color(128, 255, 128)
	nox_color_cyan_2649820   = noxcolor.RGB5551Color(0, 0, 255)
	nox_color_blue_2650684   = noxcolor.RGB5551Color(0, 160, 255)
	nox_color_orange_2614256 = noxcolor.RGB5551Color(240, 180, 42)
	nox_color_yellow_2589772 = noxcolor.RGB5551Color(255, 255, 0)
	nox_color_gray1          = noxcolor.RGB5551Color(8, 8, 8)
	nox_color_gray2          = noxcolor.RGB5551Color(115, 115, 115)
	nox_color_gray3          = noxcolor.RGB5551Color(212, 212, 212)
	nox_color_red            = noxcolor.RGB5551Color(255, 0, 0)
	nox_color_darkGreen      = noxcolor.RGB5551Color(0, 100, 0)
	nox_color_green          = noxcolor.RGB5551Color(0, 255, 0)
	nox_color_darkBlue       = noxcolor.RGB5551Color(0, 0, 140)
	nox_color_darkYellow     = noxcolor.RGB5551Color(255, 255, 128)
)

func setSoftwareCursorVisible_48B3E0(visible bool) bool {
	previous := softwareCursorVisible_6F7C5C
	softwareCursorVisible_6F7C5C = visible
	return previous
}

func nox_video_getCutSize_4766D0() int {
	return nox_video_getCutSize()
}

func nox_video_setCutSize_4766A0(v int) {
	nox_video_setCutSize(v)
}

func OnPixBufferResize(fnc func(sz image.Point)) {
	noxPixBuffer.onResize = append(noxPixBuffer.onResize, fnc)
}

// videoCanvasSize is the current game or menu canvas in game pixels.
func videoCanvasSize() image.Point {
	return image.Point{
		X: nox_win_width,
		Y: nox_win_height,
	}
}

func setVideoCanvasSize(sz image.Point) {
	legacy.Set_nox_win_width(sz.X)
	legacy.Set_nox_win_height(sz.Y)
	nox_win_width = sz.X
	nox_win_height = sz.Y
}

func cfgUpdateFullScreen() {
	g_fullscreen_cfg = noxClient.GetWindowMode()
}

func nox_video_setGammaSlider(v int) {
	setGammaSliderOpts(v)
}

func currentVideoModeID_43BE50() int {
	return videoModeID()
}

func get_video_mode_string(id int) string {
	if id < 0 || id >= len(noxVideoModes) {
		return "custom"
	}
	mode := noxVideoModes[id]
	return fmt.Sprintf("%dx%d", mode.X, mode.Y)
}

func nox_getBackbufWidth() int {
	dx := noxClient.r.PixBufferRect().Dx()
	return dx
}

func nox_getBackbufHeight() int {
	dy := noxClient.r.PixBufferRect().Dy()
	return dy
}

func nox_video_getFullScreen() int {
	return bool2int(noxClient.Win != nil && noxClient.Win.IsFullScreen())
}

func nox_video_setFullScreen(v int) {
	noxClient.UpdateFullScreen(v)
}

func setVideoMaxSize_430C30(width, height int) {
	videoSetMaxSize(image.Point{X: width, Y: height})
}

// configuredGameResolution is the selected resolution for gameplay.
func (c *Client) configuredGameResolution() image.Point {
	return image.Point{
		X: configuredGameWidth_59D684,
		Y: configuredGameHeight_59D688,
	}
}

func (c *Client) setConfiguredGameResolution(mode image.Point) {
	configuredGameWidth_59D684 = mode.X
	configuredGameHeight_59D688 = mode.Y
}

func nox_video_setBackBufferCopyFunc_4AD100() error {
	if nox_video_renderTargetFlags&0x40 != 0 {
		videoCopyMode = videoCopyBlit
	} else {
		nox_video_setBackBufferCopyFunc2_4AD150()
	}
	*memmap.PtrUint32(0x973A20, backBufferCopyCounterOffset_973C10) = 0
	return nil
}

func nox_video_setBackBufferCopyFunc2_4AD150() {
	videoCopyMode = videoCopyLocked
	if nox_video_renderTargetFlags&0x20 != 0 {
		videoCopyMode = videoCopyDirect
	}
}

// DirectDraw's locked and direct copies share the native upload boundary. The
// original direct copy has no failure return; the locked copy can fail before
// copying. Blits ignore the software skip flag and swap only after success.
func copyVideoBackBuffer(present func(*noximage.Image16) bool) {
	if videoCopyMode != videoCopyBlit && memmap.Uint32(0x973A20, 592) != 0 {
		return
	}
	if videoCopyMode == videoCopyDirect {
		present(noxPixBuffer.img)
		*memmap.PtrUint32(0x973A20, backBufferCopyCounterOffset_973C10)++
		return
	}
	if videoCopyMode == videoCopyBlit && (noxPixBuffer.img == nil || noxPixBuffer.back.img == nil) {
		return
	}
	if !present(noxPixBuffer.img) {
		return
	}
	if videoCopyMode == videoCopyBlit {
		// 4861A0 exchanges pixel/row pairs; 48A5E0 exchanges the surfaces
		// attached to those pixels. Each Image16 is the native source view.
		noxPixBuffer.videoPixelBuffer, noxPixBuffer.back = noxPixBuffer.back, noxPixBuffer.videoPixelBuffer
		publishVideoPixBuffer()
		return
	}
	*memmap.PtrUint32(0x973A20, backBufferCopyCounterOffset_973C10)++
}

func nox_video_callCopyBackBuffer_4AD170() {
	noxClient.copyPixBuffer()
}

// GAME.EXE 00444930 initializes the first block and copies it into the active one.
var (
	videoInitDone            = false
	startupRenderData_974000 *noxrender.RenderData
	activeRenderData_974420  *noxrender.RenderData
)

func videoInit(sz image.Point, flags int) error {
	legacy.SetClientRenderReady_69D774(0)
	if startupRenderData_974000 == nil {
		startupRenderData_974000, _ = alloc.New(noxrender.RenderData{})
		activeRenderData_974420, _ = alloc.New(noxrender.RenderData{})
	}
	noxClient.r.SetData(startupRenderData_974000)
	legacy.SetCurrentRenderData_973FA8(noxClient.r.Data())
	if err := drawInitAll(sz, flags); err != nil {
		videoLog.Println("init:", err)
		return err
	}
	noxClient.r.SetData(activeRenderData_974420)
	legacy.SetCurrentRenderData_973FA8(noxClient.r.Data())
	*activeRenderData_974420 = *startupRenderData_974000
	legacy.SetClientRenderReady_69D774(1)
	videoInitDone = true
	return nil
}

func videoInitStub() {
	noxClient.r.SetData(activeRenderData_974420)
	legacy.SetCurrentRenderData_973FA8(noxClient.r.Data())
	legacy.SetClientRenderReady_69D774(1)
	legacy.Set_nox_win_width(noxDefaultWidth)
	legacy.Set_nox_win_height(noxDefaultHeight)
}

func drawInitAll(sz image.Point, flags int) error {
	if err := initClientDrawing_444AC0(sz.X, sz.Y, flags); err != nil {
		return err
	}
	resetSpriteRenderState_47D200()
	if err := nox_video_initPixbuffer_486090(sz); err != nil {
		return err
	}
	resetClientRenderBounds_49F610(sz)
	if res := resetRenderStateAndPalette_4338D0(); res == 0 {
		return errors.New("resetRenderStateAndPalette_4338D0 failed")
	}
	if err := nox_video_setBackBufferCopyFunc_4AD100(); err != nil {
		return err
	}
	c := noxClient
	resetMoviePlayback_4B02D0()
	c.r.partfx.Init(c.r)
	initCircleSectorRenderer_4AE520()
	if err := c.loadGameFonts(); err != nil {
		return err
	}
	c.r.ClearPoints()
	return nil
}

// GAME.EXE 004B0610 reads this word to decide whether only Escape can stop a movie.
const movieEscapeOnlyOffset_714A50 = 0x714A50 - 0x5D4594

func resetMoviePlayback_4B02D0() {
	moviePlaybackActive_714A54 = false
	movieCompletionCallback_714A48 = nil
	queuedMovieCount_714A4C = 0
	*memmap.PtrUint32(0x5D4594, movieEscapeOnlyOffset_714A50) = 0
}

func setMovieCompletionCallback_4B0640(onComplete func()) {
	movieCompletionCallback_714A48 = onComplete
}

func finishMoviePlayback_4B05D0() {
	if moviePlaybackActive_714A54 {
		moviePlaybackActive_714A54 = false
		queuedMovieCount_714A4C = 0
		if movieCompletionCallback_714A48 != nil {
			nox_client_clearScreen_440900()
			movieCompletionCallback_714A48()
		}
	}
}

func gameUpdateVideoMode(inMenu bool) error {
	return noxClient.gameResetVideoMode(inMenu, false)
}

func recreateBuffersAndTarget(sz image.Point) error {
	noxClient.releaseFloorBuffer_430EC0()
	if err := recreateRenderTarget(sz); err != nil {
		videoLog.Println("recreate render target:", err)
		return err
	}
	videoLog.Println("recreate render target: ok")
	if err := noxClient.nox_video_initFloorBuffer_430BA0(sz); err != nil {
		return err
	}
	return nil
}

func recreateRenderTarget(sz image.Point) error {
	flags := uint(0)
	flags |= 0x10
	if smallWindowMode_699178 {
		flags |= 0x18
	}
	if !nox_enable_threads {
		flags |= 0x100
	}
	if memmap.Uint32(0x5D4594, 805864) != 0 {
		flags |= 0x200
	}
	c := noxClient
	legacy.SetDisplayModeCallback_48A210(legacy.DisplayModeCallback_47FCE0())

	previousCursor := c.Nox_client_getCursorType()
	c.Nox_client_setCursorType(gui.CursorSelect)
	wasCursorVisible := setSoftwareCursorVisible_48B3E0(false)
	if err := videoInit(videoCanvasSize(), int(flags)); err != nil {
		errorTitle := c.Strings().GetStringInFile("result:ERROR", "C:\\NoxPost\\src\\Client\\Io\\Win95\\dxvideo.c")
		drawWarning := c.Strings().GetStringInFile("gfxDdraw.c:DXWarning", "C:\\NoxPost\\src\\Client\\Io\\Win95\\dxvideo.c")
		// TODO: show OS modal message
		_, _ = drawWarning, errorTitle
		return err
	}
	loadCursorImages_477710()
	c.Nox_client_setCursorType(previousCursor)
	setSoftwareCursorVisible_48B3E0(wasCursorVisible)
	c.r.ClearScreen(c.r.Data().BgColor())
	legacy.InitRGB565PixelConversion_47FEF0()
	legacy.SwapRenderClipFlag_49F6D0(1)
	c.r.SetFullRenderClip_437290()
	*memmap.PtrUint32(0x973F18, backBufferByteSizeOffset_9756C4) = uint32(2 * sz.X * sz.Y)
	*memmap.PtrUint32(0x973F18, legacy.FloorPixelByteShiftOffset_975D28) = 1
	legacy.SetViewportClipBounds_430B50(0, 0, noxDefaultWidth-1, noxDefaultHeight-1)
	return nil
}

func nox_getBackbufferPitch() int {
	return 2 * noxPixBuffer.img.Stride
}

const (
	backBufferByteSizeOffset_9756C4          = 0x9756C4 - 0x973F18 // GAME.EXE 0047FEC0 stores height * pitch.
	displayTransparencyKeyColorOffset_6F7C0C = 0x6F7C0C - 0x5D4594 // GAME.EXE 0048BDFF stores the packed magenta key.
)

func setDisplayTransparencyKeyColor_48BDE0() {
	*memmap.PtrUint32(0x5D4594, displayTransparencyKeyColorOffset_6F7C0C) = noxcolor.RGB5551Color(255, 0, 255).Color32()
}

const (
	defaultDarkGrayColorOffset_85297C   = 0x85297C - 0x852978
	defaultLightGrayColorOffset_84EA00  = 0x84EA00 - 0x5D4594
	defaultRedColorOffset_85B7A8        = 0x85B7A8 - 0x85B3FC
	defaultDarkGreenColorOffset_85B7D4  = 0x85B7D4 - 0x85B3FC
	defaultDarkBlueColorOffset_85B7AC   = 0x85B7AC - 0x85B3FC
	defaultPaleYellowColorOffset_852978 = 0
)

// GAME.EXE 004A9604 through 004A96A4 publish the 17 PE32 color references.
const (
	defaultBlackColorRefOffset_85B480      = 0x85B480 - 0x85B3FC
	defaultDarkGrayColorRefOffset_85B484   = 0x85B484 - 0x85B3FC
	defaultGrayColorRefOffset_85B488       = 0x85B488 - 0x85B3FC
	defaultLightGrayColorRefOffset_85B48C  = 0x85B48C - 0x85B3FC
	defaultWhiteColorRefOffset_85B490      = 0x85B490 - 0x85B3FC
	defaultDarkRedColorRefOffset_85B494    = 0x85B494 - 0x85B3FC
	defaultRedColorRefOffset_85B498        = 0x85B498 - 0x85B3FC
	defaultLightRedColorRefOffset_85B49C   = 0x85B49C - 0x85B3FC
	defaultDarkGreenColorRefOffset_85B4A0  = 0x85B4A0 - 0x85B3FC
	defaultGreenColorRefOffset_85B4A4      = 0x85B4A4 - 0x85B3FC
	defaultLightGreenColorRefOffset_85B4A8 = 0x85B4A8 - 0x85B3FC
	defaultDarkBlueColorRefOffset_85B4AC   = 0x85B4AC - 0x85B3FC
	defaultBlueColorRefOffset_85B4B0       = 0x85B4B0 - 0x85B3FC
	defaultSkyBlueColorRefOffset_85B4B4    = 0x85B4B4 - 0x85B3FC
	defaultOrangeColorRefOffset_85B4B8     = 0x85B4B8 - 0x85B3FC
	defaultYellowColorRefOffset_85B4BC     = 0x85B4BC - 0x85B3FC
	defaultPaleYellowColorRefOffset_85B4C0 = 0x85B4C0 - 0x85B3FC
)

func initializeDefaultRenderColors_4A94A0() {
	legacy.Set_nox_color_black_2650656(nox_color_black_2650656.Color32())
	*memmap.PtrUint32(0x852978, defaultDarkGrayColorOffset_85297C) = nox_color_gray1.Color32()
	*memmap.PtrUint32(0x85B3FC, legacy.DefaultGrayColorOffset_85B7B8) = nox_color_gray2.Color32()
	*memmap.PtrUint32(0x5D4594, defaultLightGrayColorOffset_84EA00) = nox_color_gray3.Color32()
	legacy.Set_nox_color_white_2523948(nox_color_white_2523948.Color32())
	legacy.Set_nox_color_violet_2598268(nox_color_violet_2598268.Color32())
	*memmap.PtrUint32(0x85B3FC, defaultRedColorOffset_85B7A8) = nox_color_red.Color32()
	legacy.Set_nox_color_red_2589776(nox_color_red_2589776.Color32())
	*memmap.PtrUint32(0x85B3FC, defaultDarkGreenColorOffset_85B7D4) = nox_color_darkGreen.Color32()
	legacy.SetClientHighlightColor_853BAC(nox_color_green.Color32())
	legacy.Set_nox_color_green_2614268(nox_color_green_2614268.Color32())
	*memmap.PtrUint32(0x85B3FC, defaultDarkBlueColorOffset_85B7AC) = nox_color_darkBlue.Color32()
	legacy.Set_nox_color_cyan_2649820(nox_color_cyan_2649820.Color32())
	legacy.Set_nox_color_blue_2650684(nox_color_blue_2650684.Color32())
	legacy.Set_nox_color_orange_2614256(nox_color_orange_2614256.Color32())
	legacy.Set_nox_color_yellow_2589772(nox_color_yellow_2589772.Color32())
	*memmap.PtrUint32(0x852978, defaultPaleYellowColorOffset_852978) = nox_color_darkYellow.Color32()

	*memmap.PtrPtr(0x85B3FC, defaultBlackColorRefOffset_85B480) = unsafe.Pointer(legacy.Get_nox_color_black_2650656_ptr())
	*memmap.PtrPtr(0x85B3FC, defaultDarkGrayColorRefOffset_85B484) = memmap.PtrOff(0x852978, defaultDarkGrayColorOffset_85297C)
	*memmap.PtrPtr(0x85B3FC, defaultGrayColorRefOffset_85B488) = memmap.PtrOff(0x85B3FC, legacy.DefaultGrayColorOffset_85B7B8)
	*memmap.PtrPtr(0x85B3FC, defaultLightGrayColorRefOffset_85B48C) = memmap.PtrOff(0x5D4594, defaultLightGrayColorOffset_84EA00)
	*memmap.PtrPtr(0x85B3FC, defaultWhiteColorRefOffset_85B490) = unsafe.Pointer(legacy.Get_nox_color_white_2523948_ptr())
	*memmap.PtrPtr(0x85B3FC, defaultDarkRedColorRefOffset_85B494) = unsafe.Pointer(legacy.Get_nox_color_violet_2598268_ptr())
	*memmap.PtrPtr(0x85B3FC, defaultRedColorRefOffset_85B498) = memmap.PtrOff(0x85B3FC, defaultRedColorOffset_85B7A8)
	*memmap.PtrPtr(0x85B3FC, defaultLightRedColorRefOffset_85B49C) = unsafe.Pointer(legacy.Get_nox_color_red_2589776_ptr())
	*memmap.PtrPtr(0x85B3FC, defaultDarkGreenColorRefOffset_85B4A0) = memmap.PtrOff(0x85B3FC, defaultDarkGreenColorOffset_85B7D4)
	*memmap.PtrPtr(0x85B3FC, defaultGreenColorRefOffset_85B4A4) = unsafe.Pointer(legacy.ClientHighlightColorPtr_853BAC())
	*memmap.PtrPtr(0x85B3FC, defaultLightGreenColorRefOffset_85B4A8) = unsafe.Pointer(legacy.Get_nox_color_green_2614268_ptr())
	*memmap.PtrPtr(0x85B3FC, defaultDarkBlueColorRefOffset_85B4AC) = memmap.PtrOff(0x85B3FC, defaultDarkBlueColorOffset_85B7AC)
	*memmap.PtrPtr(0x85B3FC, defaultBlueColorRefOffset_85B4B0) = unsafe.Pointer(legacy.Get_nox_color_cyan_2649820_ptr())
	*memmap.PtrPtr(0x85B3FC, defaultSkyBlueColorRefOffset_85B4B4) = unsafe.Pointer(legacy.Get_nox_color_blue_2650684_ptr())
	*memmap.PtrPtr(0x85B3FC, defaultOrangeColorRefOffset_85B4B8) = unsafe.Pointer(legacy.Get_nox_color_orange_2614256_ptr())
	*memmap.PtrPtr(0x85B3FC, defaultYellowColorRefOffset_85B4BC) = unsafe.Pointer(legacy.Get_nox_color_yellow_2589772_ptr())
	*memmap.PtrPtr(0x85B3FC, defaultPaleYellowColorRefOffset_85B4C0) = memmap.PtrOff(0x852978, defaultPaleYellowColorOffset_852978)
}

func (c *Client) nox_video_initFloorBuffer_430BA0(sz image.Point) error {
	initFloorPixelByteShift_430CC0()
	c.allocateFloorBuffer_430DB0(sz.X, sz.Y)
	return nil
}

func initFloorPixelByteShift_430CC0() {
	*memmap.PtrUint32(0x973F18, legacy.FloorPixelByteShiftOffset_975D28) = 1
}

func initCircleSectorRenderer_4AE520() {
	noxClient.r.sectorEdges.Init(noxClient.r)
	legacy.InitVideoAngleTable_4AEE30()
}

func resetClientRenderBounds_49F610(size image.Point) {
	data := noxClient.r.Data()
	data.SetClip(false)
	data.SetImageClipBounds(image.Rectangle{Max: size})
	data.SetPrimitiveClipBounds(image.Rectangle{Max: image.Pt(size.X-1, size.Y-1)})
	data.SetRenderBounds(image.Rectangle{Max: size})
	legacy.SetRenderClipSnapshotActive_713228(0)
}

func nox_client_clearScreen_440900() {
	r := noxClient.r
	r.ClearScreen(r.Data().BgColor())
}

func nox_free_pixbuffers_486110() {
	owned := memmap.Uint32(0x5D4594, 1193200) == 0
	for _, buffer := range []*videoPixelBuffer{&noxPixBuffer.videoPixelBuffer, &noxPixBuffer.back} {
		if owned {
			buffer.img = nil
			if buffer.free != nil {
				buffer.free()
				buffer.free = nil
			}
		}
		buffer.rows = nil
		if buffer.freeRows != nil {
			buffer.freeRows()
			buffer.freeRows = nil
		}
	}
	publishVideoPixBuffer()
}

func nox_video_initPixbuffer_486090(sz image.Point) error {
	videoLog.Printf("initializing pixbuffer: %v", sz)
	nox_video_initPixbufferData_4861D0(sz)
	nox_video_initPixbufferRows_486230()
	if nox_video_renderTargetFlags&0x40 != 0 {
		// The original 48A5D0 is xor eax,eax; ret: creation of a wrapped
		// surface fails even after both buffers and row tables are allocated.
		return errors.New("pixel-buffer surface is unavailable")
	}
	for _, fnc := range noxPixBuffer.onResize {
		fnc(sz)
	}
	return nil
}

func nox_video_initPixbufferData_4861D0(sz image.Point) {
	if memmap.Uint32(0x5D4594, 1193200) != 0 {
		return
	}
	for i, buffer := range []*videoPixelBuffer{&noxPixBuffer.videoPixelBuffer, &noxPixBuffer.back} {
		if i == 1 && nox_video_renderTargetFlags&0x40 == 0 {
			break
		}
		data, free := alloc.Make([]uint16{}, sz.X*sz.Y)
		buffer.free = free
		buffer.img = noximage.NewImage16WithData(data, sz)
	}
	publishVideoPixBuffer()
}

func nox_video_initPixbufferRows_486230() {
	for i, buffer := range []*videoPixelBuffer{&noxPixBuffer.videoPixelBuffer, &noxPixBuffer.back} {
		if i == 1 && nox_video_renderTargetFlags&0x40 == 0 {
			break
		}
		sz := buffer.img.Size()
		buffer.rows, buffer.freeRows = alloc.Make([]*uint16{}, sz.Y)
		for y := 0; y < sz.Y; y++ {
			buffer.rows[y] = &buffer.img.Row(y)[0]
		}
	}
	publishVideoPixBuffer()
}

func publishVideoPixBuffer() {
	if noxClient != nil && noxClient.r != nil {
		noxClient.r.SetPixBuffer(noxPixBuffer.img)
	}
	var rows unsafe.Pointer
	if len(noxPixBuffer.rows) != 0 {
		rows = unsafe.Pointer(&noxPixBuffer.rows[0])
	}
	legacy.Set_nox_pixbuffer_rows_3798784(rows)
}

func (r *NoxRender) drawSoftwareCursor_48B3F0(img *noxrender.Image, pos image.Point) int {
	if softwareCursorVisible_6F7C5C && img != nil {
		r.DrawImageAt(img, pos)
	}
	return 1
}

func nox_draw_setCutSize_476700(percent int, relativeDelta int) {
	noxClient.nox_draw_setCutSize(percent, relativeDelta)
}
func (c *Client) nox_draw_setCutSize(percent int, relativeDelta int) {
	viewport := c.Viewport()
	backbufferSize := noxPixBuffer.img.Size()
	delta := relativeDelta
	currentWidth := viewport.Size.X
	if relativeDelta != 0 {
		widthChange := 0
		for widthChange < 4 {
			percent = delta + 100*(backbufferSize.X-2*viewport.Screen.Min.X)/backbufferSize.X
			newWidth := percent * backbufferSize.X / 100
			if delta >= 0 {
				delta++
			} else {
				delta--
			}
			if newWidth-currentWidth < 0 {
				widthChange = currentWidth - newWidth
			} else {
				widthChange = newWidth - currentWidth
			}
		}
	}
	if percent < 40 {
		percent = 40
	}
	if percent > 100 {
		percent = 100
	}
	nox_video_cutSize = percent

	viewport.Screen.Min.X = int(uint32((backbufferSize.X-percent*backbufferSize.X/100)/2) & 0xFFFFFFFC)
	if viewport.Screen.Min.X < 0 {
		viewport.Screen.Min.X = 0
	}

	viewport.Screen.Min.Y = (backbufferSize.Y - percent*backbufferSize.Y/100) / 2
	if viewport.Screen.Min.Y < 0 {
		viewport.Screen.Min.Y = 0
	}

	viewport.Screen.Max.X = int(uint32(backbufferSize.X-viewport.Screen.Min.X+2) & 0xFFFFFFFC)
	if viewport.Screen.Max.X >= backbufferSize.X {
		viewport.Screen.Max.X = backbufferSize.X - 1
	}

	viewport.Screen.Max.Y = backbufferSize.Y - viewport.Screen.Min.Y - 1
	if viewport.Screen.Max.Y >= backbufferSize.Y {
		viewport.Screen.Max.Y = backbufferSize.Y - 1
	}

	viewport.Size.X = viewport.Screen.Dx() + 1
	viewport.Size.Y = viewport.Screen.Dy() + 1
	legacy.SetFloorBufferDirty_6F7A78(1)
	c.GUI.ViewportMarginsDirty_973F78 = 1
}

// GAME.EXE sets this word at 00444AE5 and clears it after DeleteCriticalSection at 00444CEE.
const legacyRenderLockInitializedOffset_69D778 = 0x69D778 - 0x5D4594

func initClientDrawing_444AC0(width, height, flags int) error {
	*memmap.PtrUint32(0x5D4594, legacyRenderLockInitializedOffset_69D778) = 1
	nox_video_renderTargetFlags = flags

	targetFlags := byte(nox_video_renderTargetFlags | 0x20)
	nox_video_renderTargetFlags |= 0x120
	alignedWidth := int(uint32(width) & 0xFFFFFFE0)
	if targetFlags&4 != 0 {
		panic("unreachable")
	}
	if err := noxClient.resetRenderer(image.Point{X: alignedWidth, Y: height}, true); err != nil {
		return err
	}
	return nil
}

func setCursorColorMultiplication_48B680(mode int) {
	data := noxClient.r.Data()
	if mode != data.CursorColorMultiplication() {
		data.SetColorMultiplication_4345F0(mode)
	}
}

const cursorDrawCounterOffset_6E03DC = 1097288 // Original 00477A75, relative to 0x5D4594.

func (c *Client) nox_video_cursorDrawImpl_477A30(pos image.Point) {
	previousRecordPosition := memmap.Uint32(0x973F18, legacy.RecordImagePositionOffset_973F5C)
	pos = pos.Sub(image.Point{X: 64, Y: 64})
	*memmap.PtrUint32(0x973F18, legacy.RecordImagePositionOffset_973F5C) = 0
	c.drawingCursor_973C5C = true
	defer func() {
		c.drawingCursor_973C5C = false
	}()
	c.cursorDrawOrigin_6E0390 = pos
	if c.srv.Frame()&1 != 0 {
		*memmap.PtrUint32(0x5D4594, cursorDrawCounterOffset_6E03DC)++
	}
	c.r.Data().SetTextColor(nox_color_yellow_2589772)
	fh := c.r.FontHeight(nil)
	if legacy.QuickbarSpellTargeting_460650() != 0 || legacy.QuickbarAbilityTargeting_4611A0() != 0 {
		c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.Target, pos)
		c.CursorPrev = gui.CursorTarget
		*memmap.PtrUint32(0x973F18, legacy.RecordImagePositionOffset_973F5C) = previousRecordPosition
		return
	}

	if c.Cursor != c.CursorPrev && c.Cursor != 14 {
		setCursorColorMultiplication_48B680(0)
	}
	switch typ := c.Nox_client_getCursorType(); typ {
	case gui.CursorGrab:
		str := c.Strings().GetStringInFile("GRAB", "C:\\NoxPost\\src\\Client\\Gui\\guicurs.c")
		c.r.DrawString(nil, str, pos.Add(image.Point{X: 54, Y: 64 - fh}))
		c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.Grab, pos)
	case gui.CursorPickup:
		str := c.Strings().GetStringInFile("PICKUP", "C:\\NoxPost\\src\\Client\\Gui\\guicurs.c")
		c.r.DrawString(nil, str, pos.Add(image.Point{X: 49, Y: 64 + fh}))
		c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.Pickup, pos)
		c.cursorTooltipOffset_6E0388.Y = -2 * fh
	case gui.CursorShop:
		str := c.Strings().GetStringInFile("SHOPKEEPER", "C:\\NoxPost\\src\\Client\\Gui\\guicurs.c")
		c.r.DrawString(nil, str, pos.Add(image.Point{X: 39, Y: 64 - fh}))
		c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.Trade, pos)
	case gui.CursorTalk:
		str := c.Strings().GetStringInFile("TALK", "C:\\NoxPost\\src\\Client\\Gui\\guicurs.c")
		c.r.DrawString(nil, str, pos.Add(image.Point{X: 49, Y: 64 - fh}))
		c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.Talk, pos)
	case gui.CursorIdentify, gui.CursorCantIdentify:
		str := c.Strings().GetStringInFile("IDENTIFY", "C:\\NoxPost\\src\\Client\\Gui\\guicurs.c")
		c.r.DrawString(nil, str, pos.Add(image.Point{X: 49, Y: +88}))
		if typ == gui.CursorIdentify {
			c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.Identify, pos)
		} else {
			c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.IdentifyNo, pos)
		}
	case gui.CursorRepair:
		str := c.Strings().GetStringInFile("REPAIR", "C:\\NoxPost\\src\\Client\\Gui\\guicurs.c")
		c.r.DrawString(nil, str, pos.Add(image.Point{X: 49, Y: 64 - fh}))
		c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.Repair, pos)
		c.cursorTooltipOffset_6E0388.Y = 2*fh + 4
	case gui.CursorCreateGame:
		c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.CreateGame, pos)
	case gui.CursorBusy:
		c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.Busy, pos)
	case gui.CursorBuy:
		c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.Buy, pos)
	case gui.CursorSell:
		c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.Sell, pos)
	case gui.CursorUse:
		str := c.Strings().GetStringInFile("USE", "C:\\NoxPost\\src\\Client\\Gui\\guicurs.c")
		c.r.DrawString(nil, str, pos.Add(image.Point{X: 54, Y: 64 + fh}))
		c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.Use, pos)
		c.cursorTooltipOffset_6E0388.Y = -2 * fh
	case gui.CursorMoveArrow:
		mpos := c.Inp.GetMousePos()
		fromCenter := types.Pointf{
			X: float32(mpos.X - nox_win_width/2),
			Y: float32(mpos.Y - nox_win_height/2),
		}
		frameIndex := server.DirFromVec(fromCenter) / 8
		if fromCenter.X*fromCenter.X+fromCenter.Y*fromCenter.Y > 100*100 || c.ClientPlayerUnit() != nil && c.ClientPlayerUnit().AnimationState == 6 {
			frameIndex += 32
		}
		if highlighted := legacy.HighlightedDrawable_476F80(); highlighted != nil {
			setCursorColorMultiplication_48B680(1)
			if highlighted.Class()&6 == 0 || legacy.ClientFriendListed_495A80(highlighted.RawNetCode()) != 0 {
				c.r.SetColorMultAndIntensity(nox_color_blue_2650684)
			} else {
				c.r.SetColorMultAndIntensity(nox_color_red)
			}
		} else {
			setCursorColorMultiplication_48B680(0)
		}
		c.drawImageAnimationFrame_4BE710(noxCursors.Move, pos, int(frameIndex))
		c.r.Data().SetColorMultiplication_4345F0(0)
	case gui.CursorPickupFar:
		c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.PickupFar, pos)
		c.cursorTooltipOffset_6E0388.Y = -2 * fh
	case gui.CursorCaution:
		c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.Caution, pos)
		c.cursorTooltipOffset_6E0388.Y = -fh
	default:
		c.Nox_video_drawAnimatedImageOrCursorAt(noxCursors.Select, pos)
	}
	c.CursorPrev = c.Cursor
	*memmap.PtrUint32(0x973F18, legacy.RecordImagePositionOffset_973F5C) = previousRecordPosition
}

// GAME.EXE VA 0x477640, PE32 file offset 0x077640.
func storeDraggedSpell_477640(spellID, spellKind int) {
	noxClient.setDraggedSpell(uint32(spellID), spellKind)
}

// GAME.EXE VA 0x477660, PE32 file offset 0x077660.
func clearDraggedSpell_477660() {
	noxClient.clearDraggedSpell()
}

// GAME.EXE VA 0x477670, PE32 file offset 0x077670.
func draggedSpellKind_477670() int {
	return noxClient.draggedSpellKind_6E0380
}

func (c *Client) setDraggedSpell(spellID uint32, kind int) {
	c.draggedSpellID_6E037C = spellID
	c.draggedSpellKind_6E0380 = kind
}

func (c *Client) clearDraggedSpell() {
	c.draggedSpellID_6E037C = 0
	c.draggedSpellKind_6E0380 = 0
}

func (c *Client) draggedInventoryItem() *client.Drawable {
	return c.draggedInventoryItem_6E0378
}

// GAME.EXE VA 0x477690, PE32 file offset 0x077690.
func setDraggedInventoryItem_477690(item *client.Drawable) {
	noxClient.draggedInventoryItem_6E0378 = item
}

// GAME.EXE VA 0x4776A0, PE32 file offset 0x0776A0.
func clearDraggedInventoryItem_4776A0() {
	noxClient.draggedInventoryItem_6E0378 = nil
}

func (c *Client) nox_client_drawCursorAndTooltips_477830() {
	if noxCursors.Select == nil {
		loadCursorImages_477710()
	}
	mpos := c.Inp.GetMousePos()
	vp, freeVp := alloc.New(noxrender.Viewport{})
	defer freeVp()
	vp.Screen = image.Rect(0, 0, nox_win_width, nox_win_height)
	vp.World.Min = image.Pt(0, 0)
	vp.Size = image.Pt(nox_win_width, nox_win_height)
	c.cursorTooltipOffset_6E0388.X = 0
	c.cursorTooltipOffset_6E0388.Y = c.r.FontHeight(nil) + 4
	if c.draggedInventoryItem_6E0378 != nil { // Dragging item
		c.draggedInventoryItem_6E0378.SetPos(mpos)
		legacy.CallDrawFunc(c.draggedInventoryItem_6E0378, vp)
	}
	if c.draggedSpellID_6E037C != 0 { // Player is dragging spell or ability
		pl := c.srv.Players.ByID(legacy.ClientPlayerNetCode())
		if pl == nil || pl.PlayerClass() != player.Warrior {
			sp := c.srv.Spells.DefByInd(spell.ID(c.draggedSpellID_6E037C)) // Spell icon
			if sp != nil && sp.Icon != nil {
				c.r.DrawImageAt((*noxrender.Image)(sp.Icon), mpos.Sub(image.Point{X: 15, Y: 15}))
			}
		} else {
			img := c.srv.abilities.icon(server.Ability(c.draggedSpellID_6E037C), 0) // Ability icon
			if img != nil {
				c.r.DrawImageAt(img, mpos.Sub(image.Point{X: 15, Y: 15}))
			}
		}
	}
	c.nox_video_cursorDrawImpl_477A30(mpos)
	if trace := c.mouseInputTrace; trace != nil {
		trace.cursorDrawn(c.Inp.MouseMotionID(), c.srv.Frame())
	}
	c.drawCursorTooltip_477932(mpos)
}

// drawCursorTooltip_477932 measures and draws the original WCHAR buffer.
// GAME.EXE PE32 file offset 0x077932.
func (c *Client) drawCursorTooltip_477932(mousePosition image.Point) {
	if !showTooltips_59ABC8 {
		return
	}
	tooltip := legacy.CursorTooltipUTF16_6E0178()
	if len(tooltip) == 0 {
		return
	}
	textSize := c.r.GetStringSizeWrappedUTF16(nil, tooltip, 0, noxrender.TextPlain)
	boxSize := textSize.Add(image.Pt(4, 4))
	origin := mousePosition.Sub(c.cursorTooltipOffset_6E0388)
	if origin.X+boxSize.X >= nox_win_width {
		origin.X -= textSize.X
	}
	origin.X = max(origin.X, 0)
	if origin.Y+boxSize.Y >= nox_win_height {
		origin.Y = nox_win_height - boxSize.Y
	} else {
		origin.Y = max(origin.Y, 0)
	}
	c.r.DrawRectFilledAlpha(origin.X, origin.Y, boxSize.X, boxSize.Y)
	c.r.Data().SetTextColor(nox_color_yellow_2589772)
	textOrigin := origin.Add(image.Pt(2, 2))
	c.r.DrawStringWrappedUTF16(nil, tooltip, image.Rectangle{Min: textOrigin, Max: textOrigin}, noxrender.TextPlain)
	if c.GUI.ViewportInset_973F40 != 0 {
		box := image.Rectangle{Min: origin, Max: origin.Add(boxSize)}
		if !box.In(c.Viewport().Screen) {
			c.GUI.ViewportMarginsDirty_973F78 = 1
		}
	}
}

func (c *Client) clearCursorOutsideViewport_477F80() {
	if c.GUI.ViewportInset_973F40 != 0 {
		vp := c.Viewport()
		if c.cursorDrawOrigin_6E0390.X < vp.Screen.Min.X || c.cursorDrawOrigin_6E0390.X+cursorSize >= vp.Screen.Max.X ||
			c.cursorDrawOrigin_6E0390.Y < vp.Screen.Min.Y || c.cursorDrawOrigin_6E0390.Y+cursorSize >= vp.Screen.Max.Y {
			c.r.DrawRectFilledOpaque(c.cursorDrawOrigin_6E0390.X+cursorSize/2, c.cursorDrawOrigin_6E0390.Y+cursorSize/2, cursorSize, cursorSize, color.Black)
		}
	}
}

func (c *Client) freeClientRenderResources_444C50() {
	if legacy.ClientRenderReady_69D774() != 0 {
		nox_free_pixbuffers_486110()
		clearDisplayPaletteApplied_433C20()
		c.r.FadeReset()
		c.r.Part.Free()
		c.r.partfx.Free()
		c.r.sectorEdges.Free()
		c.r.Fonts.Free()
		legacy.SetClientRenderReady_69D774(0)
		if memmap.Uint32(0x5D4594, legacyRenderLockInitializedOffset_69D778) != 0 {
			*memmap.PtrUint32(0x5D4594, legacyRenderLockInitializedOffset_69D778) = 0
		}
	}
}

func cancelInventoryAndSpellDrag_478000() int {
	c := noxClient
	legacy.CancelInventoryDrag_467CD0()
	if c.draggedSpellKind_6E0380 != 0 {
		c.GUI.Captured().Capture(false)
		clearDraggedSpell_477660()
	}
	return 0
}
