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

// InGameHUDHiddenOffset_6E0174 is the HUD visibility word relative to 005D4594.
const InGameHUDHiddenOffset_6E0174 = 1096672

const (
	cursorHighlightDepthOffset_6E0148 = 1096628
	cursorGlyphTypeOffset_6E014C      = 1096632
	cursorPolypTypeOffset_6E015C      = 1096648
)

func UpdateCursorTargets_476FA0() {
	UpdateCursorTargetsAt(GetClient().GetMousePos())
}

// UpdateCursorTargetsAt resolves the highlight and interaction at a screen point.
func UpdateCursorTargetsAt(screenPos image.Point) {
	if glyphType := memmap.PtrUint32(0x5D4594, cursorGlyphTypeOffset_6E014C); *glyphType == 0 {
		*glyphType = uint32(GetServer().S().Types.IndByID("Glyph"))
	}
	cli := GetClient()
	pos := ViewportScreenToWorld_473970(screenPos)
	SetCursorHighlight_6E0154(nil)
	SetCursorInteractionDrawable_6E0158(nil)
	*memmap.PtrUint32(0x5D4594, cursorHighlightDepthOffset_6E0148) = 0
	legacyWords.interactionDepth_6E0150 = 0
	bounds := image.Rect(pos.X-96, pos.Y-96, pos.X+96, pos.Y+96)
	cli.Cli().Objs.ForEachDrawableInRect_49AB00(bounds, func(dr *client.Drawable) {
		considerCursorDrawable_477050(dr, &pos)
	})
}

func considerCursorDrawable_477050(dr *client.Drawable, mouse *image.Point) {
	polyp := memmap.PtrUint32(0x5D4594, cursorPolypTypeOffset_6E015C)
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
	if (class&0x400000 != 0 && subclass&0x80 == 0) || (class&2 != 0 && dr.AnimationState == 10) {
		return
	}
	if !cursorHoverContains(dr, *mouse) {
		return
	}

	depth := server.X87TruncateSignedDWORD419A70(float32(int16(dr.ZVal)) + float32(dr.PosVec.Y) + dr.ZSizeMin)
	if highlightDepth := memmap.PtrUint32(0x5D4594, cursorHighlightDepthOffset_6E0148); depth > int32(*highlightDepth) {
		*highlightDepth = uint32(depth)
		SetCursorHighlight_6E0154(dr)
	}
	if depth <= int32(legacyWords.interactionDepth_6E0150) ||
		!clientGlyphAccess(dr) {
		return
	}
	info := LocalClientPlayer_853BB0()
	if info != nil && info.PlayerClass() == player.Wizard && dr.TypeIDVal == *memmap.PtrUint32(0x5D4594, cursorGlyphTypeOffset_6E014C) {
		if CursorInteractionDrawable_6E0158() == nil {
			SetCursorInteractionDrawable_6E0158(dr)
			legacyWords.interactionDepth_6E0150 = 0
		}
	} else {
		legacyWords.interactionDepth_6E0150 = legacyUint32(depth)
		SetCursorInteractionDrawable_6E0158(dr)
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

func cursorTooltipBuffer_6E0178() *[256]uint16 {
	return memmap.PtrT[[256]uint16](0x5D4594, 1096676)
}

// SetCursorTooltip_4776B0 sets the text displayed beside the cursor.
func SetCursorTooltip_4776B0(text string) {
	text, _, _ = strings.Cut(text, "\x00")
	dst := cursorTooltipBuffer_6E0178()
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
	playerInfo := LocalClientPlayer_853BB0()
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
	p := LocalClientPlayer_853BB0()
	return p != nil && (drawable.TypeIDVal != glyph || p.PlayerClass() == player.Wizard)
}

func setCursorTooltipWide(text *uint16) {
	dst := cursorTooltipBuffer_6E0178()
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
