package opennox

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func TestPoisonTickDamage_51B546(t *testing.T) {
	consoleCommandTestFlags(t)
	s := &Server{Server: new(server.Server)}
	var hit int32
	callback := unsafe.Pointer(new(byte))
	server.RegisterObjectDamageGo(fmt.Sprintf("PoisonTickDamageFixture51B546/%p", callback), callback,
		func(_ *server.Object, source, weapon *server.Object, damage int32, kind object.DamageType) bool {
			if source != nil || weapon != nil || kind != object.DamagePoison {
				t.Errorf("poison damage arguments = %p, %p, %v", source, weapon, kind)
			}
			hit += damage
			return true
		})

	for _, tc := range []struct {
		name           string
		level          uint8
		frame, applied uint32
		current, max   uint16
		quest          bool
		want           int32
	}{
		{"no poison", 0, 128, 0, 20, 20, false, 0},
		{"no health remaining", 9, 128, 0, 0, 20, false, 0},
		{"no maximum health", 9, 128, 0, 20, 0, false, 0},
		{"initial delay equality", 1, 128, 68, 20, 20, false, 0},
		{"first frame beyond delay", 1, 128, 67, 20, 20, false, 1},
		{"level one off interval", 1, 129, 0, 20, 20, false, 0},
		{"level eight interval", 8, 129, 0, 20, 20, true, 2},
		{"high stack interval", 9, 129, 0, 20, 20, false, 1},
		{"frame wrap during delay", 8, 20, 0xfffffff0, 20, 20, false, 0},
		{"frame wrap after delay", 8, 64, 0xfffffff0, 20, 20, true, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			noxflags.UnsetGame(noxflags.GameModeQuest)
			if tc.quest {
				noxflags.SetGame(noxflags.GameModeQuest)
			}
			hit = 0
			s.SetFrame(tc.frame)
			unit := &server.Object{
				PoisonLevel: tc.level,
				HealthData: &server.HealthData{
					Cur: tc.current, Max: tc.max, PoisonAppliedFrame: tc.applied,
				},
				Damage: callback,
			}
			s.applyPoisonTickDamage_51B546(unit)
			if hit != tc.want {
				t.Fatalf("damage = %d, want %d", hit, tc.want)
			}
		})
	}
}
