package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

// restoreMonsterMapReferences4DBAFB follows GAME.EXE's saved-map order:
// sight targets, current enemy, actions, heard source, previous enemy,
// preferred enemy, and path traversal references.
func restoreMonsterMapReferences4DBAFB(obj *server.Object) {
	if obj == nil || obj.UpdateData == nil {
		return
	}
	update := obj.UpdateDataMonster()
	savedRefs := obj.TakeMonsterActionRefs()
	targetRefs := savedRefs
	if targetRefs == nil {
		if cgoABIPointerSize != 4 {
			return
		}
		targetRefs = readMonsterMapTargetsPE32(update)
	}

	srv := obj.Server()
	for i := 0; i < int(update.SightTargetCount); i++ {
		target := srv.ObjectByScriptID4ECF10(targetRefs.Seen[i])
		update.SightTargets[i] = target
		if target == nil {
			update.SightTargetCount = 0
			break
		}
	}
	update.CurrentEnemy = srv.ObjectByScriptID4ECF10(targetRefs.Current)
	if !obj.ObjFlags.Has(object.FlagMarked) {
		resolveMonsterActionRefs52BAF0(obj, savedRefs)
	}
	update.HeardSourceNetCode = monsterMapTargetNetCode4DBB6D(srv, targetRefs.HeardSourceScriptID)
	update.PreviousEnemyNetCode = monsterMapTargetNetCode4DBB6D(srv, targetRefs.PreviousEnemyScriptID)
	update.PreferredEnemy = srv.ObjectByScriptID4ECF10(targetRefs.Preferred)
	for i := 0; i < int(update.PathTraversalCount); i++ {
		target := srv.ObjectByScriptID4ECF10(targetRefs.TraversalScriptIDs[i])
		if target == nil {
			update.PathTraversalCount = 0
			break
		}
		update.PathTraversalNetCodes[i] = target.NetCode
	}
}

func monsterMapTargetNetCode4DBB6D(srv *server.Server, scriptID int32) uint32 {
	if target := srv.ObjectByScriptID4ECF10(scriptID); target != nil {
		return target.NetCode
	}
	return 0
}

// GAME.EXE reads IDs from the argument slots. Pure Go map loads keep those
// IDs in refs until the objects and waypoints are available.
func resolveMonsterActionRefs52BAF0(obj *server.Object, refs *server.MonsterActionRefs) {
	update := obj.UpdateDataMonster()
	srv := obj.Server()
	for i := 0; i <= int(update.AIStackIndex) && i < len(update.AIStack); i++ {
		item := &update.AIStack[i]
		if item.Action >= monsterSavedActionCount {
			continue
		}
		for j, kind := range monsterSavedActionArgs[item.Action] {
			slot := 2 * j
			switch kind {
			case monsterActionArgObject:
				id := int32(item.Args[slot])
				if refs != nil {
					id = refs.AIObjects[i][j]
				}
				item.Args[slot] = 0
				if id != 0 {
					item.Args[slot] = uintptr(unsafe.Pointer(srv.ObjectByScriptID4ECF10(id)))
				}
			case monsterActionArgWaypoint:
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
