package legacy

import "C"

import "unsafe"

func clientDecodeString(key string, _ int32) *wchar2_t {
	return (*wchar2_t)(unsafe.Pointer(loadLocalizedString(key, clientDecodeStringsFile)))
}
