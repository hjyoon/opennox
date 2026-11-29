package legacy

import (
	"runtime"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func titleDefaultCompare415960(query, title unsafe.Pointer) int32 {
	result := compareLegacyStringWide((*uint16)(query), (*uint16)(title))
	runtime.KeepAlive(query)
	runtime.KeepAlive(title)
	return result
}

func titleDefaultLoadString415960(key unsafe.Pointer, source string, _ int32) unsafe.Pointer {
	value := loadLocalizedString(alloc.GoString((*byte)(key)), source)
	runtime.KeepAlive(key)
	return unsafe.Pointer(value)
}
