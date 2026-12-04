package opennox

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

func TestWindowTextEventKeepsNativeArguments(t *testing.T) {
	text := [...]uint16{'N', 'o', 'x', 0}
	pointer := unsafe.Pointer(&text[0])
	ev, ok := gui.AsWindowPointerEvent(0x400d, pointer, ^uintptr(0)).(*WindowListAddText)
	if !ok {
		t.Fatal("list box text event lost its typed decoder")
	}
	runtime.GC()
	a1, a2 := ev.EventArgsC()
	if ev.Text != "Nox" || ev.ColorIndex != -1 || ev.EventArg1Pointer() != pointer || a1 != uintptr(pointer) || a2 != ^uintptr(0) {
		t.Fatalf("list box text event changed across dispatch: %q %d %x %x", ev.Text, ev.ColorIndex, a1, a2)
	}
}
