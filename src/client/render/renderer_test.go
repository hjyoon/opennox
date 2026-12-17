package render

import (
	"image"
	"testing"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/seat/headless"
)

type windowedTestSeat struct {
	*headless.Seat
	resizable bool
}

func (s *windowedTestSeat) SetWindowResizable(v bool) {
	s.resizable = v
}

func TestScheduledPresentationWaitsAfterPreparingTheCanvas(t *testing.T) {
	sc := headless.New(image.Pt(8, 8))
	defer sc.Close()
	r, err := New(sc)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	img := noximage.NewImage16(image.Rect(0, 0, 8, 8))
	img.Pix[0] = 0x1234
	calls := 0
	var timing PresentationTiming
	if !r.TryCopyBufferScheduled(img, &timing, func() {
		calls++
		prepared, _ := sc.Snapshot()
		if prepared == nil || prepared.Pix[0] != img.Pix[0] {
			t.Error("the frame was not ready before the presentation wait")
		}
		if sc.PresentCount() != 0 || r.Ticks() != 0 {
			t.Error("the frame was already presented before the wait")
		}
	}) {
		t.Fatal("the renderer refused the scheduled frame")
	}
	if calls != 1 || sc.PresentCount() != 1 || r.Ticks() != 1 || timing.Finished.IsZero() {
		t.Fatal("the renderer did not submit the prepared frame exactly once")
	}
}

func TestWindowedSizeFollowsGameTransitions(t *testing.T) {
	menu, game, display := image.Pt(640, 480), image.Pt(1024, 768), image.Pt(1920, 1080)
	for _, fullscreen := range []int{-1, -2, 1, 2} {
		sc := &windowedTestSeat{Seat: headless.New(menu), resizable: true}
		r, err := New(sc)
		if err != nil {
			t.Fatal(err)
		}
		check := func(want image.Point, resizable bool) {
			t.Helper()
			if sc.ScreenSize() != want || sc.resizable != resizable {
				t.Fatalf("mode %d: size = %v and resizable = %t, want %v and %t", r.WindowMode(), sc.ScreenSize(), sc.resizable, want, resizable)
			}
		}

		r.SetWindowedSize(image.Point{}, true)
		check(menu, true)
		r.RestoreInitialWindowMode(fullscreen)
		r.RestoreInitialWindowMode(0)
		if r.WindowMode() != fullscreen || !r.IsFullScreen() {
			t.Fatalf("legacy window mode %d was not retained", fullscreen)
		}
		sc.ResizeScreen(display)
		r.SetWindowedSize(game, true)
		check(display, true)
		r.ToggleWindowMode()
		check(game, true)

		// The configured canvas size stays the target even after the
		// window manager has resized the window since it was applied.
		manual := image.Pt(900, 700)
		sc.ResizeScreen(manual)
		r.SetWindowMode(0)
		check(manual, true)
		r.SetWindowMode(fullscreen)
		sc.ResizeScreen(display)
		r.SetWindowMode(0)
		check(game, true)

		r.SetWindowedSize(image.Point{}, true)
		check(game, true)
		sc.ResizeScreen(manual)
		r.SetWindowMode(fullscreen)
		sc.ResizeScreen(display)
		// Model the seat restoring its previous size during the windowed transition.
		sc.ResizeScreen(manual)
		r.SetWindowMode(0)
		check(manual, true)
		r.Close()
		_ = sc.Close()
	}
}

func TestResizePreservesCanvasAspectRatio(t *testing.T) {
	sc := headless.New(image.Pt(640, 480))
	r, err := New(sc)
	if err != nil {
		t.Fatal(err)
	}
	img := noximage.NewImage16(image.Rect(0, 0, 640, 480))
	img.Pix[0] = 0x1234
	r.CopyBuffer(img)
	var gotView image.Rectangle
	r.OnViewResize(func(view image.Rectangle) { gotView = view })
	sc.ResizeScreen(image.Pt(1920, 1080))
	got, view := sc.Snapshot()
	// A 1440-pixel canvas has 240 pixels of padding on each side.
	want := image.Rect(240, 0, 1680, 1080)
	if view != want || gotView != want {
		t.Fatalf("resized viewport = %v, callback = %v; want %v", view, gotView, want)
	}
	if got.Rect != img.Rect || got.Pix[0] != 0x1234 {
		t.Fatal("resize changed the uploaded frame")
	}
}

func TestResizeBeforeFirstFrameUsesSurfaceAspectRatio(t *testing.T) {
	sc := headless.New(image.Pt(640, 480))
	_, err := New(sc)
	if err != nil {
		t.Fatal(err)
	}
	sc.ResizeScreen(image.Pt(1920, 1080))
	_, view := sc.Snapshot()
	if want := image.Rect(240, 0, 1680, 1080); view != want {
		t.Fatalf("initial resized viewport = %v, want %v", view, want)
	}
}

func TestViewportBinary32RoundingAcrossOrientations(t *testing.T) {
	for _, test := range []struct {
		name    string
		canvas  image.Point
		screen  image.Point
		rotate  bool
		stretch bool
		want    image.Rectangle
	}{
		{"landscape", image.Pt(640, 480), image.Pt(1920, 1080), false, false, image.Rect(240, 0, 1680, 1080)},
		{"portrait", image.Pt(640, 480), image.Pt(1080, 1920), false, false, image.Rect(0, 555, 1080, 1365)},
		{"rotated portrait", image.Pt(640, 480), image.Pt(1080, 1920), true, false, image.Rect(0, 240, 1080, 1680)},
		{"portrait canvas", image.Pt(480, 640), image.Pt(1920, 1080), false, false, image.Rect(555, 0, 1365, 1080)},
		{"odd screen", image.Pt(3, 2), image.Pt(17, 10), false, false, image.Rect(1, 0, 16, 10)},
		{"stretched", image.Pt(640, 480), image.Pt(1920, 1080), false, true, image.Rect(0, 0, 1920, 1080)},
	} {
		t.Run(test.name, func(t *testing.T) {
			sc := headless.New(test.canvas)
			r, err := New(sc)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			r.rotate = test.rotate
			r.SetStretched(test.stretch)
			sc.ResizeScreen(test.screen)
			_, view := sc.Snapshot()
			if view != test.want {
				t.Fatalf("viewport=%v, want %v", view, test.want)
			}
		})
	}
}
