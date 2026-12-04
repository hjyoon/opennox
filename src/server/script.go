package server

import (
	"fmt"

	"github.com/opennox/libs/log"
)

var ScriptLog = log.New("script")

type ScriptEventType int

const (
	NoxEventCollide                       = ScriptEventType(1)  // 1+2
	NoxEventGeneratorSpawn                = ScriptEventType(2)  // 1+2
	NoxEventGeneratorDead                 = ScriptEventType(3)  // 1+2
	NoxEventMonsterMoveXXX                = ScriptEventType(4)  // 2
	NoxEventMonsterIdle                   = ScriptEventType(5)  // 2
	NoxEventMonsterDone                   = ScriptEventType(6)  // 2
	NoxEventMonsterDead                   = ScriptEventType(7)  // 2
	NoxEventTriggerActivated              = ScriptEventType(8)  // 1+2
	NoxEventTriggerDeactivated            = ScriptEventType(9)  // 2
	NoxEventToggleXXX                     = ScriptEventType(10) // 1+2
	NoxEventToggleYYY                     = ScriptEventType(11) // 2
	NoxEventMonsterYYY                    = ScriptEventType(12) // 1+2
	NoxEventMonsterFightStart             = ScriptEventType(13) // 1+2
	NoxEventMonsterSeeEnemy               = ScriptEventType(14) // 1+2
	NoxEventMonsterLostEnemy              = ScriptEventType(15) // 1+2
	NoxEventMonsterHearEnemy              = ScriptEventType(16) // 1+2 -- unit, heardMonster, raycastDistance
	NoxEventMonsterIsHit                  = ScriptEventType(17) // 1+2
	NoxEventInventoryPlace                = ScriptEventType(18) // 1+2
	NoxEventGeneratorCollide              = ScriptEventType(19) // 1+2
	NoxEventTrapdoorCollide               = ScriptEventType(20) // 1+2
	NoxEventBombCollide                   = ScriptEventType(21) // 1+2
	NoxEventMonsterCollide                = ScriptEventType(22) // 1+2
	NoxEventGeneratorDamage               = ScriptEventType(23) // 1+2
	NoxEventPolygonMonsterExit            = ScriptEventType(24) // GAME.EXE 00422121 calls the exit handler when no new polygon was found.
	NoxEventPolygonMonsterEnter           = ScriptEventType(25) // GAME.EXE 004220D5 calls the enter handler after leaving the old polygon.
	NoxEventPolygonMonsterLeaveForAnother = ScriptEventType(26) // GAME.EXE 004220C0 calls the old polygon's exit handler before entering another.
	NoxEventPolygonPlayerExit             = ScriptEventType(27) // GAME.EXE 00421EEC calls the exit handler when the player leaves all polygons.
	NoxEventPolygonPlayerEnter            = ScriptEventType(28) // GAME.EXE 00421E5D calls the enter handler on a transition.
	NoxEventPolygonPlayerLeaveForAnother  = ScriptEventType(29) // GAME.EXE 00421D81 calls the old polygon's exit handler before entering another.
	NoxEventPlayerJoin                    = ScriptEventType(30) // 1
	NoxEventPlayerLeave                   = ScriptEventType(31) // 1
)

func (ev ScriptEventType) String() string {
	switch ev {
	case 0:
		return "UnknownEvent"
	case NoxEventCollide:
		return "Collide"
	case NoxEventGeneratorSpawn:
		return "GeneratorSpawn"
	case NoxEventGeneratorDead:
		return "GeneratorDead"
	case NoxEventMonsterMoveXXX:
		return "MonsterMoveXXX"
	case NoxEventMonsterIdle:
		return "MonsterIdle"
	case NoxEventMonsterDone:
		return "MonsterDone"
	case NoxEventMonsterDead:
		return "MonsterDead"
	case NoxEventTriggerActivated:
		return "TriggerActivated"
	case NoxEventTriggerDeactivated:
		return "TriggerDeactivated"
	case NoxEventToggleXXX:
		return "ToggleXXX"
	case NoxEventToggleYYY:
		return "ToggleYYY"
	case NoxEventMonsterYYY:
		return "MonsterYYY"
	case NoxEventMonsterFightStart:
		return "MonsterFightStart"
	case NoxEventMonsterSeeEnemy:
		return "MonsterSeeEnemy"
	case NoxEventMonsterLostEnemy:
		return "MonsterLostEnemy"
	case NoxEventMonsterHearEnemy:
		return "MonsterHearEnemy"
	case NoxEventMonsterIsHit:
		return "MonsterZZZ"
	case NoxEventInventoryPlace:
		return "InventoryPlace"
	case NoxEventGeneratorCollide:
		return "GeneratorCollide"
	case NoxEventTrapdoorCollide:
		return "TrapdoorCollide"
	case NoxEventBombCollide:
		return "BombCollide"
	case NoxEventMonsterCollide:
		return "MonsterCollide"
	case NoxEventGeneratorDamage:
		return "GeneratorDamage"
	case NoxEventPolygonMonsterExit:
		return "PolygonEnterXXX"
	case NoxEventPolygonMonsterEnter:
		return "PolygonEnterYYY"
	case NoxEventPolygonMonsterLeaveForAnother:
		return "PolygonEnterZZZ"
	case NoxEventPolygonPlayerExit:
		return "PolygonPlayerXXX"
	case NoxEventPolygonPlayerEnter:
		return "PolygonPlayerEnter"
	case NoxEventPolygonPlayerLeaveForAnother:
		return "PolygonPlayerZZZ"
	default:
		return fmt.Sprintf("server.ScriptEventType(%d)", int(ev))
	}
}
