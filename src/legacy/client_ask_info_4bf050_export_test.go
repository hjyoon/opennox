//go:build cgo

package legacy

import (
	"reflect"
	"strings"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
	"github.com/opennox/opennox/v1/server"
)

func TestClientAskInfo4BF050CEntryHighPointersAndRawUTF16(t *testing.T) {
	f := newTooltipFixture4BF050(t)
	f.dr.TypeIDVal, f.dr.ObjClass = 649, object.ClassFood
	f.d.prettyName = func(uint32) *uint16 { return alloc.InternCString16("사과") }
	old := clientItemTooltipDepsFactory_4BF050
	clientItemTooltipDepsFactory_4BF050 = func() clientItemTooltipDeps_4BF050 { return f.d }
	t.Cleanup(func() { clientItemTooltipDepsFactory_4BF050 = old })
	call := func() *uint16 { return cfixture.ClientAskInfoEntry4BF050(f.dr.C()) }
	before := *f.dr
	if got := alloc.GoString16(call()); got != "사과" || *f.dr != before {
		t.Fatalf("real C entry name=%q", got)
	}
	f.dr.ObjClass = object.ClassWeapon
	base, free := alloc.CloneSliceHigh([]uint16{0xD800, 0xAC00, 0})
	t.Cleanup(free)
	f.d.weaponDef = func(uint32) *server.Modifier { return &server.Modifier{DescriptionPtr: &base[0]} }
	call()
	if !reflect.DeepEqual(f.buf[:3], base) {
		t.Fatalf("raw UTF-16 units changed: %x want=%x", f.buf[:3], base)
	}
	f.dr.ObjClass, f.dr.ObjSubClass = object.ClassInfoBook, object.SubClass(4)
	*f.dr.BookEntryIDWord() = 17
	if got := alloc.GoString16(call()); got != "BOOK ABILITY" {
		t.Fatalf("real C entry book title = %q", got)
	}
}

func TestCursorTooltip4776B0GoMatchesCEntry(t *testing.T) {
	buf := memmap.PtrT[[257]uint16](0x5D4594, 1096676)
	saved := *buf
	t.Cleanup(func() { *buf = saved })
	for _, test := range []struct {
		name, text string
	}{
		{"clear", ""},
		{"localized", "사과 😀"},
		{"embedded terminator", "사과\x00untouched"},
		{"invalid UTF-8", "apple\xff"},
		{"surrogate at the limit", strings.Repeat("가", 254) + "😀"},
	} {
		t.Run(test.name, func(t *testing.T) {
			for i := range buf {
				buf[i] = 0x55AA
			}
			initial := *buf
			if test.text == "" {
				cfixture.CursorSetTooltipEntry4776B0(nil)
			} else {
				p, free := alloc.CString16(test.text)
				defer free()
				cfixture.CursorSetTooltipEntry4776B0(p)
			}
			want := *buf
			*buf = initial
			SetCursorTooltip_4776B0(test.text)
			if *buf != want || buf[256] != 0x55AA {
				t.Fatalf("Go and C cursor writes differ or overwrote the guard")
			}
		})
	}
}
