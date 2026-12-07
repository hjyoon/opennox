package legacy

import (
	"image"
	"log/slog"
	"testing"

	"github.com/opennox/libs/noxfont"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"golang.org/x/image/font"
)

func TestNativeWrappedTextDistinguishesNullAndEmpty(t *testing.T) {
	render := noxrender.NewRender(slog.Default(), nil)
	face := &noxfont.Font{}
	empty := [1]uint16{}

	measureCalls := 0
	measure := func(gotFace font.Face, text string, width int) image.Point {
		measureCalls++
		if gotFace != face || text != "" || width != 80 {
			t.Fatalf("unexpected measurement arguments %T, %q, %d", gotFace, text, width)
		}
		return image.Pt(0, 7)
	}
	if got, status := measureWrappedTextNative_43F840(render, face, nil, 80, measure); got != (image.Point{}) || status != 0 {
		t.Fatalf("null text measured %v with status %d", got, status)
	}
	if got, status := measureWrappedTextNative_43F840(render, nil, &empty[0], 80, measure); got != (image.Point{}) || status != 0 {
		t.Fatalf("text without a font measured %v with status %d", got, status)
	}
	if got, status := measureWrappedTextNative_43F840(render, face, &empty[0], 80, measure); got != image.Pt(0, 7) || status != 1 || measureCalls != 1 {
		t.Fatalf("empty buffer measured %v with status %d after %d calls", got, status, measureCalls)
	}

	originalFlags := noxflags.GetEngine()
	noxflags.UnsetEngine(noxflags.EngineNoTextRendering)
	t.Cleanup(func() {
		noxflags.UnsetEngine(noxflags.EngineNoTextRendering)
		noxflags.SetEngine(originalFlags & noxflags.EngineNoTextRendering)
	})
	drawCalls := 0
	bounds := wrappedTextRect(-7, 10, 80, 30)
	draw := func(gotFace font.Face, text string, rect image.Rectangle) int {
		drawCalls++
		if gotFace != face || text != "" || rect != bounds {
			t.Fatalf("unexpected draw arguments %T, %q, %v", gotFace, text, rect)
		}
		return rect.Min.X
	}
	if got := drawWrappedTextNative_43FAF0(render, face, nil, bounds, draw); got != 0 {
		t.Fatalf("drawing a null buffer returned %d", got)
	}
	if got := drawWrappedTextNative_43FAF0(render, nil, &empty[0], bounds, draw); got != 0 {
		t.Fatalf("drawing without a font returned %d", got)
	}
	if got := drawWrappedTextNative_43FAF0(render, face, &empty[0], bounds, draw); got != 1 || drawCalls != 1 {
		t.Fatalf("drawing an empty buffer returned %d after %d draw calls", got, drawCalls)
	}
	noxflags.SetEngine(noxflags.EngineNoTextRendering)
	if got := drawWrappedTextNative_43FAF0(render, nil, nil, bounds, draw); got != -7 || drawCalls != 1 {
		t.Fatalf("disabled drawing returned %d after %d draw calls", got, drawCalls)
	}
}
