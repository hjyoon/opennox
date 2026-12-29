package opennox

import (
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// initializeMonsterFromDefinition_54C480 loads the original sound and monster
// definitions before applying creation defaults to the cached update record.
func initializeMonsterFromDefinition_54C480(monster *server.Object) {
	world := noxServer
	update := monster.UpdateDataMonster()
	thingName := world.Types.ByInd(int(monster.TypeInd)).ID()
	update.SoundSet = legacy.Nox_xxx_getDefaultSoundSet_424350(thingName)
	definition := legacy.MonsterDefinitionByType_517560(int(monster.TypeInd))
	world.Server.InitializeMonsterCreationState54C480(monster, update, definition, legacy.Nox_xxx_monsterAutoSpells_54C0C0)
}
