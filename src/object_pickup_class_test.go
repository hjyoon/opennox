package opennox

import (
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/opennox/v1/server"
)

func TestPlayerClassCanUseItemPreservesPE32Shift_57B3D0(t *testing.T) {
	previous := cheatAllowAll
	t.Cleanup(func() { cheatAllowAll = previous })
	cheatAllowAll = false
	manaPotion := &server.Object{ObjClass: object.ClassFood, ObjSubClass: object.SubClass(object.FoodManaPotion)}
	for _, test := range []struct {
		class   player.Class
		allowed bool
	}{
		{player.Warrior, false},
		{player.Wizard, true},
		{32, false},
		{33, true},
		{39, true},
		{40, false},
		{65, true},
	} {
		if got := playerClassCanUseItem_57B3D0(manaPotion, test.class); got != test.allowed {
			t.Errorf("class byte %d: got %t, want %t", test.class, got, test.allowed)
		}
	}
}
