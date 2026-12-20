package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// readMonsterMapTargetsPE32 copies the temporary target IDs from a PE32
// record. The action resolver will read its own IDs directly from the stack.
func readMonsterMapTargetsPE32(update *server.MonsterUpdateData) *server.MonsterActionRefs {
	refs := new(server.MonsterActionRefs)
	for i := 0; i < int(update.SightTargetCount) && i < len(refs.Seen); i++ {
		refs.Seen[i] = int32(uintptr(unsafe.Pointer(update.SightTargets[i])))
	}
	refs.Current = int32(uintptr(unsafe.Pointer(update.CurrentEnemy)))
	refs.HeardSourceScriptID = int32(update.HeardSourceNetCode)
	refs.PreviousEnemyScriptID = int32(update.PreviousEnemyNetCode)
	refs.Preferred = int32(uintptr(unsafe.Pointer(update.PreferredEnemy)))
	for i := 0; i < int(update.PathTraversalCount) && i < len(refs.TraversalScriptIDs); i++ {
		refs.TraversalScriptIDs[i] = int32(update.PathTraversalNetCodes[i])
	}
	return refs
}
