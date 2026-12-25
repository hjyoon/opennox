package legacy

import (
	"encoding/binary"
	"fmt"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

// The caller supplies the monster update record captured on entry. NPCs also
// capture their callback names on entry. Monsters read them at 00528EA3.
func transferCreatureMapPrelude528E38(
	cf *cryptfile.CryptFile,
	obj *server.Object,
	update *server.MonsterUpdateData,
	names *server.MapScriptCallbackNames,
	version int,
	npc bool,
) error {
	var direction [8]byte
	if !cf.ReadOnly() {
		var indexed server.IndexedDirectionVector509E20
		server.IndexedDirection509E20(int32(obj.FacingDirection), &indexed)
		binary.LittleEndian.PutUint32(direction[0:4], uint32(indexed.X))
		binary.LittleEndian.PutUint32(direction[4:8], uint32(indexed.Y))
	}
	// The original transfers both direction components together.
	if err := monsterRWBytes528DB0(cf, direction[:]); err != nil {
		return fmt.Errorf("direction: %w", err)
	}
	if !npc && version >= 3 {
		names = obj.MapScriptCallbackNames()
	}
	if err := transferCreatureMapCallbacks528E61(cf, obj.Server(), update, names, version, npc); err != nil {
		return err
	}
	if cf.ReadOnly() {
		angle := server.Dir16(server.DirectionToAngle509E00(&server.DirectionInitData{
			X: int32(binary.LittleEndian.Uint32(direction[0:4])),
			Y: int32(binary.LittleEndian.Uint32(direction[4:8])),
		}))
		obj.NextFacingDirection = angle
		obj.FacingDirection = angle
	}
	if npc || !cf.ReadOnly() || version >= 11 {
		if _, err := monsterRWU32(cf, 0); err != nil {
			return fmt.Errorf("direction scratch: %w", err)
		}
	}
	return nil
}

func transferCreatureMapCallbacks528E61(
	cf *cryptfile.CryptFile, world *server.Server, update *server.MonsterUpdateData, names *server.MapScriptCallbackNames, version int, npc bool,
) error {
	callbacks := [...]struct {
		name string
		cb   *server.ScriptCallback
		slot server.MapScriptCallbackNameSlot
	}{
		{"enemy sighted", &update.ScriptEnemySighted, server.MapScriptNameMonsterEnemySighted},
		{"death", &update.ScriptDeath, server.MapScriptNameMonsterDeath},
		{"looking for enemy", &update.ScriptLookingForEnemy, server.MapScriptNameMonsterLookingForEnemy},
		{"change focus", &update.ScriptChangeFocus, server.MapScriptNameMonsterChangeFocus},
		{"is hit", &update.ScriptIsHit, server.MapScriptNameMonsterIsHit},
		{"retreat", &update.ScriptRetreat, server.MapScriptNameMonsterRetreat},
		{"collision", &update.ScriptCollision, server.MapScriptNameMonsterCollision},
		{"hear enemy", &update.ScriptHearEnemy, server.MapScriptNameMonsterHearEnemy},
		{"end waypoint", &update.ScriptEndOfWaypoint, server.MapScriptNameMonsterEndOfWaypoint},
		{"lost enemy", &update.ScriptLostEnemy, server.MapScriptNameMonsterLostEnemy},
	}
	expandedVersion, lostEnemyVersion := 31, 52
	if npc {
		expandedVersion, lostEnemyVersion = 32, 50
	}
	count := 3
	if version >= expandedVersion {
		count = 9
	}
	if version >= lostEnemyVersion {
		count = len(callbacks)
	}
	legacyCallbacks := !npc && version < 3
	scriptDeps := scriptHandlerXferRuntimeDeps4F5580(cf, world)
	for _, field := range callbacks[:count] {
		if field.slot == server.MapScriptNameMonsterLookingForEnemy {
			low, err := monsterRWU16(cf, uint16(update.IdleCallbackDelayFrames))
			if err != nil {
				return fmt.Errorf("idle callback delay: %w", err)
			}
			update.IdleCallbackDelayFrames = update.IdleCallbackDelayFrames&0xffff0000 | uint32(low)
		}
		if legacyCallbacks {
			scriptCallbackInitFile4F5540(cf, field.cb)
			continue
		}
		if scriptHandlerXferNative4F5580(field.cb, names.Entry(field.slot), scriptDeps) == 0 {
			return fmt.Errorf("%s callback: script handler transfer failed", field.name)
		}
	}
	return nil
}
