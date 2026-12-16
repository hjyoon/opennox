package opennox

import (
	"testing"
	"time"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func newMonsterRecoveryTestWorld(t *testing.T) (*Server, *server.Object) {
	t.Helper()
	s, unit := newMonsterIdleTestWorld546850(t)
	previousServer := noxServer
	noxServer = s
	t.Cleanup(func() { noxServer = previousServer })
	const recoveryDisabled = noxflags.GameFlag(0x04000000)
	if noxflags.HasGame(recoveryDisabled) {
		noxflags.UnsetGame(recoveryDisabled)
		t.Cleanup(func() { noxflags.SetGame(recoveryDisabled) })
	}
	return s, unit
}

func TestMonsterRecovery50A6CAUsesOriginalFrameWidths(t *testing.T) {
	s, unit := newMonsterRecoveryTestWorld(t)
	for _, tc := range []struct {
		name                   string
		frame, tickRate, hitAt uint32
		cur, max, want         uint16
	}{
		{"at the one-second boundary", 108, 30, 78, 50, 100, 50},
		{"one frame past the boundary", 108, 30, 77, 50, 100, 51},
		{"elapsed DWORD wraps", 108, 30, 109, 50, 100, 51},
		{"recovery interval wraps before division", 0x80000000, 0x20000000, 1, 31, 64, 32},
		{"large monster uses the existing high-HP protection", 108, 30, 0, 10, 12000, 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s.SetFrame(tc.frame)
			s.SetTickRate(tc.tickRate)
			unit.DamageFrame = tc.hitAt
			unit.HealthData = &server.HealthData{Cur: tc.cur, Max: tc.max}
			monsterRegenerateHP_50A6CA(unit)
			if got := unit.HealthData.Cur; got != tc.want {
				t.Fatalf("health = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestMonsterRecovery50A6CAPreservesConfiguredRecovery(t *testing.T) {
	s, unit := newMonsterRecoveryTestWorld(t)
	unit.HealthData = &server.HealthData{Cur: 50, Max: 100}
	unit.SetHealthRegenToMaxDur(10 * time.Second)
	s.SetFrame(33)
	monsterRegenerateHP_50A6CA(unit)
	if got := unit.HealthData.Cur; got != 51 {
		t.Fatalf("health after configured interval = %d, want 51", got)
	}
	unit.SetHealthRegenPerFrame(0.5)
	for frame, want := range []uint16{51, 52} {
		s.SetFrame(uint32(34 + frame))
		monsterRegenerateHP_50A6CA(unit)
		if got := unit.HealthData.Cur; got != want {
			t.Fatalf("health at frame %d = %d, want %d", 34+frame, got, want)
		}
	}
}
