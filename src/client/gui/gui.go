package gui

import (
	"fmt"
	"image"
	"sync"
	"unsafe"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	emu     sync.RWMutex
	exts    = make(map[*Window]*windowExt)
	extData = make(map[*WindowData]*windowExt)

	// MainBg holds the shell background registered at GAME.EXE 00713838.
	MainBg *Window
)

// FocusMainBg implements the focus handoff at GAME.EXE 004A24F0.
func FocusMainBg() {
	MainBg.Focus()
}

func setExt(win *Window, ext *windowExt) {
	emu.Lock()
	if ext == nil {
		delete(exts, win)
		delete(extData, win.DrawData())
	} else {
		exts[win] = ext
		extData[win.DrawData()] = ext
	}
	emu.Unlock()
}

func (win *Window) ext() *windowExt {
	if win == nil {
		return nil
	}
	emu.RLock()
	ext := exts[win]
	emu.RUnlock()
	return ext
}

// OwnsWindow reports whether win is currently allocated by this GUI. It is
// safe to call with an untrusted legacy pointer because the lookup does not
// dereference win.
func (g *GUI) OwnsWindow(win *Window) bool {
	if g == nil || win == nil {
		return false
	}
	ext := win.ext()
	return ext != nil && ext.GUI == g
}

// ResolveLegacyWindow resolves a window pointer received through legacy C.
//
// Some remaining PE32 GUI code carries nox_window pointers through signed or
// unsigned 32-bit integer slots. On a 64-bit host those values reach Go with
// the upper half discarded. Only a zero- or sign-extended 32-bit value may be
// repaired, and only when its low dword uniquely identifies a live window
// owned by this GUI. The registry lookup never dereferences the supplied
// address, so stale, foreign, and otherwise malformed values are safe to
// reject.
func (g *GUI) ResolveLegacyWindow(addr uintptr) *Window {
	if g == nil || addr == 0 {
		return nil
	}

	alias, canRecover := legacyWindowAlias32(addr)
	var found *Window
	emu.RLock()
	defer emu.RUnlock()
	for win, ext := range exts {
		if ext == nil || ext.GUI != g {
			continue
		}
		cur := uintptr(unsafe.Pointer(win))
		if cur == addr {
			return win
		}
		if !canRecover || uint32(cur) != alias {
			continue
		}
		if found != nil && found != win {
			return nil
		}
		found = win
	}
	return found
}

func legacyWindowAlias32(addr uintptr) (uint32, bool) {
	if unsafe.Sizeof(addr) <= 4 {
		return 0, false
	}
	low := uint32(addr)
	if addr == uintptr(low) || uint64(addr) == uint64(int64(int32(low))) {
		return low, true
	}
	return 0, false
}

func (win *Window) isNilOrDead() bool {
	return win == nil ||
		uint32(win.id) == alloc.DeadWord ||
		uint32(win.Flags) == alloc.DeadWord ||
		win.Flags.Has(StatusDestroyed)
}

func (win *Window) GUI() *GUI {
	if win == nil {
		return nil
	}
	ext := win.ext()
	if ext == nil {
		if win.isNilOrDead() {
			panic(fmt.Errorf("no GUI for deallocated Window(%p), id: 0x%x, flags: 0x%x", win, win.id, uint32(win.Flags)))
		}
		panic(fmt.Errorf("no GUI associated with Window(%p), id: %d, flags: %v", win, win.id, win.Flags))
	}
	return ext.GUI
}

func (d *WindowData) gui() *GUI {
	if d == nil {
		return nil
	}
	if d.Window != nil {
		return d.Window.GUI()
	}
	emu.RLock()
	ext := extData[d]
	emu.RUnlock()
	if ext == nil {
		return nil
	}
	return ext.GUI
}

func New(r *noxrender.NoxRender) *GUI {
	return &GUI{r: r}
}

// NewHigh explicitly selects high foreign window addresses for native-pointer
// fixtures. New retains the ordinary product window allocator.
func NewHigh(r *noxrender.NoxRender) *GUI {
	return &GUI{r: r, highAddresses: true}
}

func newGUIData[T comparable](g *GUI, zero T) (*T, func()) {
	if g != nil && g.highAddresses {
		return alloc.NewHigh(zero)
	}
	return alloc.New(zero)
}

func makeGUIData[T comparable](g *GUI, src []T, count int) ([]T, func()) {
	if g != nil && g.highAddresses {
		return alloc.MakeHigh(src, count)
	}
	return alloc.Make(src, count)
}

type windowRef struct {
	Win  *Window
	Next *windowRef
}

type GUI struct {
	r                       *noxrender.NoxRender
	inp                     *input.Handler
	borders                 Borders
	alloc                   alloc.ClassT[Window]
	highAddresses           bool
	listBoxColor            func(int) (uint32, bool)
	spriteDrawer            func(*noxrender.Image, image.Point)
	beginRenderClipSnapshot func() func()

	captured *Window
	stack    *windowRef
	head     *Window
	last     *Window
	focused  *Window
	free     *Window

	HoveredWindow               *Window // PE32 0x6D8558. GAME.EXE 0046BD99 stores the last window entered.
	LeftButtonWindow            *Window // PE32 0x6D8568. GAME.EXE 0046BCB7 records the target for hold and release.
	ViewportInset_973F40        int     // Set when the world viewport has margins.
	ViewportMarginsDirty_973F78 int     // Clear the margins on the next world draw.
	entryCaretDrawCount_6F7B14  uint8   // GAME.EXE 004884B6 and 00488B10 advance the focused edit caret.
}

func (g *GUI) SetInput(inp *input.Handler) {
	if g != nil {
		g.inp = inp
	}
}

func (g *GUI) SetBorders(b Borders) {
	g.borders = b
}

func (g *GUI) SetListBoxColorLookup(lookup func(int) (uint32, bool)) {
	g.listBoxColor = lookup
}

// SetSpriteDrawer installs the client sprite entry point for GUI drawing.
func (g *GUI) SetSpriteDrawer(draw func(*noxrender.Image, image.Point)) {
	g.spriteDrawer = draw
}

func (g *GUI) drawSpriteAt(img *noxrender.Image, pos image.Point) {
	if g.spriteDrawer != nil {
		g.spriteDrawer(img, pos)
		return
	}
	g.r.DrawImage16(img, pos)
}

// SetRenderClipSnapshot shares the client's clip save slot with the widgets.
func (g *GUI) SetRenderClipSnapshot(save, restore func()) {
	g.beginRenderClipSnapshot = func() func() {
		save()
		return restore
	}
}

func (g *GUI) preserveRenderClip() func() {
	if g.beginRenderClipSnapshot != nil {
		return g.beginRenderClipSnapshot()
	}
	data := g.r.Data()
	flag, images, primitives := data.ClipFlag(), data.ImageClipBounds(), data.PrimitiveClipBounds()
	return func() {
		data.SetClipFlag(flag)
		data.SetImageClipBounds(images)
		data.SetPrimitiveClipBounds(primitives)
	}
}

func (g *GUI) Render() *noxrender.NoxRender {
	return g.r
}

func (g *GUI) NewWindowRaw(parent *Window, status StatusFlags, px, py, w, h int, messageProc WindowFunc) *Window {
	if g.alloc.Class == nil {
		if g.highAddresses {
			g.alloc = alloc.NewClassTHigh("Window", Window{}, 576)
		} else {
			g.alloc = alloc.NewClassT("Window", Window{}, 576)
		}
	}
	win := g.alloc.NewObject()
	setExt(win, &windowExt{GUI: g})
	if parent != nil {
		win.setParent(parent)
	} else {
		g.add(win)
	}
	win.SetID(0)
	win.Flags = status
	win.SizeVal = image.Pt(int(int32(w)), int(int32(h)))
	win.SetPos(image.Point{X: px, Y: py})
	win.drawData.tooltip[0] = 0
	win.SetDraw(nil)
	win.SetInputProc(nil)
	win.SetMessageProc(messageProc)
	if messageProc != nil {
		messageProc(win, WindowInit{})
	}
	win.userDataWord = 0
	return win
}

// createOverlappingClientWindows_46C610 uses the same draw-data template
// twice. The two constants are raw words, not packed display colors.
func (g *GUI) createOverlappingClientWindows_46C610(template WindowData) bool {
	for i, background := range [...]uint32{4, 8} {
		offset := 100 + 50*i
		win := g.NewWindowRaw(nil, StatusEnabled|StatusDraggable, offset, offset, 200, 200, nil)
		template.BgColorVal = background
		win.CopyDrawData(&template)
	}
	return true
}

func (g *GUI) NewUserWindow(parent *Window, id uint, status StatusFlags, px, py, w, h int, drawData *WindowData, fnc WindowFunc) *Window {
	win := g.NewWindowRaw(parent, status, px, py, w, h, fnc)
	drawData.Style |= StyleUserWindow
	win.SetID(id)
	win.CopyDrawData(drawData)
	if parent != nil {
		parent.DispatchWindowMessage(WindowNewChild{ID: id})
	}
	return win
}

func (g *GUI) GameexCheck() bool {
	return g.free == nil && g.HoveredWindow == nil
}

func (g *GUI) Draw() {
	// back layer (background and some UI parts)
	for win := g.head; win != nil; win = win.Next() {
		if win.GetFlags().Has(StatusBelow) {
			win.drawWindowAndChildren_46C370()
		}
	}
	// middle layer
	for win := g.head; win != nil; win = win.Next() {
		if win.GetFlags().HasNone(StatusBelow | StatusAbove) {
			win.drawWindowAndChildren_46C370()
		}
	}
	// front layer
	for win := g.head; win != nil; win = win.Next() {
		if win.GetFlags().Has(StatusAbove) {
			win.drawWindowAndChildren_46C370()
		}
	}
}

func (g *GUI) Last() *Window {
	return g.last
}

func (g *GUI) ChildByID(id uint) *Window {
	return g.last.ChildByID(id)
}

// Focus sends the loss notification before offering focus to the window and
// its parents. GAME.EXE 0046B500, PE32 file offset 0x06B500.
func (g *GUI) Focus(win *Window) {
	if g == nil {
		return
	}
	if win != nil && win.GetFlags().Has(StatusNoFocus) {
		return
	}
	if g.focused != nil && g.focused != win {
		g.focused.notifyFocusLost_46B525()
	}
	g.focused = win
	for cur := win; cur != nil; cur = cur.Parent() {
		if EventRespBool(cur.DispatchWindowMessage(WindowFocusGained)) {
			return
		}
	}
	g.focused = nil
}

func (g *GUI) Focused() *Window {
	return g.focused
}

func (g *GUI) add(win *Window) {
	win.next = nil
	win.prev = g.last
	if g.last != nil {
		g.last.next = win
	} else {
		g.head = win
	}
	g.last = win
}

func (g *GUI) remove(win *Window) {
	prev := win.Prev()
	next := win.Next()
	if prev != nil {
		prev.next = next
	} else {
		g.head = next
	}
	if next != nil {
		next.prev = prev
	} else {
		g.last = prev
	}
}

// CaptureWindow_46ADC0 matches the original capture slot operation, including
// the successful empty request when there is no capture. PE32 offset 0x06ADC0.
func (g *GUI) CaptureWindow_46ADC0(win *Window) int32 {
	if g.captured != nil {
		return -4
	}
	g.captured = win
	return 0
}

func (g *GUI) clearCapture_46ADE0(win *Window) {
	if g.captured == win {
		g.captured = nil
	}
}

func (g *GUI) Captured() *Window {
	return g.captured
}

func (g *GUI) ProcessKeys(inp *input.Handler) {
	for ev := range inp.KeyboardEvents {
		g.processKey_46B6B0(ev)
	}
}

func (g *GUI) processKey_46B6B0(ev input.KeyboardEvent) {
	if g.focused == nil {
		return
	}
	key := WindowKeyPress{Key: ev.Key(), Pressed: ev.Pressed(), IMEConfirmRelease: ev.IMEConfirmRelease()}
	for win := g.focused; win != nil; win = win.Parent() {
		if EventRespBool(win.DispatchInputEvent(key)) {
			ev.SetHandled(true)
			return
		}
	}
	ev.SetHandled(false)
}

func (g *GUI) StackHead() *Window {
	if g.stack == nil {
		return nil
	}
	return g.stack.Win
}

func (g *GUI) stackPush(win *Window) int {
	if win == nil {
		return -2
	}
	if win.Parent() != nil {
		return -3
	}
	g.stack = &windowRef{Next: g.stack, Win: win}
	return 0
}

func (g *GUI) stackPop(win *Window) int {
	if win == nil {
		return -2
	}
	if g.stack == nil || g.stack.Win != win {
		return -1
	}
	g.stack = g.stack.Next
	return 0
}

func (g *GUI) FreeDestroyed() {
	destroyAll := false
	win := g.free
	g.free = nil
	for win != nil {
		prev := win.Prev()
		g.clearWindowInput_46C508(win)
		destroyAll = win.finishWindowDestroy_46C272() || destroyAll
		setExt(win, nil)
		g.alloc.FreeObjectFirst(win)
		win = prev
	}
	if destroyAll && !g.deferDestroyAllFromWindowCallback() {
		g.DestroyAll()
	}
}

func (g *GUI) destroyWindow(win *Window) { // GAME.EXE 0046C4E0
	if win == nil {
		return
	}
	if win.GetFlags().Has(StatusDestroyed) {
		return
	}
	win.Flags |= StatusDestroyed

	g.clearWindowInput_46C508(win)
	child := win.LastChild()
	for child != nil {
		previousChild := child.Prev()
		g.destroyWindow(child)
		child = previousChild
	}
	if win.Parent() != nil {
		win.unlink()
	} else {
		g.remove(win)
	}
	win.next = nil
	win.prev = g.free
	g.free = win

	ext := win.ext()
	// The message procedure and Go cleanups still own the window until it is freed.
	*ext = windowExt{
		GUI:               ext.GUI,
		MessageProc:       ext.MessageProc,
		initializer:       ext.initializer,
		cleanups:          ext.cleanups,
		cleanupDestroyAll: ext.cleanupDestroyAll,
	}
}

// GAME.EXE clears these references in the same order during destruction
// and before freeing a deferred window. PE32 offsets 0x06C508 and 0x06C215.
func (g *GUI) clearWindowInput_46C508(win *Window) {
	g.clearCapture_46ADE0(win)
	if g.focused == win {
		g.Focus(nil)
	}
	if g.stack != nil && g.stack.Win == win {
		g.stackPop(win)
	}
	if g.HoveredWindow == win {
		g.HoveredWindow = nil
	}
	if g.LeftButtonWindow == win {
		g.LeftButtonWindow = nil
	}
}

func (g *GUI) showModal(win *Window) int {
	if win == nil {
		return -2
	}
	for it := g.last; it != nil; it = it.Prev() {
		if it == win {
			g.remove(win)
			g.add(win)
			win.Flags |= StatusActive
			win.Show()
			return 0
		}
	}
	return -3
}

func (g *GUI) DestroyAll() {
	if g.deferDestroyAllFromWindowCallback() {
		return
	}
	for {
		var prev *Window
		for it := g.last; it != nil; it = prev {
			prev = it.Prev()
			it.Destroy()
		}
		g.FreeDestroyed()
		// A cleanup may have created or queued another owned window. Drain it
		// before a pool-wide free can invalidate its live side-storage entry.
		if g.last == nil && g.free == nil {
			break
		}
	}
	g.alloc.FreeAllObjects()
}

func (g *GUI) setParent(win, par *Window) int {
	if win == nil {
		return -2
	}
	if win.Parent() != nil {
		win.unlink()
	} else {
		g.remove(win)
	}
	if par != nil {
		win.setParent(par)
	} else {
		g.add(win)
		win.parent = nil
	}
	return 0
}

// drawWindowBorder_4AA030 selects the first applicable border by style.
// GAME.EXE PE32 file offset 0x0AA030.
func (g *GUI) drawWindowBorder_4AA030(win *Window) {
	data := win.DrawData()
	gpos := win.GlobalPos()
	sz := win.Size()

	for i := 0; i < 32; i++ {
		flag := data.Style & (1 << i)
		if flag == 0 {
			continue
		}
		switch flag {
		case StylePushButton, StyleRadioButton, StyleStaticText, StyleProgressBar, StyleUserWindow:
			g.borders.drawTiles_4A9E90(g.drawSpriteAt, gpos.X, gpos.Y, sz.X, sz.Y)
			return
		case StyleCheckBox, StyleVertSlider, StyleHorizSlider:
			return
		case StyleScrollListBox:
			dsx := 0
			dy := 0
			if data := scrollListBoxData(win); data != nil && data.OwnsScrollbar != 0 {
				if slider := scrollListBoxWindow(data.ScrollSlider); slider != nil {
					if thumb := slider.LastChild(); thumb != nil {
						dsx = thumb.Size().Y
					}
				}
			}
			if data.text[0] != 0 {
				dy = 4
			}
			g.borders.drawTiles_4A9E90(g.drawSpriteAt, gpos.X-3, gpos.Y-dy-3, sz.X-dsx+3, sz.Y+6)
			return
		case StyleEntryField:
			windowLeft := gpos.X

			sx := sz.X
			x := gpos.X
			if text := data.Text(); text != "" {
				tsz := g.r.GetStringSizeWrapped(data.Font(), text, 0)
				x += tsz.X + 6
				sx -= tsz.X + 6
			}
			widthLimit := int(entryFieldData(win).MaxWidth)
			if widthLimit > 0 && sx > widthLimit {
				sx = widthLimit
				x = windowLeft + sz.X - widthLimit
			}
			g.borders.drawTiles_4A9E90(g.drawSpriteAt, x, gpos.Y, sx, sz.Y)
			return
		}
	}
}

func (b *Borders) Draw(r *noxrender.NoxRender, x, y, w, h int) {
	b.drawTiles_4A9E90(func(img *noxrender.Image, pos image.Point) {
		r.DrawImage16(img, pos)
	}, x, y, w, h)
}

// drawTiles_4A9E90 draws the horizontal edges, vertical edges and corners.
// GAME.EXE PE32 file offset 0x0A9E90.
func (b *Borders) drawTiles_4A9E90(draw func(*noxrender.Image, image.Point), px, py, w, h int) {
	x, y, width, height := int32(px), int32(py), int32(w), int32(h)
	left, right := x-10, x+width-10
	top, bottom := y-10, y+height-10
	drawAt := func(img *noxrender.Image, x, y int32) {
		draw(img, image.Pt(int(x), int(y)))
	}

	edgeX := x + 10
	// A wrapped endpoint cannot add more full tiles than the window has space for.
	for remaining := width; remaining >= 40 && edgeX <= right-20; remaining -= 20 {
		drawAt(b.Horizontal, edgeX, top)
		drawAt(b.Horizontal, edgeX, bottom)
		edgeX += 20
	}
	if right-edgeX >= 10 {
		drawAt(b.HorizontalShort, edgeX, top)
		drawAt(b.HorizontalShort, edgeX, bottom)
		edgeX += 10
	}
	if edgeX < right {
		tailX := edgeX + ((right - edgeX + 1) &^ 1) - 10
		drawAt(b.HorizontalShort, tailX, top)
		drawAt(b.HorizontalShort, tailX, bottom)
	}

	edgeY := y + 10
	for remaining := height; remaining >= 40 && edgeY <= bottom-20; remaining -= 20 {
		drawAt(b.Vertical, left, edgeY)
		drawAt(b.Vertical, right, edgeY)
		edgeY += 20
	}
	if bottom-edgeY >= 10 {
		drawAt(b.VerticalShort, left, edgeY)
		drawAt(b.VerticalShort, right, edgeY)
		edgeY += 10
	}
	if edgeY < bottom {
		tailY := edgeY + ((bottom - edgeY + 1) &^ 1) - 10
		drawAt(b.VerticalShort, left, tailY)
		drawAt(b.VerticalShort, right, tailY)
	}
	drawAt(b.CornerUL, left, top)
	drawAt(b.CornerUR, right, top)
	drawAt(b.CornerLL, left, bottom)
	drawAt(b.CornerLR, right, bottom)
}
