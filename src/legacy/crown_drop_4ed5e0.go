package legacy

import (
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func crownDropRuntime4ED5E0(world *server.Server) server.CrownDropRuntime4ED5E0 {
	return server.CrownDropRuntime4ED5E0{
		GameFlags: func() noxflags.GameFlag {
			return GameFlagsInWorld_40A5B0(world)
		},
		GameplayFlags: func() noxflags.GameplayFlag {
			return GameplayFlagsInWorld_417D90(world)
		},
		DefaultDrop: defaultDropCall4ED290,
		TeamContains: func(team *server.ObjectTeam, id server.TeamID) int32 {
			return int32(bool2int(world.Teams.ContainsLinkedObject_419180(team, id)))
		},
		BuffOff: func(target *server.Object, enchant server.EnchantID) {
			world.SpellBuffOff4FF5B0(target, int32(enchant), spellBuffOffRuntime4FF5B0())
		},
	}
}

// DropCrown_4ED5E0 applies the Crown drop routine at PE32 offset 0xED5E0.
func DropCrown_4ED5E0(
	carrier, crown *server.Object,
	dropPosition *types.Pointf,
) int32 {
	world := objectDropHost(carrier, crown).S()
	return world.CrownDrop4ED5E0(carrier, crown, dropPosition, crownDropRuntime4ED5E0(world))
}

func Nox_xxx_teamCompare2_419180(value *server.ObjectTeam, id server.TeamID) int {
	if value != nil && GetServer().S().Teams.ContainsLinkedObject_419180(value, id) {
		return 1
	}
	return 0
}

func crownPickupRuntime4F3400(world *server.Server) server.CrownPickupRuntime4F3400 {
	buffRuntime := buffApplyRuntime4FF380(world)
	return server.CrownPickupRuntime4F3400{
		ApplyEnchant: func(obj *server.Object, enchant server.EnchantID, duration, power uint32) {
			world.BuffApply4FF380(obj, int32(enchant), int16(duration), int8(power), buffRuntime)
		},
	}
}

// PickupCrown_4F3400 applies the Crown pickup routine at PE32 offset 0xF3400.
func PickupCrown_4F3400(
	s *server.Server,
	playerUnit, crown *server.Object,
	reportPickup, reportEquip int32,
) uint32 {
	return s.CrownPickup4F3400(
		playerUnit,
		crown,
		reportPickup,
		reportEquip,
		crownPickupRuntime4F3400(s),
	)
}

func dropOwnedCrownsRuntime4ED050(s *server.Server) server.DropOwnedCrownsRuntime4ED050 {
	return server.DropOwnedCrownsRuntime4ED050{
		LoadCrownTypeCache: func() uint32 {
			return *memmap.PtrUint32(0x5D4594, dropOwnedCrownsTypeCacheOffset4ED050)
		},
		LookupCrownType: func() uint32 {
			return uint32(s.Types.IndByID("Crown"))
		},
		StoreCrownTypeCache: func(value uint32) {
			*memmap.PtrUint32(0x5D4594, dropOwnedCrownsTypeCacheOffset4ED050) = value
		},
		DropCrown: func(owner, crown *server.Object, position *types.Pointf) uint32 {
			return uint32(objectDropDispatchCall4ED790(owner, crown, position))
		},
	}
}

var unitOwnedTypeNativeHooks = unitOwnedTypeHooks4E7BE0[*uint32, *server.Object]{
	loadCache:  func(cache *uint32) uint32 { return *cache },
	storeCache: func(cache *uint32, id uint32) { *cache = id },
	lookupType: func(name string) uint32 { return uint32(GetServer().S().Types.IndByID(name)) },
	loadFirst:  func(owner *server.Object) *server.Object { return owner.OwnedFirst },
	loadType:   func(obj *server.Object) uint16 { return obj.TypeInd },
	loadNext:   func(obj *server.Object) *server.Object { return obj.OwnedNext },
}

func unitHasCrown_4E7BE0(owner *server.Object) bool {
	cache := memmap.PtrUint32(0x5D4594, 1567716)
	return unitHasCrown4E7BE0(cache, owner, unitOwnedTypeNativeHooks) != 0
}
