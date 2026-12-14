package legacy

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"unsafe"

	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

const monsterActionXferVersion529CE0 = 4

func monsterRWActionWordPair529CE0(cf *cryptfile.CryptFile, left, right *uint32) error {
	var buf [8]byte
	binary.LittleEndian.PutUint32(buf[:4], *left)
	binary.LittleEndian.PutUint32(buf[4:], *right)
	if err := monsterRWBytes528DB0(cf, buf[:]); err != nil {
		return err
	}
	if cf.ReadOnly() {
		*left = binary.LittleEndian.Uint32(buf[:4])
		*right = binary.LittleEndian.Uint32(buf[4:])
	}
	return nil
}

func monsterRWActionFloatPair529CE0(cf *cryptfile.CryptFile, x, y *float32) error {
	left, right := math.Float32bits(*x), math.Float32bits(*y)
	if err := monsterRWActionWordPair529CE0(cf, &left, &right); err != nil {
		return err
	}
	if cf.ReadOnly() {
		*x, *y = math.Float32frombits(left), math.Float32frombits(right)
	}
	return nil
}

// The whole path is one item in the original CRC stream. An empty path
// still writes one zero-byte item, just like an empty action string.
func monsterRWActionPath529CE0(cf *cryptfile.CryptFile, path []types.Pointf) error {
	if len(path) == 0 && !cf.ReadOnly() {
		_, err := cf.Write(nil)
		return err
	}
	var buf [8 * len(server.MonsterUpdateData{}.DetailedPathPoints)]byte
	data := buf[:8*len(path)]
	if !cf.ReadOnly() {
		for i, point := range path {
			binary.LittleEndian.PutUint32(data[8*i:], math.Float32bits(point.X))
			binary.LittleEndian.PutUint32(data[8*i+4:], math.Float32bits(point.Y))
		}
	}
	if err := monsterRWBytes528DB0(cf, data); err != nil {
		return err
	}
	if cf.ReadOnly() {
		for i := range path {
			path[i].X = math.Float32frombits(binary.LittleEndian.Uint32(data[8*i:]))
			path[i].Y = math.Float32frombits(binary.LittleEndian.Uint32(data[8*i+4:]))
		}
	}
	return nil
}

func monsterXferActionData529CE0(cf *cryptfile.CryptFile, obj *server.Object, refs *server.MonsterActionRefs, clampOnWrite bool) error {
	ud := obj.UpdateDataMonster()
	version, err := monsterRWU16(cf, monsterActionXferVersion529CE0)
	if err != nil {
		return fmt.Errorf("action version: %w", err)
	}
	if version > monsterActionXferVersion529CE0 {
		return fmt.Errorf("unsupported action version %d", version)
	}
	enabled := byte(0)
	if noxflags.HasGame(noxflags.GameHost) && !noxflags.HasGame(noxflags.GameMapGeneration) {
		enabled = 1
	}
	if version >= 2 {
		enabled, err = monsterRWU8(cf, enabled)
		if err != nil {
			return fmt.Errorf("action enabled: %w", err)
		}
		if enabled == 0 {
			return nil
		}
	}

	frame := obj.Server().Frame()
	storedFrame, err := monsterRWU32(cf, frame)
	if err != nil {
		return fmt.Errorf("action frame: %w", err)
	}
	delta := int32(frame - storedFrame)
	// The original C entry also clamps live deadlines after writing them.
	clampDeadlines := cf.ReadOnly() || clampOnWrite
	if _, err = monsterRWU32(cf, 0); err != nil {
		return fmt.Errorf("action scratch: %w", err)
	}
	if err := monsterXferActionPathState529CE0(cf, obj, ud, delta); err != nil {
		return err
	}
	if err := monsterXferActionMotionState529CE0(cf, ud, version, delta, clampDeadlines); err != nil {
		return err
	}
	if err := monsterXferActionStack529CE0(cf, ud, refs, delta); err != nil {
		return err
	}
	if err := monsterXferActionTargets529CE0(cf, ud, refs, delta, clampDeadlines); err != nil {
		return err
	}
	if err := monsterXferActionDialog529CE0(cf, ud); err != nil {
		return err
	}
	if version < 4 {
		return nil
	}
	return monsterXferActionDataV4Tail529CE0(cf, obj, refs, delta, clampDeadlines)
}

func monsterXferActionPathState529CE0(cf *cryptfile.CryptFile, obj *server.Object, ud *server.MonsterUpdateData, delta int32) error {
	var err error
	if ud.DetailedPathCount, err = monsterRWU32(cf, ud.DetailedPathCount); err != nil {
		return fmt.Errorf("path count: %w", err)
	}
	if ud.DetailedPathCount > uint32(len(ud.DetailedPathPoints)) {
		return fmt.Errorf("path count %d exceeds %d", ud.DetailedPathCount, len(ud.DetailedPathPoints))
	}
	if err := monsterRWActionPath529CE0(cf, ud.DetailedPathPoints[:ud.DetailedPathCount]); err != nil {
		return fmt.Errorf("path: %w", err)
	}
	if ud.DetailedPathIndex, err = monsterRWU32(cf, ud.DetailedPathIndex); err != nil {
		return fmt.Errorf("field67: %w", err)
	}
	if err := monsterRWActionFloatPair529CE0(cf, &ud.DetailedPathTarget.X, &ud.DetailedPathTarget.Y); err != nil {
		return fmt.Errorf("field68: %w", err)
	}
	if ud.DetailedPathFrame, err = monsterRWU32(cf, ud.DetailedPathFrame); err != nil {
		return fmt.Errorf("field70: %w", err)
	}
	detailedPathResult, err := monsterRWU8(cf, ud.DetailedPathResult())
	if err != nil {
		return fmt.Errorf("field71: %w", err)
	}
	ud.SetDetailedPathResult(detailedPathResult)
	if cf.ReadOnly() {
		ud.DetailedPathFrame = monsterShiftFrame528DB0(ud.DetailedPathFrame, delta)
	}

	if ud.WaypointCount, err = monsterRWU32(cf, ud.WaypointCount); err != nil {
		return fmt.Errorf("waypoint count: %w", err)
	}
	if ud.WaypointCount > uint32(len(ud.Waypoints)) {
		return fmt.Errorf("waypoint count %d exceeds %d", ud.WaypointCount, len(ud.Waypoints))
	}
	for i := 0; i < int(ud.WaypointCount); i++ {
		ind := uint32(0)
		if !cf.ReadOnly() && ud.Waypoints[i] != nil {
			ind = ud.Waypoints[i].Index
		}
		ind, err = monsterRWU32(cf, ind)
		if err != nil {
			return fmt.Errorf("waypoint[%d]: %w", i, err)
		}
		if cf.ReadOnly() {
			ud.Waypoints[i] = obj.Server().WPs.PendingByInd(int(ind))
		}
	}
	if ud.WaypointIndex, err = monsterRWU32(cf, ud.WaypointIndex); err != nil {
		return fmt.Errorf("field91: %w", err)
	}
	if err := monsterRWActionWordPair529CE0(cf, &ud.WaypointTargetXBits, &ud.WaypointTargetYBits); err != nil {
		return fmt.Errorf("field92 and field93: %w", err)
	}
	if ud.HomeDirection, err = monsterRWU32(cf, ud.HomeDirection); err != nil {
		return fmt.Errorf("direction94: %w", err)
	}
	if err := monsterRWActionFloatPair529CE0(cf, &ud.HomePosition.X, &ud.HomePosition.Y); err != nil {
		return fmt.Errorf("pos95: %w", err)
	}
	return nil
}

func monsterXferActionMotionState529CE0(cf *cryptfile.CryptFile, ud *server.MonsterUpdateData, version uint16, delta int32, clampDeadlines bool) error {
	soundName := ""
	if !cf.ReadOnly() {
		soundName = sound.ID(ud.HeardSoundID).String()
	}
	soundName, err := monsterRWString8(cf, soundName)
	if err != nil {
		return fmt.Errorf("sound: %w", err)
	}
	if cf.ReadOnly() {
		ud.HeardSoundID = uint32(sound.ByName(soundName))
	}
	if err := monsterRWActionFloatPair529CE0(cf, &ud.HeardSoundX, &ud.HeardSoundY); err != nil {
		return fmt.Errorf("field99: %w", err)
	}
	if ud.HeardSoundFrame, err = monsterRWU32(cf, ud.HeardSoundFrame); err != nil {
		return fmt.Errorf("field101: %w", err)
	}
	if cf.ReadOnly() {
		ud.HeardSoundFrame = monsterShiftFrame528DB0(ud.HeardSoundFrame, delta)
	}
	for _, it := range []struct {
		name string
		p    *uint8
	}{
		{"field120.1", &ud.AnimationFrame},
		{"field120.2", &ud.AnimationFrameTicks},
		{"field120.3", &ud.AnimationFinished},
	} {
		if *it.p, err = monsterRWU8(cf, *it.p); err != nil {
			return fmt.Errorf("%s: %w", it.name, err)
		}
	}
	if version < 3 {
		if _, err := monsterRWU32(cf, 0); err != nil {
			return fmt.Errorf("version %d compatibility word: %w", version, err)
		}
	}
	if ud.MoveProgressFrame, err = monsterRWU32(cf, ud.MoveProgressFrame); err != nil {
		return fmt.Errorf("field124: %w", err)
	}
	if err := monsterRWActionWordPair529CE0(cf, &ud.MoveProgressXBits, &ud.MoveProgressYBits); err != nil {
		return fmt.Errorf("field125 and field126: %w", err)
	}
	if cf.ReadOnly() {
		ud.MoveProgressFrame = monsterShiftFrame528DB0(ud.MoveProgressFrame, delta)
	}
	if _, err = monsterRWU32(cf, ud.WaypointCount); err != nil {
		return fmt.Errorf("waypoint loop scratch: %w", err)
	}
	if ud.NextEnemySightSoundFrame, err = monsterRWU32(cf, ud.NextEnemySightSoundFrame); err != nil {
		return fmt.Errorf("field134: %w", err)
	}
	if ud.PathRetryFrame, err = monsterRWU32(cf, ud.PathRetryFrame); err != nil {
		return fmt.Errorf("field135: %w", err)
	}
	if clampDeadlines {
		ud.NextEnemySightSoundFrame = monsterShiftFrame528DB0(ud.NextEnemySightSoundFrame, delta)
		ud.PathRetryFrame = monsterShiftFrame528DB0(ud.PathRetryFrame, delta)
	}
	return nil
}

func monsterXferActionStack529CE0(cf *cryptfile.CryptFile, ud *server.MonsterUpdateData, refs *server.MonsterActionRefs, delta int32) error {
	stackInd, err := monsterRWU8(cf, byte(ud.AIStackIndex))
	if err != nil {
		return fmt.Errorf("AI stack index: %w", err)
	}
	ud.AIStackIndex = int8(stackInd)
	if ud.AIStackIndex >= int8(len(ud.AIStack)) {
		return fmt.Errorf("AI stack index %d exceeds %d", ud.AIStackIndex, len(ud.AIStack)-1)
	}
	for i := 0; i <= int(ud.AIStackIndex); i++ {
		if err := monsterXferAIStackItem52A440(cf, &ud.AIStack[i], &refs.AIObjects[i], &refs.AIWaypoints[i], delta); err != nil {
			return fmt.Errorf("AI stack[%d]: %w", i, err)
		}
	}
	return nil
}

func monsterXferActionTargets529CE0(cf *cryptfile.CryptFile, ud *server.MonsterUpdateData, refs *server.MonsterActionRefs, delta int32, clampDeadlines bool) error {
	var err error
	if ud.SightTargetCount, err = monsterRWU8(cf, ud.SightTargetCount); err != nil {
		return fmt.Errorf("seen-enemy count: %w", err)
	}
	if int(ud.SightTargetCount) > len(ud.SightTargets) {
		return fmt.Errorf("seen-enemy count %d exceeds %d", ud.SightTargetCount, len(ud.SightTargets))
	}
	for i := 0; i < int(ud.SightTargetCount); i++ {
		id := int32(0)
		if !cf.ReadOnly() && ud.SightTargets[i] != nil {
			id = ud.SightTargets[i].ScriptIDVal
		}
		id, err = monsterRWI32(cf, id)
		if err != nil {
			return fmt.Errorf("seen enemy[%d]: %w", i, err)
		}
		if cf.ReadOnly() {
			refs.Seen[i] = id
			ud.SightTargets[i] = nil
		}
	}
	current := int32(0)
	if !cf.ReadOnly() && ud.CurrentEnemy != nil {
		current = ud.CurrentEnemy.ScriptIDVal
	}
	if current, err = monsterRWI32(cf, current); err != nil {
		return fmt.Errorf("current enemy: %w", err)
	}
	if cf.ReadOnly() {
		refs.Current = current
		ud.CurrentEnemy = nil
	}
	if ud.LastEnemyScanFrame, err = monsterRWU32(cf, ud.LastEnemyScanFrame); err != nil {
		return fmt.Errorf("field301: %w", err)
	}
	if clampDeadlines {
		ud.LastEnemyScanFrame = monsterShiftFrame528DB0(ud.LastEnemyScanFrame, delta)
	}
	return nil
}

func monsterXferActionDialog529CE0(cf *cryptfile.CryptFile, ud *server.MonsterUpdateData) error {
	var err error
	if ud.DialogStartFunc, err = monsterRWI32(cf, ud.DialogStartFunc); err != nil {
		return fmt.Errorf("dialog start: %w", err)
	}
	if ud.DialogEndFunc, err = monsterRWI32(cf, ud.DialogEndFunc); err != nil {
		return fmt.Errorf("dialog end: %w", err)
	}
	if ud.DialogFlags, err = monsterRWU8(cf, ud.DialogFlags); err != nil {
		return fmt.Errorf("dialog flags: %w", err)
	}
	if ud.DialogResult, err = monsterRWU8(cf, ud.DialogResult); err != nil {
		return fmt.Errorf("dialog result: %w", err)
	}
	portrait, err := monsterRWString8(cf, cStringBytes528DB0(ud.DialogPortraitBuf[:]))
	if err != nil {
		return fmt.Errorf("dialog portrait: %w", err)
	}
	if len(portrait) >= len(ud.DialogPortraitBuf) {
		return fmt.Errorf("dialog portrait length %d exceeds %d", len(portrait), len(ud.DialogPortraitBuf)-1)
	}
	if cf.ReadOnly() {
		setCStringBytes528DB0(ud.DialogPortraitBuf[:], portrait)
	}
	return nil
}

func monsterXferAIStackItem52A440(cf *cryptfile.CryptFile, item *server.AIStackItem, objectIDs *[2]int32, waypointIDs *[2]uint32, delta int32) error {
	actionName := ai.ActionType(item.Action).String()
	// Slot 39 is unnamed in the original wire table. Keep String's
	// diagnostic spelling separate from the serialized action name.
	if name, ok := monsterActionNameNative534650(item.Action); ok {
		actionName = name
	}
	if cf.ReadOnly() {
		actionName = ""
	}
	var err error
	actionName, err = monsterRWString8(cf, actionName)
	if err != nil {
		return fmt.Errorf("action name: %w", err)
	}
	if cf.ReadOnly() {
		item.Action = uint32(monsterActionByName528DB0(actionName, 72, ai.ACTION_IDLE))
		if actionName == "" {
			item.Action = 39
		}
		item.Args = [4]uintptr{}
	}
	action := int(item.Action)
	if action < 0 || action >= 72 {
		return fmt.Errorf("invalid action %d", action)
	}
	argCount := int(memmap.Uint8(0x587000, uintptr(255604+16*action)))
	storedCount, err := monsterRWU8(cf, byte(argCount))
	if err != nil {
		return fmt.Errorf("argument count: %w", err)
	}
	if cf.ReadOnly() && int(storedCount) != argCount {
		return fmt.Errorf("action %d argument count %d, want %d", action, storedCount, argCount)
	}
	if argCount > 2 {
		return fmt.Errorf("action %d argument count %d exceeds native slots", action, argCount)
	}
	for i := 0; i < argCount; i++ {
		slot := 2 * i
		kind := memmap.Uint32(0x587000, uintptr(255608+4*(i+4*action)))
		switch kind {
		case 0:
			// A PE32 vector is one eight-byte I/O/CRC item, not two
			// scalar items or two native-width uintptrs.
			var buf [8]byte
			binary.LittleEndian.PutUint32(buf[:4], uint32(item.Args[slot]))
			binary.LittleEndian.PutUint32(buf[4:], uint32(item.Args[slot+1]))
			var n int
			if cf.ReadOnly() {
				n, err = io.ReadFull(cf, buf[:])
				if n >= 4 {
					item.Args[slot] = uintptr(binary.LittleEndian.Uint32(buf[:4]))
				}
				if n == 4 && err == io.ErrUnexpectedEOF {
					// Preserve the native reader's complete-word commit
					// and second-word EOF error, without admitting CRC
					// for an incomplete eight-byte item.
					err = io.EOF
				}
			} else {
				n, err = cf.Write(buf[:])
				if err == nil && n != len(buf) {
					err = io.ErrShortWrite
				}
			}
			if err != nil {
				return fmt.Errorf("argument %d.%d: %w", i, min(n/4, 1), err)
			}
			item.Args[slot] = uintptr(binary.LittleEndian.Uint32(buf[:4]))
			item.Args[slot+1] = uintptr(binary.LittleEndian.Uint32(buf[4:]))
		case 1:
			id := int32(0)
			if !cf.ReadOnly() {
				if target := item.ArgObj(slot); target != nil {
					id = target.ScriptIDVal
				}
			}
			id, err = monsterRWI32(cf, id)
			if err != nil {
				return fmt.Errorf("object argument %d: %w", i, err)
			}
			if cf.ReadOnly() {
				objectIDs[i] = id
				item.Args[slot] = 0
			}
		case 2:
			ind := uint32(0)
			if !cf.ReadOnly() && item.Args[slot] != 0 {
				ind = legacyActionWaypointIndex(item.Args[slot])
			}
			ind, err = monsterRWU32(cf, ind)
			if err != nil {
				return fmt.Errorf("waypoint argument %d: %w", i, err)
			}
			if cf.ReadOnly() {
				waypointIDs[i] = ind
				item.Args[slot] = 0
			}
		case 3, 4, 6:
			value, e := monsterRWU32(cf, uint32(item.Args[slot]))
			if e != nil {
				return fmt.Errorf("argument %d kind %d: %w", i, kind, e)
			}
			item.Args[slot] = uintptr(value)
		case 5:
			value, e := monsterRWU32(cf, uint32(item.Args[slot]))
			if e != nil {
				return fmt.Errorf("frame argument %d: %w", i, e)
			}
			if cf.ReadOnly() {
				value = monsterShiftFrame528DB0(value, delta)
			}
			item.Args[slot] = uintptr(value)
		case 7:
			value, e := monsterRWU8(cf, byte(item.Args[slot]))
			if e != nil {
				return fmt.Errorf("byte argument %d: %w", i, e)
			}
			item.Args[slot] = uintptr(value)
		default:
			return fmt.Errorf("action %d argument %d has unknown kind %d", action, i, kind)
		}
	}
	if item.Started, err = monsterRWU32(cf, item.Started); err != nil {
		return fmt.Errorf("field5: %w", err)
	}
	return nil
}

func monsterXferActionDataV4Tail529CE0(cf *cryptfile.CryptFile, obj *server.Object, refs *server.MonsterActionRefs, delta int32, clampDeadlines bool) error {
	ud := obj.UpdateDataMonster()
	var err error
	for _, it := range []struct {
		name string
		p    *uint32
	}{
		{"field1", &ud.DamageCarryBits},
		{"reserved action word +0x120", &ud.ReservedActionWord120},
		{"reserved action word +0x124", &ud.ReservedActionWord124},
	} {
		if *it.p, err = monsterRWU32(cf, *it.p); err != nil {
			return fmt.Errorf("%s: %w", it.name, err)
		}
	}
	heardSourceScriptID := int32(0)
	if !cf.ReadOnly() {
		if target := monsterObjectByNetCode528DB0(obj.Server(), ud.HeardSourceNetCode); target != nil {
			heardSourceScriptID = target.ScriptIDVal
		}
	}
	if heardSourceScriptID, err = monsterRWI32(cf, heardSourceScriptID); err != nil {
		return fmt.Errorf("field98 reference: %w", err)
	}
	if cf.ReadOnly() {
		refs.HeardSourceScriptID = heardSourceScriptID
		ud.HeardSourceNetCode = 0
	}
	if ud.ZombieReviveDelay, err = monsterRWU32(cf, ud.ZombieReviveDelay); err != nil {
		return fmt.Errorf("field123: %w", err)
	}
	for _, it := range []struct {
		name  string
		p     *uint32
		frame bool
	}{
		{"field127", &ud.MoveAttemptFrame, true},
		{"field128", &ud.NextAttackFrame, true},
		{"field129", &ud.HandledDamageFrame, true},
		{"field130", &ud.PendingHitFrame, true},
		{"field132", &ud.IdleSoundFrameOrAction, true},
		{"field133", &ud.NextHurtSoundFrame, true},
		{"field131", &ud.NearestEnemyDistanceBits, false},
		{"field137", &ud.ActionResetFrame, true},
	} {
		if *it.p, err = monsterRWU32(cf, *it.p); err != nil {
			return fmt.Errorf("%s: %w", it.name, err)
		}
		if clampDeadlines && it.frame {
			*it.p = monsterShiftFrame528DB0(*it.p, delta)
		}
	}
	if ud.Stamina, err = monsterRWU8(cf, ud.Stamina); err != nil {
		return fmt.Errorf("field282.0: %w", err)
	}
	previousEnemyScriptID := int32(0)
	if !cf.ReadOnly() {
		if target := monsterObjectByNetCode528DB0(obj.Server(), ud.PreviousEnemyNetCode); target != nil {
			previousEnemyScriptID = target.ScriptIDVal
		}
	}
	if previousEnemyScriptID, err = monsterRWI32(cf, previousEnemyScriptID); err != nil {
		return fmt.Errorf("field300 reference: %w", err)
	}
	if cf.ReadOnly() {
		refs.PreviousEnemyScriptID = previousEnemyScriptID
		ud.PreviousEnemyNetCode = 0
	}
	if ud.NextEnemyScanFrame, err = monsterRWU32(cf, ud.NextEnemyScanFrame); err != nil {
		return fmt.Errorf("field302: %w", err)
	}
	if ud.LastSightTraceFrame, err = monsterRWU32(cf, ud.LastSightTraceFrame); err != nil {
		return fmt.Errorf("field303: %w", err)
	}
	if clampDeadlines {
		ud.NextEnemyScanFrame = monsterShiftFrame528DB0(ud.NextEnemyScanFrame, delta)
		ud.LastSightTraceFrame = monsterShiftFrame528DB0(ud.LastSightTraceFrame, delta)
	}
	preferred := int32(0)
	if !cf.ReadOnly() && ud.PreferredEnemy != nil {
		preferred = ud.PreferredEnemy.ScriptIDVal
	}
	if preferred, err = monsterRWI32(cf, preferred); err != nil {
		return fmt.Errorf("preferred enemy: %w", err)
	}
	if cf.ReadOnly() {
		refs.Preferred = preferred
		ud.PreferredEnemy = nil
	}
	if ud.PathTraversalCount, err = monsterRWU8(cf, ud.PathTraversalCount); err != nil {
		return fmt.Errorf("field535 reference count: %w", err)
	}
	if int(ud.PathTraversalCount) > len(ud.PathTraversalNetCodes) {
		return fmt.Errorf("field535 reference count %d exceeds %d", ud.PathTraversalCount, len(ud.PathTraversalNetCodes))
	}
	for i := 0; i < int(ud.PathTraversalCount); i++ {
		id := int32(0)
		if !cf.ReadOnly() {
			if target := monsterObjectByNetCode528DB0(obj.Server(), ud.PathTraversalNetCodes[i]); target != nil {
				id = target.ScriptIDVal
			}
		}
		id, err = monsterRWI32(cf, id)
		if err != nil {
			return fmt.Errorf("field535 reference[%d]: %w", i, err)
		}
		if cf.ReadOnly() {
			refs.TraversalScriptIDs[i] = id
			ud.PathTraversalNetCodes[i] = 0
		}
	}
	return nil
}

func monsterObjectByNetCode528DB0(srv *server.Server, code uint32) *server.Object {
	if code == 0 {
		return nil
	}
	return srv.ObjectFromNetCode4ECCB0(code)
}

func monsterShiftFrame528DB0(value uint32, delta int32) uint32 {
	return uint32(max(shiftedMonsterActionFrame(value, delta), 1))
}

func shiftedMonsterActionFrame(value uint32, delta int32) int32 {
	return int32(value + uint32(delta))
}

//go:nocheckptr
func legacyActionWaypointIndex(address uintptr) uint32 {
	return (*server.Waypoint)(unsafe.Pointer(address)).Index
}
