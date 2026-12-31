package legacy

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestSpellFlashWriteAndReset460EB0(t *testing.T) {
	// Include one guard byte on each side of the 140 writable entries.
	data := memmap.Slice(0x5D4594, spellFlashCounterOffset_6D495C-1)[:142]
	previous := [142]byte(data)
	t.Cleanup(func() { copy(data, previous[:]) })
	var want [142]byte
	for i := range data {
		data[i], want[i] = 0xcc, 0xcc
	}
	for id := int32(-1); id <= 140; id++ {
		setClientSpellFlash_460EB0(id, byte(id+7))
		if id >= 0 && id < 140 {
			want[id+1] = byte(id + 7)
		}
		if [142]byte(data) != want {
			t.Fatalf("unexpected spell flash write for index %d", id)
		}
	}
	ResetSpellFlashCounters_45DB90()
	clear(want[1:138])
	if [142]byte(data) != want {
		t.Fatalf("reset must clear exactly 137 entries, tail = % x", data[136:])
	}
}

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

func TestQuickbarMissingWindows45F630(t *testing.T) {
	previous := quickbarControlStorage.right
	t.Cleanup(func() { quickbarControlStorage.right = previous })
	quickbarControlStorage.right = nil
	if got := handleQuickbarArrow_45F630(nil, 5); got != 0 {
		t.Fatalf("missing arrow handled input with result %d", got)
	}
	if got := drawQuickbarArrow_45F6F0(nil, nil); got != 0 {
		t.Fatalf("missing arrow draw returned %d", got)
	}
	if got := advanceTrapQuickbarSlide_460000(nil, nil); got != 0 {
		t.Fatalf("missing trap window slide returned %d", got)
	}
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

func TestQuickbarSwap45F390ReadsSecondWordAfterDestinationSpell(t *testing.T) {
	oldMain, oldWindows, oldHooks := mainQuickbarData_5A7968(), quickbarWindowStorage[0], game2QuickbarTestHooks
	var main [64]uint32
	base, button := unsafe.Pointer(&main[0]), new(gui.Window)
	worldOwnerStorage.quickbarData_5A7968 = base
	quickbarWindowStorage[0] = quickbarWindowSet{data: base, buttons: [5]*gui.Window{button}}
	t.Cleanup(func() {
		worldOwnerStorage.quickbarData_5A7968 = oldMain
		quickbarWindowStorage[0], game2QuickbarTestHooks = oldWindows, oldHooks
	})
	var tooltips []uint32
	game2QuickbarTestHooks = &game2QuickbarHooks{Tooltip: func(owner unsafe.Pointer, spell uint32) {
		if owner != button.C() {
			t.Fatalf("tooltip owner = %p, want %p", owner, button)
		}
		tooltips = append(tooltips, spell)
	}}
	words := [3]uint32{0x27, 0xAA223344, 0xBB556677}
	swapQuickbarSlotsAcrossRows_45F390(unsafe.Pointer(&words[0]), unsafe.Pointer(&words[1]), 0, 0)
	if want := [3]uint32{0xAA223344, 0xBB556677, 0x27}; words != want {
		t.Fatalf("overlapping slot words = %#x, want %#x", words, want)
	}
	if len(tooltips) != 1 || tooltips[0] != words[1] {
		t.Fatalf("tooltip calls = %#x, want [%#x]", tooltips, words[1])
	}
}

func TestSpellbook45CFC0UsesHiddenBitOfDestroyedWindow(t *testing.T) {
	oldList := bookWindowStorage.list
	t.Cleanup(func() { bookWindowStorage.list = oldList })
	bookWindowStorage.list = nil
	if spellbookVisible_45CFC0() {
		t.Fatal("the nil list appeared visible")
	}
	list := &gui.Window{Flags: gui.StatusHidden | gui.StatusDestroyed}
	bookWindowStorage.list = list
	if spellbookVisible_45CFC0() {
		t.Fatal("the destroyed list lost its hidden flag")
	}
	list.Flags &^= gui.StatusHidden
	if !spellbookVisible_45CFC0() {
		t.Fatal("the destroyed flag was treated as the hidden flag")
	}
}
