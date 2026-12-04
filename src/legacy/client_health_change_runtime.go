package legacy

import (
	"image"
	"strconv"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type clientHealthChange struct {
	drawableID uint32
	delta      int16
	_          uint16
	frame      uint32
	next, prev *clientHealthChange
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
	change.frame = uint32(GetClient().GetInputSeq())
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
	frame := uint32(GetClient().GetInputSeq())
	damageColor := uint32(clientRenderColors.yellow)
	if drawable.C() == *memmap.PtrPtr(0x852978, 8) {
		damageColor = memmap.Uint32(0x85B3FC, 940)
	}
	for change := healthChangeHead(); change != nil; {
		next := change.next
		age := frame - uint32(change.frame)
		if age > 30 {
			releaseHealthChange(change)
		} else if change.drawableID == drawable.NetCode32 {
			point := view.ToScreenPos(drawable.Pos())
			point.Y -= int(2*age) + int(int16(drawable.ZVal)) + int(int32(drawable.ZSizeMax))
			point = image.Pt(int(int32(point.X)), int(int32(point.Y)))
			value := int(change.delta)
			color := damageColor
			if value > 0 {
				color = uint32(worldWordStorage.clientHighlightColor_853BAC)
			}
			if value < 0 {
				value = -value
			}
			drawHealthChangeNumber(point, strconv.Itoa(value), color)
		}
		change = next
	}
}

var healthChangeOutline = [...]image.Point{{X: -1, Y: -1}, {X: -1, Y: 1}, {X: 1, Y: -1}, {X: 1, Y: 1}}

func drawHealthChangeNumber(point image.Point, text string, color uint32) {
	r := GetClient().R2()
	font := r.GetFonts().AsFont(clientDisplayStorageNative.healthChangeFont)
	point.X -= r.GetStringSizeWrapped(font, text, 0).X / 2
	r.Data().SetTextColor(noxcolor.RGBA5551(clientRenderColors.black))
	for _, offset := range healthChangeOutline {
		r.DrawString(font, text, point.Add(offset))
	}
	r.Data().SetTextColor(noxcolor.RGBA5551(color))
	r.DrawString(font, text, point)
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

func Sub_49A8C0() {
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

func Sub_49A630() { resetHealthChanges() }

func Sub_49A6A0(view *noxrender.Viewport, drawable *client.Drawable) {
	drawHealthChanges(view, drawable)
}
