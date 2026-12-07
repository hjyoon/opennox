package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"golang.org/x/image/font"
)

type nativeTextRenderer interface {
	GetFonts() *noxrender.RenderFonts
	Data() *noxrender.RenderData
	GetStringSizeWrapped(font.Face, string, int) image.Point
	GetStringSizeWrappedStyle(font.Face, string, int) image.Point
	DrawString(font.Face, string, image.Point) int
	DrawStringHL(font.Face, string, image.Point) int
	DrawStringStyle(font.Face, string, image.Point) int
	DrawStringWrapped(font.Face, string, image.Rectangle) int
	DrawStringWrappedHL(font.Face, string, image.Rectangle) int
	DrawStringWrappedStyle(font.Face, string, image.Rectangle) int
}

type utf16TextRenderer interface {
	GetStringSizeWrappedUTF16(font.Face, []uint16, int, noxrender.TextStyle) image.Point
	DrawStringUTF16(font.Face, []uint16, image.Point, noxrender.TextStyle) int
	DrawStringWrappedUTF16(font.Face, []uint16, image.Rectangle, noxrender.TextStyle) int
}

func wrappedTextRect(left, top, width, height int32) image.Rectangle {
	pos := image.Pt(int(left), int(top))
	return image.Rectangle{Min: pos, Max: pos.Add(image.Pt(int(width), int(height)))}
}

func nativeTextFont(render nativeTextRenderer, face font.Face) font.Face {
	if face != nil {
		return face
	}
	return render.GetFonts().DefaultFont()
}

// measureWrappedTextNative_43F840 preserves the native null-buffer test and status.
// GAME.EXE PE32 file offsets 0x03F840 and 0x03FA80.
func measureWrappedTextNative_43F840(render nativeTextRenderer, face font.Face, text *uint16, width int, style noxrender.TextStyle) (image.Point, int32) {
	if text == nil {
		return image.Point{}, 0
	}
	face = nativeTextFont(render, face)
	if face == nil {
		return image.Point{}, 0
	}
	return measureWrappedUTF16_43F840(render, face, alloc.String16Units(text), width, style), 1
}

func measureWrappedUTF16_43F840(render nativeTextRenderer, face font.Face, units []uint16, width int, style noxrender.TextStyle) image.Point {
	if wide, ok := render.(utf16TextRenderer); ok {
		return wide.GetStringSizeWrappedUTF16(face, units, width, style)
	}
	label := alloc.GoString16S(units)
	if style == noxrender.TextBold {
		return render.GetStringSizeWrappedStyle(face, label, width)
	}
	return render.GetStringSizeWrapped(face, label, width)
}

// drawStringNative_43F6E0 returns the native pen position or the missing-font result.
// GAME.EXE PE32 file offsets 0x03F6E0, 0x03F730 and 0x03F7B0.
func drawStringNative_43F6E0(render nativeTextRenderer, face font.Face, text *uint16, pos image.Point, style noxrender.TextStyle) int32 {
	if !render.Data().ShouldDrawText() {
		return int32(pos.X)
	}
	face = nativeTextFont(render, face)
	if face == nil {
		return 0
	}
	if wide, ok := render.(utf16TextRenderer); ok {
		return int32(wide.DrawStringUTF16(face, alloc.String16Units(text), pos, style))
	}
	label := alloc.GoString16(text)
	switch style {
	case noxrender.TextHighlight:
		return int32(render.DrawStringHL(face, label, pos))
	case noxrender.TextBold:
		return int32(render.DrawStringStyle(face, label, pos))
	default:
		return int32(render.DrawString(face, label, pos))
	}
}

// drawWrappedTextNative_43FAF0 reports the legacy draw status.
// GAME.EXE PE32 file offsets 0x03FAF0, 0x03FD00 and 0x03FD80.
func drawWrappedTextNative_43FAF0(render nativeTextRenderer, face font.Face, text *uint16, rect image.Rectangle, style noxrender.TextStyle) int32 {
	if !render.Data().ShouldDrawText() {
		return int32(rect.Min.X)
	}
	if text == nil {
		return 0
	}
	face = nativeTextFont(render, face)
	if face == nil {
		return 0
	}
	if wide, ok := render.(utf16TextRenderer); ok {
		wide.DrawStringWrappedUTF16(face, alloc.String16Units(text), rect, style)
		return 1
	}
	label := alloc.GoString16(text)
	switch style {
	case noxrender.TextHighlight:
		render.DrawStringWrappedHL(face, label, rect)
	case noxrender.TextBold:
		render.DrawStringWrappedStyle(face, label, rect)
	default:
		render.DrawStringWrapped(face, label, rect)
	}
	return 1
}
