package server

import (
	"fmt"

	"github.com/opennox/libs/log"
)

var ScriptLog = log.New("script")

// ScriptEventType identifies the OpenNox hook for a legacy call site.
// GAME.EXE 00502490 receives the callback and two object pointers.
type ScriptEventType int

const (
	NoxEventCollide                          = ScriptEventType(1)  // GAME.EXE 0054FD58 invokes the collision callback with the other object as caller.
	NoxEventGeneratorSpawn                   = ScriptEventType(2)  // GAME.EXE 0054F213 passes the newly spawned monster as caller.
	NoxEventGeneratorDead                    = ScriptEventType(3)  // GAME.EXE 0054E65A passes the last damage source as caller.
	NoxEventMonsterRetreat                   = ScriptEventType(4)  // GAME.EXE 0054789F invokes ScriptRetreat at update offset 0x4E8.
	NoxEventMonsterIdle                      = ScriptEventType(5)  // GAME.EXE 00546888 invokes ScriptLookingForEnemy at update offset 0x4C8.
	NoxEventMonsterDone                      = ScriptEventType(6)  // GAME.EXE 0054500C invokes ScriptEndOfWaypoint after popping the action.
	NoxEventMonsterDead                      = ScriptEventType(7)  // GAME.EXE 00544C74 invokes ScriptDeath at update offset 0x4F0.
	NoxEventTriggerActivated                 = ScriptEventType(8)  // GAME.EXE 0053B2BB passes the collision target and the trigger.
	NoxEventTriggerDeactivated               = ScriptEventType(9)  // GAME.EXE 0053B27E passes a nil caller and the trigger.
	NoxEventToggleActivated                  = ScriptEventType(10) // GAME.EXE 0053B165 passes the collision target and the toggle.
	NoxEventToggleDeactivated                = ScriptEventType(11) // GAME.EXE 0053B118 passes a nil caller and the toggle.
	NoxEventMonsterReportEnemySighted_533030 = ScriptEventType(12) // GAME.EXE 00533067 invokes ScriptEnemySighted after the optional sound.
	NoxEventMonsterFightStart                = ScriptEventType(13) // GAME.EXE 00531E59 invokes ScriptChangeFocus with the current enemy.
	NoxEventMonsterSeeEnemy                  = ScriptEventType(14) // GAME.EXE 005288FB invokes ScriptEnemySighted after adding the visible enemy.
	NoxEventMonsterLostEnemy                 = ScriptEventType(15) // GAME.EXE 005285AA invokes ScriptLostEnemy with the lost target.
	NoxEventMonsterHearEnemy                 = ScriptEventType(16) // GAME.EXE 0050D184 resolves the source player and invokes ScriptHearEnemy.
	NoxEventMonsterIsHit                     = ScriptEventType(17) // GAME.EXE 0050A66C passes the damage source as caller.
	NoxEventInventoryPlace                   = ScriptEventType(18) // GAME.EXE 004F37B1 passes the new owner and the picked-up object.
	NoxEventGeneratorCollide                 = ScriptEventType(19) // GAME.EXE 004EBE2E invokes the generator collision callback for a player.
	NoxEventTrapdoorCollide                  = ScriptEventType(20) // GAME.EXE 004EAC7C invokes the trapdoor collision callback.
	NoxEventBombCollide                      = ScriptEventType(21) // GAME.EXE 004E972B invokes the bomb collision callback.
	NoxEventMonsterCollide                   = ScriptEventType(22) // GAME.EXE 004E83C7 passes the colliding object and the monster.
	NoxEventGeneratorDamage                  = ScriptEventType(23) // GAME.EXE 004E28E8 invokes the damage callback after a loss of health.
	NoxEventPolygonMonsterExit               = ScriptEventType(24) // GAME.EXE 00422121 calls the exit handler when no new polygon was found.
	NoxEventPolygonMonsterEnter              = ScriptEventType(25) // GAME.EXE 004220D5 calls the enter handler after leaving the old polygon.
	NoxEventPolygonMonsterLeaveForAnother    = ScriptEventType(26) // GAME.EXE 004220C0 calls the old polygon's exit handler before entering another.
	NoxEventPolygonPlayerExit                = ScriptEventType(27) // GAME.EXE 00421EEC calls the exit handler when the player leaves all polygons.
	NoxEventPolygonPlayerEnter               = ScriptEventType(28) // GAME.EXE 00421E5D calls the enter handler on a transition.
	NoxEventPolygonPlayerLeaveForAnother     = ScriptEventType(29) // GAME.EXE 00421D81 calls the old polygon's exit handler before entering another.
	NoxEventPlayerJoin                       = ScriptEventType(30) // 1
	NoxEventPlayerLeave                      = ScriptEventType(31) // 1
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
	case NoxEventMonsterRetreat:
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
	case NoxEventToggleActivated:
		return "ToggleXXX"
	case NoxEventToggleDeactivated:
		return "ToggleYYY"
	case NoxEventMonsterReportEnemySighted_533030:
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
