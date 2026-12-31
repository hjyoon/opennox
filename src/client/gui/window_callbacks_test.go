package gui

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

func TestWindowIndirectDispatchOriginal_46B490_46B4C0(t *testing.T) {
	previous := windowProcs
	windowProcs = ccall.NewFuncs(wrapWindowProc)
	t.Cleanup(func() { windowProcs = previous })
	g := New(nil)
	t.Cleanup(g.DestroyAll)
	win := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 100, 100, nil)
	first, freeFirst := alloc.NewHigh(byte(0))
	second, freeSecond := alloc.NewHigh(byte(0))
	t.Cleanup(freeFirst)
	t.Cleanup(freeSecond)
	for _, tc := range []struct {
		name     string
		code     int
		a, b     uintptr
		set      func(unsafe.Pointer)
		dispatch func(*Window, WindowEvent) WindowEventResp
	}{
		{"message", EventWindowResized, 800, 600, win.SetMessageProcC, (*Window).DispatchWindowMessage},
		{"input", EventKeyPress, 0x1c, 2, win.SetInputProcC, (*Window).DispatchInputEvent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			event := AsWindowEvent(tc.code, tc.a, tc.b)
			calls := 0
			check := func(got *Window, code int, a, b uintptr) {
				t.Helper()
				if got != win || code != tc.code || a != tc.a || b != tc.b {
					t.Fatalf("callback arguments = (%p, %#x, %#x, %#x), want (%p, %#x, %#x, %#x)",
						got, code, a, b, win, tc.code, tc.a, tc.b)
				}
				calls++
			}
			RegisterWindowProcC(unsafe.Pointer(first), func(got *Window, code int, a, b uintptr) uintptr {
				check(got, code, a, b)
				tc.set(unsafe.Pointer(second))
				return uintptr(uint32(0xfffffff9))
			})
			RegisterWindowProcC(unsafe.Pointer(second), func(got *Window, code int, a, b uintptr) uintptr {
				check(got, code, a, b)
				return 81
			})
			if got := EventRespInt(tc.dispatch(nil, event)); got != 0 {
				t.Fatalf("nil window returned %d", got)
			}
			tc.set(nil)
			if got := EventRespInt(tc.dispatch(win, event)); got != 0 {
				t.Fatalf("default procedure returned %d", got)
			}
			tc.set(unsafe.Pointer(first))
			if got := EventRespInt(tc.dispatch(win, event)); got != -7 {
				t.Fatalf("first procedure returned %d, want -7", got)
			}
			if got := EventRespInt(tc.dispatch(win, event)); got != 81 || calls != 2 {
				t.Fatalf("replacement procedure returned %d with %d calls, want 81 with 2 calls", got, calls)
			}
			tc.set(nil)
		})
	}
}

func TestWindowNativeCallbackStorage(t *testing.T) {
	g := New(nil)
	defer g.alloc.Free()

	win := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 100, 100, nil)
	inputProc, freeInputProc := alloc.NewHigh(byte(0))
	defer freeInputProc()
	messageProc, freeMessageProc := alloc.NewHigh(byte(0))
	defer freeMessageProc()
	draw, freeDraw := alloc.NewHigh(byte(0))
	defer freeDraw()

	win.SetInputProcC(unsafe.Pointer(inputProc))
	if win.inputProc != unsafe.Pointer(inputProc) || win.ext().InputProc != nil {
		t.Fatal("SetInputProcC did not retain the native callback")
	}
	win.SetInputProc(nil)
	if win.inputProc != nil || win.ext().InputProc == nil {
		t.Fatal("SetInputProc did not replace the native callback")
	}

	win.SetMessageProcC(unsafe.Pointer(messageProc))
	if win.messageProc != unsafe.Pointer(messageProc) || win.ext().MessageProc != nil {
		t.Fatal("SetMessageProcC did not retain the native callback")
	}
	win.SetMessageProc(nil)
	if win.messageProc != nil || win.ext().MessageProc == nil {
		t.Fatal("SetMessageProc did not replace the native callback")
	}

	win.SetDrawC(unsafe.Pointer(draw))
	if win.drawFunc != unsafe.Pointer(draw) || win.ext().Draw != nil {
		t.Fatal("SetDrawC did not retain the native callback")
	}
	win.SetDraw(nil)
	if win.drawFunc != nil || win.ext().Draw == nil {
		t.Fatal("SetDraw did not replace the native callback")
	}
}

func TestResolveLegacyWindow(t *testing.T) {
	g := New(nil)
	defer g.alloc.Free()

	first := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 100, 100, nil)
	second := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 100, 100, nil)
	defer setExt(first, nil)
	defer setExt(second, nil)

	firstAddr := uintptr(unsafe.Pointer(first))
	if got := g.ResolveLegacyWindow(firstAddr); got != first {
		t.Fatalf("exact pointer resolved to %p, want %p", got, first)
	}
	if got := g.ResolveLegacyWindow(firstAddr ^ 1); got != nil {
		t.Fatalf("unknown pointer resolved to %p", got)
	}

	if unsafe.Sizeof(firstAddr) <= 4 {
		return
	}
	if firstAddr <= uintptr(^uint32(0)) {
		t.Fatalf("test window %p does not exercise native pointer truncation", first)
	}
	low := uint32(firstAddr)
	if got := g.ResolveLegacyWindow(uintptr(low)); got != first {
		t.Fatalf("zero-extended alias %#x resolved to %p, want %p", low, got, first)
	}
	signed := uintptr(uint64(int64(int32(low))))
	if got := g.ResolveLegacyWindow(signed); got != first {
		t.Fatalf("sign-extended alias %#x resolved to %p, want %p", signed, got, first)
	}
	wrongHighWord := uint32(0x12345678)
	if wrongHighWord == uint32(firstAddr>>32) {
		wrongHighWord = 0x23456789
	}
	wrongHigh := (uintptr(wrongHighWord) << 32) | uintptr(low)
	if got := g.ResolveLegacyWindow(wrongHigh); got != nil {
		t.Fatalf("non-legacy alias %#x resolved to %p", wrongHigh, got)
	}

	setExt(first, nil)
	if got := g.ResolveLegacyWindow(uintptr(low)); got != nil {
		t.Fatalf("deallocated alias %#x resolved to %p", low, got)
	}
}
