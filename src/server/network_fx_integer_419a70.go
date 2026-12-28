package server

import "github.com/opennox/libs/types"

// NetFXPointSignedDWORD419A70 converts effect positions to the original
// signed-DWORD endpoints used by packet fields and viewport filters.
func NetFXPointSignedDWORD419A70(pos types.Pointf) types.Point {
	return types.Point{
		X: int(X87TruncateSignedDWORD419A70(pos.X)),
		Y: int(X87TruncateSignedDWORD419A70(pos.Y)),
	}
}
