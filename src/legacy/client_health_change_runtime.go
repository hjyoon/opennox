package legacy

import (
	"image"
	"strconv"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type clientHealthChange struct {
	drawableID uint32 // PE32 +0x00. Drawable network code.
	delta      int16  // PE32 +0x04. Signed health change.
	_          uint16
	inputTick  uint32              // PE32 +0x08. Input tick captured at 0049A679.
	next       *clientHealthChange // PE32 +0x0C.
	prev       *clientHealthChange // PE32 +0x10.
}

func Nox_xxx_allocArrayHealthChanges_49A5F0() int {
	pool := alloc.NewClass("HealthChange", unsafe.Sizeof(clientHealthChange{}), 32)
	clientDisplayStorageNative.healthChangeAlloc = pool.UPtr()
	if pool == nil {
		return 0
	}
	clientDisplayStorageNative.healthChangeFont = GetClient().R2().GetFonts().FontPtrByName("numbers")
	return 1
}

func resetHealthChanges() {
	alloc.AsClass(clientDisplayStorageNative.healthChangeAlloc).FreeAllObjects()
	clientDisplayStorageNative.healthChangeHead = nil
}

func addHealthChange(code uint32, delta int16) *clientHealthChange {
	pool := alloc.AsClass(clientDisplayStorageNative.healthChangeAlloc)
	change := (*clientHealthChange)(pool.NewObject())
	if change == nil {
		return nil
	}
	change.drawableID, change.delta = code, delta
	change.inputTick = uint32(GetClient().GetInputSeq())
	change.next, change.prev = healthChangeHead(), nil
	if change.next != nil {
		change.next.prev = change
	}
	clientDisplayStorageNative.healthChangeHead = unsafe.Pointer(change)
	return change.next
}

func healthChangeHead() *clientHealthChange {
	return (*clientHealthChange)(clientDisplayStorageNative.healthChangeHead)
}

func drawHealthChanges(view *noxrender.Viewport, drawable *client.Drawable) {
	inputTick := uint32(GetClient().GetInputSeq())
	damageColor := uint32(clientRenderColors.yellow)
	if drawable.C() == *memmap.PtrPtr(0x852978, 8) {
		const localPlayerDamageColorOffset_85B7A8 = 940
		damageColor = memmap.Uint32(0x85B3FC, localPlayerDamageColorOffset_85B7A8)
	}
	for change := healthChangeHead(); change != nil; {
		next := change.next
		age := inputTick - change.inputTick
		if age > 30 {
			releaseHealthChange(change)
		} else if change.drawableID == drawable.NetCode32 {
			point := view.ToScreenPos(drawable.Pos())
			// GAME.EXE 0049A746 uses the low DWORD of the signed QWORD truncation.
			height := legacycrt.TruncateSignedQWORDLow(float64(drawable.ZSizeMax))
			point.Y -= int(2*age) + int(int16(drawable.Elevation)) + int(height)
			drawHealthChangeNumber(point, change, damageColor)
		}
		change = next
	}
}

var healthChangeOutline = [...]image.Point{{X: -1, Y: -1}, {X: -1, Y: 1}, {X: 1, Y: -1}, {X: 1, Y: 1}}

func drawHealthChangeNumber(point image.Point, change *clientHealthChange, damageColor uint32) {
	value := int(change.delta)
	if value < 0 {
		value = -value
	}
	text := strconv.Itoa(value)
	r := GetClient().R2()
	font := r.GetFonts().AsFont(clientDisplayStorageNative.healthChangeFont)
	size := r.GetStringSizeWrapped(font, text, 0)
	point.X = int(int32(point.X) - int32(size.X)/2)
	draw := func(at image.Point) {
		font := r.GetFonts().AsFont(clientDisplayStorageNative.healthChangeFont)
		r.DrawString(font, text, image.Pt(int(int32(at.X)), int(int32(at.Y))))
	}
	r.Data().SetTextColorPacked(clientRenderColors.black)
	for _, offset := range healthChangeOutline {
		draw(point.Add(offset))
	}
	// GAME.EXE 0049A82A checks the live delta after drawing all four shadows.
	color := damageColor
	if change.delta > 0 {
		color = worldWordStorage.clientHighlightColor_853BAC
	}
	r.Data().SetTextColorPacked(color)
	draw(point)
}

func releaseHealthChange(change *clientHealthChange) {
	if change.prev != nil {
		change.prev.next = change.next
	} else {
		clientDisplayStorageNative.healthChangeHead = unsafe.Pointer(change.next)
	}
	if change.next != nil {
		change.next.prev = change.prev
	}
	alloc.AsClass(clientDisplayStorageNative.healthChangeAlloc).FreeObjectFirst(unsafe.Pointer(change))
}

func FreeHealthChangeIndicators_49A8C0() {
	alloc.AsClass(clientDisplayStorageNative.healthChangeAlloc).Free()
	clientDisplayStorageNative.healthChangeAlloc, clientDisplayStorageNative.healthChangeHead, clientDisplayStorageNative.healthChangeFont = nil, nil, nil
}

// HealthChangeForDrawable reports the newest live damage-number event for a
// client drawable. It is read-only and is also used by gameplay E2E checks to
// verify that a server health delta reached the actual client display list.
func HealthChangeForDrawable(drawableID uint32) (int16, bool) {
	for entry := healthChangeHead(); entry != nil; entry = entry.next {
		if uint32(entry.drawableID) == drawableID {
			return int16(entry.delta), true
		}
	}
	return 0, false
}

func ResetHealthChangeIndicators_49A630() { resetHealthChanges() }

func DrawHealthChangeIndicators_49A6A0(view *noxrender.Viewport, drawable *client.Drawable) {
	drawHealthChanges(view, drawable)
}
