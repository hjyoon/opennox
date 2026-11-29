package legacy

import (
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func crownDropRuntime4ED5E0() server.CrownDropRuntime4ED5E0 {
	return server.CrownDropRuntime4ED5E0{
		DefaultDrop: defaultDropCall4ED290,
		TeamContains: func(team *server.ObjectTeam, id server.TeamID) int32 {
			return int32(Nox_xxx_teamCompare2_419180(team, id))
		},
		BuffOff: Nox_xxx_spellBuffOff_4FF5B0,
	}
}

func crownDropCall4ED5E0(
	owner, crown *server.Object,
	point *types.Pointf,
) int32 {
	s := GetServer().S()
	return s.CrownDrop4ED5E0(owner, crown, point, crownDropRuntime4ED5E0())
}

func Nox_xxx_teamCompare2_419180(value *server.ObjectTeam, id server.TeamID) int {
	if value != nil && GetServer().S().Teams.ContainsObject(value, id) {
		return 1
	}
	return 0
}

func crownPickupRuntime4F3400(_ *server.Server) server.CrownPickupRuntime4F3400 {
	return server.CrownPickupRuntime4F3400{
		ApplyEnchant: func(obj *server.Object, enchant server.EnchantID, duration, power uint32) {
			Nox_xxx_buffApplyTo_4FF380(obj, enchant, int(uint16(duration)), int(uint8(power)))
		},
	}
}

func crownPickupCall4F3400(
	s *server.Server,
	who, crown *server.Object,
	flag1, flag2 int32,
) uint32 {
	return s.CrownPickup4F3400(
		who,
		crown,
		flag1,
		flag2,
		crownPickupRuntime4F3400(s),
	)
}
