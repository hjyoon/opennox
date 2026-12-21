package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

func playerAttackTraceRuntime538330() server.PlayerAttackTraceRuntime538330 {
	srv := GetServer()
	s := srv.S()
	return server.PlayerAttackTraceRuntime538330{
		Scan: func(center *types.Pointf, radius float32, visit func(*server.Object)) {
			server.PlayerAttackScanCircle518040(center, radius, s.Map.EachObjInRect, circleBoxCollisionNative54A990, visit)
		},
		Selection: playerAttackTargetRuntime5386A0(s),
		Direction: func(from types.Pointf, direction int32, to types.Pointf) uint8 {
			return uint8(twoPointsAndDirection4E6E50(from, direction, to))
		},
		Trace: func(from, to types.Pointf) bool {
			return s.MapTraceRay(from, to, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows)
		},
		PreHit: func(target, owner, weapon *server.Object, attack *server.PlayerAttackData538330) {
			if weapon != nil && weapon.InitData != nil {
				s.PlayerPreAttackEffects538290(target, owner, weapon, unsafe.Pointer(attack))
			}
		},
		Damage: func(target, owner, weapon *server.Object, damage int32, damageType uint8) {
			if target.Damage != nil {
				target.CallDamage(owner, weapon, int(damage), object.DamageType(damageType))
			}
		},
		ReportPlayerFX: func() bool { return noxflags.HasGame(noxflags.GameModeCoop) },
		PointFX: func(pos *types.Pointf) {
			server.NetSendPointFXNative522FF0(139, pos, pointFXRuntimeForCall522FF0())
		},
		Force: func(origin *types.Pointf, target *server.Object, force float32) {
			applyForceExport52DF80(target, unsafe.Pointer(origin), force)
		},
		Walls: func(bounds [4]int32, center *types.Pointf, radius float32, damage int32, damageType uint8, source *server.Object) {
			rect := ntype.MapRegionBounds{
				Min: ntype.Point32{X: bounds[0], Y: bounds[1]},
				Max: ntype.Point32{X: bounds[2], Y: bounds[3]},
			}
			srv.DamageWallsInAreaNative_534FC0(&rect, center, radius, damage, object.DamageType(damageType), source)
		},
		ItemDamage: func() float64 { return s.Balance.Float("ItemDamagePercentage") },
		WeaponDamage: func(weapon, owner, source, effective *server.Object, damage float32, damageType uint8) {
			playerDamageWeaponNative4E1560(weapon, owner, source, effective, damage, object.DamageType(damageType))
		},
	}
}

func playerAttackTargetRuntime5386A0(s *server.Server) server.PlayerAttackTargetRuntime5386A0 {
	return server.PlayerAttackTargetRuntime5386A0{
		IsEnemy: s.IsEnemyTo, CanInteract: s.CanInteract,
		Direction: func(direction server.Dir16) types.Pointf {
			offset := uintptr(int(int16(direction)) * 8)
			return types.Ptf(memmap.Float32(0x587000, 194136+offset), memmap.Float32(0x587000, 194140+offset))
		},
		Box: circleBoxCollisionNative54A990,
	}
}
