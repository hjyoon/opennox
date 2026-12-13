//go:build cgo

package legacy

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"math"
	"reflect"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
	"github.com/opennox/opennox/v1/server"
)

func game3TestDrawable(t *testing.T) *client.Drawable {
	t.Helper()
	p := cfixture.Game3Alloc(unsafe.Sizeof(client.Drawable{}))
	if p == nil {
		t.Fatal("C allocation failed")
	}
	t.Cleanup(func() {
		if !cfixture.Game3Guards(p, unsafe.Sizeof(client.Drawable{})) {
			t.Error("native drawable canary changed")
		}
		cfixture.Game3Free(p)
	})
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(p) <= math.MaxUint32 {
		t.Fatalf("C drawable must exercise a full native address: %p", p)
	}
	return (*client.Drawable)(p)
}
func game3TestSnapshot(d *client.Drawable) []byte {
	return append([]byte(nil), unsafe.Slice((*byte)(d.C()), int(unsafe.Sizeof(*d)))...)
}
func mapObjectTestServices(t *testing.T, raw []byte, d *client.Drawable, fail bool) (clientMapObjectServices, *int) {
	t.Helper()
	cursor := new(int)
	h := clientMapObjectServices{
		transferBytes: func(p []byte) {
			if *cursor+len(p) > len(raw) {
				panic("bounded input exhausted")
			}
			copy(p, raw[*cursor:*cursor+len(p)])
			*cursor += len(p)
		},
		skipBytes: func(n int32) {
			next := *cursor + int(n)
			if next < 0 || next > len(raw) {
				panic("bounded seek outside literal input")
			}
			*cursor = next
		},
		loadDrawable: func(id int32, p image.Point) *client.Drawable {
			if fail {
				return nil
			}
			d.TypeIDVal = uint32(id)
			d.WorldPosition = p
			return d
		},
		typeIndexByName: func(string) uint32 { return 999 }, linkTeam: func(*client.Drawable) {}, truncatePosition: server.X87TruncateSignedDWORD419A70,
		readOnly: func() bool { return false }, markLoadError: func() {},
	}
	return h, cursor
}

func TestGame3SpecialObjectDataGoAndCABI(t *testing.T) {
	oldFactory := clientMapObjectServicesFactory
	t.Cleanup(func() { clientMapObjectServicesFactory = oldFactory })
	for _, tc := range []struct {
		name     string
		raw      []byte
		readOnly bool
		want     int32
	}{
		{"empty", []byte{1, 0, 0, 0}, true, 1},
		{"newer-version", []byte{2, 0}, true, 0},
		{"read-write", []byte{1, 0}, false, 0},
		{"unknown-type", []byte{1, 0, 7, 0, 3, 0, 0, 0}, true, 0},
		{"skip-server-object", []byte{1, 0, 2, 0, 3, 0, 0, 0, 100, 110, 120, 0, 0}, true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, cursor := mapObjectTestServices(t, tc.raw, nil, false)
			h.readOnly = func() bool { return tc.readOnly }
			h.readAligned = h.transferBytes
			h.typeIndexForCode = func(id uint16) uint16 {
				if id == 2 {
					return 19
				}
				return 0
			}
			h.typeByIndex = func(uint16) *client.ObjectType { return nil }
			clientMapObjectServicesFactory = func() clientMapObjectServices { return h }

			got := Nox_client_mapSpecialRWObjectData_4AC610()
			if got != tc.want || *cursor != len(tc.raw) {
				t.Fatalf("Go result = %d, read %d/%d bytes, want result %d", got, *cursor, len(tc.raw), tc.want)
			}
			*cursor = 0
			got = int32(ccall.CallIntVoid(Get_nox_client_mapSpecialRWObjectData_4AC610()))
			if got != tc.want || *cursor != len(tc.raw) {
				t.Fatalf("C result = %d, read %d/%d bytes, want result %d", got, *cursor, len(tc.raw), tc.want)
			}
		})
	}
}

func game3TestMapRecord(version uint16, withFlags bool) []byte {
	var b bytes.Buffer
	put := func(v any) {
		if err := binary.Write(&b, binary.LittleEndian, v); err != nil {
			panic(err)
		}
	}
	put(version)
	put(uint32(0xe1234567))
	put(uint32(0x01020408))
	put(float32(-4))
	put(float32(22))
	if version < 61 {
		put(byte(0))
		put(byte(7))
		put(byte(0xfe))
		put(uint32(0xabababab))
		put(uint16(2))
		put([8]byte{1, 2, 3, 4, 5, 6, 7, 8})
		put(uint32(0x8000005e))
		return b.Bytes()
	}
	if !withFlags {
		put(byte(0))
		return b.Bytes()
	}
	put(byte(1))
	put(uint32(0x01020408))
	put(byte(3))
	put([3]byte{'a', 0, 'z'})
	put(byte(7))
	put(byte(0xfe))
	put(uint16(2))
	put([8]byte{1, 2, 3, 4, 5, 6, 7, 8})
	put(uint32(0x8000005e))
	if version >= 63 {
		put(uint16(0x1020))
		put(uint32(3))
		put([3]byte{8, 9, 10})
		put(uint32(0x40404040))
	}
	if version >= 64 {
		put(uint32(0x50505050))
	}
	return b.Bytes()
}

func TestGame3MapSpriteCABIAndRetainedCurrentC(t *testing.T) {
	layout := cfixture.Game3DrawLayouts()
	align := unsafe.Alignof(client.Drawable{})
	prefix := (unsafe.Offsetof(client.Drawable{}.EffectDirectionWord) + 4 + align - 1) &^ (align - 1)
	// Go appends a private client handle after the exact native C prefix.
	if layout[0] != prefix || unsafe.Sizeof(client.Drawable{}) != prefix+unsafe.Sizeof(uintptr(0)) || layout[1] != unsafe.Sizeof(server.EquipmentData{}) || layout[2] != unsafe.Offsetof(server.EquipmentData{}.ModifierEffects) || layout[3] != unsafe.Offsetof(client.Drawable{}.Union) {
		t.Fatalf("actual native C/Go layout mismatch: %v", layout)
	}
	oldFlags := noxflags.GetGame()
	noxflags.ResetGame()
	noxflags.SetGame(1)
	defer func() { noxflags.ResetGame(); noxflags.SetGame(oldFlags) }()
	oldFactory := clientMapObjectServicesFactory
	defer func() { clientMapObjectServicesFactory = oldFactory }()
	for _, version := range []uint16{5, 61, 62, 63, 64} {
		for _, withFlags := range []bool{false, true} {
			if version == 5 && !withFlags {
				continue
			}
			for _, fail := range []bool{false, true} {
				t.Run(fmt.Sprintf("%d/flags%t/nil%t", version, withFlags, fail), func(t *testing.T) {
					reference, actual := game3TestDrawable(t), game3TestDrawable(t)
					for _, d := range []*client.Drawable{reference, actual} {
						d.ObjFlags = object.Flags(0xfedcba98)
						d.XStatusFlags = 0x102030ff
						d.TeamVal.NextMemberPE32 = 0xaabbccdd
						d.TeamVal.ID = 11
					}
					raw := game3TestMapRecord(version, withFlags)
					before := append([]byte(nil), raw...)
					ref, refCount, refCursor := cfixture.Game3ReferenceMapSprite(raw, reference, 17, 40, fail)
					hooks, cursor := mapObjectTestServices(t, raw, actual, fail)
					clientMapObjectServicesFactory = func() clientMapObjectServices { return hooks }
					got, count := cfixture.Game3PublicMapSprite(17, 40)
					if (got == nil) != (ref == nil) || count != refCount || *cursor != refCursor || !bytes.Equal(game3TestSnapshot(actual), game3TestSnapshot(reference)) {
						t.Fatalf("native public entry differs from preserved C: count=%d/%d cursor=%d/%d", count, refCount, *cursor, refCursor)
					}
					if !bytes.Equal(raw, before) {
						t.Fatal("wire input changed")
					}
					if !fail && (got != actual || got.NetCode32 != 0xe1234567 || got.WorldPosition != image.Pt(-4, 22)) {
						t.Fatalf("full pointer/WORD-DWORD coordinates: %p %+v", got, actual.WorldPosition)
					}
				})
			}
		}
	}
	runtime.GC()
}

func TestGame3MapLightAndFullModifierPointers(t *testing.T) {
	oldFlags := noxflags.GetGame()
	noxflags.ResetGame()
	noxflags.SetGame(1)
	defer func() { noxflags.ResetGame(); noxflags.SetGame(oldFlags) }()
	oldFactory := clientMapObjectServicesFactory
	defer func() { clientMapObjectServicesFactory = oldFactory }()
	t.Run("native-four-modifier-slots", func(t *testing.T) {
		d := game3TestDrawable(t)
		raw := append([]byte{42, 0}, game3TestMapRecord(61, false)...)
		for _, s := range []string{"one", "two\x00ignored", "three", "four"} {
			raw = append(raw, byte(len(s)))
			raw = append(raw, []byte(s)...)
		}
		owners := []*server.ModifierEff{{}, {}, {}, {}}
		var pins runtime.Pinner
		for _, p := range owners {
			pins.Pin(p)
		}
		data := (*client.DrawableUnionItem)(unsafe.Pointer(&d.Union))
		defer func() {
			data.EffectivenessModifier = nil
			data.MaterialModifier = nil
			data.FirstEnchantment = nil
			data.SecondEnchantment = nil
			pins.Unpin()
		}()
		h, cursor := mapObjectTestServices(t, raw, d, false)
		names := []string{}
		h.findModifier = func(name string) unsafe.Pointer {
			names = append(names, name)
			return unsafe.Pointer(owners[len(names)-1])
		}
		clientMapObjectServicesFactory = func() clientMapObjectServices { return h }
		got := cfixture.Game3PublicLoad(17, 2)
		if int(got) != len(raw) || *cursor != len(raw) || !reflect.DeepEqual(names, []string{"one", "two", "three", "four"}) {
			t.Fatalf("exact stream/C-name boundary %d/%d %v", got, *cursor, names)
		}
		runtime.GC()
		for i, p := range owners {
			if cfixture.Game3ItemModifier(d, i) != unsafe.Pointer(p) {
				t.Fatalf("modifier %d truncated/lost", i)
			}
		}
		if data.CurrentCharges != -1 || data.MaxCharges != -1 {
			t.Fatal("native trailing WORD defaults")
		}
	})
	t.Run("fixed140-light-native-RGB", func(t *testing.T) {
		d := game3TestDrawable(t)
		raw := append([]byte{42, 0}, game3TestMapRecord(61, false)...)
		var light [140]byte
		for i := range light {
			light[i] = byte(13*i + 5)
		}
		binary.LittleEndian.PutUint32(light[16:], 0xffffffff)
		binary.LittleEndian.PutUint32(light[20:], 0x7fffffff)
		binary.LittleEndian.PutUint32(light[24:], 0x80000000)
		spans := [][2]int{{0, 4}, {4, 4}, {8, 4}, {12, 4}, {16, 12}, {28, 2}, {30, 2}, {32, 4}, {40, 2}, {42, 48}, {90, 16}, {106, 16}, {122, 2}, {124, 2}, {126, 2}, {128, 4}, {134, 2}, {136, 2}, {138, 1}, {36, 4}}
		for _, s := range spans {
			raw = append(raw, light[s[0]:s[0]+s[1]]...)
		}
		h, cursor := mapObjectTestServices(t, raw, d, false)
		clientMapObjectServicesFactory = func() clientMapObjectServices { return h }
		n := cfixture.Game3PublicLoad(17, 1)
		if int(n) != len(raw) || *cursor != len(raw) || d.LightColor.R != -1 || d.LightColor.G != 2147483647 || int64(d.LightColor.B) != -2147483648 {
			t.Fatalf("fixed-wire light projection/count: %d/%d RGB=%+v", n, len(raw), d.LightColor)
		}
		got := d.LightXferData()
		for _, s := range spans {
			if !bytes.Equal(got[s[0]:s[0]+s[1]], light[s[0]:s[0]+s[1]]) {
				t.Fatalf("light span %v shifted at native width", s)
			}
		}
	})
}

func TestGame3BounceCABIOriginalSignedWidths(t *testing.T) {
	old := game3EffectsFactory
	defer func() { game3EffectsFactory = old }()
	actual, ref := game3TestDrawable(t), game3TestDrawable(t)
	for _, z := range []int16{-32768, -1, 0, 1, 32767} {
		for _, v := range []int8{-128, -3, -1, 0, 1, 4, 127} {
			for _, frame := range []uint32{0, 1} {
				actual.Elevation = uint16(z)
				ref.Elevation = uint16(z)
				actual.VerticalSpeed = v
				ref.VerticalSpeed = v
				game3EffectsFactory = func() game3EffectServices { return game3EffectServices{frame: func() uint32 { return frame }} }
				want := cfixture.Game3ReferenceBounce(ref, frame)
				got := cfixture.Game3PublicBounce(actual)
				if got != want || !bytes.Equal(game3TestSnapshot(actual), game3TestSnapshot(ref)) {
					t.Fatalf("WORD=%d BYTE=%d frame=%d return=%d/%d", z, v, frame, got, want)
				}
			}
		}
	}
	runtime.GC()
}

func TestGame3SummonFullChildPointerAndFreeOrder(t *testing.T) {
	oldBlue := cfixture.Game3Owner(0)
	defer cfixture.Game3SetOwner(0, oldBlue)
	parent, child := game3TestDrawable(t), game3TestDrawable(t)
	old := game3EffectsFactory
	defer func() { game3EffectsFactory = old }()
	clock := uint32(0xfedcba98)
	pos := [2]uint16{65535, 32768}
	calls := []string{}
	h := game3EffectServices{typeID: func(s string) uint32 { calls = append(calls, s); return 17 }, load: func(id uint32, p image.Point) *client.Drawable {
		if id != 17 || p != image.Pt(65535, 32768) {
			t.Error("literal packet coordinates/thing")
		}
		parent.WorldPosition = p
		parent.TypeIDVal = id
		return parent
	}, newChild: func(id uint16) *client.Drawable {
		if id != 0xaffe {
			t.Error("WORD thing id")
		}
		pos = [2]uint16{2222, 4444}
		return child
	}, direction: func(v byte) byte { return v ^ 0x80 }, frame: func() uint32 { v := clock; clock++; return v }}
	game3EffectsFactory = func() game3EffectServices { return h }
	got := cfixture.Game3PublicSummon(-123, &pos, 0xaffe, 255, -4)
	runtime.GC()
	if got != 0xfedcba98 || parent.AnimationStartFrame != got || clock != 0xfedcba99 || cfixture.Game3SummonChild(parent) != child.C() || parent.UnionSummon().ID != uint16(0xff85) || parent.UnionSummon().Lifetime != 65532 || child.AnimationDirection != 127 || child.AnimationState != 8 {
		t.Fatalf("native summon child/token fields: %#x child=%p", got, cfixture.Game3SummonChild(parent))
	}
	if child.WorldPosition != image.Pt(2222, 4444) || parent.WorldPosition != image.Pt(65535, 32768) {
		t.Fatalf("parent position = %v, child position = %v", parent.WorldPosition, child.WorldPosition)
	}
	p := memmap.PtrUint32(0x5D4594, 1313744)
	save := *p
	*p = 17
	defer func() { *p = save }()
	h.first = func() *client.Drawable { return parent }
	h.pointFX = func(uint32, image.Point) { calls = append(calls, "spark") }
	h.deleteChild = func(d *client.Drawable) {
		if d != child {
			t.Error("truncated child passed to deletion")
		}
		calls = append(calls, "child")
	}
	h.deleteSelf = func(d *client.Drawable) {
		if d != parent {
			t.Error("parent identity")
		}
		calls = append(calls, "parent")
	}
	game3EffectsFactory = func() game3EffectServices { return h }
	cfixture.Game3PublicRemoveSummon(-123)
	if !reflect.DeepEqual(calls[len(calls)-3:], []string{"spark", "child", "parent"}) {
		t.Fatalf("delete order %v", calls)
	}
}

func TestGame3ShieldTypedPointerAndOpaqueSentinel(t *testing.T) {
	oldFound := cfixture.Game3Owner(1)
	defer cfixture.Game3SetOwner(1, oldFound)
	offsets := []uintptr{1313748, 1313752, 1313756, 1313760, 1313764, 1313768, 1313772, 1313776, 1313780, 1313784}
	saved := make([]uint32, len(offsets))
	for i, off := range offsets {
		saved[i] = memmap.Uint32(0x5D4594, off)
		*memmap.PtrUint32(0x5D4594, off) = uint32(1000 + i)
	}
	*memmap.PtrUint32(0x5D4594, 1313784) = 1
	defer func() {
		for i, off := range offsets {
			*memmap.PtrUint32(0x5D4594, off) = saved[i]
		}
	}()
	owner, existing, created := game3TestDrawable(t), game3TestDrawable(t), game3TestDrawable(t)
	owner.WorldPosition = image.Pt(50, 70)
	existing.TypeIDVal = 1001
	*existing.ShieldTargetNetCodeWord() = 0x80001234
	old := game3EffectsFactory
	defer func() { game3EffectsFactory = old }()
	seen := []string{}
	loadCalls := 0
	h := game3EffectServices{typeID: func(s string) uint32 { seen = append(seen, s); return 77 }, byCode: func(code uint32) *client.Drawable {
		if code != 0x80001234 {
			t.Error("DWORD network id changed")
		}
		return owner
	}, each: func(r image.Rectangle, f func(*client.Drawable)) {
		if r != image.Rect(40, 60, 60, 80) {
			t.Error("native scan rectangle")
		}
		f(existing)
	}, load: func(id uint32, p image.Point) *client.Drawable {
		loadCalls++
		if id != 1001 || p != image.Pt(80, 93) {
			t.Error("typed shield location/id")
		}
		return created
	}}
	game3EffectsFactory = func() game3EffectServices { return h }
	if got := cfixture.Game3PublicShield(0x80001234, 1); got != 1 || loadCalls != 0 {
		t.Fatalf("opaque found sentinel %#x loads=%d", got, loadCalls)
	}
	h.each = func(image.Rectangle, func(*client.Drawable)) {
		owner.WorldPosition = image.Pt(80, 90)
	}
	game3EffectsFactory = func() game3EffectServices { return h }
	if got := cfixture.Game3PublicShield(0x80001234, 1); got != uintptr(created.C()) || *created.ShieldTargetNetCodeWord() != 0x80001234 {
		t.Fatalf("full native shield %#x", got)
	}
	if !reflect.DeepEqual(seen, []string{"ShpericalShieldN", "ShpericalShieldN"}) {
		t.Fatalf("preserved lookup spelling/order %v", seen)
	}
}

func TestGame3EquipmentNativeStrideModifiersAndGC(t *testing.T) {
	n := unsafe.Sizeof([server.PlayerWeaponCnt]server.EquipmentData{})
	p := cfixture.Game3Alloc(n)
	if p == nil {
		t.Fatal("C allocation")
	}
	defer cfixture.Game3Free(p)
	entries := (*[server.PlayerWeaponCnt]server.EquipmentData)(p)
	index := 26
	entries[index].AppearanceBit = 0x80000000
	owners := []*server.ModifierEff{{}, {}, {}, {}}
	var pins runtime.Pinner
	for _, v := range owners {
		pins.Pin(v)
	}
	defer func() { clear(entries[index].ModifierEffects[:]); pins.Unpin() }()
	for i, v := range owners {
		v.Color.R = byte(100 + i)
		v.Color.G = byte(150 + i)
		v.Color.B = byte(200 + i)
		entries[index].ModifierEffects[i] = unsafe.Pointer(v)
	}
	def := new(server.Modifier)
	def.EffectivenessIndex = 9
	def.MaterialIndex = 10
	def.PrimaryEnchantmentIndex = 11
	def.SecondaryEnchantmentIndex = 12
	for i := 1; i <= 6; i++ {
		def.Colors[i].R = byte(i)
		def.Colors[i].G = byte(2 * i)
		def.Colors[i].B = byte(3 * i)
	}
	calls := [][4]int32{}
	old := game3MaterialFactory
	defer func() { game3MaterialFactory = old }()
	game3MaterialFactory = func() game3MaterialServices {
		return game3MaterialServices{definition: func(bit uint32) *server.Modifier {
			if bit != 0x80000000 {
				t.Error("wire bit narrowed")
			}
			return def
		}, set: func(i, r, g, b int32) int32 {
			calls = append(calls, [4]int32{i, r, g, b})
			if i == 11 {
				entries[index].ModifierEffects[3] = unsafe.Pointer(owners[0])
				def.SecondaryEnchantmentIndex = 13
			}
			return b * 0x10001
		}}
	}
	runtime.GC()
	got := cfixture.Game3PublicMaterial(p, 0x80000000)
	if got != 0x00c800c8 || len(calls) != 10 {
		t.Fatalf("native modifier return/call count %#x %v", got, calls)
	}
	for i := int32(1); i <= 6; i++ {
		if calls[i-1] != [4]int32{i, i, 2 * i, 3 * i} {
			t.Fatalf("base material %d", i)
		}
	}
	for i := int32(0); i < 3; i++ {
		if calls[6+i] != [4]int32{9 + i, 100 + i, 150 + i, 200 + i} {
			t.Fatalf("modifier order %d", i)
		}
	}
	if calls[9] != [4]int32{13, 100, 150, 200} {
		t.Fatalf("last modifier did not reload the live index and pointer: %v", calls[9])
	}
	entries[index].ModifierEffects[2] = nil
	entries[index].ModifierEffects[3] = nil
	if got := cfixture.Game3PublicMaterial(p, 0x80000000); got != 0 {
		t.Fatalf("empty final modifier returned %#x", got)
	}
	if !cfixture.Game3Guards(p, n) {
		t.Fatal("native equipment array canary changed")
	}
	if got := cfixture.Game3PublicMaterial(p, 0x12345678); got != uintptr(unsafe.Add(p, n)) {
		t.Fatalf("native one-past no-match return %#x", got)
	}
}
