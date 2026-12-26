package legacy

import (
	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

type objectIsCoopPlayerPixieHooks struct {
	pixieTypeInd          func() int
	gameCoop              func() bool
	findParentChainPlayer func(*server.Object) *server.Object
}

func objectIsCoopPlayerPixie_4E5B80(obj *server.Object, hooks objectIsCoopPlayerPixieHooks) bool {
	pixieTypeInd := hooks.pixieTypeInd()
	if obj == nil || !obj.Class().Has(object.ClassMissile) {
		return false
	}
	if !hooks.gameCoop() || int(obj.TypeInd) != pixieTypeInd {
		return false
	}
	owner := hooks.findParentChainPlayer(obj)
	return owner != nil && owner.Class().Has(object.ClassPlayer)
}

func objectIsOfflineMigratingMonster_4E5B50(obj *server.Object, gameOnline bool) bool {
	return !gameOnline &&
		obj.Class().Has(object.ClassMonster) &&
		obj.SubClass().AsMonster().Has(object.MonsterMigrate)
}

// IsOfflineMigratingMonster_4E5B50 checks ClassMonster and MonsterMigrate in offline play.
// GAME.EXE PE32 file offset 0xE5B50.
func IsOfflineMigratingMonster_4E5B50(obj *server.Object) bool {
	return IsOfflineMigratingMonsterInWorld_4E5B50(nil, obj)
}

func IsOfflineMigratingMonsterInWorld_4E5B50(world *server.Server, obj *server.Object) bool {
	return objectIsOfflineMigratingMonster_4E5B50(obj, GameFlagsInWorld_40A5B0(world).Has(noxflags.GameOnline))
}

func objectIsCoopPlayerPixieRuntime_4E5B80(obj *server.Object) bool {
	return IsCoopPlayerPixieInWorld_4E5B80(GetServer().S(), obj)
}

func IsCoopPlayerPixieInWorld_4E5B80(world *server.Server, obj *server.Object) bool {
	return objectIsCoopPlayerPixie_4E5B80(obj, objectIsCoopPlayerPixieHooks{
		pixieTypeInd: world.Types.PixieID,
		gameCoop: func() bool {
			return GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeCoop)
		},
		findParentChainPlayer: (*server.Object).FindOwnerChainPlayer,
	})
}
