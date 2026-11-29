//go:build !windows

package legacy

import "unsafe"

const nativeLongBits = unsafe.Sizeof(uintptr(0)) * 8
