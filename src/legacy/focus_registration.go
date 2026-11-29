package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

type focusRecord struct {
	callback unsafe.Pointer
	field    int32
	name     [12]byte
}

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
		runFocusCallbacks(&worldOwnerStorage.focus_primary, &worldOwnerStorage.focus_primary_count)
	} else {
		runFocusCallbacks(&worldOwnerStorage.focus_secondary, &worldOwnerStorage.focus_secondary_count)
		windowFocused = false
	}
}

func runFocusCallbacks(records *unsafe.Pointer, count *int32) {
	// A callback can register another entry and move the array.
	for i := 0; *records != nil && i < int(*count); i++ {
		record := unsafe.Slice((*focusRecord)(*records), int(*count))[i]
		focusHandlers.Get(record.callback)(record.field)
	}
}

func resetFocusCallbacks() {
	alloc.FreeWithCRT(worldOwnerStorage.focus_primary)
	alloc.FreeWithCRT(worldOwnerStorage.focus_secondary)
	worldOwnerStorage.focus_primary, worldOwnerStorage.focus_secondary = nil, nil
	worldOwnerStorage.focus_primary_count, worldOwnerStorage.focus_secondary_count = 0, 0
	windowFocused = true
}

func registerFocusCallback(kind uint32, callback unsafe.Pointer, field int32, label *byte) {
	var records *unsafe.Pointer
	var count *int32
	switch kind {
	case 1:
		records, count = &worldOwnerStorage.focus_primary, &worldOwnerStorage.focus_primary_count
	case 2:
		records, count = &worldOwnerStorage.focus_secondary, &worldOwnerStorage.focus_secondary_count
	default:
		return
	}
	name := alloc.GoString(label)
	n := int(*count)
	*records = alloc.Realloc(*records, uintptr(n+1)*unsafe.Sizeof(focusRecord{}))
	if *records == nil {
		focusRegistrationAbort()
		return
	}
	record := &unsafe.Slice((*focusRecord)(*records), n+1)[n]
	record.callback = callback
	record.field = field
	end := copy(record.name[:len(record.name)-1], name)
	record.name[end] = 0
	*count += 1
}
