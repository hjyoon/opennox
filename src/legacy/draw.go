package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3_1.h"
#include "GAME5_2.h"
#include "common__system__team.h"
#include "client__gui__guiquit.h"
#include "client__draw__debugdraw.h"
#include "client__draw__fx.h"
typedef const wchar2_t nox_draw_const_wchar2;
*/
import "C"
import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

var (
	_ = [1]struct{}{}[unsafe.Sizeof(C.nox_render_data_t{})-unsafe.Sizeof(noxrender.RenderData{})]
	_ = [1]struct{}{}[unsafe.Sizeof(C.nox_render_mat_t{})-unsafe.Sizeof(noxrender.RenderMat{})]
	_ = [1]struct{}{}[unsafe.Sizeof(C.nox_draw_viewport_t{})-unsafe.Sizeof(noxrender.Viewport{})]
)

type nox_draw_viewport_t = C.nox_draw_viewport_t

func asViewportP(address unsafe.Pointer) *noxrender.Viewport {
	return (*noxrender.Viewport)(address)
}

func asViewport(viewport *nox_draw_viewport_t) *noxrender.Viewport {
	return asViewportP(unsafe.Pointer(viewport))
}

//export get_nox_client_texturedFloors_154956
func get_nox_client_texturedFloors_154956() C.bool {
	return C.bool(Get_nox_client_texturedFloors_154956())
}

// GAME.EXE at PE32 offset 0x0C42A0 takes two 8-byte points followed by
// the addresses of the input and output X bounds.
//
//export sub_4C42A0
func sub_4C42A0(segmentStart, segmentEnd *C.int2, leftClipX32, rightClipX32 *int32) int32 {
	leftClipX, finishLeft := cgoABIIntPtr(leftClipX32)
	defer finishLeft()
	rightClipX, finishRight := cgoABIIntPtr(rightClipX32)
	defer finishRight()
	front := GetClient()
	start := AsPoint(unsafe.Pointer(segmentStart))
	end := AsPoint(unsafe.Pointer(segmentEnd))
	return front.ClipWallSegmentToSight_4C42A0(start, end, leftClipX, rightClipX)
}

//export sub_4C5630
func sub_4C5630(leftX32, rightX32, screenRow32 int32) int32 {
	return int32(GetClient().SightScanlineIntersects_4C5630(int(leftX32), int(rightX32), int(screenRow32)))
}

//export nox_draw_getViewport_437250
func nox_draw_getViewport_437250() *nox_draw_viewport_t {
	return (*nox_draw_viewport_t)(GetClient().Viewport().C())
}

//export nox_xxx_getSomeCoods_435670
func nox_xxx_getSomeCoods_435670(centerOut *C.int2) {
	center := GetClient().Viewport().World.Max
	centerOut.field_0 = C.int(center.X)
	centerOut.field_4 = C.int(center.Y)
}

//export nox_xxx_cliUpdateCameraPos_435600
func nox_xxx_cliUpdateCameraPos_435600(centerX32, centerY32 int32) {
	centerX := int(centerX32)
	centerY := int(centerY32)
	UpdateCameraCenter_435600(centerX, centerY)
}

//export sub_437260
func sub_437260() {
	ApplyViewportRenderClip_437260()
}

//export nox_draw_splitColor_435280
func nox_draw_splitColor_435280(packed C.short, redOut, greenOut, blueOut *C.uchar) {
	rgb := noxrender.SplitColor(noxcolor.RGBA5551(packed))
	*redOut = C.uchar(rgb.R)
	*greenOut = C.uchar(rgb.G)
	*blueOut = C.uchar(rgb.B)
}

//export nox_draw_setMaterial_4340A0
func nox_draw_setMaterial_4340A0(materialIndex, red, green, blue int32) int32 {
	return setMaterialRGB4340A0(GetClient().R2().Data(), materialIndex, red, green, blue)
}

//export nox_draw_setMaterial_4341D0
func nox_draw_setMaterial_4341D0(materialIndex32, packedColor32 int32) {
	materialIndex := int(materialIndex32)
	packedColor := int(packedColor32)
	GetClient().R2().Data().SetMaterial(materialIndex, noxcolor.RGBA5551(packedColor))
}

//export sub_434080
func sub_434080(radius32 int32) {
	radius := int(radius32)
	GetClient().R2().Data().SetParticleRadius_434080(radius)
}

//export nox_xxx_drawSetTextColor_434390
func nox_xxx_drawSetTextColor_434390(packedColor32 int32) {
	packedColor := int(packedColor32)
	GetClient().R2().Data().SetTextColor(noxcolor.RGBA5551(packedColor))
}

//export nox_xxx_drawSetColor_4343E0
func nox_xxx_drawSetColor_4343E0(packedColor32 int32) {
	packedColor := int(packedColor32)
	GetClient().R2().Data().SetColor(noxcolor.RGBA5551(packedColor))
}

//export nox_client_drawSetColor_434460
func nox_client_drawSetColor_434460(packedColor32 int32) {
	packedColor := int(packedColor32)
	GetClient().R2().Data().SetColor2(noxcolor.RGBA5551(packedColor))
}

//export nox_client_drawEnableAlpha_434560
func nox_client_drawEnableAlpha_434560(enableFlag32 int32) {
	enableFlag := int(enableFlag32)
	GetClient().R2().Data().SetAlphaEnabled(enableFlag != 0)
}

//export sub_4345F0
func sub_4345F0(mode32 int32) {
	mode := int(mode32)
	GetClient().R2().Data().SetColorMultiplication_4345F0(mode)
}

//export nox_xxx_draw_434600
func nox_xxx_draw_434600(mode32 int32) {
	mode := int(mode32)
	GetClient().R2().Data().SetColorization_434600(mode)
}

//export sub_434990
func sub_434990(red32, green32, blue32 int32) {
	red := int(red32)
	green := int(green32)
	blue := int(blue32)
	GetClient().R2().Data().SetLightColor(noxrender.RGB{
		R: red,
		G: green,
		B: blue,
	})
}

//export sub_4349C0
func sub_4349C0(rgb *C.uint) {
	setRenderLightColor4349C0((*[3]uint32)(unsafe.Pointer(rgb)))
}

//export sub_47D370
func sub_47D370(cropRows32 int32) {
	cropRows := int(cropRows32)
	GetClient().R2().SetSpriteBottomCrop_47D370(cropRows)
}

// GAME.EXE 0047D400 keeps the initial row's parity at 00973F68.
//
//export sub_47D400
func sub_47D400(enableFlag32 int32, initialRow C.char) {
	enableFlag := int(enableFlag32)
	GetClient().R2().SetInterlacing(enableFlag != 0, int(initialRow))
}

//export sub_49F7C0_def
func sub_49F7C0_def() {
	GetClient().R2().ClipToCroppedSpriteBottom_49F7C0()
}

//export nox_client_drawSetAlpha_434580
func nox_client_drawSetAlpha_434580(alpha C.uchar) {
	GetClient().R2().Data().SetAlpha(byte(alpha))
}

//export nox_draw_enableTextSmoothing_43F670
func nox_draw_enableTextSmoothing_43F670(enableFlag32 int32) {
	enableFlag := int(enableFlag32)
	GetClient().R2().SetTextSmooting(enableFlag != 0)
}

//export nox_client_drawResetPoints_49F5A0
func nox_client_drawResetPoints_49F5A0() {
	GetClient().R2().ClearPoints()
}

//export nox_client_drawAddPoint_49F500
func nox_client_drawAddPoint_49F500(screenX32, screenY32 int32) {
	screenX := int(screenX32)
	screenY := int(screenY32)
	GetClient().R2().AddPoint(image.Pt(screenX, screenY))
}

//export nox_xxx_rasterPointRel_49F570
func nox_xxx_rasterPointRel_49F570(deltaX32, deltaY32 int32) {
	deltaX := int(deltaX32)
	deltaY := int(deltaY32)
	GetClient().R2().AddPointRel(image.Pt(deltaX, deltaY))
}

//export nox_client_drawLineFromPoints_49E4B0
func nox_client_drawLineFromPoints_49E4B0() int32 {
	r := GetClient().R2()
	return int32(bool2int(r.DrawLineFromPoints(r.Data().Color2())))
}

//export sub_49E4F0
func sub_49E4F0(brightness32 int32) int32 {
	brightness := int(brightness32)
	return int32(bool2int(GetClient().R2().DrawGlowLine_49ED80(brightness)))
}

// GAME.EXE 00480860 shades a span of 16-bit pixels with 16.16 RGB values and increments.
//
//export sub_480860
func sub_480860(dstPixels, srcPixels *C.ushort, pixelCount32 int32, rgbLight, rgbLightStep *C.int) {
	pixelCount := int(pixelCount32)
	destination := unsafe.Slice((*uint16)(unsafe.Pointer(dstPixels)), pixelCount)
	source := unsafe.Slice((*uint16)(unsafe.Pointer(srcPixels)), pixelCount)
	light := unsafe.Slice((*uint32)(unsafe.Pointer(rgbLight)), 3)
	lightStep := unsafe.Slice((*uint32)(unsafe.Pointer(rgbLightStep)), 3)
	ShadeWallSpan_480860(destination, source, pixelCount, light, lightStep)
}

//export nox_draw_setColorMultAndIntensityRGB_433CD0
func nox_draw_setColorMultAndIntensityRGB_433CD0(red, green, blue C.uchar) int32 {
	return int32(int(GetClient().R2().SetColorMultAndIntensityRGB(byte(red), byte(green), byte(blue))))
}

//export nox_draw_set54RGB32_434040
func nox_draw_set54RGB32_434040(packedColor32 int32) {
	packedColor := int(packedColor32)
	rgb := noxrender.SplitColor(noxcolor.RGBA5551(packedColor))
	GetClient().R2().Data().SetParticleColor_433F10(noxrender.RGB{
		R: int(rgb.R),
		G: int(rgb.G),
		B: int(rgb.B),
	})
}

//export nox_draw_setColorMultAndIntensity_433E40
func nox_draw_setColorMultAndIntensity_433E40(packedColor32 int32) int32 {
	packedColor := int(packedColor32)
	rgb := noxrender.SplitColor(noxcolor.RGBA5551(packedColor))
	return int32(int(GetClient().R2().SetColorMultAndIntensityRGB(byte(rgb.R), byte(rgb.G), byte(rgb.B))))
}

//export sub_437290
func sub_437290() {
	GetClient().R2().SetFullRenderClip_437290()
}

//export nox_client_drawRectFilledOpaque_49CE30
func nox_client_drawRectFilledOpaque_49CE30(left32, top32, width32, height32 int32) {
	left := int(left32)
	top := int(top32)
	width := int(width32)
	height := int(height32)
	r := GetClient().R2()
	r.DrawRectFilledOpaque(left, top, width, height, r.Data().Color2())
}

//export nox_client_drawRectFilledAlpha_49CF10
func nox_client_drawRectFilledAlpha_49CF10(left32, top32, width32, height32 int32) {
	left := int(left32)
	top := int(top32)
	width := int(width32)
	height := int(height32)
	GetClient().R2().DrawRectFilledAlpha(left, top, width, height)
}

//export nox_client_drawBorderLines_49CC70
func nox_client_drawBorderLines_49CC70(left32, top32, width32, height32 int32) {
	left := int(left32)
	top := int(top32)
	width := int(width32)
	height := int(height32)
	r := GetClient().R2()
	r.DrawBorder(left, top, width, height, r.Data().Color2())
}

//export nox_client_drawPixel_49EFA0
func nox_client_drawPixel_49EFA0(screenX32, screenY32 int32) {
	screenX := int(screenX32)
	screenY := int(screenY32)
	r := GetClient().R2()
	r.DrawPixel(image.Pt(screenX, screenY), r.Data().Color2())
}

//export nox_client_drawPoint_4B0BC0
func nox_client_drawPoint_4B0BC0(centerX32, centerY32, radius32 int32) {
	centerX := int(centerX32)
	centerY := int(centerY32)
	radius := int(radius32)
	r := GetClient().R2()
	r.DrawPointRad(image.Pt(centerX, centerY), radius, r.Data().Color2())
}

//export nox_xxx_drawPointMB_499B70
func nox_xxx_drawPointMB_499B70(screenX32, screenY32, diameter32 int32) {
	screenX := int(screenX32)
	screenY := int(screenY32)
	diameter := int(diameter32)
	r := GetClient().R2()
	r.DrawPoint(image.Pt(screenX, screenY), diameter, r.Data().Color2())
}

//export nox_xxx_guiFontHeightMB_43F320
func nox_xxx_guiFontHeightMB_43F320(fontHandle unsafe.Pointer) int32 {
	r := GetClient().R2()
	return int32(r.FontHeight(r.GetFonts().AsFont(fontHandle)))
}

//export nox_draw_setTabWidth_43FE20
func nox_draw_setTabWidth_43FE20(width32 int32) int32 {
	width := int(width32)
	previousWidth := GetClient().R2().TabWidth()
	GetClient().R2().SetTabWidth(width)
	return int32(previousWidth)
}

//export nox_xxx_drawGetStringSize_43F840
func nox_xxx_drawGetStringSize_43F840(fontHandle unsafe.Pointer, text *C.nox_draw_const_wchar2, widthOut, heightOut *C.int, wrapWidth32 int32) int32 {
	r := GetClient().R2()
	face := r.GetFonts().AsFont(fontHandle)
	size, status := measureWrappedTextNative_43F840(r, face, (*uint16)(unsafe.Pointer(text)), int(wrapWidth32), noxrender.TextPlain)
	if widthOut != nil {
		*widthOut = C.int(size.X)
	}
	if heightOut != nil {
		*heightOut = C.int(size.Y)
	}
	return status
}

//export nox_xxx_bookGetStringSize_43FA80
func nox_xxx_bookGetStringSize_43FA80(fontHandle unsafe.Pointer, text *wchar2_t, widthOut, heightOut *C.int, wrapWidth32 int32) int32 {
	r := GetClient().R2()
	face := r.GetFonts().AsFont(fontHandle)
	size, status := measureWrappedTextNative_43F840(r, face, (*uint16)(unsafe.Pointer(text)), int(wrapWidth32), noxrender.TextBold)
	if widthOut != nil {
		*widthOut = C.int(size.X)
	}
	if heightOut != nil {
		*heightOut = C.int(size.Y)
	}
	return status
}

//export nox_xxx_drawString_43F6E0
func nox_xxx_drawString_43F6E0(fontHandle unsafe.Pointer, text *wchar2_t, left32, top32 int32) int32 {
	left := int(left32)
	top := int(top32)
	r := GetClient().R2()
	return drawStringNative_43F6E0(r, r.GetFonts().AsFont(fontHandle), (*uint16)(unsafe.Pointer(text)), image.Pt(left, top), noxrender.TextPlain)
}

//export nox_draw_drawStringHL_43F730
func nox_draw_drawStringHL_43F730(fontHandle unsafe.Pointer, text *wchar2_t, left32, top32 int32) int32 {
	left := int(left32)
	top := int(top32)
	r := GetClient().R2()
	return drawStringNative_43F6E0(r, r.GetFonts().AsFont(fontHandle), (*uint16)(unsafe.Pointer(text)), image.Pt(left, top), noxrender.TextHighlight)
}

//export nox_xxx_drawStringWrap_43FAF0
func nox_xxx_drawStringWrap_43FAF0(fontHandle unsafe.Pointer, text *wchar2_t, left32, top32, width32, height32 int32) int32 {
	r := GetClient().R2()
	face := r.GetFonts().AsFont(fontHandle)
	return drawWrappedTextNative_43FAF0(r, face, (*uint16)(unsafe.Pointer(text)), wrappedTextRect(left32, top32, width32, height32), noxrender.TextPlain)
}

//export nox_xxx_drawStringWrapHL_43FD00
func nox_xxx_drawStringWrapHL_43FD00(fontHandle unsafe.Pointer, text *wchar2_t, left32, top32, width32, height32 int32) int32 {
	r := GetClient().R2()
	face := r.GetFonts().AsFont(fontHandle)
	return drawWrappedTextNative_43FAF0(r, face, (*uint16)(unsafe.Pointer(text)), wrappedTextRect(left32, top32, width32, height32), noxrender.TextHighlight)
}

//export nox_xxx_bookDrawString_43FA80_43FD80
func nox_xxx_bookDrawString_43FA80_43FD80(fontHandle unsafe.Pointer, text *wchar2_t, left32, top32, width32, height32 int32) int32 {
	r := GetClient().R2()
	face := r.GetFonts().AsFont(fontHandle)
	return drawWrappedTextNative_43FAF0(r, face, (*uint16)(unsafe.Pointer(text)), wrappedTextRect(left32, top32, width32, height32), noxrender.TextBold)
}

//export nox_xxx_drawStringStyle_43F7B0
func nox_xxx_drawStringStyle_43F7B0(fontHandle unsafe.Pointer, text *wchar2_t, left32, top32 int32) int32 {
	left := int(left32)
	top := int(top32)
	r := GetClient().R2()
	return drawStringNative_43F6E0(r, r.GetFonts().AsFont(fontHandle), (*uint16)(unsafe.Pointer(text)), image.Pt(left, top), noxrender.TextBold)
}

//export nox_video_drawAnimatedImageOrCursorAt_4BE6D0
func nox_video_drawAnimatedImageOrCursorAt_4BE6D0(imageRef uintptr, screenX32, screenY32 int32) {
	screenX := int(screenX32)
	screenY := int(screenY32)
	GetClient().Nox_video_drawAnimatedImageOrCursorAt(AsImageRefP(unsafe.Pointer(imageRef)), image.Point{X: screenX, Y: screenY})
}

//export sub_484C60
func sub_484C60(lightIntensity C.float) int32 {
	return int32(client.LightRadius(float32(lightIntensity)))
}

//export sub_469920
func sub_469920(worldPosition *C.nox_point) *C.char {
	sampledLight := GetClient().SampleWorldLight_469920(AsPoint(unsafe.Pointer(worldPosition)))
	return (*C.char)(unsafe.Pointer(&sampledLight[0]))
}

//export nox_video_drawCircleColored_4C3270
func nox_video_drawCircleColored_4C3270(centerX32, centerY32, radius32, packedColor32 int32) {
	centerX := int(centerX32)
	centerY := int(centerY32)
	radius := int(radius32)
	packedColor := int(packedColor32)
	GetClient().R2().DrawCircle(centerX, centerY, radius, noxcolor.RGBA5551(packedColor))
}

//export nox_video_drawCircle_4B0B90
func nox_video_drawCircle_4B0B90(centerX32, centerY32, radius32 int32) {
	centerX := int(centerX32)
	centerY := int(centerY32)
	radius := int(radius32)
	GetClient().R2().DrawCircle(centerX, centerY, radius, GetClient().R2().Data().Color2())
}

//export nox_client_drawImageAt_47D2C0
func nox_client_drawImageAt_47D2C0(img *nox_video_bag_image_t, screenX32, screenY32 int32) {
	screenX := int(screenX32)
	screenY := int(screenY32)
	GetClient().R2().DrawImageAt(asImage(img), image.Point{X: screenX, Y: screenY})
}

// GAME.EXE 0047D5C0 adds the signed sprite offsets to the caller's X and Y.
//
//export nox_draw_imageMeta_47D5C0
func nox_draw_imageMeta_47D5C0(img *nox_video_bag_image_t, xInOut, yInOut, widthOut, heightOut *C.uint) int32 {
	if img == nil {
		return int32(0)
	}
	if widthOut != nil {
		*widthOut = 0
	}
	if heightOut != nil {
		*heightOut = 0
	}
	offset, size, ok := asImage(img).Meta()
	if !ok {
		return int32(0)
	}
	if xInOut != nil {
		*xInOut += C.uint(offset.X)
	}
	if yInOut != nil {
		*yInOut += C.uint(offset.Y)
	}
	if widthOut != nil {
		*widthOut = C.uint(size.X)
	}
	if heightOut != nil {
		*heightOut = C.uint(size.Y)
	}
	return int32(1)
}

//export nox_video_getImagePixdata_42FB30
func nox_video_getImagePixdata_42FB30(img *nox_video_bag_image_t) unsafe.Pointer {
	data := asImage(img).Pixdata()
	if len(data) == 0 {
		return nil
	}
	return unsafe.Pointer(&data[0])
}

//export sub_4AE6F0
func sub_4AE6F0(centerX32, centerY32, radius32, angle32, packedColor32 int32) {
	centerX := int(centerX32)
	centerY := int(centerY32)
	radius := int(radius32)
	angle := int(angle32)
	packedColor := int(packedColor32)
	GetClient().R2().DrawCircleSegment(centerX, centerY, radius, angle, noxcolor.RGBA5551(packedColor))
}

// GAME.EXE 00473970 adds the viewport offset at 006E0080 and 006E0084.
//
//export sub_473970
func sub_473970(screenPoint, worldOut *C.int2) {
	worldPoint := ViewportScreenToWorld_473970(image.Pt(int(screenPoint.field_0), int(screenPoint.field_4)))
	worldOut.field_0 = C.int(worldPoint.X)
	worldOut.field_4 = C.int(worldPoint.Y)
}

//export nox_client_isConnected_43C700
func nox_client_isConnected_43C700() int32 {
	return int32(bool2int(Nox_client_isConnected()))
}

//export nox_video_stopAllFades_44E040
func nox_video_stopAllFades_44E040() {
	GetClient().Nox_video_stopAllFades44E040()
}

//export nox_video_inFadeTransition_44E0D0
func nox_video_inFadeTransition_44E0D0() int32 {
	return int32(Nox_video_inFadeTransition_44E0D0())
}

//export nox_video_fadeInScreen_44DAB0
func nox_video_fadeInScreen_44DAB0(durationFrames, menuLayer C.int, completionCallback unsafe.Pointer) {
	GetClient().R2().FadeInScreen(int(durationFrames), menuLayer != 0, func() {
		ccall.CallVoidVoid(completionCallback)
	})
}

//export nox_video_fadeOutScreen_44DB30
func nox_video_fadeOutScreen_44DB30(durationFrames, menuLayer C.int, completionCallback unsafe.Pointer) {
	GetClient().R2().FadeOutScreen(int(durationFrames), menuLayer != 0, func() {
		ccall.CallVoidVoid(completionCallback)
	})
}

//export sub_4B6720
func sub_4B6720(screenPoint *C.int2, packedColor, radius C.int, brightnessStep C.char) {
	GetClient().R2().DrawGlow_4B6720(AsPoint(unsafe.Pointer(screenPoint)), noxcolor.RGBA5551(packedColor), int(radius), int(brightnessStep))
}

func toRect(nativeRect *C.nox_rect) image.Rectangle {
	return image.Rect(int(nativeRect.min_x), int(nativeRect.min_y), int(nativeRect.max_x), int(nativeRect.max_y))
}

func setRect(nativeRect *C.nox_rect, bounds image.Rectangle) {
	nativeRect.min_x = C.intptr_t(bounds.Min.X)
	nativeRect.min_y = C.intptr_t(bounds.Min.Y)
	nativeRect.max_x = C.intptr_t(bounds.Max.X)
	nativeRect.max_y = C.intptr_t(bounds.Max.Y)
}

func Get_nullsub_8() unsafe.Pointer {
	return C.nullsub_8
}
