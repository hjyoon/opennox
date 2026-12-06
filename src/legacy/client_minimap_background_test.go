package legacy

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/noxrender"
)

type minimapBackgroundTestClient struct {
	Client
	view   noxrender.Viewport
	render *minimapBackgroundTestRender
}

func (c *minimapBackgroundTestClient) Viewport() *noxrender.Viewport { return &c.view }
func (c *minimapBackgroundTestClient) R2() Render2                   { return c.render }

type minimapBackgroundFill struct {
	rect  image.Rectangle
	alpha bool
}

type minimapBackgroundTestRender struct {
	Render2
	data  *noxrender.RenderData
	fills []minimapBackgroundFill
}

func (r *minimapBackgroundTestRender) Data() *noxrender.RenderData { return r.data }
func (*minimapBackgroundTestRender) AddPoint(image.Point)          {}
func (*minimapBackgroundTestRender) DrawLineFromPoints(color.Color, ...image.Point) bool {
	return true
}
func (r *minimapBackgroundTestRender) DrawRectFilledOpaque(x, y, width, height int, _ color.Color) {
	rect := image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x+width, y+height)}
	r.fills = append(r.fills, minimapBackgroundFill{rect: rect})
}
func (r *minimapBackgroundTestRender) DrawRectFilledAlpha(x, y, width, height int) {
	rect := image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x+width, y+height)}
	r.fills = append(r.fills, minimapBackgroundFill{rect: rect, alpha: true})
}

func TestMinimapBackgroundTracksTheLeftViewportEdge(t *testing.T) {
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	data.SetRenderBounds(image.Rect(0, 0, 640, 480))
	render := &minimapBackgroundTestRender{data: data}
	front := &minimapBackgroundTestClient{render: render}
	oldClient, oldRenderData := GetClient, currentRenderData_973FA8
	oldWidth, oldHeight := clientDisplayStorageNative.width, clientDisplayStorageNative.height
	t.Cleanup(func() {
		GetClient, currentRenderData_973FA8 = oldClient, oldRenderData
		clientDisplayStorageNative.width, clientDisplayStorageNative.height = oldWidth, oldHeight
	})
	GetClient = func() Client { return front }
	SetCurrentRenderData_973FA8(data)
	clientDisplayStorageNative.width, clientDisplayStorageNative.height = 640, 480

	whole := image.Rect(0, 187, 106, 293)
	for _, tc := range []struct {
		name string
		left int
		want []minimapBackgroundFill
	}{
		{"left of screen", -8, []minimapBackgroundFill{{rect: whole, alpha: true}}},
		{"flush with screen", 0, []minimapBackgroundFill{{rect: whole, alpha: true}}},
		{"partial left margin", 23, []minimapBackgroundFill{
			{rect: image.Rect(0, 187, 23, 293)},
			{rect: image.Rect(23, 187, 106, 293), alpha: true},
		}},
		{"full left margin", 181, []minimapBackgroundFill{{rect: whole}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			front.view.Screen.Min.X = tc.left
			render.fills = render.fills[:0]
			drawClientMinimapBackground_472644(187, 106)
			if !slices.Equal(render.fills, tc.want) {
				t.Fatalf("background fills = %+v, want %+v", render.fills, tc.want)
			}
			if data.ImageClipBounds() != whole {
				t.Fatalf("minimap image clip = %v, want %v", data.ImageClipBounds(), whole)
			}
		})
	}
}

func TestMinimapDotSizeUsesSignedZoom(t *testing.T) {
	oldZoom := readMinimapZoom_472530()
	t.Cleanup(func() { SetMinimapZoom(uint32(oldZoom)) })
	for _, tc := range []struct{ zoom, size int32 }{
		{-5, 4}, {0, 4}, {1200, 4}, {1201, 3}, {1749, 3}, {1750, 2},
	} {
		SetMinimapZoom(uint32(tc.zoom))
		if got := minimapDotSize(); got != tc.size {
			t.Errorf("zoom %d: dot size = %d, want %d", tc.zoom, got, tc.size)
		}
	}
}
