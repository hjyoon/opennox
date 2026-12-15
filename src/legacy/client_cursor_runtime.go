package legacy

import (
	"image"
	"strings"
	"sync/atomic"
	"unicode/utf16"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// InGameHUDHiddenOffset_6E0174 is the HUD visibility word relative to 005D4594.
const InGameHUDHiddenOffset_6E0174 = 0x6E0174 - 0x5D4594

const (
	cursorHighlightDepthOffset_6E0148  = 0x6E0148 - 0x5D4594 // GAME.EXE 0047733A stores the winning highlight depth.
	cursorSearchGlyphTypeOffset_6E014C = 0x6E014C - 0x5D4594 // 00476FBD caches the server type index for wizard target priority.
	cursorSearchPolypTypeOffset_6E015C = 0x6E015C - 0x5D4594 // 00477069 caches the client type index for the hover class exception.
	cursorTooltipTextOffset_6E0178     = 0x6E0178 - 0x5D4594 // 004776B0 uses this wide string buffer.
	cursorGlyphAccessTypeOffset_83C878 = 0x83C878 - 0x5D4594 // 0057B416 caches the client type index for the glyph interaction check.
	pickupGlyphTypeOffset_83C87C       = 0x83C87C - 0x5D4594 // 0057B466 caches the client type index for the pickup indicator.
	cursorSearchHalfExtent_476FA0      = 96                  // 00477000 and 00477016 form the world-space search bounds.
	cursorHoverClasses_4770C9          = object.MaskUnits | object.ClassTrigger | object.ClassImmobile | object.ClassPickup
)

// UpdateCursorTargets_476FA0 refreshes the two cursor targets from the current pointer position.
// GAME.EXE 00476FA0 is at PE32 file offset 0x76FA0.
func UpdateCursorTargets_476FA0() {
	UpdateCursorTargetsAt(GetClient().GetMousePos())
}

// UpdateCursorTargetsAt resolves the highlight and interaction at a screen point.
func UpdateCursorTargetsAt(screenPos image.Point) {
	if glyphTypeIndex := memmap.PtrUint32(0x5D4594, cursorSearchGlyphTypeOffset_6E014C); *glyphTypeIndex == 0 {
		*glyphTypeIndex = uint32(GetServer().S().Types.IndByID("Glyph"))
	}
	cli := GetClient()
	cursorWorld := ViewportScreenToWorld_473970(screenPos)
	SetCursorHighlight_6E0154(nil)
	SetCursorInteractionDrawable_6E0158(nil)
	*memmap.PtrUint32(0x5D4594, cursorHighlightDepthOffset_6E0148) = 0
	legacyWords.cursorInteractionDepth_6E0150 = 0
	searchBounds := image.Rect(cursorWorld.X-cursorSearchHalfExtent_476FA0, cursorWorld.Y-cursorSearchHalfExtent_476FA0,
		cursorWorld.X+cursorSearchHalfExtent_476FA0, cursorWorld.Y+cursorSearchHalfExtent_476FA0)
	cli.Cli().Objs.ForEachDrawableInRect_49AB00(searchBounds, func(candidate *client.Drawable) {
		considerCursorDrawable_477050(candidate, &cursorWorld)
	})
}

// GAME.EXE 00477050 (PE32 file offset 0x77050) ranks hit-tested candidates for highlighting and interaction separately.
func considerCursorDrawable_477050(candidate *client.Drawable, cursorWorld *image.Point) {
	polypTypeIndex := memmap.PtrUint32(0x5D4594, cursorSearchPolypTypeOffset_6E015C)
	if *polypTypeIndex == 0 {
		*polypTypeIndex = uint32(GetClient().Cli().Things.IndByID("Polyp"))
	}
	if candidate == nil || cursorWorld == nil || candidate == localPlayerDrawable_852980() {
		return
	}
	if candidate.Flags().Has(object.FlagDead) ||
		(candidate.HasEnchant(server.ENCHANT_INVISIBLE) && !localPlayerDrawable_852980().HasEnchant(server.ENCHANT_INFRAVISION)) {
		return
	}
	drawableClass, drawableSubclass := candidate.Class(), candidate.SubClass()
	if drawableClass.Has(object.ClassMonster) && drawableSubclass.AsMonster().Has(object.MonsterNoTarget) {
		return
	}
	if !drawableClass.HasAny(cursorHoverClasses_4770C9) && candidate.TypeIDVal != *polypTypeIndex {
		return
	}
	if !GetClient().DrawableInSight_4984B0(candidate) {
		return
	}
	// 004770F1 reads the class after the sight check. 0047711B reads it
	// again for the immobile and dead-monster checks after the player lookup.
	if candidate.Class().Has(object.ClassPlayer) {
		targetPlayer := lookupPlayerByNetCode417040(candidate.NetCode32)
		if targetPlayer == nil || targetPlayer.StatusFlags&server.PlayerStatusObserver != 0 {
			return
		}
	}
	drawableClass, drawableSubclass = candidate.Class(), candidate.SubClass()
	if (drawableClass.Has(object.ClassImmobile) && !drawableSubclass.AsOther().Has(object.OtherUseable)) ||
		(drawableClass.Has(object.ClassMonster) && candidate.AnimationState == uint32(things.MonsterAnimDead)) {
		return
	}
	if !cursorHitsDrawableProjection_477140(candidate, *cursorWorld) {
		return
	}

	// 0047731A adds elevation, world Y and lower height before storing to float32.
	groundDepth := float64(int16(candidate.Elevation)) + float64(int32(candidate.WorldPosition.Y))
	depth := legacycrt.Add53TowardZero(groundDepth, float64(candidate.ZSizeMin))
	candidateDepth := server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(depth))
	if highlightDepth := memmap.PtrUint32(0x5D4594, cursorHighlightDepthOffset_6E0148); candidateDepth > int32(*highlightDepth) {
		*highlightDepth = uint32(candidateDepth)
		SetCursorHighlight_6E0154(candidate)
	}
	if candidate == localPlayerDrawable_852980() || // 00477346 checks the current local drawable again.
		candidateDepth <= int32(legacyWords.cursorInteractionDepth_6E0150) ||
		!cursorGlyphInteractionAllowed_57B400(candidate) {
		return
	}
	localPlayer := LocalClientPlayer_853BB0()
	if localPlayer != nil && localPlayer.PlayerClass() == player.Wizard && candidate.TypeIDVal == memmap.Uint32(0x5D4594, cursorSearchGlyphTypeOffset_6E014C) {
		if CursorInteractionDrawable_6E0158() == nil {
			SetCursorInteractionDrawable_6E0158(candidate)
			legacyWords.cursorInteractionDepth_6E0150 = 0
		}
	} else {
		legacyWords.cursorInteractionDepth_6E0150 = legacyUint32(candidateDepth)
		SetCursorInteractionDrawable_6E0158(candidate)
	}
}

// GAME.EXE 00477140 (PE32 file offset 0x77140) begins the projected shape test in the hover callback.
func cursorHitsDrawableProjection_477140(drawable *client.Drawable, cursorWorld image.Point) bool {
	toInt := server.X87TruncateSignedDWORD419A70
	elevation := float64(int16(drawable.Elevation))
	centerX, groundY := int32(drawable.WorldPosition.X), float64(int32(drawable.WorldPosition.Y))
	cursorX, cursorY := int32(cursorWorld.X), int32(cursorWorld.Y)
	projectedY := func(collisionHeight float32) int32 {
		y := legacycrt.Add53TowardZero(groundY, -float64(collisionHeight))
		return toInt(legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(y, -elevation)))
	}
	topY, bottomY := projectedY(drawable.ZSizeMax), projectedY(drawable.ZSizeMin)
	switch drawable.Shape.Kind {
	case server.ShapeKindCircle:
		radius := drawable.Shape.Circle.Radius
		capY := bottomY
		if cursorY <= bottomY {
			if cursorY >= topY {
				horizontalRadius := toInt(radius)
				return cursorX > centerX-horizontalRadius && cursorX < centerX+horizontalRadius
			}
			capY = topY // GAME.EXE 004772D7 selects the upper cap.
		}
		radiusSquared := legacycrt.Float32TowardZero(float64(radius) * float64(radius)) // 0047729F.
		deltaX, deltaY := cursorX-centerX, cursorY-capY
		return deltaX*deltaX+deltaY*deltaY < toInt(radiusSquared)
	case server.ShapeKindBox:
		cursor := types.Pointf{X: legacycrt.Float32TowardZero(float64(cursorX)), Y: legacycrt.Float32TowardZero(float64(cursorY))}
		shapeOrigin := types.Pointf{X: legacycrt.Float32TowardZero(float64(centerX)), Y: legacycrt.Float32TowardZero(float64(bottomY))}
		if server.MapPointInBox57B850(&shapeOrigin, &drawable.Shape, &cursor) {
			return true
		}
		shapeOrigin.Y = legacycrt.Float32TowardZero(float64(topY))
		if server.MapPointInBox57B850(&shapeOrigin, &drawable.Shape, &cursor) {
			return true
		}
		box := &drawable.Shape.Box
		leftEdgeX, leftEdgeY := toInt(box.WestX), toInt(box.WestY)
		if cursorX > centerX+leftEdgeX && cursorX < centerX && cursorY > topY+leftEdgeY && cursorY < bottomY+leftEdgeY {
			return true
		}
		rightEdgeX, rightEdgeY := toInt(box.EastX), toInt(box.EastY)
		return cursorX >= centerX && cursorX < centerX+rightEdgeX && cursorY > topY+rightEdgeY && cursorY < bottomY+rightEdgeY
	default:
		return false
	}
}

func cursorTooltipBuffer_6E0178() *[256]uint16 {
	return memmap.PtrT[[256]uint16](0x5D4594, cursorTooltipTextOffset_6E0178)
}

// CursorTooltipUTF16_6E0178 views the current cursor tooltip before its terminator.
func CursorTooltipUTF16_6E0178() []uint16 {
	buffer := cursorTooltipBuffer_6E0178()
	return buffer[:alloc.StrLenS(buffer[:])]
}

// SetCursorTooltipUTF16_4776B0 copies up to 255 original WCHAR code units into
// the cursor tooltip buffer. GAME.EXE PE32 file offset 0x0776B0.
func SetCursorTooltipUTF16_4776B0(text *uint16) {
	buffer := cursorTooltipBuffer_6E0178()
	limit := len(buffer) - 1
	length := copy(buffer[:limit], alloc.String16UnitsN(text, limit))
	buffer[length] = 0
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

func cachedClientGlyphTypeIndex(offset uintptr) uint32 {
	cache := memmap.PtrUint32(0x5D4594, offset)
	if *cache == 0 {
		*cache = uint32(GetClient().Cli().Things.IndByID("Glyph"))
	}
	return *cache
}

// DrawablePickupAllowed_57B450 checks the local player's pickup indicator class mask.
// GAME.EXE 0057B450 is at PE32 file offset 0x17B450.
func DrawablePickupAllowed_57B450(drawable *client.Drawable) int {
	glyphTypeIndex := cachedClientGlyphTypeIndex(pickupGlyphTypeOffset_83C87C)
	if drawable == nil || *memmap.PtrPtr(0x852978, localPlayerDrawableOffset_852980) == nil {
		return 0
	}
	localPlayer := LocalClientPlayer_853BB0()
	if localPlayer == nil || (drawable.TypeIDVal == glyphTypeIndex && localPlayer.PlayerClass() != player.Wizard) {
		return 0
	}
	if cheatEquipAll.Load() {
		return 1
	}
	// The original x86 byte shift uses the low five bits of the class.
	playerClassBit := byte(1 << (localPlayer.PlayerClass() & 31))
	allowedClassMask := ItemAllowedClassMask_57B370(drawable.ObjClass, drawable.ObjSubClass, int(int32(drawable.TypeIDVal)))
	return bool2int(playerClassBit&allowedClassMask != 0)
}

var cheatEquipAll atomic.Bool

func CheatEquipAll(v bool) {
	cheatEquipAll.Store(v)
}

// Deprecated: Use DrawablePickupAllowed_57B450.
func Sub_57B450(drawable *client.Drawable) int {
	return DrawablePickupAllowed_57B450(drawable)
}

// GAME.EXE 0057B400 (PE32 file offset 0x17B400) permits only wizards to target a glyph for interaction.
func cursorGlyphInteractionAllowed_57B400(drawable *client.Drawable) bool {
	glyphTypeIndex := cachedClientGlyphTypeIndex(cursorGlyphAccessTypeOffset_83C878)
	localPlayer := LocalClientPlayer_853BB0()
	return localPlayer != nil && (drawable.TypeIDVal != glyphTypeIndex || localPlayer.PlayerClass() == player.Wizard)
}
