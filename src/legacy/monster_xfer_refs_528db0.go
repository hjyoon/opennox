package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func monsterResolveXferRefs528DB0(obj *server.Object) {
	if obj == nil || obj.UpdateData == nil {
		return
	}
	if refs := obj.TakeMonsterActionRefs(); refs != nil {
		applyMonsterXferRefs528DB0(obj, refs)
		return
	}
	if cgoABIPointerSize == 4 {
		resolveLegacyMonsterRefs528DB0(obj)
	}
}

func applyMonsterXferRefs528DB0(obj *server.Object, refs *server.MonsterActionRefs) {
	if obj == nil || obj.UpdateData == nil || refs == nil {
		return
	}
	ud := obj.UpdateDataMonster()
	srv := obj.Server()
	for i := 0; i < int(ud.SightTargetCount); i++ {
		ud.SightTargets[i] = srv.ObjectByScriptID4ECF10(refs.Seen[i])
		if ud.SightTargets[i] == nil {
			ud.SightTargetCount = 0
		}
	}
	ud.CurrentEnemy = srv.ObjectByScriptID4ECF10(refs.Current)
	if int32(obj.ObjFlags) >= 0 {
		resolveMonsterActionRefs52BAF0(obj, refs)
	}
	if target := srv.ObjectByScriptID4ECF10(refs.HeardSourceScriptID); target != nil {
		ud.HeardSourceNetCode = target.NetCode
	} else {
		ud.HeardSourceNetCode = 0
	}
	if target := srv.ObjectByScriptID4ECF10(refs.PreviousEnemyScriptID); target != nil {
		ud.PreviousEnemyNetCode = target.NetCode
	} else {
		ud.PreviousEnemyNetCode = 0
	}
	ud.PreferredEnemy = srv.ObjectByScriptID4ECF10(refs.Preferred)
	for i := 0; i < int(ud.PathTraversalCount); i++ {
		if target := srv.ObjectByScriptID4ECF10(refs.TraversalScriptIDs[i]); target != nil {
			ud.PathTraversalNetCodes[i] = target.NetCode
		} else {
			ud.PathTraversalCount = 0
		}
	}
}

// The original C entry reads IDs from the argument slots. The map loader
// keeps those IDs in refs until the objects and waypoints are available.
func resolveMonsterActionRefs52BAF0(obj *server.Object, refs *server.MonsterActionRefs) {
	update := obj.UpdateDataMonster()
	srv := obj.Server()
	for i := 0; i <= int(update.AIStackIndex) && i < len(update.AIStack); i++ {
		item := &update.AIStack[i]
		if item.Action >= 72 {
			continue
		}
		descriptor := 16 * uintptr(item.Action)
		argCount := int32(memmap.Uint32(0x587000, 255604+descriptor))
		for j := 0; j < int(argCount) && j < len(item.Args)/2; j++ {
			slot := 2 * j
			switch memmap.Uint32(0x587000, 255608+descriptor+4*uintptr(j)) {
			case 1:
				id := int32(item.Args[slot])
				if refs != nil {
					id = refs.AIObjects[i][j]
				}
				item.Args[slot] = 0
				if id != 0 {
					item.Args[slot] = uintptr(unsafe.Pointer(srv.ObjectByScriptID4ECF10(id)))
				}
			case 2:
				index := uint32(item.Args[slot])
				if refs != nil {
					index = refs.AIWaypoints[i][j]
				}
				item.Args[slot] = 0
				if index != 0 {
					item.Args[slot] = uintptr(unsafe.Pointer(srv.WPs.ByInd(int(index))))
				}
			}
		}
	}
}
