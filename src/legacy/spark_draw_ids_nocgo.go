//go:build !cgo

package legacy

import "unsafe"

var sparkDrawTokens [8]byte

var sparkDrawIDs = sparkDrawIdentities{
	yellow:    unsafe.Pointer(&sparkDrawTokens[0]),
	red:       unsafe.Pointer(&sparkDrawTokens[1]),
	blue:      unsafe.Pointer(&sparkDrawTokens[2]),
	cyan:      unsafe.Pointer(&sparkDrawTokens[3]),
	green:     unsafe.Pointer(&sparkDrawTokens[4]),
	violet:    unsafe.Pointer(&sparkDrawTokens[5]),
	white:     unsafe.Pointer(&sparkDrawTokens[6]),
	deathBall: unsafe.Pointer(&sparkDrawTokens[7]),
}
