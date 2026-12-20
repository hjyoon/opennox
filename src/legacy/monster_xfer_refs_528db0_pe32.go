package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

// resolveLegacyMonsterRefs528DB0 converts the temporary PE32 slots used by
// legacy 32-bit loaders that did not provide typed action references.
func resolveLegacyMonsterRefs528DB0(obj *server.Object) {
	ud := obj.UpdateDataMonster()
	refs := new(server.MonsterActionRefs)
	for i := 0; i < int(ud.SightTargetCount) && i < len(refs.Seen); i++ {
		refs.Seen[i] = int32(uintptr(unsafe.Pointer(ud.SightTargets[i])))
	}
	refs.Current = int32(uintptr(unsafe.Pointer(ud.CurrentEnemy)))
	refs.HeardSourceScriptID = int32(ud.HeardSourceNetCode)
	refs.PreviousEnemyScriptID = int32(ud.PreviousEnemyNetCode)
	refs.Preferred = int32(uintptr(unsafe.Pointer(ud.PreferredEnemy)))
	for i := 0; i < int(ud.PathTraversalCount) && i < len(refs.TraversalScriptIDs); i++ {
		refs.TraversalScriptIDs[i] = int32(ud.PathTraversalNetCodes[i])
	}
	if !obj.ObjFlags.Has(object.FlagMarked) && ud.AIStackIndex >= 0 {
		for i := 0; i <= int(ud.AIStackIndex) && i < len(refs.AIObjects); i++ {
			item := &ud.AIStack[i]
			if item.Action >= monsterSavedActionCount {
				continue
			}
			for j, kind := range monsterSavedActionArgs[item.Action] {
				slot := 2 * j
				switch kind {
				case monsterActionArgObject:
					refs.AIObjects[i][j] = int32(item.Args[slot])
				case monsterActionArgWaypoint:
					refs.AIWaypoints[i][j] = uint32(item.Args[slot])
				}
			}
		}
	}
	applyMonsterXferRefs528DB0(obj, refs)
}
