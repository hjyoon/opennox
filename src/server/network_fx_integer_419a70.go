package server

import (
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

// netFXTruncateSignedDWORD419A70 preserves the original startup FISTP
// signed-DWORD conversion before packet fields retain its low WORD/BYTE.
// Invalid operands produce integer-indefinite, whose low WORD/BYTE is zero.
func netFXTruncateSignedDWORD419A70(value float32) int32 {
	return legacycrt.TruncateSignedDWORD(value)
}

// X87TruncateSignedDWORD419A70 applies the stock startup FISTP conversion.
func X87TruncateSignedDWORD419A70(value float32) int32 {
	return netFXTruncateSignedDWORD419A70(value)
}

// netFXPointSignedDWORD419A70 preserves the original signed-DWORD endpoints
// used by both the ray packet fields and its viewport filter.
func netFXPointSignedDWORD419A70(pos types.Pointf) types.Point {
	return types.Point{
		X: int(netFXTruncateSignedDWORD419A70(pos.X)),
		Y: int(netFXTruncateSignedDWORD419A70(pos.Y)),
	}
}
