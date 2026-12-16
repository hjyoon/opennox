package legacy

import (
	"testing"

	"github.com/opennox/libs/player"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestQuickbarAbilityDefaults45EEAEUseTheCurrentClass(t *testing.T) {
	defaults := memmap.PtrT[[5][6]uint32](0x587000, 0x5A79A0-0x587000)
	runtime := memmap.PtrT[[37]uint32](0x5D4594, 0x6D4268-0x5D4594)
	oldDefaults, oldRuntime, oldPlayer := *defaults, *runtime, LocalClientPlayer_853BB0()
	current, free := alloc.NewHigh(server.Player{})
	t.Cleanup(free)
	t.Cleanup(func() {
		*defaults, *runtime = oldDefaults, oldRuntime
		SetLocalClientPlayer_853BB0(oldPlayer)
	})
	for row := range defaults {
		for field := range defaults[row] {
			defaults[row][field] = uint32(100*row + field + 1)
		}
	}
	for _, tc := range []struct {
		name              string
		initialWarrior    bool
		currentClass      player.Class
		playerPresent     bool
		wantAbilityStates bool
	}{
		{"became warrior", false, player.Warrior, true, true},
		{"became wizard", true, player.Wizard, true, false},
		{"stayed conjurer", false, player.Conjurer, true, false},
		{"removed warrior", true, player.Warrior, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.playerPresent {
				current.Info().SetPlayerClass(tc.currentClass)
				SetLocalClientPlayer_853BB0(current)
			} else {
				SetLocalClientPlayer_853BB0(nil)
			}
			var want [37]uint32
			for index := range want {
				want[index] = 0xFEFEFEFE
			}
			*runtime = want
			if tc.wantAbilityStates {
				for row, definition := range defaults {
					definition[5] = 0
					copy(want[6+6*row:], definition[:])
				}
			}
			initializeQuickbarAbilities_45EEAE(tc.initialWarrior)
			if got := *runtime; got != want {
				t.Errorf("ability records = %#v, want %#v", got, want)
			}
		})
	}
}
