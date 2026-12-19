package legacy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"os"
	"runtime"
	"slices"
	"testing"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	rankMarkerInitialColor = 0x77651234
	rankMarkerChangedColor = 0x24567c1f
)

type rankMarkerTraceRenderer struct {
	Render2
	render        *noxrender.NoxRender
	events        [][6]int64
	points        []image.Point
	traceOnly     bool
	changeInk     bool
	circleInkDiff bool
	afterFirstKey func()
}

func (r *rankMarkerTraceRenderer) Data() *noxrender.RenderData { return r.render.Data() }

func (r *rankMarkerTraceRenderer) DrawPoint(pos image.Point, radius int, ink color.Color) {
	r.DrawPointPacked(pos, radius, noxcolor.ToRGBA5551Color(ink).Color32())
}

func (r *rankMarkerTraceRenderer) DrawPointPacked(pos image.Point, radius int, ink uint32) {
	r.events = append(r.events, [6]int64{1, int64(pos.X), int64(pos.Y), int64(radius), 0, int64(ink)})
	if !r.traceOnly {
		r.render.DrawPointPacked(pos, radius, ink)
	}
}

func (r *rankMarkerTraceRenderer) DrawCircle(x, y, radius int, ink color.Color) {
	packed := r.Data().Color2Packed()
	if uint16(packed) != uint16(noxcolor.ToRGBA5551Color(ink)) {
		r.circleInkDiff = true
	}
	r.events = append(r.events, [6]int64{2, int64(x), int64(y), int64(radius), 0, int64(packed)})
	if !r.traceOnly {
		r.render.DrawCircle(x, y, radius, ink)
	}
	if r.changeInk && len(r.events) == 1 {
		r.Data().SetColor2Packed(rankMarkerChangedColor)
	}
}

func (r *rankMarkerTraceRenderer) AddPoint(pos image.Point) {
	r.points = append(r.points, pos)
}

func (r *rankMarkerTraceRenderer) DrawLineFromPoints(ink color.Color, extra ...image.Point) bool {
	return r.DrawLineFromPointsPacked(noxcolor.ToRGBA5551Color(ink).Color32(), extra...)
}

func (r *rankMarkerTraceRenderer) DrawLineFromPointsPacked(ink uint32, extra ...image.Point) bool {
	r.points = append(r.points, extra...)
	from, to := r.points[0], r.points[1]
	r.points = r.points[:0]
	r.events = append(r.events, [6]int64{3, int64(from.X), int64(from.Y), int64(to.X), int64(to.Y), int64(ink)})
	if r.afterFirstKey != nil && len(r.events) == 4 {
		r.afterFirstKey()
	}
	if r.traceOnly {
		return true
	}
	return r.render.DrawLineFromPointsPacked(ink, from, to)
}

// The PE32 trace executes the original window, marker, outline, and line
// functions. Trace-only inputs exercise signed overflow outside the surface.
func TestOriginalRankMarkers(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_RANK_MARKERS")
	if path == "" {
		path = "testdata/rank_markers_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kind      string
		Page, Row int32
		Windows   [2][3]int
		Parent    [2]int
		Palette   [2]uint32
		Keys      [2]byte
		Alpha     bool
		Stride    int
		Clip      [4]int
		Change    int
		TraceOnly bool
		Events    [][6]int64
		LastColor uint32
		SHA       string
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 12 {
		t.Fatalf("invalid original rank marker trace %s: %v", path, err)
	}

	render := noxrender.NewRender(nil, nil)
	t.Cleanup(render.Part.Free)
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	render.SetData(data)
	trace := &rankMarkerTraceRenderer{render: render}
	ui := gui.New(nil)
	t.Cleanup(ui.DestroyAll)
	parent := ui.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 200, 120, nil)
	var widgets [2]gui.ScrollListBoxData
	var windows [2]*gui.Window
	for i := range windows {
		windows[i] = ui.NewWindowRaw(parent, gui.StatusEnabled, 0, 0, 160, 64, nil)
		windows[i].WidgetData = unsafe.Pointer(&widgets[i])
	}

	page := memmap.PtrUint32(rankStateBase, rankHighlightPageOffset_6DE378)
	oldPage, oldRow := *page, rankHighlightLine_5AA908
	oldColors, oldWindows, oldClient := clientRenderColors, clientRankWindows, GetClient
	GetClient = func() Client { return lightningSegmentTestClient{render: trace} }
	t.Cleanup(func() {
		*page, rankHighlightLine_5AA908 = oldPage, oldRow
		clientRenderColors, clientRankWindows, GetClient = oldColors, oldWindows, oldClient
	})

	var calls, pixelWords, differences, pixelDifferences int
	for i, tc := range cases {
		*page, rankHighlightLine_5AA908 = uint32(tc.Page), uint32(tc.Row)
		clientRenderColors.white, clientRenderColors.yellow = tc.Palette[0], tc.Palette[1]
		parent.SetOffs(image.Pt(tc.Parent[0], tc.Parent[1]))
		for j, win := range windows {
			geo := tc.Windows[j]
			win.SetOffs(image.Pt(geo[0], geo[1]))
			widgets[j].LineHeight = uint16(geo[2])
			clientRankStoreWindow(rankColumnWindowOffset(j, 0), win)
		}
		clientRankStoreWindow(rankMarkerColumnWindowOffset_6DE7A8, windows[0])
		player := server.Player{QuestClientKeys: 0xbaba0000 | uint32(tc.Keys[0]) | uint32(tc.Keys[1])<<8}

		frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*80), Stride: tc.Stride, Rect: image.Rect(0, 0, 96, 80)}
		for j := range frame.Pix {
			frame.Pix[j] = 0x1400 | uint16((j/tc.Stride*3+j%tc.Stride*5)&255)
		}
		render.SetPixBuffer(frame)
		data.SetClip(true)
		data.SetImageClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2], tc.Clip[3]))
		data.SetPrimitiveClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2]-1, tc.Clip[3]-1))
		data.SetColor2Packed(rankMarkerInitialColor)
		data.SetAlpha(96)
		data.SetAlphaEnabled(tc.Alpha)
		trace.events, trace.points = trace.events[:0], trace.points[:0]
		trace.traceOnly, trace.changeInk, trace.circleInkDiff = tc.TraceOnly, tc.Change == 3, false
		trace.afterFirstKey = func() {
			switch tc.Change {
			case 1:
				player.QuestClientKeys = 0xdddd0101
			case 2:
				player.QuestClientKeys = 0xaaaa0002
			default:
				return
			}
			clientRankStoreWindow(rankMarkerColumnWindowOffset_6DE7A8, windows[1])
			clientRenderColors.yellow = 0x005503e0
		}

		switch tc.Kind {
		case "highlight":
			drawLocalPlayerRankMarker_46FAE0()
		case "quest":
			clientRankDrawQuestKeys_47016E(tc.Row, &player)
		default:
			t.Fatalf("unknown original marker kind %q", tc.Kind)
		}
		pixels := make([]byte, 0, len(frame.Pix)*2)
		for _, value := range frame.Pix {
			pixels = binary.LittleEndian.AppendUint16(pixels, value)
		}
		hash := sha256.Sum256(pixels)
		rasterMatch := hex.EncodeToString(hash[:]) == tc.SHA
		if !rasterMatch {
			pixelDifferences++
		}
		if !rasterMatch || !slices.Equal(trace.events, tc.Events) ||
			data.Color2Packed() != tc.LastColor || len(trace.points) != 0 || trace.circleInkDiff {
			differences++
			if differences <= 7 {
				t.Logf("case %d %s: raster matched=%t, events %v want %v, color %#x want %#x",
					i, tc.Kind, rasterMatch, trace.events, tc.Events, data.Color2Packed(), tc.LastColor)
			}
		}
		calls += len(trace.events)
		if !tc.TraceOnly {
			pixelWords += len(frame.Pix)
		}
	}
	runtime.KeepAlive(&widgets)
	t.Logf("original marker cases=%d, draw operations=%d, RGB555 words=%d, differences=%d (%d raster)",
		len(cases), calls, pixelWords, differences, pixelDifferences)
	if differences != 0 {
		t.Fail()
	}
}
