package opennox

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func TestCommitUnitMovementAndTickStatuses51B43F(t *testing.T) {
	// Finite speed words from GAME.EXE 0051B453 through 0051B539. NaN cases
	// follow the x87 rules for FLD conversion and FADD memory operands.
	cases := []struct {
		name                   string
		base, bonus, wantSpeed uint32
		stacks, wantStacks     byte
		timer, wantTimer       uint16
		slowEnchantment        bool
	}{
		{
			name: "clamp before decrement", bonus: 0x40d7443e, wantSpeed: 0x3fac3698,
			stacks: 5, wantStacks: 3, timer: 1, wantTimer: 1000,
		},
		{
			name: "enchantment uses stored speed", base: 0x3e800000, bonus: 0x3fda9c3d, wantSpeed: 0x3f487cfd,
			stacks: 1, wantStacks: 1, timer: 2, wantTimer: 1, slowEnchantment: true,
		},
		{
			name: "signed timer", bonus: 0x40d7443e, wantSpeed: 0x3fac3698,
			stacks: 5, wantStacks: 4, timer: 0x8000, wantTimer: 0x8000,
		},
		{
			name: "FLD quiets signaling bonus", base: 0xff900000, bonus: 0x7f800001, wantSpeed: 0x7fc00001,
		},
		{
			name: "FADD preserves signaling base until arithmetic", base: 0xff900000, bonus: 0xffc00005, wantSpeed: 0xffc00005,
			slowEnchantment: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			position, nextPosition := types.Ptf(101.5, 102.75), types.Ptf(-4.25, 410.125)
			unit := &server.Object{
				WorldPosition:       position,
				NextPosition:        nextPosition,
				MovementForce:       types.Ptf(15, -3),
				FacingDirection:     0x0100,
				NextFacingDirection: 0xd6e4,
				BaseMovementSpeed:   math.Float32frombits(tc.base),
				MovementSpeedBonus:  math.Float32frombits(tc.bonus),
				SlowStacks:          tc.stacks,
				StatusTimer:         tc.timer,
			}
			if tc.slowEnchantment {
				unit.Buffs = 1 << server.ENCHANT_SLOWED
				unit.BuffsDur[server.ENCHANT_SLOWED] = 30
			}
			s := &Server{Server: new(server.Server)}
			previous := noxServer
			noxServer = s
			t.Cleanup(func() { noxServer = previous })
			s.Objs.UpdatableList = unit
			s.commitUnitMovementAndTickStatuses_51B43F()
			if unit.WorldPosition != nextPosition || unit.NextPosition != nextPosition ||
				unit.PreviousPosition != position || unit.MovementForce != (types.Pointf{}) ||
				unit.FacingDirection != 0xd6e4 || unit.NextFacingDirection != 0xd6e4 {
				t.Fatalf("movement commit = %v -> %v, proposed %v, force %v, facing %04x/%04x",
					unit.PreviousPosition, unit.WorldPosition, unit.NextPosition, unit.MovementForce, unit.FacingDirection, unit.NextFacingDirection)
			}
			if speed := math.Float32bits(unit.MovementSpeed); speed != tc.wantSpeed ||
				unit.StatusTimer != tc.wantTimer || unit.SlowStacks != tc.wantStacks {
				t.Fatalf("speed/stacks/timer = %08x/%d/%d, want %08x/%d/%d",
					speed, unit.SlowStacks, unit.StatusTimer, tc.wantSpeed, tc.wantStacks, tc.wantTimer)
			}
		})
	}
}
