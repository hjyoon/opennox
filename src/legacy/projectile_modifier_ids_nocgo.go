//go:build !cgo

package legacy

import "unsafe"

var projectileModifierIDs [3]byte

func init() {
	registerProjectileModifiers(
		unsafe.Pointer(&projectileModifierIDs[0]),
		unsafe.Pointer(&projectileModifierIDs[1]),
		unsafe.Pointer(&projectileModifierIDs[2]),
	)
}
