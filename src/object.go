package opennox

import (
	"encoding/binary"
	"image/color"
	"math"
	"time"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/script"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	ns4 "github.com/opennox/noxscript/ns/v4"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func asObject(p unsafe.Pointer) *Object {
	return (*Object)(p)
}
func asObjectS(p *server.Object) *Object {
	return (*Object)(unsafe.Pointer(p))
}

func (s *Server) getObjectGroupByID(id string) *script.ObjectGroup {
	g := s.MapGroups.GroupByID(id, server.MapGroupObjects)
	if g == nil {
		return nil
	}
	// may contain map name, so we load it again
	id = g.ID()
	var list []script.Object
	for it := g.First(); it != nil; it = it.Next() {
		if wl := s.Objs.GetObjectByInd(it.IndexOrWallX()); wl != nil {
			list = append(list, scrObject{asObjectS(wl)})
		}
	}
	return script.NewObjectGroup(id, list...)
}

func (s *Server) getObjectFromNetCode(code int) *server.Object { // nox_server_getObjectFromNetCode_4ECCB0
	return s.S().ObjectFromNetCode4ECCB0(uint32(code))
}

// DelayedDelete marks an object for removal at GAME.EXE 004E5CC0 (PE32 offset 0xE5CC0).
func (s *Server) DelayedDelete(deletingObject *server.Object) {
	delayedDeleteObject_4E5CC0(deletingObject, delayedDeleteObject4E5CC0Hooks{
		isCreatureMonitored:   server.Nox_xxx_creatureIsMonitored_500CC0,
		removeMonsterMonitors: legacy.UnitBecomeEnemy_4E7B60,
		removeFromInventory:   legacy.DetachInventoryItem_4ED0C0,
		cancelPlayerSpells:    legacy.Nox_xxx_playerCancelSpells_4FEAE0,
		questMode: func() bool {
			return noxflags.HasGame(noxflags.GameModeQuest)
		},
		questDeleteMonster: func(monster *server.Object) {
			s.S().MonsterSpawnDelete50E210(monster, server.MonsterSpawnDeleteRuntime50E210{
				DelayedDelete: s.DelayedDelete,
			})
		},
		removePlayerVotes: legacy.RemovePlayerVotes_506740,
		getPendingDeletionHead: func() *server.Object {
			return s.Objs.PendingDeletionList
		},
		setPendingDeletionHead: func(head *server.Object) {
			s.Objs.PendingDeletionList = head
		},
		frame:      s.Frame,
		changeTeam: legacy.Nox_xxx_netChangeTeamMb_419570,
	})
}

func (s *Server) DeleteAfter(obj *server.Object, frames uint32) {
	legacy.Nox_xxx_unitSetDecayTime_511660(obj, int(frames))
}

// FinalizeDeletingObjects drains the list at GAME.EXE 004E5EC0 (PE32 offset 0xE5EC0).
func (s *Server) FinalizeDeletingObjects() {
	finalizeDeletingObjects_4E5EC0(finalizeDeletingObjects4E5EC0Hooks{
		getPendingDeletionHead: func() *server.Object {
			return s.Objs.PendingDeletionList
		},
		setPendingDeletionHead: func(head *server.Object) {
			s.Objs.PendingDeletionList = head
		},
		finish: s.objectDeleteFinish,
	})
}

func (s *Server) visitDeletedObjects_4E5F00(callback deletedObjectVisit4E5F00, arg int32) {
	visitDeletedObjects_4E5F00(s.Objs.PendingDeletionList, s.Frame, callback, arg)
}

func (s *Server) objectDeleteFinish(deletingObject *server.Object) {
	objectDeleteFinish_4E5E80(deletingObject, objectDeleteFinish4E5E80Hooks{
		transferSlaves: s.S().ObjTransferSlaves,
		clearOwner: func(deletingObject *server.Object) {
			deletingObject.SetOwner(nil)
		},
		clearActivators: s.Activators.ClearOnObject,
		decay:           legacy.CancelObjectDecay_5116F0,
		dropAllItems: func(deletingObject *server.Object) {
			asObjectS(deletingObject).dropAllItems()
		},
		finalize: s.ObjectDeleteLast,
		free: func(deletingObject *server.Object) {
			s.Objs.FreeObject(deletingObject)
		},
	})
}

// ObjectDeleteLast detaches a world object at GAME.EXE 004DADE0 (PE32 offset 0xDADE0).
// Pickup can reuse the detached object. Deferred deletion frees it separately.
func (s *Server) ObjectDeleteLast(worldObject *server.Object) {
	if worldObject == nil {
		return
	}
	// Invalidate the Go caster pointer before map teardown can free the object
	// and spell-runtime shutdown attempts to delete it again.
	if scriptSpellCaster_753914 == worldObject {
		scriptSpellCaster_753914 = nil
	}
	if !worldObject.Flags().Has(object.FlagActive) {
		return
	}
	worldObject.ObjFlags &^= object.FlagActive
	s.retargetObserversWatchingObject_4E60A0(worldObject)
	if !noxflags.HasGame(noxflags.GameMapCleanup) {
		legacy.Nox_xxx_netReportDestroyObject_5289D0(worldObject)
	}
	legacy.RemoveUnitCollision_511810(worldObject)
	worldObject.SetOwner(nil)
	clearOwnedObjectLinks_4EC470(worldObject)
	s.Map.RemoveObjectFromIndex(worldObject)
	s.unlinkObjectFromWorldLists_4DAE50(worldObject)
	legacy.RemoveObjectFromNetCodeCache_4ECFA0(worldObject)
	legacy.ForgetCachedScriptObject_511DE0(worldObject)
	if worldObject.Class().HasAny(object.MaskUnits) {
		legacy.ForgetTargetForMonsters_528990(worldObject)
	}
}

func (s *Server) deletedObjectsUpdate() {
	deletedObjectsUpdate_4E5E20(deletedObjectsUpdate4E5E20Hooks{
		getPendingDeletionHead: func() *server.Object {
			return s.Objs.PendingDeletionList
		},
		setPendingDeletionHead: func(head *server.Object) {
			s.Objs.PendingDeletionList = head
		},
		frame:               s.Frame,
		removeFromUpdatable: s.Objs.RemoveFromUpdatable,
		finish:              s.objectDeleteFinish,
	})
}

// ObjectsAddPending publishes the pending list at GAME.EXE 004DAC00 (PE32 offset 0xDAC00).
func (s *Server) ObjectsAddPending() {
	for pendingObject := s.Objs.Pending; pendingObject != nil; {
		nextPendingObject := pendingObject.Next()
		for owner := pendingObject.Owner(); owner != nil && owner.Flags().Has(object.FlagDestroyed); owner = pendingObject.Owner() {
			s.ObjSetOwner(owner.Owner(), pendingObject)
		}

		worldListHead := &s.Objs.MissileList
		if !pendingObject.Class().Has(object.ClassMissile) {
			worldListHead = &s.Objs.List
			if pendingObject.Flags().Has(object.FlagShadow) {
				pendingObject.ObjFlags &^= object.FlagShadow
				legacy.AddObjectShadow_4DA9A0(pendingObject)
			}
			if pendingObject.Flags().Has(object.FlagRespawn) && !noxflags.HasGame(noxflags.GameModeQuest) {
				legacy.Nox_xxx_respawnAdd_4EC5E0(pendingObject)
			}
			velocity := pendingObject.HorizontalVelocity
			// The x87 C3 test at 004DACC6 groups unordered comparisons with equality.
			moving := velocity.X < 0 || velocity.X > 0 || velocity.Y < 0 || velocity.Y > 0
			if (pendingObject.Update != nil || moving) && !pendingObject.Class().Has(object.ClassDoor) {
				s.Objs.AddToUpdatable(pendingObject)
			}
		}
		pendingObject.ObjPrev = nil
		pendingObject.ObjNext = *worldListHead
		if previousHead := *worldListHead; previousHead != nil {
			previousHead.ObjPrev = pendingObject
		}
		*worldListHead = pendingObject

		s.Map.AddObjectToIndex(pendingObject)
		if pendingObject.Collide != nil {
			legacy.QueueUnitCollision_5117F0(pendingObject)
		}
		pendingObject.CallInit()

		objectClass := pendingObject.Class()
		startsUnseen := objectClass.Has(object.ClassClientPersist)
		if objectClass.Has(object.ClassImmobile) {
			const visibleImmobileSubclasses = object.OtherUseable | object.OtherVisibleObelisk | object.OtherInvisibleObelisk
			startsUnseen = !pendingObject.SubClass().AsOther().HasAny(visibleImmobileSubclasses)
		}
		if startsUnseen && !objectClass.Has(object.ClassVisibleEnable) {
			pendingObject.MakeUnseen()
			pendingObject.ClearPendingSyncFlags_527E00()
			pendingObject.KnownPlayerMask = math.MaxUint32
		} else {
			pendingObject.NeedSync()
			if !pendingObject.Class().HasAny(object.ClassClientPersist | object.ClassImmobile) {
				pendingObject.KnownPlayerMask = 0
			}
		}
		pendingObject.ObjFlags &^= object.FlagPending
		pendingObject = nextPendingObject
	}
	s.Objs.Pending = nil
	for _, deferredAction := range s.Objs.PendingActions {
		deferredAction()
	}
	s.Objs.PendingActions = nil
}

// GAME.EXE 004DAE50 (PE32 offset 0xDAE50) splices the list around the departing object.
func (s *Server) unlinkObjectFromWorldLists_4DAE50(worldObject *server.Object) {
	legacy.RemoveObjectShadow_4DA9F0(worldObject)
	worldListHead := &s.Objs.MissileList
	if !worldObject.Class().Has(object.ClassMissile) {
		s.Objs.RemoveFromUpdatable(worldObject)
		worldListHead = &s.Objs.List
	}
	previousObject := worldObject.ObjPrev
	if previousObject != nil {
		previousObject.ObjNext = worldObject.ObjNext
	} else {
		*worldListHead = worldObject.ObjNext
	}
	if nextObject := worldObject.ObjNext; nextObject != nil {
		nextObject.ObjPrev = previousObject
	}
}

// CreateObjectAt queues a placed object at GAME.EXE 004DAA50 (PE32 offset 0xDAA50).
func (s *Server) CreateObjectAt(objectRef, ownerRef server.Obj, position types.Pointf) {
	const (
		placementFlagsMask_4DAA9C = object.Flags(0x35E9FEDB)
		noncollidingOnlineItems   = object.ClassFood | object.ClassInfoBook | object.ClassWand | object.ClassWeapon | object.ClassArmor
	)
	goldTypeIndex := s.Types.GoldID()
	placedObject := server.ToObject(objectRef)
	if placedObject.Flags().HasAny(object.FlagActive | object.FlagDestroyed) {
		return
	}
	placedObject.ObjFlags &= placementFlagsMask_4DAA9C
	placedObject.PreviousPosition = position
	placedObject.WorldPosition = position
	placedObject.NextPosition = position
	placedObject.ReferencePos = position
	placedObject.UpdateColliderAtCurrentPosition_4E7290()
	if placedObject.Class().HasAny(object.MaskUnits) {
		legacy.InitObjectFriendList_4E7F10(placedObject)
	}
	if newOwner := server.ToObject(ownerRef); newOwner != nil {
		s.ObjSetOwner(newOwner, placedObject)
	}
	placedObject.HorizontalVelocity = types.Pointf{}
	placedObject.MovementForce = types.Pointf{}
	placedObject.ObjFlags |= object.FlagActive
	placedObject.StateFrame = s.Frame()
	placedObject.LifetimeStartFrame = s.Frame()
	if noxflags.HasGame(noxflags.GameOnline) && !noxflags.HasGame(noxflags.GameModeQuest) &&
		(int(placedObject.TypeInd) == goldTypeIndex || placedObject.Class().HasAny(noncollidingOnlineItems)) &&
		!placedObject.Class().Has(object.ClassMissile) {
		placedObject.ObjFlags |= object.FlagNoCollide
	}
	placedObject.ObjPrev = nil
	placedObject.ObjNext = s.Objs.Pending
	if previousPendingHead := s.Objs.Pending; previousPendingHead != nil {
		previousPendingHead.ObjPrev = placedObject
	}
	s.Objs.Pending = placedObject
	placedObject.ObjFlags |= object.FlagPending
	if teamID := placedObject.TeamVal.ID; teamID != 0 &&
		(!placedObject.Class().Has(object.ClassFlag) || memmap.Int32(0x973F18, legacy.MapMetadataModeFlagsOffset_974DF0) >= 0) &&
		(noxflags.HasGame(noxflags.GameModeCoop) || noxflags.HasGamePlay(noxflags.GameplayUseTeams)) {
		legacy.Nox_xxx_createAtImpl_4191D0(teamID, placedObject.TeamPtr(), 0, int(placedObject.NetCode), 0)
	}
}

func (s *Server) deleteAllObjectsOfType(typeInd int) {
	deleteAllObjectsOfType_4E5DB0(s.Objs.First(), typeInd, s.DelayedDelete)
}

var _ = [1]struct{}{}[unsafe.Sizeof(server.Object{})-unsafe.Sizeof(Object{})]

type Object server.Object

func (obj *Object) getServer() *Server {
	s := obj.Server()
	if s == nil {
		return nil
	}
	return (*Server)(s.ExtServer)
}

func (obj *Object) Server() *server.Server {
	return obj.SObj().Server()
}

func (obj *Object) UniqueKey() uintptr {
	return uintptr(unsafe.Pointer(obj))
}

func (obj *Object) SObj() *server.Object {
	return (*server.Object)(obj)
}

func (obj *Object) ID() string {
	return obj.SObj().ID()
}

func (obj *Object) ScriptID() int {
	return obj.SObj().ScriptID()
}

func (obj *Object) ObjScriptID() int {
	return obj.SObj().ObjScriptID()
}

func (obj *Object) String() string {
	return obj.SObj().String()
}

func (obj *Object) Class() object.Class {
	return obj.SObj().Class()
}

func (obj *Object) SubClass() object.SubClass {
	return obj.SObj().SubClass()
}

func (obj *Object) MonsterClass() object.MonsterClass {
	return obj.SObj().MonsterClass()
}

func (obj *Object) ArmorClass() object.ArmorClass {
	return obj.SObj().ArmorClass()
}

func (obj *Object) WeaponClass() object.WeaponClass {
	return obj.SObj().WeaponClass()
}

func (obj *Object) OtherClass() object.OtherClass {
	return obj.SObj().OtherClass()
}

func (obj *Object) SetExt() *server.ObjectExt {
	return obj.SObj().SetExt()
}

func (obj *Object) GetExt() *server.ObjectExt {
	return obj.SObj().GetExt()
}

func (obj *Object) Flags() object.Flags {
	return obj.SObj().Flags()
}

func (obj *Object) SetFlags(v object.Flags) {
	obj.SObj().SetFlags(v)
}

func (obj *Object) FlagsEnable(v object.Flags) {
	obj.SObj().FlagsEnable(v)
}

func (obj *Object) FlagsDisable(v object.Flags) {
	obj.SObj().FlagsDisable(v)
}

func (obj *Object) Health() (cur, max int) {
	return obj.SObj().Health()
}

func (obj *Object) SetHealth(v int) {
	if obj == nil {
		return
	}
	if noxflags.HasGame(noxflags.GameSuddenDeath) {
		return
	}
	if v < 0 {
		v = 0
	}
	if _, max := obj.Health(); v > max {
		v = max
	}
	if v == 0 {
		legacy.UnitSetHealthZero4EE5E0(obj.SObj())
		return
	}
	legacy.Nox_xxx_unitSetHP_4E4560(obj.SObj(), uint16(v))
	if obj.Class().Has(object.ClassMonster) {
		legacy.ReportMonsterHealthToOwner_4EE4C0(obj.SObj())
	}
}

func (obj *Object) SetMaxHealth(v int) {
	if obj == nil {
		return
	}
	if noxflags.HasGame(noxflags.GameSuddenDeath) {
		return
	}
	if v < 0 {
		v = 0
	}
	h := obj.HealthData
	if h == nil {
		return
	}
	// TODO: verify it works in MP
	// TODO: if it's the player, we need to adjust GUI health bars
	h.Max = uint16(v)
	obj.SetHealth(v)
}

func (obj *Object) Mana() (cur, max int) {
	return obj.SObj().Mana()
}

func (obj *Object) SetMana(v int) {
	if obj == nil {
		return
	}
	if v < 0 {
		v = 0
	}
	if _, max := obj.Mana(); v > max {
		v = max
	}
	if obj.Class().Has(object.ClassPlayer) {
		p := obj.UpdateDataPlayer()
		if p == nil {
			return
		}
		cur := int(p.ManaCur)
		p.ManaPrev = uint16(cur)
		p.ManaCur = uint16(v)
		pt := p.Player
		legacy.AdjustProtectedMana_56F9E0(int(pt.ProtUnitManaCur), int16(v-cur))
	} else if obj.Class().Has(object.ClassImmobile) && obj.SubClass().AsOther().HasAny(object.OtherVisibleObelisk|object.OtherInvisibleObelisk) {
		ud := obj.UpdateDataObelisk()
		if ud == nil {
			return
		}
		ud.Mana = int32(v)
		obj.NeedSync()
	}
}

func (obj *Object) SetMaxMana(v int) {
	if obj == nil {
		return
	}
	if v < 0 {
		v = 0
	}
	if obj.Class().Has(object.ClassPlayer) {
		p := obj.UpdateDataPlayer()
		if p == nil {
			return
		}
		p.ManaMax = uint16(v)
	} else if obj.Class().Has(object.ClassImmobile) && obj.SubClass().AsOther().HasAny(object.OtherVisibleObelisk|object.OtherInvisibleObelisk) {
		// TODO: looks like max mana for obelisks is hardcoded; set regular mana instead
		ud := obj.UpdateDataObelisk()
		if ud == nil {
			return
		}
		ud.Mana = int32(v)
		obj.NeedSync()
	}
	obj.SetMana(v)
}

func (obj *Object) CurrentSpeed() float32 {
	return obj.SObj().CurrentSpeed()
}

func (obj *Object) BaseSpeed() float32 {
	return obj.SObj().BaseSpeed()
}

func (obj *Object) SetBaseSpeed(v float32) {
	obj.SObj().SetBaseSpeed(v)
}

func (obj *Object) Strength() int {
	return obj.SObj().Strength()
}

func (obj *Object) SetStrength(v int) {
	obj.SObj().SetStrength(v)
}

func (obj *Object) IsMovable() bool {
	return obj.SObj().IsMovable()
}

func (obj *Object) FindByID(id string) *server.Object {
	return obj.SObj().FindByID(id)
}

func (obj *Object) NeedSync() { // nox_xxx_unitNeedSync_4E44F0
	obj.SObj().NeedSync()
}

func (obj *Object) MakeUnseen() { // nox_xxx_objectMakeUnseenByNoone_4E44E0
	obj.SObj().MakeUnseen()
}

func (obj *Object) Next() *server.Object { // nox_server_getNextObject_4DA7A0, nox_xxx_getNextUpdatable2Object_4DA850, nox_server_getNextObjectUninited_4DA880
	if obj == nil {
		return nil
	}
	return obj.SObj().Next()
}

func (obj *Object) FirstItem() *server.Object { // nox_xxx_inventoryGetFirst_4E7980
	return obj.SObj().FirstItem()
}

func (obj *Object) NextItem() *server.Object {
	return obj.SObj().NextItem()
}

func (obj *Object) HasItem(item *server.Object) bool {
	return obj.SObj().HasItem(item)
}

func (obj *Object) CountInventory(filter func(it *Object) bool) int {
	if filter == nil {
		return obj.SObj().CountInventory(nil)
	}
	return obj.SObj().CountInventory(func(it *server.Object) bool {
		return filter(asObjectS(it))
	})
}

func (obj *Object) CountInventoryWithType(typ int32) int32 {
	return obj.SObj().CountInventoryWithType(typ)
}

func nox_xxx_inventoryCountObjects_4E7D30(owner *server.Object, typeInd int32) int32 {
	return owner.CountInventoryWithType(typeInd)
}

func (obj *Object) Inventory() []*server.Object {
	return obj.SObj().Inventory()
}

func (obj *Object) Equipment() []*server.Object {
	return obj.SObj().Equipment()
}

func (obj *Object) NextOwned() *server.Object {
	return obj.SObj().NextOwned()
}

func (obj *Object) FirstOwned() *server.Object {
	return obj.SObj().FirstOwned()
}

func (obj *Object) OwnedObjects() []*server.Object {
	return obj.SObj().OwnedObjects()
}

func (obj *Object) HasEnchant(v server.EnchantID) bool { // nox_xxx_testUnitBuffs_4FF350
	return obj.SObj().HasEnchant(v)
}

func (obj *Object) EnchantDur(v server.EnchantID) int { // nox_xxx_unitGetBuffTimer_4FF550
	return obj.SObj().EnchantDur(v)
}

func (obj *Object) EnchantPower(v server.EnchantID) int { // nox_xxx_buffGetPower_4FF570
	return obj.SObj().EnchantPower(v)
}

func (obj *Object) ApplyEnchant(v server.EnchantID, dur, power int) { // nox_xxx_buffApplyTo_4FF380
	if obj == nil || v >= 32 {
		return
	}
	legacy.Nox_xxx_buffApplyTo_4FF380(obj.SObj(), v, dur, power)
}

func (obj *Object) DisableEnchant(v server.EnchantID) { // nox_xxx_spellBuffOff_4FF5B0
	if obj == nil || v >= 32 {
		return
	}
	legacy.Nox_xxx_spellBuffOff_4FF5B0(obj.SObj(), v)
}

func (obj *Object) ChangeScore(val int) {
	obj.SObj().ChangeScore(val)
}

func (obj *Object) ObjectTypeC() *server.ObjectType {
	return obj.SObj().ObjectTypeC()
}

func (obj *Object) ObjectType() script.ObjectType {
	t := obj.ObjectTypeC()
	if t == nil {
		return nil
	}
	return noxScriptObjType{t}
}

func (obj *Object) TeamPtr() *server.ObjectTeam {
	if obj == nil {
		return nil
	}
	return obj.SObj().TeamPtr()
}

func (obj *Object) HasTeam() bool {
	if obj == nil {
		return false
	}
	return obj.SObj().HasTeam()
}

func (obj *Object) Team() *server.Team {
	if obj == nil {
		return nil
	}
	return obj.SObj().Team()
}

func (obj *Object) Owner() *server.Object {
	return obj.SObj().Owner()
}

func (obj *Object) SetOwner(owner *server.Object) {
	obj.SObj().SetOwner(owner)
}

func (obj *Object) SetMonsterStatus(v object.MonsterStatus) {
	obj.SObj().SetMonsterStatus(v)
}

func (obj *Object) MonsterStatusEnable(v object.MonsterStatus) {
	obj.SObj().MonsterStatusEnable(v)
}

func (obj *Object) MonsterStatusDisable(v object.MonsterStatus) {
	obj.SObj().MonsterStatusDisable(v)
}

func (obj *Object) Pos() types.Pointf {
	return obj.SObj().Pos()
}

func (obj *Object) Vel() types.Pointf {
	return obj.SObj().Vel()
}

func (obj *Object) Force() types.Pointf {
	return obj.SObj().Force()
}

func (obj *Object) Dir1() server.Dir16 {
	return obj.SObj().Dir1()
}

func (obj *Object) Dir2() server.Dir16 {
	return obj.SObj().Dir2()
}

func (obj *Object) Z() float32 {
	return obj.SObj().Z()
}

func (obj *Object) Speed() float32 {
	return obj.SObj().MovementSpeed
}

func (obj *Object) SetPos(pos types.Pointf) {
	if obj == nil {
		return
	}
	if obj.Class().Has(object.ClassImmobile) {
		return
	}
	s := obj.Server()
	ss := obj.getServer()
	if !unitMoveSameIntegerPosition4E7010(obj.WorldPosition, pos) {
		obj.NeedSync()
	}
	obj.NextPosition = pos
	obj.WorldPosition = pos
	obj.PreviousPosition = pos
	ss.reindexObjectAfterMovement_517970(obj.SObj())
	if obj.Collide != nil {
		legacy.QueueObjectCollision_537610(obj.SObj())
	}
	if obj.ObjClass&6 != 0 {
		obj.breakHarpoonsTargetingObject_537540()
	}
	if obj.Class().Has(object.ClassMonster) {
		obj.ClearMonsterPaths_5346D0()
	}
	ss.teleportOwnedPixies_4FD090(obj.SObj())
	if obj.ObjClass&6 != 0 {
		legacy.Nox_xxx_frameCounterSetCopyToNextFrame_5281D0()
	}
	if obj.Class().Has(object.ClassPlayer) && noxflags.HasGame(noxflags.GameOnline) {
		ud := obj.UpdateDataPlayer()
		unitMoveOnlinePlayer4E7010(s, ud)
	}
	if obj.Class().Has(object.ClassPlayer) {
		pl := obj.UpdateDataPlayer().Player
		if pl.CameraFollowTarget == nil && pl.StatusFlags&0x3 == 0 {
			pl.ViewCenterPos = obj.WorldPosition
		}
	}
}

func (obj *Object) breakHarpoonsTargetingObject_537540() {
	if obj == nil {
		return
	}
	s := obj.getServer()
	for it := s.Players.FirstUnit(); it != nil; it = s.Players.NextUnit(it) {
		if it.UpdateDataPlayer().HarpoonTarget == obj.SObj() {
			s.abilities.harpoon.breakForOwner(it, true)
		}
	}
}

func (obj *Object) ClearMonsterPaths_5346D0() {
	obj.SObj().ClearMonsterPaths_5346D0()
}

// ApplyForce adds a new force vector to the object. If another force in effect, it will adds up.
func (obj *Object) ApplyForce(p types.Pointf) {
	obj.SObj().ApplyForce(p)
}

func (obj *Object) SetZ(z float32) {
	legacy.Nox_xxx_unitRaise_4E46F0(obj.SObj(), z)
}

func (obj *Object) Push(vec types.Pointf, force float32) {
	obj.SObj().Push(vec, force)
}

func (obj *Object) PushTo(p types.Pointf) {
	obj.SObj().PushTo(p)
}

func (obj *Object) IsEnabled() bool {
	return obj.SObj().IsEnabled()
}

// Toggle the object's enable state.
// The returning boolean represents the enabled state of the object before toggled.
func (obj *Object) Toggle() bool {
	_, wasEnabled := legacy.ToggleObject_4E7650(obj.SObj())
	return wasEnabled
}

func (obj *Object) Enable(enable bool) {
	if obj == nil {
		return
	}
	if enable {
		legacy.TurnObjectOn_4E75B0(obj.SObj())
	} else {
		legacy.TurnObjectOff_4E7600(obj.SObj())
	}
}

func (obj *Object) Delete() {
	obj.getServer().DelayedDelete(obj.SObj())
}

func (obj *Object) DeleteAfter(frames uint32) {
	obj.getServer().DeleteAfter(obj.SObj(), frames)
}

func (obj *Object) UpdateDataPlayer() *server.PlayerUpdateData {
	return obj.SObj().UpdateDataPlayer()
}

func (obj *Object) UpdateDataMonster() *server.MonsterUpdateData {
	return obj.SObj().UpdateDataMonster()
}

func (obj *Object) UpdateDataMonsterGen() *server.MonsterGenUpdateData {
	return obj.SObj().UpdateDataMonsterGen()
}

func (obj *Object) UpdateDataObelisk() *server.ObeliskUpdateData {
	return obj.SObj().UpdateDataObelisk()
}

func (obj *Object) UpdateDataMissile() *server.MissileUpdateData {
	return obj.SObj().UpdateDataMissile()
}

func (obj *Object) UpdateDataElevator() *server.ElevatorUpdateData {
	return obj.SObj().UpdateDataElevator()
}

func (obj *Object) UpdateDataMover() *server.MoverUpdateData {
	return obj.SObj().UpdateDataMover()
}

func (obj *Object) ControllingPlayer() *Player {
	return obj.SObj().ControllingPlayer()
}

func (obj *Object) CallUpdate() {
	if obj.Update == nil {
		return
	}
	switch obj.Update {
	case unsafe.Pointer(legacy.Get_nox_xxx_updatePlayer_4F8100()):
		updatePlayer_4F8100(obj.SObj())
	case unsafe.Pointer(legacy.Get_nox_xxx_updatePlayerObserver_4E62F0()):
		updatePlayerObserver_4E62F0(obj.SObj())
	case unsafe.Pointer(legacy.Get_nox_xxx_updateHarpoon_54F380()):
		updateHarpoonBolt_54F380(obj.SObj())
	case unsafe.Pointer(legacy.Get_nox_xxx_updatePixie_53CD20()):
		updatePixie_53CD20(obj.SObj())
	case unsafe.Pointer(legacy.Get_nox_xxx_updateLifetime_53B8F0()):
		noxServer.updateLifetimeNative53B8F0(obj.SObj())
	default:
		obj.SObj().CallUpdate()
	}
}

func (obj *Object) CallXfer(transferContext unsafe.Pointer) error {
	switch obj.Xfer {
	case unsafe.Pointer(legacy.Get_nox_xxx_XFerDefault_4F49A0()):
		return nox_xxx_XFerDefault4F49A0(cryptfile.Global(), obj.SObj(), transferContext)
	}
	return obj.SObj().CallXfer(transferContext)
}

func (obj *Object) CallDamage(source, weapon server.Obj, damage int, damageType object.DamageType) bool {
	return obj.SObj().CallDamage(source, weapon, damage, damageType)
}

func (obj *Object) CallCollide(otherAddress, collisionAddress int) {
	obj.SObj().CallCollide(otherAddress, collisionAddress)
}

func (obj *Object) CallPickup(item server.Obj, reportPickup, reportEquip int) bool {
	return obj.SObj().CallPickup(server.ToObject(item), reportPickup, reportEquip)
}

func (obj *Object) CallDrop(it server.Obj, pos types.Pointf) bool {
	return legacy.DropObject_4ED790(obj.SObj(), server.ToObject(it), pos) != 0
}

func (obj *Object) forceDrop(item *server.Object) int { // nox_xxx_invForceDropItem_4ED930
	return legacy.Nox_xxx_invForceDropItem_4ED930(obj.SObj(), item)
}

func (obj *Object) CanSee(obj2 *server.Object) bool {
	return obj.SObj().CanSee(obj2)
}

func (obj *Object) FindOwnerChainPlayer() *server.Object { // nox_xxx_findParentChainPlayer_4EC580
	return obj.SObj().FindOwnerChainPlayer()
}

func (obj *Object) HasOwner(owner *server.Object) bool {
	return obj.SObj().HasOwner(owner)
}

func (obj *Object) dropAllItems() {
	legacy.DropAllItems_4EDA40(obj.SObj())
}

func (obj *Object) MoveTo(p types.Pointf) {
	// TODO: originally, this method required Waypoint as an argument
	//       but now we actually have WalkTo and friends which accept both position or a waypoint (in LUA)
	//       so we will call WalkTo here for now, but that Waypoint requirement was probably done for a reason
	obj.WalkTo(p)
}

func (obj *Object) WalkTo(p types.Pointf) {
	legacy.Nox_xxx_monsterWalkTo_514110(obj.SObj(), p.X, p.Y)
}

func (obj *Object) SetDir(v server.Dir16) {
	obj.SObj().SetDir(v)
}

func (obj *Object) LookAt(p types.Pointf) {
	obj.SObj().LookAt(p)
}

func (obj *Object) LookAtDir(dir int) {
	legacy.Nox_xxx_monsterLookAt_5125A0(obj.SObj(), dir)
}

func (obj *Object) Freeze(freeze bool) {
	if freeze {
		legacy.Nox_xxx_unitFreeze_4E79C0(obj.SObj(), 1)
	} else {
		legacy.Nox_xxx_unitUnFreeze_4E7A60(obj.SObj(), 1)
	}
}

func (obj *Object) Wander() {
	legacy.Nox_xxx_scriptMonsterRoam_512930(obj.SObj())
}

func (obj *Object) Return() {
	legacy.Nox_server_gotoHome(obj.SObj())
}

func (obj *Object) Idle() {
	legacy.Nox_xxx_unitIdle_515820(obj.SObj())
}

func (obj *Object) IsAttackedBy(obj2 *server.Object) bool {
	return obj.SObj().IsAttackedBy(obj2)
}

func (obj *Object) Follow(targ ns4.Positioner) {
	if targ == nil {
		return
	}
	if v, ok := targ.(script.ObjectWrapper); ok {
		targ = v.GetObject()
	}
	cobj := server.ToObject(targ.(server.Obj))
	legacy.Nox_xxx_unitSetFollow_5158C0(obj.SObj(), cobj)
}

func (obj *Object) Flee(target ns4.Positioner, dt ns4.Duration) {
	var targ *server.Object
	if t, ok := target.(server.Obj); ok {
		targ = server.ToObject(t)
	}
	legacy.Nox_server_scriptFleeFrom_515F70(obj.SObj(), targ, obj.Server().AsFrames(dt))
}

func (obj *Object) Aggression() float32 {
	return obj.SObj().Aggression()
}

func (obj *Object) SetAggression(v float32) {
	obj.SObj().SetAggression(v)
}

func (obj *Object) RetreatLevel() float32 {
	return obj.SObj().RetreatLevel()
}

func (obj *Object) SetRetreatLevel(v float32) {
	obj.SObj().SetRetreatLevel(v)
}

func (obj *Object) RegroupLevel() float32 {
	return obj.SObj().RegroupLevel()
}

func (obj *Object) SetRegroupLevel(v float32) {
	obj.SObj().SetRegroupLevel(v)
}

func (obj *Object) Attack(targ ns4.Positioner) {
	if wr, ok := targ.(script.ObjectWrapper); ok {
		targ = wr.GetObject()
	}
	var tobj *server.Object
	switch targ := targ.(type) {
	case nil:
		tobj = nil
	case nsObj:
		tobj = targ.SObj()
	case server.Obj:
		tobj = server.ToObject(targ)
	default:
		// Fallback to hitting position (ground).
		// TODO: pick melee/ranged automatically
		obj.HitMelee(targ.Pos())
		return
	}
	legacy.Nox_xxx_mobSetFightTarg_515D30(obj.SObj(), tobj)
}

func (obj *Object) HitMelee(pos types.Pointf) {
	legacy.Nox_xxx_monsterActionMelee_515A30(obj.SObj(), pos)
}

func (obj *Object) HitRanged(pos types.Pointf) {
	legacy.Nox_xxx_monsterMissileAttack_515B80(obj.SObj(), pos)
}

func (obj *Object) Guard(p1, p2 types.Pointf, distance float32) {
	legacy.Nox_xxx_monsterGoPatrol_515680(obj.SObj(), p1, p2, distance)
}

func (obj *Object) Hunt() {
	legacy.Nox_xxx_unitHunt_5157A0(obj.SObj())
}

func (obj *Object) AddGold(v int) {
	if v < 0 {
		legacy.Nox_xxx_playerSubGold_4FA5D0(obj.SObj(), -v)
	} else {
		legacy.Nox_xxx_playerAddGold_4FA590(obj.SObj(), v)
	}
}

func (obj *Object) LookAtDirection(dir ns4.Direction) {
	if obj.Class().Has(object.ClassMonster) && !obj.Flags().Has(object.FlagDead) {
		obj.LookAtDir(int(dir))
	}
}

func (obj *Object) LookWithAngle(angle int) {
	obj.SObj().LookWithAngle(angle)
}

func (obj *Object) LookAtObject(targ ns4.Positioner) {
	obj.SObj().LookAtObject(targ)
}

func (obj *Object) Move(w ns4.WaypointObj) {
	if w == nil {
		return
	}
	if obj.Flags().Has(object.FlagDead) {
		return
	}
	wp := w.(*server.Waypoint)
	legacy.Nox_server_scriptMoveTo_5123C0(obj.SObj(), wp)
}

func (obj *Object) Pause(dt ns4.Duration) {
	legacy.MonsterScriptPause_516090(obj.SObj(), obj.Server().AsFrames(dt))
}

// DoDamage follows GAME.EXE 00512FE0 for positive scripted damage and uses
// OpenNox's DamageTrue extension for direct HP damage. PE32 file offset 0x112FE0.
func (obj *Object) DoDamage(attackingObject *server.Object, amount int, damageType object.DamageType) bool {
	if obj == nil || amount <= 0 {
		return false
	}
	if damageType == object.DamageTrue {
		legacy.ApplyDirectDamage_4EE5E0(obj.SObj(), amount)
		return true
	}
	damageSource := attackingObject.FindOwnerChainPlayer()
	return obj.CallDamage(damageSource, attackingObject, amount, damageType)
}

func (obj *Object) DisplayName() string {
	return obj.SObj().DisplayName()
}

func (obj *Object) SetDisplayName(name string, cl color.Color) {
	obj.SObj().SetDisplayName(name, cl)
}

func (obj *Object) Chat(message ns4.StringID) {
	obj.ChatTimer(message, ns4.Frames(0))
}

func (obj *Object) ChatTimer(message ns4.StringID, dt ns4.Duration) {
	s := obj.Server()
	v, _ := s.Strings().GetVariantInFile(strman.ID(message), "CScrFunc.c")
	legacy.Nox_xxx_netSendChat_528AC0(obj.SObj(), v.Str, uint16(s.AsFrames(dt)))
	if noxflags.HasGame(noxflags.GameModeCoop) {
		legacy.Dialogs.QueueDialogFile_44D900(v.Str2, 100)
	}
}

func (obj *Object) ChatStr(message string) {
	obj.ChatStrTimer(message, ns4.Frames(0))
}

func (obj *Object) ChatStrTimer(message string, dt ns4.Duration) {
	legacy.Nox_xxx_netSendChat_528AC0(obj.SObj(), message, uint16(obj.Server().AsFrames(dt)))
}

func (obj *Object) DestroyChat() {
	obj.SObj().DestroyChat()
}

func (obj *Object) CreateMover(wp ns4.WaypointObj, speed float32) *server.Object {
	s := obj.getServer()
	mv := s.NewObjectByTypeID("Mover")
	if mv == nil {
		return nil
	}
	s.CreateObjectAt(mv, nil, obj.Pos())
	mv.HorizontalVelocity = types.Pointf{}

	ud := mv.UpdateDataMover()
	mv.SetMoverTarget(obj.SObj())
	ud.StartWaypointIndex = int32(wp.WaypointScriptID())
	ud.SpeedUnitsBits = speed
	ud.MovementState = 0

	asObjectS(mv).Enable(true)
	s.Objs.AddToUpdatable(mv)
	return mv
}

func (obj *Object) ZombieStayDown() {
	obj.SObj().ZombieStayDown()
}

func (obj *Object) RaiseZombie() {
	legacy.MonsterScriptRaiseZombie_516D00(obj.SObj())
}

func (obj *Object) DoPickup(item *server.Object) bool {
	if item == nil {
		return false
	}
	s := obj.Server()
	it := item
	gold := s.Types.GoldID()
	goldPile := s.Types.GoldPileID()
	goldChest := s.Types.GoldChestID()
	isPlayerInCoop := noxflags.HasGame(noxflags.GameModeCoop) && obj.Class().Has(object.ClassPlayer)
	if isPlayerInCoop {
		if f := s.Frame(); *memmap.PtrUint32(0x5D4594, legacy.CoopPickupFrameOffset_81B130) != f {
			*memmap.PtrUint32(0x5D4594, legacy.CoopPickupFrameOffset_81B130) = f
			legacy.SetCoopPickupCount_81B134(0)
			legacy.SetCoopCarryLimitWarned_81B138(0)
		}
		if typ := int(it.TypeInd); typ != gold && typ != goldPile && typ != goldChest {
			legacy.EnforcePlayerCarryLimit_513B00(obj.SObj(), it)
		}
	}
	if !placeInventoryItem_4F36F0(obj.SObj(), it, 1, 1) {
		return false
	}
	if isPlayerInCoop && int(it.TypeInd) != gold {
		legacy.IncrementCoopPickupCount_81B134()
	}
	return true
}

func (obj *Object) DoDrop(item *server.Object) bool {
	if item == nil {
		return false
	}
	return obj.forceDrop(item) != 0
}

func (obj *Object) Equip(item *server.Object) bool {
	if item == nil {
		return false
	}
	it := item
	if obj.Flags().Has(object.FlagPending) || it.Flags().Has(object.FlagPending) {
		// TODO: figure out a way to equip pending items directly
		obj.Server().Objs.QueueAction(func() {
			obj.Equip(item)
		})
		return true
	}
	if !obj.HasItem(item) {
		if !obj.DoPickup(item) {
			return false
		}
	}
	return legacy.Nox_xxx_playerTryEquip_4F2F70(obj.SObj(), it)
}

func (obj *Object) HasEquipment(item *server.Object) bool {
	return obj.SObj().HasEquipment(item)
}

func (obj *Object) Unequip(item *server.Object) bool {
	if item == nil {
		return false
	}
	if !obj.HasEquipment(item) {
		return false
	}
	it := item
	return legacy.Nox_xxx_playerTryDequip_4F2FB0(obj.SObj(), it)
}

func (obj *Object) TeamEqual(tm *server.Team) bool {
	if tm == nil {
		return !obj.HasTeam()
	}
	return legacy.Nox_xxx_teamCompare2_419180(obj.TeamPtr(), tm.ID()) != 0
}

func (obj *Object) SetTeam(tm *server.Team) {
	if tm == nil {
		if obj != nil {
			legacy.Nox_xxx_netChangeTeamMb_419570(obj.TeamPtr(), obj.NetCode)
		}
		return
	}
	// TODO: check arg3 and arg5
	legacy.Nox_xxx_createAtImpl_4191D0(tm.ID(), obj.TeamPtr(), 1, int(obj.NetCode), 0)
}

func (obj *Object) IsLocked() bool {
	return obj.SObj().IsLocked()
}

func (obj *Object) Lock(lock bool) {
	obj.SObj().Lock(lock)
}

func (obj *Object) RestoreHealth(amount int) {
	if amount <= 0 {
		return
	}
	legacy.AdjustUnitHP_4EE460(obj.SObj(), amount)
}

func (obj *Object) SetHealthRegenToMaxDur(t time.Duration) {
	obj.SObj().SetHealthRegenToMaxDur(t)
}

func (obj *Object) SetHealthRegenPerFrame(v float32) {
	obj.SObj().SetHealthRegenPerFrame(v)
}

func (obj *Object) GetGold() int {
	if obj == nil {
		return 0
	}
	if obj.Init == legacy.Get_nox_xxx_unitInitGold_4F04B0() {
		idata := obj.SObj().InitDataGold()
		return int(idata.Amount)
	}
	if obj.Class().Has(object.ClassPlayer) {
		ud := obj.SObj().UpdateDataPlayer()
		return ud.Player.Gold()
	}
	return 0
}

func (obj *Object) SetGold(amount int) {
	if obj == nil {
		return
	}
	if obj.Init == legacy.Get_nox_xxx_unitInitGold_4F04B0() {
		idata := obj.SObj().InitDataGold()
		idata.Amount = uint32(amount)
		return
	}
	obj.ChangeGold(amount - obj.GetGold())
}

func (obj *Object) ChangeGold(delta int) {
	if obj == nil {
		return
	}
	if obj.Init == legacy.Get_nox_xxx_unitInitGold_4F04B0() {
		idata := obj.SObj().InitDataGold()
		idata.Amount = uint32(int(idata.Amount) + delta)
		return
	}
	legacy.Nox_object_setGold_4FA620(obj.SObj(), delta)
}

func (obj *Object) Cast(sp spell.ID, lvl int, targ script.Positioner) bool {
	if !sp.Valid() || lvl <= 0 {
		return false
	}
	var s *Server = obj.getServer()
	sa, freeArg := alloc.New(server.SpellAcceptArg{})
	defer freeArg()
	if targ == nil {
		targ = obj
	}
	if o, ok := targ.(server.Obj); ok {
		sa.Obj = server.ToObject(o)
	}
	sa.Pos = targ.Pos()
	return s.castSpellAtLevel(sp, lvl, obj.SObj(), sa)
}

func (obj *Object) ClearActionStack() { // aka nox_xxx_monsterClearActionStack_50A3A0
	obj.SObj().ClearActionStack()
}

func (obj *Object) MonsterPushAction(act ai.ActionType, args ...any) *server.AIStackItem { // aka nox_xxx_monsterPushAction_50A260
	return obj.SObj().MonsterPushAction(act, args...)
}

func (obj *Object) MonsterActionIsScheduled(act ai.ActionType) bool { // nox_xxx_monsterIsActionScheduled_50A090
	return obj.SObj().MonsterActionIsScheduled(act)
}

func (obj *Object) CountSubOfType(typ int) int { // nox_xxx_unitIsUnitTT_4E7C80
	return int(obj.SObj().CountSubOfType(int32(typ)))
}

func (obj *Object) SetTrapSpells(spells ...spell.ID) {
	setBomberSpells(obj.SObj(), spells...)
}

func countOwnedObjectsOfType_4E7C80(owner *server.Object, typeIndex int32) int32 {
	return owner.CountSubOfType(typeIndex)
}

func nox_xxx_script_forcedialog_548CD0(obj, obj2 *server.Object) {
	if obj == nil || obj2 == nil ||
		!obj.ObjClass.Has(object.ClassPlayer) || !obj2.ObjClass.Has(object.ClassMonster) ||
		obj.ObjFlags&0x8020 != 0 || obj2.XStatusFlags&0x10 == 0 || obj2.UpdateData == nil {
		return
	}
	update := obj2.UpdateDataMonster()
	if update.DialogStartFunc == -1 || update.DialogEndFunc == -1 {
		return
	}
	if err := noxServer.noxScript.CallByIndex(int(update.DialogStartFunc), obj, obj2); err != nil {
		server.ScriptLog.Println(err)
	}
}

func nox_xxx_startShopDialog_548DE0(player, npc *server.Object, snd sound.ID, str strman.ID) {
	if str == "" {
		return
	}
	if player == nil || !player.Class().Has(object.ClassPlayer) {
		return
	}
	if npc == nil || !npc.Class().Has(object.ClassMonster) {
		return
	}
	s := noxServer
	tud := npc.UpdateDataMonster()
	pud := player.UpdateDataPlayer()
	pud.DialogWith = npc

	buf, free := alloc.Make([]byte{}, 135)
	defer free()
	buf[0] = byte(netmsg.MSG_DIALOG)
	buf[1] = 3
	copy(buf[2:34], str)
	shopkeeperName := s.ShopObjectName4E39F0(npc)
	alloc.StrCopy16B(buf[34:96], shopkeeperName)
	buf[96] = 0
	buf[97] = 0
	binary.LittleEndian.PutUint32(buf[98:], uint32(snd))
	if pname := tud.DialogPortrait(); pname != "" {
		copy(buf[102:134], pname)
	} else {
		copy(buf[102:134], "ShopKeeperPic")
	}
	buf[134] = tud.DialogFlags
	pl := player.ControllingPlayer()
	s.QueueUnsequencedImportantPacket_4E5420(pl.Index(), buf[:135], nil, 1)
	legacy.Nox_xxx_unitFreeze_4E79C0(player, 0)
}

func (obj *Object) MonsterIsInjured() bool {
	return obj.SObj().MonsterIsInjured()
}

func (obj *Object) MonsterLookAtDamager() bool {
	return obj.SObj().MonsterLookAtDamager()
}

func (obj *Object) SetColor(ind int, cl color.Color) {
	obj.SObj().SetColor(ind, cl)
}

func (obj *Object) SetShopText(id strman.ID) {
	obj.SObj().SetShopText(id)
}

func nox_xxx_playerSetState_4FA020(unit *server.Object, nextState server.PlayerState) bool {
	s := noxServer
	accepted := true
	update := unit.UpdateDataPlayer()
	if unit.Flags().Has(object.FlagDead) && nextState != server.PlayerStateDying && nextState != server.PlayerStateDead {
		return false
	}
	if !noxflags.HasGame(2048) {
		if unit.Flags().Has(object.FlagAirborne) {
			if nextState == server.PlayerStateRecoil {
				return false
			}
		}
	}
	switch nextState {
	case server.PlayerStateTalk, server.PlayerStateShakeFist, server.PlayerStateLaugh, server.PlayerStatePointStart, server.PlayerStatePoint, server.PlayerStatePointEnd:
		if s.Abils.HasAbilityExecution_4FC250(unit, server.AbilityBerserk) {
			return false
		}
		if update.State == server.PlayerStateJump {
			return false
		}
	}
	if update.State == server.PlayerStateAttack {
		if nextState == server.PlayerStateAttack {
			goto checkAttackDeadline
		}
		if s.Abils.IsAbilityEffectActive(unit, server.AbilityWarcry) && nextState != server.PlayerStateDead && nextState != server.PlayerStateDying {
			return false
		}
	}
	if nextState != server.PlayerStateAttack {
		*(*uint8)(unsafe.Pointer(&update.Player.UnarmedAttackAnimationWord)) = 0
		switch nextState {
		case server.PlayerStateDying, server.PlayerStateDead:
			update.ElectricZapFrames = 0
			update.RecoilStartFrame = 0
		case server.PlayerStateShakeFist:
			if update.State != nextState {
				s.Audio.EventObj(sound.SoundTauntShakeFist, unit, 0, 0)
			}
		case server.PlayerStateLaugh:
			if update.State != nextState {
				s.Audio.EventObj(sound.SoundTauntLaugh, unit, 0, 0)
			}
		case server.PlayerStatePoint:
			if update.State != nextState {
				s.Audio.EventObj(sound.SoundTauntPoint, unit, 0, 0)
			}
		}
		goto applyState
	}
checkAttackDeadline:
	if update.NextAttackFrame <= s.Frame() {
		playerInfo := update.Player
		update.NextAttackFrame = 0
		if playerInfo.WeaponEquip != 0 {
			*(*uint8)(unsafe.Pointer(&playerInfo.UnarmedAttackAnimationWord)) = 0
		} else {
			*(*uint8)(unsafe.Pointer(&playerInfo.UnarmedAttackAnimationWord)) = uint8(int8(s.Rand.Logic.IntClamp(23, 24)))
			if update.Player.PlayerClass() == player.Warrior && s.Rand.Logic.IntClamp(0, 100) > 75 {
				*(*uint8)(unsafe.Pointer(&playerInfo.UnarmedAttackAnimationWord)) = 25
			}
			asObjectS(unit).DisableEnchant(server.ENCHANT_INVISIBLE)
			asObjectS(unit).DisableEnchant(server.ENCHANT_INVULNERABLE)
			s.Spells.Dur.CancelFor(spell.SPELL_OVAL_SHIELD, unit)
		}
	} else {
		accepted = false
		nextState = update.State
	}
applyState:
	if update.State != nextState {
		update.PreviousState = update.State
		update.State = nextState
		unit.StateFrame = s.Frame()
		update.AnimationFrame = 0
	}
	if nextState == server.PlayerStateRecoil {
		update.RecoilStartFrame = s.Frame()
	}
	return accepted
}
