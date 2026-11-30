package legacy

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type Nox_screenParticle struct {
	Draw_fnc unsafe.Pointer      // 0, 0, func(unsafe.Pointer, *Nox_screenParticle) int
	Field_4  uint32              // 1, 4
	Field_8  uint32              // 2, 8
	Field_12 uint32              // 3, 12, color
	Field_16 uint32              // 4, 16, vx
	Field_20 uint32              // 5, 20, vy
	Field_24 uint32              // 6, 24, x
	Field_28 uint32              // 7, 28, y
	Field_32 uint32              // 8, 32
	Field_36 uint32              // 9, 36
	Field_40 [4]byte             // 10, 40
	Field_44 *Nox_screenParticle // 11, 44, next
	Field_48 *Nox_screenParticle // 12, 48, prev
}

var screenParticles, _ = alloc.New(struct {
	allocator  unsafe.Pointer
	head, tail *Nox_screenParticle
}{})

func Get_nox_alloc_screenParticles_806044() unsafe.Pointer {
	return screenParticles.allocator
}

func Set_nox_alloc_screenParticles_806044(pool unsafe.Pointer) {
	screenParticles.allocator = pool
}

func Set_nox_screenParticles_head(value unsafe.Pointer) {
	screenParticles.head = (*Nox_screenParticle)(value)
}

func Set_dword_5d4594_806052(value unsafe.Pointer) {
	screenParticles.tail = (*Nox_screenParticle)(value)
}

func Nox_client_screenParticlesDraw_431720(vp *noxrender.Viewport) { drawScreenParticles(vp) }

func Nox_client_newScreenParticle_431540(color, x, y, vx, vy, accel, radius, interval, mode, flags int) {
	newScreenParticle(int32(color), int32(x), int32(y), int32(vx), int32(vy), int32(accel),
		byte(radius), byte(interval), byte(mode), byte(flags))
}

var screenParticleColors = [...][2]uintptr{
	{806016, 806036},
	{806028, 806004},
	{806032, 806040},
	{806020, 806012},
	{806008, 806024},
}

func newScreenParticle(color, x, y, vx, vy, accel int32, radius, interval, mode, flags byte) *Nox_screenParticle {
	pool := alloc.AsClass(screenParticles.allocator)
	if pool == nil || color < 0 || int(color) >= len(screenParticleColors) {
		return nil
	}
	p := (*Nox_screenParticle)(pool.NewObject())
	if p == nil {
		p = screenParticles.tail
		if p == nil {
			return nil
		}
		unlinkScreenParticle(p)
	}
	palette := screenParticleColors[color]
	p.Field_4 = uint32(color)
	p.Field_8 = uint32(*memmap.PtrUint32(0x5D4594, palette[0]))
	p.Field_12 = uint32(*memmap.PtrUint32(0x5D4594, palette[1]))
	p.Field_16, p.Field_20 = uint32(vx)<<16, uint32(vy)<<16
	p.Field_24, p.Field_28 = uint32(x)<<16, uint32(y)<<16
	p.Field_32 = p.Field_32&^0xff | uint32(byte(flags))
	p.Field_36 = uint32(accel) << 16
	p.Field_40 = [4]uint8{uint8(radius), uint8(interval), uint8(mode), uint8(interval)}
	p.Draw_fnc = screenParticleDrawIdentity
	addScreenParticle(p)
	if p.Field_36 == 0 && p.Field_40[1] == 0 {
		p.Field_40[1], p.Field_40[2], p.Field_40[3] = 3, 2, 3
	}
	return p
}

func addScreenParticle(p *Nox_screenParticle) {
	head := screenParticles.head
	p.Field_44, p.Field_48 = head, nil
	if head != nil {
		head.Field_48 = p
	} else {
		screenParticles.tail = p
	}
	screenParticles.head = p
}

func unlinkScreenParticle(p *Nox_screenParticle) {
	next, prev := p.Field_44, p.Field_48
	if p == screenParticles.tail {
		screenParticles.tail = prev
	}
	if next != nil {
		next.Field_48 = prev
	}
	if prev != nil {
		prev.Field_44 = next
	} else {
		screenParticles.head = next
	}
}

func freeScreenParticle(p *Nox_screenParticle) {
	unlinkScreenParticle(p)
	alloc.AsClass(screenParticles.allocator).FreeObjectFirst(unsafe.Pointer(p))
}

func drawScreenParticles(vp *noxrender.Viewport) {
	if vp == nil {
		return
	}
	setLegacyViewBounds(int32(vp.Screen.Min.X), int32(vp.Screen.Min.Y), int32(vp.Screen.Max.X), int32(vp.Screen.Max.Y))
	for p := screenParticles.head; p != nil; {
		GetClient().Cli().GUI.ValYYY = 1
		// The draw callback can release or recycle the current particle.
		next := p.Field_44
		if p.Draw_fnc == screenParticleDrawIdentity {
			drawScreenParticle(vp, p)
		} else {
			callForeignScreenParticle(p.Draw_fnc, vp, p)
		}
		p = next
	}
}

func drawScreenParticle(vp *noxrender.Viewport, p *Nox_screenParticle) int32 {
	x, y := int32(p.Field_24>>16), int32(p.Field_28>>16)
	if x <= 0 || y <= 0 || int(x) >= vp.Size.X || int(y) >= vp.Size.Y {
		freeScreenParticle(p)
		return 0
	}
	pos := image.Pt(int(x), int(y))
	r := GetClient().R2()
	r.DrawGlow(pos, noxcolor.RGBA5551(p.Field_8), int(p.Field_40[0]), int(int8(p.Field_40[0])))
	r.Data().SetColor2(noxcolor.RGBA5551(p.Field_12))
	r.DrawPoint(pos, int(p.Field_40[0]>>1), r.Data().Color2())

	p.Field_20 += p.Field_36
	if p.Field_40[1] != 0 {
		p.Field_40[1]--
		if p.Field_40[1] == 0 {
			if p.Field_40[2] == 1 {
				p.Field_40[0]++
				if p.Field_40[0] >= 4 {
					p.Field_40[2] = 2
				}
			} else {
				p.Field_40[0]--
				if p.Field_40[0] == 0 {
					freeScreenParticle(p)
					return 0
				}
			}
			p.Field_40[1] = p.Field_40[3]
		}
	}

	if byte(p.Field_32) == 1 && commonRandomIntMinMax(0, 10) >= 8 {
		interval := byte(commonRandomIntMinMax(3, 5))
		radius := byte(commonRandomIntMinMax(2, 3))
		dx := int32(commonRandomIntMinMax(-2, 2))
		newScreenParticle(int32(p.Field_4), x+dx, y, 0, 0, 1, radius, interval, 2, 2)
	}
	p.Field_24 += p.Field_16
	p.Field_28 += p.Field_20
	return 1
}
