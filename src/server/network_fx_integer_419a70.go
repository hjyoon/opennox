package server

import "github.com/opennox/libs/types"

// netFXPointSignedDWORD419A70 preserves the original signed-DWORD endpoints
// used by both the ray packet fields and its viewport filter.
func netFXPointSignedDWORD419A70(pos types.Pointf) types.Point {
	return types.Point{
		X: int(X87TruncateSignedDWORD419A70(pos.X)),
		Y: int(X87TruncateSignedDWORD419A70(pos.Y)),
	}
}
