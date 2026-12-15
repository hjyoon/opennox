package legacy

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type quickbarArrowTestClient struct {
	Client
	render Render2
}

func (client quickbarArrowTestClient) R2() Render2 { return client.render }

type quickbarArrowTestRenderer struct {
	Render2
	bag   noxrender.RenderSprites
	draws int
}

func (render *quickbarArrowTestRenderer) GetBag() *noxrender.RenderSprites { return &render.bag }
func (render *quickbarArrowTestRenderer) DrawImageAt(_ *noxrender.Image, _ image.Point) {
	render.draws++
}

func TestQuickbarArrowDraw45F6F0UsesSignedTargetAndWindowData(t *testing.T) {
	highlight := quickbarArrowHighlight_6D49F8()
	oldHighlight, oldClient := *highlight, GetClient
	oldLeft, oldBook := quickbarControlStorage.left, quickbarControlStorage.bookButton
	t.Cleanup(func() {
		*highlight, GetClient = oldHighlight, oldClient
		quickbarControlStorage.left, quickbarControlStorage.bookButton = oldLeft, oldBook
	})

	panel, arrow := new(gui.Window), new(gui.Window)
	quickbarControlStorage.left, quickbarControlStorage.bookButton = panel, nil
	icon := noxrender.ImageHandle(unsafe.Pointer(new(byte)))
	panel.DrawData().HlImageHnd = icon
	render := new(quickbarArrowTestRenderer)
	GetClient = func() Client { return quickbarArrowTestClient{render: render} }
	borrowed := gui.WindowData{HlImageHnd: icon}

	target := int32(-1)
	arrow.SetUserDataWord(uint32(target))
	*highlight = quickbarArrowHighlight{remainingDraws: 2, controlID: target}
	drawQuickbarArrow_45F6F0(arrow, &borrowed)
	if highlight.remainingDraws != 1 || panel.DrawData().BgImageHnd != nil {
		t.Fatal("the first draw expired the highlight early")
	}
	drawQuickbarArrow_45F6F0(arrow, &borrowed)
	if highlight.remainingDraws != 0 || panel.DrawData().BgImageHnd != icon {
		t.Fatal("the matching signed target did not restore the left panel on the second draw")
	}
	if render.draws != 0 {
		t.Fatal("the arrow used an image from the borrowed draw data")
	}
}

func TestQuickbarDropBounds45E212IncludeEdges(t *testing.T) {
	bounds := quickbarDropBounds_5A7A18()
	oldBounds := *bounds
	t.Cleanup(func() { *bounds = oldBounds })
	updateQuickbarDropBounds_45E212(-3, 406, 480)
	if got := *bounds; got != [4]int32{-3, 389, 317, 480} {
		t.Fatalf("drop bounds = %v", got)
	}
	if !g2qPointRect(-3, 389) || !g2qPointRect(317, 480) || g2qPointRect(-4, 389) || g2qPointRect(317, 481) {
		t.Fatal("quickbar drop bounds did not use inclusive signed edges")
	}
}
