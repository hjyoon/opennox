package gui

import (
	"image"
	"runtime"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

const deadWord = 0xacacacac

type WindowFunc func(win *Window, ev WindowEvent) WindowEventResp
type WindowDrawFunc func(win *Window, draw *WindowData) int
type WindowTooltipFunc func(win *Window, draw *WindowData, position uintptr)

type nativeWindowProc func(win *Window, event int, a, b uintptr) uintptr
type nativeWindowTooltip func(win *Window, draw *WindowData, pos uintptr)

var (
	windowProcs        = ccall.NewFuncs(wrapWindowProc)
	windowInitializers = ccall.NewFuncs(wrapWindowInitializer)
	windowDraws        = ccall.NewFuncs(wrapWindowDraw)
	windowTooltips     = ccall.NewFuncs(wrapWindowTooltip)
)

// RegisterWindowProcC associates an exported C address with its Go procedure.
// The legacy package registers its procedures during package initialization.
func RegisterWindowProcC(addr unsafe.Pointer, proc func(*Window, int, uintptr, uintptr) uintptr) {
	windowProcs.Register(addr, proc)
}

// RegisterWindowInitializerC binds a native-width constructor procedure.
func RegisterWindowInitializerC(addr unsafe.Pointer, proc func(*Window, int, uintptr, uintptr) uintptr) {
	windowInitializers.Register(addr, proc)
}

// RegisterWindowDrawC binds a legacy draw procedure to its Go implementation.
func RegisterWindowDrawC(addr unsafe.Pointer, proc WindowDrawFunc) {
	windowDraws.Register(addr, proc)
}

// RegisterWindowTooltipC binds a legacy tooltip procedure to its Go implementation.
func RegisterWindowTooltipC(addr unsafe.Pointer, proc func(*Window, *WindowData, uintptr)) {
	windowTooltips.Register(addr, proc)
}

func windowProcResponse(proc nativeWindowProc, win *Window, e WindowEvent) WindowEventResp {
	event := e.EventCode()
	a, b := e.EventArgsC()
	r := proc(win, event, a, b)
	runtime.KeepAlive(e)
	if r == 0 {
		return nil
	}
	return RawEventResp(r)
}

func WrapFuncC(fnc unsafe.Pointer) WindowFunc {
	proc := windowProcs.Get(fnc)
	if proc == nil {
		return nil
	}
	return func(win *Window, e WindowEvent) WindowEventResp {
		return windowProcResponse(proc, win, e)
	}
}

func WrapDrawFuncC(fnc unsafe.Pointer) WindowDrawFunc {
	return windowDraws.Get(fnc)
}

type windowExt struct {
	GUI         *GUI
	InputProc   WindowFunc
	MessageProc WindowFunc
	Draw        WindowDrawFunc
	Tooltip     WindowTooltipFunc

	initializer  unsafe.Pointer
	canvasResize []func(previous, current image.Point)
	localized    windowLocalizedText
	wheelTarget  *Window

	cleanups          []func()
	cleanupRunning    bool
	cleanupDestroyAll bool
}

// AddCleanup registers a GUI-thread resource cleanup before this window is
// returned to its pool by FreeDestroyed. Callbacks run once in registration
// order. Registration after Destroy is ignored. A DestroyAll requested from a
// cleanup callback is deferred until the active cleanup batch has drained.
func (win *Window) AddCleanup(f func()) {
	if win == nil || f == nil {
		return
	}
	ext := win.ext()
	if ext == nil || win.isNilOrDead() {
		return
	}
	ext.cleanups = append(ext.cleanups, f)
}

// GAME.EXE 0046C272 sends the destroy message while the window still belongs
// to the pool. The Go cleanup callbacks follow the message before recycling.
func (win *Window) finishWindowDestroy_46C272() bool {
	ext := win.ext()
	if ext == nil {
		return false
	}
	pending := ext.cleanups
	ext.cleanups = nil
	ext.cleanupRunning = true
	defer func() { ext.cleanupRunning = false }()
	win.callWindowMessageProc_46B490(WindowDestroy{Targ: win}, ext)
	for _, cleanup := range pending {
		cleanup()
	}
	return ext.cleanupDestroyAll
}

// A window callback may reenter DestroyAll before the current window has
// finished destruction. Keep that request until the owned window is released.
func (g *GUI) deferDestroyAllFromWindowCallback() bool {
	emu.Lock()
	defer emu.Unlock()
	deferred := false
	for _, ext := range exts {
		if ext.GUI == g && ext.cleanupRunning {
			ext.cleanupDestroyAll = true
			deferred = true
		}
	}
	return deferred
}

type WidgetData interface {
	CWidgetData() unsafe.Pointer
}

type Window struct {
	id             int32          // 0, 0
	Flags          StatusFlags    // 1, 4
	SizeVal        image.Point    // 2, 8
	Off            image.Point    // 4, 16
	EndPos         image.Point    // 6, 24
	WidgetData     unsafe.Pointer // 8, 32; different types
	drawData       WindowData     // 9, 36
	userDataWord   uint32         // PE32 +0x170. Control-specific user word cleared at 0046C4C9.
	inputProc      unsafe.Pointer // PE32 +0x174. Input callback called by 0046B4D9.
	messageProc    unsafe.Pointer // PE32 +0x178. Window message callback called by 0046B4A9.
	drawFunc       unsafe.Pointer // 95, 380 (32-bit), 480 (64-bit); second arg is &field_9
	TooltipFuncPtr unsafe.Pointer // 96, 384 (32-bit), 488 (64-bit)
	prev           *Window        // 97, 388 (32-bit), 496 (64-bit)
	next           *Window        // 98, 392 (32-bit), 504 (64-bit)
	parent         *Window        // 99, 396 (32-bit), 512 (64-bit)
	LastChildPtr   *Window        // 100, 400 (32-bit), 520 (64-bit)
}

func (win *Window) C() unsafe.Pointer {
	return unsafe.Pointer(win)
}

func (win *Window) ID() uint {
	if win.isNilOrDead() {
		return 0
	}
	return uint(win.id)
}

func (win *Window) SetID(id uint) int {
	if win.isNilOrDead() {
		return -2
	}
	win.id = int32(id)
	return 0
}

func (win *Window) GetFlags() StatusFlags {
	if win.isNilOrDead() {
		return 0
	}
	return win.Flags
}

func (win *Window) Offs() image.Point { // nox_gui_getWindowOffs_46AA20
	if win.isNilOrDead() {
		return image.Point{}
	}
	return win.Off
}

func (win *Window) SetOffs(p image.Point) {
	win.Off = p
}

func (win *Window) End() image.Point {
	if win.isNilOrDead() {
		return image.Point{}
	}
	return win.EndPos
}

func (win *Window) SetEnd(p image.Point) {
	win.EndPos = p
}

func (win *Window) Size() image.Point {
	if win.isNilOrDead() {
		return image.Point{}
	}
	return win.SizeVal
}

func (win *Window) DrawData() *WindowData {
	return &win.drawData
}

func (win *Window) CopyDrawData(p *WindowData) int {
	if win == nil {
		return -2
	}
	if p == nil {
		return -3
	}
	win.drawData = *p
	return 0
}

func (win *Window) PointIn(p image.Point) bool {
	off, end := win.Offs(), win.End()
	x, y := int32(p.X), int32(p.Y)
	return x >= int32(off.X) && x <= int32(end.X) && y >= int32(off.Y) && y <= int32(end.Y)
}

// ContainsScreenPoint checks the inclusive screen bounds used by
// GAME.EXE 0046AAB0. The original adds the size to the absolute origin in
// signed 32-bit coordinates.
func (win *Window) ContainsScreenPoint(p image.Point) bool {
	if win.isNilOrDead() {
		return false
	}
	origin, size := win.GlobalPos(), win.Size()
	x, y := int32(p.X), int32(p.Y)
	left, top := int32(origin.X), int32(origin.Y)
	return x >= left && x <= left+int32(size.X) && y >= top && y <= top+int32(size.Y)
}

func (win *Window) Next() *Window {
	if win == nil {
		return nil
	}
	return win.next
}

func (win *Window) Prev() *Window {
	if win == nil {
		return nil
	}
	return win.prev
}

func (win *Window) Parent() *Window {
	if win == nil {
		return nil
	}
	return win.parent
}

func (win *Window) setParent(par *Window) {
	if par == nil {
		return
	}
	win.next = nil
	previousSibling := par.LastChildPtr
	win.prev = previousSibling
	if previousSibling != nil {
		previousSibling.next = win
	}
	par.LastChildPtr = win
	win.parent = par
}

func (win *Window) SetParent(par *Window) int { return win.Reparent_46B120(par) }

func (win *Window) Reparent_46B120(par *Window) int {
	if win == nil {
		return -2
	}
	return win.GUI().setParent(win, par)
}

func (win *Window) UserDataWord() uint32 {
	return win.userDataWord
}

func (win *Window) SetUserDataWord(value uint32) {
	win.userDataWord = value
}

func (win *Window) LastChild() *Window {
	if win == nil {
		return nil
	}
	return win.LastChildPtr
}

func (win *Window) Show() {
	if win.isNilOrDead() {
		return
	}
	win.Flags &^= StatusHidden
}

func (win *Window) ToggleHidden() {
	if win.isNilOrDead() {
		return
	}
	win.SetHidden(!win.GetFlags().IsHidden())
}

func (win *Window) SetHidden(hidden bool) {
	if win.isNilOrDead() {
		return
	}
	if hidden {
		win.Hide()
	} else {
		win.Show()
	}
}

func (win *Window) Hide() {
	if win.isNilOrDead() {
		return
	}
	g := win.GUI()
	if g.ViewportInset_973F40 != 0 && !win.Flags.IsHidden() {
		// GAME.EXE 0046AC3D requests a margin repaint before hiding the window.
		g.ViewportMarginsDirty_973F78 = 1
	}
	win.Flags |= StatusHidden
}

// SetEnabled updates this window and every descendant. It is the native-width
// implementation of nox_xxx_wnd_46ABB0.
func (win *Window) SetEnabled(enabled bool) int {
	if win.isNilOrDead() {
		return -2
	}
	if enabled {
		win.Flags |= StatusEnabled
	} else {
		win.Flags &^= StatusEnabled
	}
	for child := win.LastChild(); child != nil; child = child.Prev() {
		child.SetEnabled(enabled)
	}
	return 0
}

// GlobalPos adds the ancestor offsets using the original signed 32-bit
// screen coordinates (GAME.EXE 0046AA60).
func (win *Window) GlobalPos() image.Point {
	if win.isNilOrDead() {
		return image.Point{}
	}
	pos := win.Offs()
	x, y := int32(pos.X), int32(pos.Y)
	for it := win.Parent(); it != nil; it = it.Parent() {
		offset := it.Offs()
		x += int32(offset.X)
		y += int32(offset.Y)
	}
	return image.Pt(int(x), int(y))
}

func (win *Window) IsChild(win2 *Window) bool {
	if win.isNilOrDead() || win2.isNilOrDead() {
		return false
	}
	for cur := win2.Parent(); cur != nil; cur = cur.Parent() {
		if win == cur {
			return true
		}
	}
	return false
}

func (win *Window) ChildByID(id uint) *Window {
	if win.isNilOrDead() {
		return nil
	}
	for cur := win; cur != nil; cur = cur.Prev() {
		if cur.ID() == id {
			return cur
		}
		if sub := cur.LastChildPtr; sub != nil {
			if res := sub.ChildByID(id); res != nil {
				return res
			}
		}
	}
	return nil
}

// ChildByPos finds the deepest enabled, visible child under p.
// GAME.EXE 0046B5B0 falls back to the supplied window.
func (win *Window) ChildByPos(p image.Point) *Window {
	return win.deepestChildAt(p, StatusEnabled)
}

// VisibleChildByPos also searches disabled children for tooltips.
// GAME.EXE 0046B630 falls back to the supplied window.
func (win *Window) VisibleChildByPos(p image.Point) *Window {
	return win.deepestChildAt(p, 0)
}

func (win *Window) deepestChildAt(p image.Point, required StatusFlags) *Window {
	if win.isNilOrDead() {
		return nil
	}
	for {
		var next *Window
		for child := win.LastChild(); child != nil; child = child.Prev() {
			flags := child.GetFlags()
			if !flags.IsHidden() && flags&required == required && child.ContainsScreenPoint(p) {
				next = child
				break
			}
		}
		if next == nil {
			return win
		}
		win = next
	}
}

func (win *Window) SetInputProc(fnc WindowFunc) { // nox_xxx_wndSetWindowProc_46B300
	if win.isNilOrDead() {
		return
	}
	if fnc == nil {
		fnc = func(win *Window, ev WindowEvent) WindowEventResp { return nil }
	}
	win.inputProc = nil
	win.ext().InputProc = fnc
}

// SetInputProcC installs a native C window procedure without hiding its address in
// a Go closure. Legacy C code still observes this field through nox_window.
func (win *Window) SetInputProcC(fnc unsafe.Pointer) {
	if win.isNilOrDead() {
		return
	}
	if fnc == nil {
		win.SetInputProc(nil)
		return
	}
	win.ext().InputProc = nil
	win.inputProc = fnc
}

func (win *Window) SetMessageProc(fnc WindowFunc) { // nox_xxx_wndSetProc_46B2C0
	if win.isNilOrDead() {
		return
	}
	if fnc == nil {
		fnc = func(win *Window, ev WindowEvent) WindowEventResp { return nil }
	}
	win.messageProc = nil
	ext := win.ext()
	ext.MessageProc = fnc
	ext.initializer = nil
}

// SetMessageProcC is the native counterpart of SetMessageProc.
func (win *Window) SetMessageProcC(fnc unsafe.Pointer) {
	if win.isNilOrDead() {
		return
	}
	if fnc == nil {
		win.SetMessageProc(nil)
		return
	}
	ext := win.ext()
	ext.MessageProc = nil
	ext.initializer = nil
	win.messageProc = fnc
}

// SetInitializerC installs the native-width constructor procedure in messageProc.
// It remains in that slot until another control procedure is installed.
func (win *Window) SetInitializerC(fnc unsafe.Pointer) {
	win.SetMessageProcC(fnc)
	if fnc != nil && !win.isNilOrDead() {
		win.ext().initializer = fnc
	}
}

func (win *Window) SetDraw(fnc WindowDrawFunc) { // nox_xxx_wndSetDrawFn_46B340
	if win.isNilOrDead() {
		return
	}
	if fnc == nil {
		fnc = drawDefaultWindow_46B370
	}
	win.drawFunc = nil
	win.ext().Draw = fnc
}

// SetDrawC installs a native C draw procedure in the ABI-visible field.
func (win *Window) SetDrawC(fnc unsafe.Pointer) {
	if win.isNilOrDead() {
		return
	}
	if fnc == nil {
		win.SetDraw(nil)
		return
	}
	win.ext().Draw = nil
	win.drawFunc = fnc
}

func (win *Window) SetTooltipFunc(fnc unsafe.Pointer) {
	if win.isNilOrDead() {
		return
	}
	if ext := win.ext(); ext != nil {
		ext.Tooltip = nil
	}
	win.TooltipFuncPtr = fnc
}

func (win *Window) SetTooltip(fnc WindowTooltipFunc) {
	if win.isNilOrDead() {
		return
	}
	win.TooltipFuncPtr = nil
	win.ext().Tooltip = fnc
}

func (win *Window) HasTooltip() bool {
	if win.isNilOrDead() {
		return false
	}
	ext := win.ext()
	return win.TooltipFuncPtr != nil || ext != nil && ext.Tooltip != nil
}

func (win *Window) SetAllFuncs(input WindowFunc, draw WindowDrawFunc, tooltip unsafe.Pointer) {
	if win.isNilOrDead() {
		return
	}
	win.SetInputProc(input)
	win.SetDraw(draw)
	win.SetTooltipFunc(tooltip)
}

// SetPos adds the size and orders the bounds using the signed 32-bit
// coordinates in GAME.EXE 0046A9B0 and 0046A9F0.
func (win *Window) SetPos(pos image.Point) {
	if win.isNilOrDead() {
		return
	}
	sz := win.Size()
	x, y := int32(pos.X), int32(pos.Y)
	right, bottom := x+int32(sz.X), y+int32(sz.Y)
	win.SetOffs(image.Pt(int(min(x, right)), int(min(y, bottom))))
	win.SetEnd(image.Pt(int(max(x, right)), int(max(y, bottom))))
}

func (win *Window) SetSize(size image.Point) int {
	if win.isNilOrDead() {
		return -2
	}
	return win.SetSize_46AB20(size)
}

// SetSize_46AB20 writes the signed DWORD bounds before delivering the resize event.
func (win *Window) SetSize_46AB20(size image.Point) int {
	if win == nil {
		return -2
	}
	width, height := int32(size.X), int32(size.Y)
	win.SetResizeBounds(width, height)
	win.DispatchWindowMessage(AsWindowEvent(EventWindowResized, uintptr(uint32(width)), uintptr(uint32(height))))
	return 0
}

// SetResizeBounds stores the four DWORD coordinates seen by the resize callback.
func (win *Window) SetResizeBounds(width, height int32) {
	win.SizeVal = image.Pt(int(width), int(height))
	win.EndPos = image.Pt(int(int32(win.Off.X)+width), int(int32(win.Off.Y)+height))
}

// DispatchInputEvent calls the input procedure from GAME.EXE 0046B4C0.
func (win *Window) DispatchInputEvent(e WindowEvent) WindowEventResp {
	if win.isNilOrDead() {
		return nil
	}
	if ext := win.ext(); ext != nil {
		if target := ext.wheelTarget; target != nil {
			if mouse, ok := e.(*WindowMouseState); ok && mouse.WheelDelta() != 0 {
				return target.DispatchInputEvent(e)
			}
		}
		if ext.InputProc != nil {
			return ext.InputProc(win, e)
		}
	}
	if win.inputProc == nil || uintptr(win.inputProc) == deadWord {
		return nil
	}
	return windowProcResponse(windowProcs.Get(win.inputProc), win, e)
}

// DispatchWindowMessage calls the message procedure from GAME.EXE 0046B490.
func (win *Window) DispatchWindowMessage(e WindowEvent) WindowEventResp {
	if win.isNilOrDead() {
		return nil
	}
	return win.callWindowMessageProc_46B490(e, win.ext())
}

// 0046C500 sets the destroyed flag before 0046B525 delivers the loss of focus.
func (win *Window) notifyFocusLost_46B525() {
	if ext := win.ext(); ext != nil && win.Flags.Has(StatusDestroyed) {
		wasRunning := ext.cleanupRunning
		ext.cleanupRunning = true
		defer func() { ext.cleanupRunning = wasRunning }()
		win.callWindowMessageProc_46B490(WindowFocusLost, ext)
		return
	}
	win.DispatchWindowMessage(WindowFocusLost)
}

func (win *Window) callWindowMessageProc_46B490(e WindowEvent, ext *windowExt) WindowEventResp {
	if ext != nil && ext.MessageProc != nil {
		return ext.MessageProc(win, e)
	}
	fnc := win.messageProc
	if fnc == nil || uintptr(fnc) == deadWord {
		return nil
	}
	if ext != nil && ext.initializer == fnc {
		return windowProcResponse(windowInitializers.Get(fnc), win, e)
	}
	return windowProcResponse(windowProcs.Get(fnc), win, e)
}

func (win *Window) Draw() {
	if win.isNilOrDead() {
		return
	}
	if ext := win.ext(); ext != nil && ext.Draw != nil {
		ext.Draw(win, win.DrawData())
		return
	}
	if win.drawFunc == nil || uintptr(win.drawFunc) == deadWord {
		return
	}
	windowDraws.Get(win.drawFunc)(win, win.DrawData())
}

func (win *Window) TooltipFunc(packedPosition uintptr) {
	if win.isNilOrDead() {
		return
	}
	if ext := win.ext(); ext != nil && ext.Tooltip != nil {
		ext.Tooltip(win, win.DrawData(), packedPosition)
		return
	}
	if win.TooltipFuncPtr == nil || uintptr(win.TooltipFuncPtr) == deadWord {
		return
	}
	windowTooltips.Get(win.TooltipFuncPtr)(win, win.DrawData(), packedPosition)
}

func (win *Window) Focus() {
	if win.isNilOrDead() {
		return
	}
	win.GUI().Focus(win)
}

func (win *Window) Capture(enable bool) bool {
	if win.isNilOrDead() {
		return false
	}
	g := win.GUI()
	if !enable {
		g.clearCapture_46ADE0(win)
		return true
	}
	return g.CaptureWindow_46ADC0(win) == 0
}

func (win *Window) ShowModal() int {
	if win.isNilOrDead() {
		return -2
	}
	return win.GUI().showModal(win)
}

func (win *Window) StackPush() int { return win.PushInputStack_46C690() }

func (win *Window) PushInputStack_46C690() int {
	if win.isNilOrDead() {
		return -2
	}
	return win.GUI().stackPush(win)
}

func (win *Window) StackPop() int { // nox_xxx_wnd_46C6E0
	if win.isNilOrDead() {
		return -2
	}
	return win.GUI().stackPop(win)
}

func (win *Window) Destroy() {
	if win.isNilOrDead() {
		return
	}
	win.GUI().destroyWindow(win)
}

func (win *Window) drawWindowAndChildren_46C370() bool {
	if win.isNilOrDead() {
		return false
	}
	if win.GetFlags().IsHidden() {
		return true
	}
	win.Draw()
	if win.Flags.Has(StatusBorder) {
		win.GUI().drawWindowBorder_4AA030(win)
	}

	for sub := win.LastChildPtr; sub != nil; sub = sub.Prev() {
		sub.drawWindowAndChildren_46C370()
	}
	return true
}

func (win *Window) unlink() {
	next := win.Next()
	prev := win.Prev()
	if next != nil {
		next.prev = prev
		if prev != nil {
			prev.next = win.Next()
		}
	} else if prev != nil {
		win.Parent().LastChildPtr = prev
		win.Prev().next = win.Next()
		win.prev = nil
	} else {
		win.Parent().LastChildPtr = nil
	}
}

// drawDefaultWindow_46B370 paints the default background of a window.
// GAME.EXE PE32 file offset 0x06B370.
func drawDefaultWindow_46B370(win *Window, draw *WindowData) int {
	g := win.GUI()
	gpos := win.GlobalPos()
	if !win.Flags.Has(StatusImage) {
		if setControlPrimitiveColor(g.r, draw.BgColorVal) {
			size := win.Size()
			g.r.DrawRectFilledOpaquePacked(gpos.X, gpos.Y, size.X, size.Y, draw.BgColorVal)
		}
		return 1
	}
	gpos = gpos.Add(win.DrawData().ImagePoint())
	img := draw.BackgroundImage()
	if win.DrawData().StateFlags&2 != 0 {
		img = draw.HighlightImage()
	}
	// This callback also passes an empty image to the sprite state handler.
	g.drawSpriteAt(img, gpos)
	return 1
}
