//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/server"
)

func monsterActionNativeSlots(ai.ActionType) monsterActionNativeCallbacks {
	return monsterActionNativeCallbacks{}
}

func invokeMonsterActionNative(unsafe.Pointer, *server.Object) {
	panic("foreign monster action requires cgo")
}
