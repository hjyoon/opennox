package server

import (
	"testing"
	"unsafe"
)

func TestWallDrawScalarPrefixLayout(t *testing.T) {
	fields := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"Dir0", unsafe.Offsetof(Wall{}.Direction), 0},
		{"Tile1", unsafe.Offsetof(Wall{}.TileIndex), 1},
		{"Field2", unsafe.Offsetof(Wall{}.Variation), 2},
		{"Field3", unsafe.Offsetof(Wall{}.SightSegments), 3},
		{"Flags4", unsafe.Offsetof(Wall{}.WallFlags), 4},
		{"X5", unsafe.Offsetof(Wall{}.GridX), 5},
		{"Y6", unsafe.Offsetof(Wall{}.GridY), 6},
		{"Health7", unsafe.Offsetof(Wall{}.Health), 7},
		{"Field8", unsafe.Offsetof(Wall{}.AudioZoneWord), 8},
		{"Field10", unsafe.Offsetof(Wall{}.ReplicationID), 10},
		{"Field12", unsafe.Offsetof(Wall{}.Explored), 12},
		{"NextByPos16", unsafe.Offsetof(Wall{}.NextInBucket), 16},
	}
	for _, field := range fields {
		if field.got != field.want {
			t.Errorf("Wall.%s offset = %d, want %d", field.name, field.got, field.want)
		}
	}
}
