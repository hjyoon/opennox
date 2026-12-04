package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

type focusRecord struct {
	callback unsafe.Pointer // PE32 offset 0.
	argument int32          // PE32 offset 4.
	label    [12]byte       // PE32 offset 8.
}

// windowFocused is the inverse of the focus-loss word at 0068C74C.
var windowFocused = true
var focusHandlers = ccall.NewFuncs(wrapForeignFocusCallback)

// SetWindowFocused delivers focus transitions through the callbacks registered
// for GAME.EXE 0042ED20 and 0042ED70.
func SetWindowFocused(focused bool) {
	if focused == windowFocused {
		return
	}
	if focused {
		windowFocused = true
		runFocusCallbacks(&worldOwnerStorage.focusGainCallbacks_68C73C, &worldOwnerStorage.focusGainCallbackCount_68C744)
	} else {
		runFocusCallbacks(&worldOwnerStorage.focusLossCallbacks_68C740, &worldOwnerStorage.focusLossCallbackCount_68C748)
		windowFocused = false
	}
}

func runFocusCallbacks(records *unsafe.Pointer, count *int32) {
	// A callback can register another entry and move the array.
	for i := 0; *records != nil && i < int(*count); i++ {
		record := unsafe.Slice((*focusRecord)(*records), int(*count))[i]
		focusHandlers.Get(record.callback)(record.argument)
	}
}

func resetFocusCallbacks_42EDC0() {
	alloc.FreeWithCRT(worldOwnerStorage.focusGainCallbacks_68C73C)
	alloc.FreeWithCRT(worldOwnerStorage.focusLossCallbacks_68C740)
	worldOwnerStorage.focusGainCallbacks_68C73C, worldOwnerStorage.focusLossCallbacks_68C740 = nil, nil
	worldOwnerStorage.focusGainCallbackCount_68C744, worldOwnerStorage.focusLossCallbackCount_68C748 = 0, 0
	windowFocused = true
}

func registerFocusCallback_42EBB0(kind uint32, callback unsafe.Pointer, argument int32, label *byte) {
	var records *unsafe.Pointer
	var count *int32
	switch kind {
	case 1:
		records, count = &worldOwnerStorage.focusGainCallbacks_68C73C, &worldOwnerStorage.focusGainCallbackCount_68C744
	case 2:
		records, count = &worldOwnerStorage.focusLossCallbacks_68C740, &worldOwnerStorage.focusLossCallbackCount_68C748
	default:
		return
	}
	callbackLabel := alloc.GoString(label)
	n := int(*count)
	*records = alloc.Realloc(*records, uintptr(n+1)*unsafe.Sizeof(focusRecord{}))
	if *records == nil {
		focusRegistrationAbort()
		return
	}
	record := &unsafe.Slice((*focusRecord)(*records), n+1)[n]
	record.callback = callback
	record.argument = argument
	end := copy(record.label[:len(record.label)-1], callbackLabel)
	record.label[end] = 0
	*count += 1
}
