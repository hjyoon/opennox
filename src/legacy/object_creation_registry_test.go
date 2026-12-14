package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestObjectInitRegistrationSizesByName(t *testing.T) {
	// GAME.EXE records 005C9AE8 and 005C9AF8 both select 004F0040.
	// ShopkeeperInit uses the size of the Go shopkeeper record at runtime.
	for _, tc := range []struct {
		name    string
		address unsafe.Pointer
		size    uintptr
	}{
		{"MonsterInit", objectCreationIDs.initMonster, 0},
		{"ShopkeeperInit", objectCreationIDs.initMonster, unsafe.Sizeof(server.ShopkeeperInitData{})},
		{"SkullInit", objectCreationIDs.initSkull, unsafe.Sizeof(server.DirectionInitData{})},
		{"DirectionInit", objectCreationIDs.initDirection, unsafe.Sizeof(server.DirectionInitData{})},
		{"GoldInit", objectCreationIDs.initGold, unsafe.Sizeof(server.GoldInitData{})},
	} {
		address, size, ok := server.ObjectInitHandler(tc.name)
		if !ok || address != tc.address || size != tc.size {
			t.Errorf("%s = %p/%d/%t, want %p/%d/true", tc.name, address, size, ok, tc.address, tc.size)
		}
	}
}
