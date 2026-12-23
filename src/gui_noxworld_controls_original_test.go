package opennox

import (
	"encoding/json"
	"image"
	"os"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
)

func TestNoxWorldGameListControlsMatchOriginal437F09(t *testing.T) {
	var fixture struct {
		GameExeSHA256         string
		ControlIDs, OwnerIDs  [3]uint
		ThumbSize             [2]int
		ThumbPosition         [2]int
		ThumbImagePoint       [2]int
		InitialThumbBoundsEnd [2]int
	}
	raw, err := os.ReadFile("testdata/nox_world_controls_original_437f09.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original {
		t.Fatal("missing original Nox World control setup")
	}
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	master := g.NewWindowRaw(root, gui.StatusEnabled, 220, 53, 413, 400, nil)
	master.SetID(10037)
	st := &noxWorldNativeState{root: root, list: master}
	st.slider = gui.NewSliderRaw(g, master, gui.StatusEnabled, 396, 40, 16, 323,
		&gui.WindowData{Style: gui.StyleVertSlider, Window: root}, &gui.SliderData{Max: 350})
	st.up = g.NewWindowRaw(master, gui.StatusEnabled, 393, 0, 20, 25, nil)
	st.down = g.NewWindowRaw(master, gui.StatusEnabled, 393, 375, 20, 25, nil)
	controls := [3]*gui.Window{st.slider, st.up, st.down}
	for i, control := range controls {
		control.SetID(fixture.ControlIDs[i])
	}
	st.bindGameListControls_437F09()
	for i, control := range controls {
		if owner := control.DrawData().Window.ID(); owner != fixture.OwnerIDs[i] {
			t.Errorf("control %d owner is window %d, want %d", control.ID(), owner, fixture.OwnerIDs[i])
		}
	}
	thumb := st.slider.LastChild()
	for _, field := range []struct {
		name string
		got  image.Point
		want [2]int
	}{
		{"size", thumb.Size(), fixture.ThumbSize},
		{"position", thumb.Offs(), fixture.ThumbPosition},
		{"image point", thumb.DrawData().ImagePoint(), fixture.ThumbImagePoint},
		{"initial bounds end", thumb.End(), fixture.InitialThumbBoundsEnd},
	} {
		if want := image.Pt(field.want[0], field.want[1]); field.got != want {
			t.Errorf("thumb %s is %v, want %v", field.name, field.got, want)
		}
	}
}
