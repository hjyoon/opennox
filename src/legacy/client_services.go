package legacy

import (
	"image"
	"image/color"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type Client interface {
	Strings() *strman.StringManager
	AbilityResult4FB960(status uint32) bool
	SpellResult4FB0B0(status uint32) bool
	Cli() *client.Client
	Viewport() *noxrender.Viewport
	R2() Render2
	GetCtrlEvent() CtrlEventHandler
	SetDrawFunc(fnc func() bool)
	Nox_client_setCursorType(c gui.Cursor)
	DrawGeneral(escapeOnly bool) error
	ClipWallSegment(segmentStart, segmentEnd image.Point, leftClipX, rightClipX int) (int, int, bool)
	ClipWallSegmentToSight_4C42A0(segmentStart, segmentEnd image.Point, leftClipX, rightClipX *int) int32
	SightScanlineIntersects_4C5630(leftX, rightX, screenRow int) int
	Nox_video_drawAnimatedImageOrCursorAt(ref *ImageRef, pos image.Point)
	SampleWorldLight_469920(p image.Point) []uint32
	Nox_video_stopAllFades44E040()
	GameAddStateCode(code gui.StateID)
	GameGetStateCode() gui.StateID
	GamePopState()
	GameStateSwitch() bool
	GetMousePos() image.Point
	GetInputSeq() uint
	ChangeMousePos(pos image.Point, abs bool)
	SetMouseBounds(rect image.Rectangle)
	SetSensitivity(v float32)
	SetTextInput(enable bool)
	GetTextEditBuf() string
	NewGUIAdvOptsOn(par *gui.Window)
	GUIAdvVideoOptsLoad()
	Nox_drawable_find(pt image.Point, r int) *client.Drawable
	LoadAndLinkDrawable_45A360(thingInd int, pos image.Point) *client.Drawable
	DeleteStaleDrawables_45A670(cutoffFrame uint32)
	FreeDrawable_45A4B0(dr *client.Drawable) int
	NewDrawableForThing_45A240(i int) *client.Drawable
	DeleteDrawable_45A4E0(dr *client.Drawable)
	DeleteAllDrawables_45A5E0(preservePlayers bool)
	DrawableInSight_4984B0(dr *client.Drawable) bool
	CreateNetworkDrawable_48E970(typeID int, code uint16, x, y int) *client.Drawable
	AddDurationRay_49C160(packet *[7]byte) *client.Drawable
	RemoveLegacyDurationRay(packet [7]byte)
	ClearDurationRays()
	IsDurationRayDrawable(dr *client.Drawable) bool
}

type Render2 interface {
	Data() *noxrender.RenderData
	SetFullRenderClip_437290()
	SetInterlacing_47D400(enable bool, y int)
	SetTextSmooting(enabled bool)
	SetColorMultAndIntensityRGB(cr, cg, cb byte) byte
	ClearPoints()
	AddPoint(pos image.Point)
	AddPointRel(pos image.Point)
	DrawLineFromPoints(cl color.Color, arr ...image.Point) bool
	DrawLineFromPointsPacked(word uint32, arr ...image.Point) bool
	DrawGlowLine_49ED80(brightness int) bool
	DrawRectFilledOpaque(x, y, w, h int, cl color.Color)
	DrawRectFilledOpaquePacked(x, y, w, h int, word uint32)
	DrawRectFilledAlpha(x, y, w, h int)
	DrawBorder(x, y, w, h int, cl color.Color)
	DrawBorderPacked(x, y, w, h int, word uint32)
	DrawPixel(pos image.Point, cl color.Color)
	DrawPointRad(p image.Point, rad int, cl color.Color)
	DrawPointRadPacked(p image.Point, rad int, word uint32)
	DrawPoint(pos image.Point, rad int, cl color.Color)
	DrawPointPacked(pos image.Point, rad int, word uint32)
	DrawCircle(x, y, rad int, cl color.Color)
	DrawCircleSegment_4AE6F0(cx, cy, rad, ang int, cl color.Color)
	DrawImageAt(img *noxrender.Image, pos image.Point)
	DrawGlow_4B6720(pos image.Point, glowColor color.Color, radius int, brightnessStep int)
	FontHeight(fnt font.Face) int
	GetFonts() *noxrender.RenderFonts
	TabWidth() int
	SetTabWidth(w int)
	GetStringSizeWrapped(fnt font.Face, s string, maxW int) image.Point
	GetStringSizeWrappedStyle(fnt font.Face, s string, maxW int) image.Point
	DrawString(font font.Face, str string, pos image.Point) int
	DrawStringHL(font font.Face, str string, pos image.Point) int
	DrawStringStyle(font font.Face, str string, pos image.Point) int
	DrawStringWrapped(font font.Face, s string, rect image.Rectangle) int
	DrawStringWrappedHL(font font.Face, s string, rect image.Rectangle) int
	DrawStringWrappedStyle(font font.Face, s string, rect image.Rectangle) int
	FadeInScreen(t int, menu bool, done func()) bool
	FadeOutScreen(t int, menu bool, done func()) int
	GetBag() *noxrender.RenderSprites
	SetSpriteBottomCrop_47D370(v int)
	ClipToCroppedSpriteBottom_49F7C0()
}

var (
	GetClient func() Client
)

type CtrlEventHandler interface {
	Reset()
	BindingTitle_42E8E0(event keybind.Event, bindingIndex int) string
}
