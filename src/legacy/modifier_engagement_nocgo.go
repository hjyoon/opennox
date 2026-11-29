//go:build !cgo

package legacy

import "unsafe"

var modifierEngagementIdentity [12]byte

var modifierEngagementIDs = func() [12]unsafe.Pointer {
	var ids [12]unsafe.Pointer
	for i := range ids {
		ids[i] = unsafe.Pointer(&modifierEngagementIdentity[i])
	}
	return ids
}()
