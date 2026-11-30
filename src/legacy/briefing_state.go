package legacy

import (
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"unsafe"
)

type briefingStateNative struct {
	outer, panel, previewFont, dialogPath          unsafe.Pointer
	mode, readyForDialogEnd, active, dialogEnabled uint32
}

var briefingStorage = func() *briefingStateNative {
	state, _ := alloc.New(briefingStateNative{})
	state.dialogEnabled = 1
	return state
}()

func Sub_44D960() { briefingStorage.dialogEnabled = 0 }

func Sub_44D990() int { return int(briefingStorage.dialogEnabled) }
