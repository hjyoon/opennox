package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"golang.org/x/image/font"
)

type wrappedTextRenderer interface {
	GetFonts() *noxrender.RenderFonts
	Data() *noxrender.RenderData
}

func wrappedTextRect(left, top, width, height int32) image.Rectangle {
	pos := image.Pt(int(left), int(top))
	return image.Rectangle{Min: pos, Max: pos.Add(image.Pt(int(width), int(height)))}
}

func wrappedTextFont(render wrappedTextRenderer, face font.Face) font.Face {
	if face != nil {
		return face
	}
	return render.GetFonts().DefaultFont()
}

// measureWrappedTextNative_43F840 preserves the native null-buffer test and status.
// GAME.EXE PE32 file offset 0x03F840.
func measureWrappedTextNative_43F840(render wrappedTextRenderer, face font.Face, text *uint16, width int, measure func(font.Face, string, int) image.Point) (image.Point, int32) {
	if text == nil {
		return image.Point{}, 0
	}
	face = wrappedTextFont(render, face)
	if face == nil {
		return image.Point{}, 0
	}
	return measure(face, alloc.GoString16(text), width), 1
}

// drawWrappedTextNative_43FAF0 reports the legacy draw status.
// GAME.EXE PE32 file offsets 0x03FAF0, 0x03FD00 and 0x03FD80.
func drawWrappedTextNative_43FAF0(render wrappedTextRenderer, face font.Face, text *uint16, rect image.Rectangle, draw func(font.Face, string, image.Rectangle) int) int32 {
	if !render.Data().ShouldDrawText() {
		return int32(rect.Min.X)
	}
	if text == nil {
		return 0
	}
	face = wrappedTextFont(render, face)
	if face == nil {
		return 0
	}
	draw(face, alloc.GoString16(text), rect)
	return 1
}
