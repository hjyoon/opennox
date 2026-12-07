package opennox

import (
	"testing"

	"github.com/opennox/libs/player"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
)

func TestClassicScriptCharacterProfileReadsPackedFields(t *testing.T) {
	world := newClassicMapTargetTestServer(t)
	profile := legacy.ClientHostProfile_431770()
	previous := *profile
	t.Cleanup(func() { *profile = previous })

	profile.SetSpeedStat(0x80123456)
	profile.SetStrength(0xfedcba98)
	profile.SetMaxMana(0x11009876)
	profile.SetMaxHealth(0x7fffffff)
	profile.SetPlayerClass(player.Class(0x91))
	profile.SetIsFemale(0xe7)
	for _, tc := range []struct {
		selector uint32
		want     uint32
	}{
		{0, 0x80123456},
		{1, 0xfedcba98},
		{2, 0x11009876},
		{3, 0x7fffffff},
		{4, 0x91},
		{5, 0xe7},
		{6, 0},
		{0x80000005, 0},
		{0xffffffff, 0},
	} {
		got := runClassicMapTargetBuiltin(t, world, "Character", "", asm.BuiltinGetCharacterData, 1, tc.selector)
		if got != tc.want {
			t.Errorf("character selector %#x returned %#x, want %#x", tc.selector, got, tc.want)
		}
	}
	if got := world.NoxScript().GetCharacterData(5); got != 1 {
		t.Errorf("Go script API character selector 5 returned %d, want 1", got)
	}
}
