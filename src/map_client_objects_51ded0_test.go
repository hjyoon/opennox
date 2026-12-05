package opennox

import (
	"fmt"
	"image"
	"math"
	"testing"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestSaveClientObjectsNative51DED0OrderAndFields(t *testing.T) {
	third := &client.Drawable{TypeIDVal: 33}
	second := &client.Drawable{TypeIDVal: 22, NextDrawable: third}
	first := &client.Drawable{
		TypeIDVal:     11,
		WorldPosition: image.Pt(-7, 19),
		NetCode32:     0x81234567,
		ObjFlags:      object.Flags(0x10203040),
		XStatusFlags:  0x50607080,
		NextDrawable:  second,
	}
	var events []string
	temp := &server.Object{NetCode: 0x99}
	err := writeClientOnlyMapObjectRecords_51DED0(clientMapObjectSaveServices_51DED0{
		firstDrawable: func() *client.Drawable { return first },
		typeNeedsServerObject: func(ind int) bool {
			events = append(events, fmt.Sprintf("visible:%d", ind))
			return ind == 22
		},
		typeHasMapIcon: func(ind int) bool {
			events = append(events, fmt.Sprintf("saveable:%d", ind))
			return ind != 33
		},
		typeName: func(ind int) string {
			events = append(events, fmt.Sprintf("name:%d", ind))
			return "InvisibleLight"
		},
		newObject: func(name string) *server.Object {
			events = append(events, "new:"+name)
			return temp
		},
		saveObject: func(obj *server.Object) int {
			events = append(events, "save")
			if obj != temp {
				t.Fatalf("saved object = %p, want %p", obj, temp)
			}
			if obj.WorldPosition.X != -6.5 || obj.WorldPosition.Y != 19.5 {
				t.Errorf("position = (%v,%v), want (-6.5,19.5)", obj.WorldPosition.X, obj.WorldPosition.Y)
			}
			if obj.NetCode != first.NetCode32 || obj.Extent != first.NetCode32 ||
				obj.ScriptIDVal != int32(first.NetCode32) {
				t.Errorf("identity fields = %#x/%#x/%#x", obj.NetCode, obj.Extent, obj.ScriptIDVal)
			}
			if obj.ObjFlags != first.ObjFlags || obj.XStatusFlags != first.XStatusFlags {
				t.Errorf("flags = %#x/%#x, want %#x/%#x", obj.ObjFlags, obj.XStatusFlags, first.ObjFlags, first.XStatusFlags)
			}
			return 0
		},
		freeObject: func(obj *server.Object) {
			events = append(events, "free")
			if obj.NetCode != 0x99 {
				t.Errorf("restored net code = %#x, want 0x99", obj.NetCode)
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"visible:11", "saveable:11", "name:11", "new:InvisibleLight", "save", "free",
		"visible:22", "visible:33", "saveable:33",
	}
	if fmt.Sprint(events) != fmt.Sprint(want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestCenterClientMapDrawableCoordinate51DF2C(t *testing.T) {
	// GAME.EXE 0051DF2C and 0051DF38 store the centered coordinate toward zero.
	for _, test := range []struct {
		coordinate int32
		wantBits   uint32
	}{
		{16777219, 0x4b800001},
		{-16777219, 0xcb800001},
		{math.MinInt32, 0xceffffff},
		{math.MaxInt32, 0x4effffff},
	} {
		if bits := math.Float32bits(legacy.CenterDrawableMapCoordinate_51DF2C(test.coordinate)); bits != test.wantBits {
			t.Errorf("center of %d has bits %#08x, want %#08x", test.coordinate, bits, test.wantBits)
		}
	}
}
