package legacy

import (
	"image"
	"strings"
	"sync/atomic"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_clientEnumHover_476FA0() {
	if glyph := memmap.PtrUint32(0x5D4594, 1096632); *glyph == 0 {
		*glyph = uint32(GetServer().S().Types.IndByID("Glyph"))
	}
	cli := GetClient()
	pos := Sub_473970(cli.GetMousePos())
	Set_dword_5d4594_1096640(nil)
	Set_nox_client_spriteUnderCursorXxx_1096644(nil)
	*memmap.PtrUint32(0x5D4594, 1096628) = 0
	legacyWords.dword_5d4594_1096636 = 0
	bounds := image.Rect(pos.X-96, pos.Y-96, pos.X+96, pos.Y+96)
	cli.Cli().Objs.EachInRect(bounds, func(dr *client.Drawable) {
		clientOnCursorHover(dr, &pos)
	})
}

func clientOnCursorHover(dr *client.Drawable, mouse *image.Point) {
	polyp := memmap.PtrUint32(0x5D4594, 1096648)
	if *polyp == 0 {
		*polyp = uint32(GetClient().Cli().Things.IndByID("Polyp"))
	}
	local := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	if dr == nil || mouse == nil || dr == local {
		return
	}
	if dr.ObjFlags&0x8000 != 0 || (dr.HasEnchant(0) && !local.HasEnchant(21)) {
		return
	}
	class, subclass := dr.ObjClass, dr.ObjSubClass
	if class&2 != 0 && subclass&0x4000 != 0 {
		return
	}
	if class&0x80400206 == 0 && dr.TypeIDVal != *polyp {
		return
	}
	if !GetClient().DrawableInSight_4984B0(dr) {
		return
	}
	if class&4 != 0 {
		info := lookupPlayerByNetCode417040(dr.NetCode32)
		if info == nil || info.StatusFlags&1 != 0 {
			return
		}
	}
	if (class&0x400000 != 0 && subclass&0x80 == 0) || (class&2 != 0 && dr.AnimInd == 10) {
		return
	}
	if !cursorHoverContains(dr, *mouse) {
		return
	}

	depth := server.X87TruncateSignedDWORD419A70(float32(int16(dr.ZVal)) + float32(dr.PosVec.Y) + dr.ZSizeMin)
	if top := memmap.PtrUint32(0x5D4594, 1096628); depth > int32(*top) {
		*top = uint32(depth)
		Set_dword_5d4594_1096640(dr)
	}
	if depth <= int32(legacyWords.dword_5d4594_1096636) ||
		!clientGlyphAccess(dr) {
		return
	}
	info := Get_dword_8531A0_2576()
	if info != nil && info.PlayerClass() == player.Wizard && dr.TypeIDVal == *memmap.PtrUint32(0x5D4594, 1096632) {
		if Get_nox_client_spriteUnderCursorXxx_1096644() == nil {
			Set_nox_client_spriteUnderCursorXxx_1096644(dr)
			legacyWords.dword_5d4594_1096636 = 0
		}
	} else {
		legacyWords.dword_5d4594_1096636 = legacyUint32(depth)
		Set_nox_client_spriteUnderCursorXxx_1096644(dr)
	}
}

func cursorHoverContains(dr *client.Drawable, mouse image.Point) bool {
	toInt := server.X87TruncateSignedDWORD419A70
	z := float32(int16(dr.ZVal))
	cx, cy := int32(dr.PosVec.X), float32(dr.PosVec.Y)
	x, y := int32(mouse.X), int32(mouse.Y)
	lower := toInt(cy - dr.ZSizeMax - z)
	upper := toInt(cy - dr.ZSizeMin - z)
	switch dr.Shape.Kind {
	case server.ShapeKindCircle:
		r := dr.Shape.Circle.R
		radius := toInt(r)
		if y >= lower && y <= upper {
			return x > cx-radius && x < cx+radius
		}
		dx, dy := x-cx, y-upper
		return dx*dx+dy*dy < toInt(r*r)
	case server.ShapeKindBox:
		cursor := types.Pointf{X: float32(x), Y: float32(y)}
		origin := types.Pointf{X: float32(dr.PosVec.X), Y: float32(upper)}
		if server.MapPointInBox57B850(&origin, &dr.Shape, &cursor) {
			return true
		}
		origin.Y = float32(lower)
		if server.MapPointInBox57B850(&origin, &dr.Shape, &cursor) {
			return true
		}
		box := &dr.Shape.Box
		left, leftY := toInt(box.LeftBottom2), toInt(box.LeftTop2)
		if x > cx+left && x < cx && y > lower+leftY && y < upper+leftY {
			return true
		}
		right, rightY := toInt(box.RightTop), toInt(box.RightBottom)
		return x >= cx && x < cx+right && y > lower+rightY && y < upper+rightY
	default:
		return false
	}
}

func cursorTooltipBuffer() *[256]uint16 {
	return memmap.PtrT[[256]uint16](0x5D4594, 1096676)
}

// SetCursorTooltip_4776B0 sets the text displayed beside the cursor.
func SetCursorTooltip_4776B0(text string) {
	text, _, _ = strings.Cut(text, "\x00")
	dst := cursorTooltipBuffer()
	count := copy(dst[:len(dst)-1], utf16.Encode([]rune(text)))
	dst[count] = 0
}

// Deprecated: Use SetCursorTooltip_4776B0.
func Nox_xxx_cursorSetTooltip_4776B0(text string) {
	SetCursorTooltip_4776B0(text)
}

func clientGlyphType57B400(offset uintptr) uint32 {
	cache := memmap.PtrUint32(0x5D4594, offset)
	if *cache == 0 {
		*cache = uint32(GetClient().Cli().Things.IndByID("Glyph"))
	}
	return *cache
}

// DrawablePickupAllowed_57B450 reports whether the local player can pick up the drawable.
func DrawablePickupAllowed_57B450(drawable *client.Drawable) int {
	glyph := clientGlyphType57B400(2523880)
	if drawable == nil || *memmap.PtrPtr(0x852978, 8) == nil {
		return 0
	}
	playerInfo := Get_dword_8531A0_2576()
	if playerInfo == nil || (drawable.TypeIDVal == glyph && playerInfo.PlayerClass() != player.Wizard) {
		return 0
	}
	if cheatEquipAll.Load() {
		return 1
	}
	// The original x86 byte shift uses the low five bits of the class.
	classBit := byte(1 << (playerInfo.PlayerClass() & 31))
	allowed := ItemAllowedClassMask_57B370(drawable.ObjClass, drawable.ObjSubClass, int(int32(drawable.TypeIDVal)))
	return bool2int(classBit&allowed != 0)
}

var cheatEquipAll atomic.Bool

func CheatEquipAll(v bool) {
	cheatEquipAll.Store(v)
}

// Deprecated: Use DrawablePickupAllowed_57B450.
func Sub_57B450(drawable *client.Drawable) int {
	return DrawablePickupAllowed_57B450(drawable)
}

func clientGlyphAccess(drawable *client.Drawable) bool {
	glyph := clientGlyphType57B400(2523876)
	p := Get_dword_8531A0_2576()
	return p != nil && (drawable.TypeIDVal != glyph || p.PlayerClass() == player.Wizard)
}

func setCursorTooltipWide(text *uint16) {
	dst := cursorTooltipBuffer()
	if text == nil {
		dst[0] = 0
		return
	}
	for i := range len(dst) - 1 {
		word := *(*uint16)(unsafe.Add(unsafe.Pointer(text), i*2))
		dst[i] = word
		if word == 0 {
			return
		}
	}
	dst[len(dst)-1] = 0
}
