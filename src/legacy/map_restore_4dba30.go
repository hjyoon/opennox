package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

const (
	saveLocationTypeIndexOffset_751F8C = 1563128 // GAME.EXE 0x4DBA79 caches the SaveGameLocation type.
	glyphTypeIndexOffset_751F90        = 1563132 // GAME.EXE 0x4DBA86 caches the Glyph type.
)

type mapRestoreObjectsHooks4DBA30 struct {
	playerUnit     func() *server.Object
	moveToMarker   func(playerUnit, marker *server.Object)
	delayedDelete  func(*server.Object)
	resolveMonster func(*server.Object)
	needSync       func(*server.Object)
	addUpdatable   func(*server.Object)
	elevatorLink   func(*server.Object) *server.Object
}

// mapRestoreObjects4DBA30 restores all post-transfer object links and update
// scheduling. Every successor is loaded before callbacks can unlink or queue
// the current object, matching GAME.EXE's PE32 traversal order.
func mapRestoreObjects4DBA30(first *server.Object, saveLocationType *uint32, h mapRestoreObjectsHooks4DBA30) {
	for obj := first; obj != nil; {
		next := obj.ObjNext
		if uint32(obj.TypeInd) == *saveLocationType {
			h.moveToMarker(h.playerUnit(), obj)
			// GAME.EXE 004DBAD3 reloads the unit after movement.
			h.playerUnit().ScriptIDVal = obj.ScriptIDVal
			obj.ScriptIDVal = 0
			h.delayedDelete(obj)
		} else {
			class := obj.Class()
			switch {
			case class.Has(object.ClassMonster):
				h.resolveMonster(obj)
			case class.Has(object.ClassElevator):
				if obj.UpdateDataElevator().PlatformHeight != 0 {
					h.needSync(obj)
				}
			case class.Has(object.ClassElevatorShaft):
				if elevator := h.elevatorLink(obj); elevator != nil && elevator.UpdateDataElevator().PlatformHeight != 0 {
					h.needSync(obj)
				}
			case class.Has(object.ClassDoor):
				update := obj.UpdateDataDoor()
				if update.CurrentDirection != update.TargetDirection {
					h.addUpdatable(obj)
				}
			}
		}
		obj = next
	}
}

type mapRestoreCleanupHooks4DBA30 struct {
	isOfflineMigratingMonster func(*server.Object) bool
	firstMissile              func() *server.Object
	isCoopPlayerPixie         func(*server.Object) bool
	delayedDelete             func(*server.Object)
}

func mapRestoreCleanup4DBA30(first *server.Object, glyphType *uint32, h mapRestoreCleanupHooks4DBA30) {
	for obj := first; obj != nil; {
		next := obj.ObjNext
		if !obj.ObjFlags.Has(object.FlagMarked) && h.isOfflineMigratingMonster(obj) {
			if obj.Class().Has(object.ClassMonster) && obj.SubClass().AsMonster().Has(object.MonsterBomber) {
				for item := obj.InvFirstItem; item != nil; {
					nextItem := item.InvNextItem
					if uint32(item.TypeInd) == *glyphType {
						h.delayedDelete(item)
					}
					item = nextItem
				}
			}
			h.delayedDelete(obj)
		}
		obj = next
	}
	for obj := h.firstMissile(); obj != nil; {
		next := obj.ObjNext
		if !obj.ObjFlags.Has(object.FlagMarked) && h.isCoopPlayerPixie(obj) {
			h.delayedDelete(obj)
		}
		obj = next
	}
}

type mapRestoreOwnedHooks4DBA30 struct {
	reportAcquire func(byte, *server.Object)
	monitor       func(byte, *server.Object)
	markMinimap   func(byte, *server.Object)
}

func mapRestoreOwned4DBA30(player *server.Player, first *server.Object, h mapRestoreOwnedHooks4DBA30) {
	for owned := first; owned != nil; owned = owned.OwnedNext {
		if !owned.Class().Has(object.ClassMonster) {
			continue
		}
		if owned.UpdateData != nil && owned.UpdateDataMonster().StatusFlags.Has(object.MonStatusSummoned) {
			h.reportAcquire(player.PlayerInd, owned)
		} else if owned.SubClass().AsMonster().Has(object.MonsterMonitor) {
			h.monitor(player.PlayerInd, owned)
		} else {
			continue
		}
		// GAME.EXE 004DBDD1 rereads the index after the report.
		h.markMinimap(player.PlayerInd, owned)
	}
}

// RestoreSavedMapObjects_4DBA30 relinks saved solo map objects and refreshes
// owned-creature reports for the host.
func RestoreSavedMapObjects_4DBA30(outer Server, switchToSolo int32) {
	srv := outer.S()
	pl := srv.Players.ByInd(ntype.PlayerInd(server.HostPlayerIndex))
	if pl == nil || pl.PlayerUnit == nil {
		return
	}
	playerUnit := pl.PlayerUnit
	state := SoloMapRestoreInWorld(srv)
	saveLocationType, glyphType := &state.SaveLocationType_751F8C, &state.GlyphType_751F90
	if state == &activeSoloMapRestore {
		saveLocationType = memmap.PtrUint32(0x5D4594, saveLocationTypeIndexOffset_751F8C)
		glyphType = memmap.PtrUint32(0x5D4594, glyphTypeIndexOffset_751F90)
	}
	if *saveLocationType == 0 {
		*saveLocationType = uint32(srv.Types.IndByID("SaveGameLocation"))
		*glyphType = uint32(srv.Types.IndByID("Glyph"))
	}
	// GAME.EXE 004DBA8B compares the entire saved value with one.
	if switchToSolo == 1 {
		mapRestoreObjects4DBA30(srv.Objs.First(), saveLocationType, mapRestoreObjectsHooks4DBA30{
			playerUnit: func() *server.Object {
				return pl.PlayerUnit
			},
			moveToMarker: func(playerUnit, marker *server.Object) {
				Nox_xxx_unitMove_4E7010(playerUnit, marker.Pos())
			},
			delayedDelete:  outer.DelayedDelete,
			resolveMonster: restoreMonsterMapReferences4DBAFB,
			needSync: func(obj *server.Object) {
				obj.NeedSync()
			},
			addUpdatable: srv.Objs.AddToUpdatable,
			elevatorLink: (*server.Object).ElevatorLink,
		})
		outer.NoxScriptC().ActResolveObjs()
		restoreMapObjectOwnership_516FC0(srv)
		if state.CleanupMigratingCreatures_751F6C != 0 {
			mapRestoreCleanup4DBA30(srv.Objs.First(), glyphType, mapRestoreCleanupHooks4DBA30{
				isOfflineMigratingMonster: IsOfflineMigratingMonster_4E5B50,
				firstMissile: func() *server.Object {
					return srv.Objs.MissileList
				},
				isCoopPlayerPixie: func(obj *server.Object) bool {
					return objectIsCoopPlayerPixieInWorld_4E5B80(srv, obj)
				},
				delayedDelete: outer.DelayedDelete,
			})
		}
	}
	mapRestoreOwned4DBA30(pl, playerUnit.OwnedFirst, mapRestoreOwnedHooks4DBA30{
		reportAcquire: func(playerInd byte, obj *server.Object) {
			reportCreatureStatus(netmsg.MSG_REPORT_ACQUIRE_CREATURE, int(playerInd), obj, reportCreaturePacketSender(srv))
		},
		monitor: func(playerInd byte, obj *server.Object) {
			netMonitorCreatureNative4D9250(srv, playerInd, obj)
		},
		markMinimap: func(playerInd byte, obj *server.Object) {
			srv.Players.MarkMinimapObject_417190(ntype.PlayerInd(playerInd), obj, 1)
		},
	})
	state.Pending_751F44 = 0
	state.CleanupMigratingCreatures_751F6C = 0
	outer.ResetFrameClock_416D40()
}

var activeSoloMapRestore server.SoloMapRestoreState

// SoloMapRestoreInWorld keeps the ABI's active state and gives each other
// server its own saved path and flag words.
func SoloMapRestoreInWorld(world *server.Server) *server.SoloMapRestoreState {
	if usesSharedMapState(world) {
		return &activeSoloMapRestore
	}
	return &world.SoloMapRestore
}
