package client

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func readThingAttributeFixture(t *testing.T, lines ...string) *ObjectType {
	t.Helper()
	const name = "Fixture"
	raw := append([]byte{byte(len(name))}, name...)
	for _, line := range lines {
		raw = append(raw, byte(len(line)))
		raw = append(raw, line...)
	}
	raw = append(raw, 0)
	data, _ := alloc.CloneSlice(raw)
	file := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
	t.Cleanup(file.Free)

	types := clientObjTypes{sm: strman.New()}
	types.Nox_things_free_44C580_B()
	t.Cleanup(types.Nox_things_free_44C580_B)
	if err := types.ReadType(file, make([]byte, 256)); err != nil {
		t.Fatal(err)
	}
	typ := types.TypeByInd(1)
	if typ == nil || types.TypeByID(name) != typ || len(file.Data()) != 0 {
		t.Fatal("fixture did not publish a complete type")
	}
	return typ
}

func TestReadThingAttributeScalars_44CE00(t *testing.T) {
	// These outputs were captured from GAME.EXE 0044CE00 with its real
	// decimal scanner and shape parser.
	typ := readThingAttributeFixture(t,
		"SIZE = -513\t  515 a",
		"ZSIZE = 55\t-40",
		"Z = -32769.",
		"LIFETIME = 4294967297ticks",
		"WEIGHT = 259g",
		"HEALTH = -1hp",
		"EXTENT = BOXCUSTOM 12.5 100.25",
	)
	if typ.HalfWidth != 0 || typ.HalfHeight != 1 || typ.ZSizeMin != 55 || typ.ZSizeMax != 55 {
		t.Errorf("sprite size %d,%d, height bounds %g,%g", typ.HalfWidth, typ.HalfHeight, typ.ZSizeMin, typ.ZSizeMax)
	}
	if typ.SpriteZOffset != 32767 || typ.LifetimeFrames != 1 || typ.Weight != 3 ||
		typ.Health != 65535 || typ.ObjClass != object.ClassPickup {
		t.Errorf("sprite Z %d, lifetime %d, weight %d, health %d, class %#x",
			typ.SpriteZOffset, typ.LifetimeFrames, typ.Weight, typ.Health, uint32(typ.ObjClass))
	}
	if typ.ShapeKind != uint16(server.ShapeKindBox) || typ.ShapeBoxWidth != 12.5 || typ.ShapeBoxHeight != 100.25 {
		t.Errorf("box kind %d, dimensions %g,%g", typ.ShapeKind, typ.ShapeBoxWidth, typ.ShapeBoxHeight)
	}
}

func TestReadThingKeepsLastValidDimensionsAndContinues44CE00(t *testing.T) {
	typ := readThingAttributeFixture(t, "ZSIZE = 1 4", "EXTENT = BOX 12 15",
		"ZSIZE = 8", "EXTENT = BOX 9", "EXTENT = CIRCLE", "HEALTH = 37")
	if typ.ZSizeMin != 1 || typ.ZSizeMax != 4 || typ.ShapeKind != uint16(server.ShapeKindBox) ||
		typ.ShapeBoxWidth != 12 || typ.ShapeBoxHeight != 15 || typ.Health != 37 {
		t.Fatalf("height %g..%g, shape %d (%g,%g), health %d", typ.ZSizeMin, typ.ZSizeMax,
			typ.ShapeKind, typ.ShapeBoxWidth, typ.ShapeBoxHeight, typ.Health)
	}
}

func TestReadThingClearsUnusedDimensions44B1F0(t *testing.T) {
	for _, tc := range []struct {
		line                  string
		kind                  server.ShapeKind
		radius, width, height float32
	}{
		{"NULL", server.ShapeKindNone, 0, 0, 0},
		{"CENTER", server.ShapeKindCenter, 0, 0, 0},
		{"CIRCLE 7", server.ShapeKindCircle, 7, 0, 0},
		{"BOX 2 3", server.ShapeKindBox, 0, 2, 3},
	} {
		t.Run(tc.line, func(t *testing.T) {
			typ := ObjectType{ShapeBoxWidth: 12, ShapeBoxHeight: 15, ShapeRadius: 8}
			if err := parseThingExtent_44B1F0(&typ, nil, tc.line, nil); err != nil {
				t.Fatal(err)
			}
			if typ.ShapeKind != uint16(tc.kind) || typ.ShapeRadius != tc.radius ||
				typ.ShapeBoxWidth != tc.width || typ.ShapeBoxHeight != tc.height {
				t.Fatalf("shape %d, radius %g, box %g x %g", typ.ShapeKind, typ.ShapeRadius, typ.ShapeBoxWidth, typ.ShapeBoxHeight)
			}
		})
	}
}

func TestReadThingAttributeTokens_44CE00(t *testing.T) {
	typ := readThingAttributeFixture(t,
		"   SIZE = 19 21",
		"Z = 123=456",
		"CLASS = NULL+FOOD",
		"FLAGS = ENABLED+NO_COLLIDE+NOT_A_FLAG+ACTIVE",
		"SUBCLASS = RED_APPLE + FISH+APPLE",
		"HEALTH = 100",
		"HEALTH = empty",
		"AUDIOLOOP = bIrDaMbIeNt1",
		"EXTENT = CIRCLE 9.994e1 remainder",
	)
	if typ.HalfWidth != 9 || typ.HalfHeight != 10 || typ.SpriteZOffset != 123 {
		t.Errorf("sprite size %d,%d, sprite Z %d", typ.HalfWidth, typ.HalfHeight, typ.SpriteZOffset)
	}
	if typ.ObjClass != 0 || typ.ObjFlags != object.FlagEnabled|object.FlagNoCollide|object.FlagActive || typ.ObjSubClass != 2 {
		t.Errorf("class %#x, flags %#x, subclass %#x", uint32(typ.ObjClass), uint32(typ.ObjFlags), uint32(typ.ObjSubClass))
	}
	if typ.AmbientLoopSoundID != uint32(sound.SoundBirdAmbient1) {
		t.Errorf("ambient sound ID %d", typ.AmbientLoopSoundID)
	}
	if typ.Health != 0 {
		t.Errorf("health after a nonnumeric value %d", typ.Health)
	}
	if typ.ShapeKind != uint16(server.ShapeKindCircle) || math.Float32bits(typ.ShapeRadius) != 0x42c7e148 {
		t.Errorf("circle kind %d, radius %#08x", typ.ShapeKind, math.Float32bits(typ.ShapeRadius))
	}
}

func TestReadThingAttributeASCIIMasks_44CE00(t *testing.T) {
	typ := readThingAttributeFixture(t,
		"CLASS = ſIMPLE+MISſILE+pLaYeR",
		"FLAGS = ſTILL+eNaBleD+ſHADOW",
		"SUBCLASS = ſMALL_MONSTER+aPpLe",
	)
	if typ.ObjClass != object.ClassPlayer || typ.ObjFlags != object.FlagEnabled || typ.ObjSubClass != object.SubClass(object.FoodApple) {
		t.Errorf("class %#x, flags %#x, subclass %#x",
			uint32(typ.ObjClass), uint32(typ.ObjFlags), uint32(typ.ObjSubClass))
	}
}

func TestReadThingZSizeRoundsTowardZero_44C320(t *testing.T) {
	for _, test := range []struct {
		value string
		want  [2]uint32
	}{
		{"-2147483648 2147483647", [2]uint32{0xcf000000, 0x4effffff}},
		{"16777219 16777223", [2]uint32{0x4b800001, 0x4b800003}},
		{"-16777219 -16777223", [2]uint32{0xcb800001, 0xcb800001}},
	} {
		t.Run(test.value, func(t *testing.T) {
			typ := readThingAttributeFixture(t, "ZSIZE = "+test.value)
			got := [2]uint32{math.Float32bits(typ.ZSizeMin), math.Float32bits(typ.ZSizeMax)}
			if got != test.want {
				t.Errorf("Z bounds = %#08x, want %#08x", got, test.want)
			}
		})
	}
}

func TestReadThingAudioLoop_44C3F0(t *testing.T) {
	for _, test := range []struct {
		name string
		want sound.ID
	}{
		{"bIrDaMbIeNt1", sound.SoundBirdAmbient1},
		{"LoCK\x00suffix", sound.SoundLock},
		{"LocK", sound.SoundNone},
		{"Forest01", sound.SoundNone},
	} {
		t.Run(test.name, func(t *testing.T) {
			typ := readThingAttributeFixture(t, "AUDIOLOOP = bIrDaMbIeNt1", "AUDIOLOOP = "+test.name)
			if got := sound.ID(typ.AmbientLoopSoundID); got != test.want {
				t.Errorf("ambient sound ID = %d, want %d", got, test.want)
			}
		})
	}
}
