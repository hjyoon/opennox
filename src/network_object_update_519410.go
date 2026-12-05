package opennox

import (
	"encoding/binary"
	"math"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

type objectSpecialHooks527E50 struct {
	reportAnimation func()
	reportHealth    func()
	reportHidden    func()
	reportXStatus   func()
	reportHeight    func()
	reportEnchant   func()
	reportTeamBase  func()
	reportNPC       func()
}

// consumeObjectSpecialFlags527E50 preserves the ordered tests, callbacks and
// post-callback bit clears of GAME.EXE 00527E50.
func consumeObjectSpecialFlags527E50(state *uint32, hooks objectSpecialHooks527E50) bool {
	return server.ConsumeObjectSpecialFlagsNative527E50(state, server.ObjectSpecialFlagHooks527E50{
		Animation: hooks.reportAnimation, Health: hooks.reportHealth, Hidden: hooks.reportHidden,
		XStatus: hooks.reportXStatus, Height: hooks.reportHeight, Enchant: hooks.reportEnchant,
		TeamBase: hooks.reportTeamBase, NPC: hooks.reportNPC,
	})
}

func (s *Server) netUpdateObjectSpecialNative527E50(recipient, obj *server.Object) bool {
	if recipient == nil || obj == nil {
		return true
	}
	pl := recipient.ControllingPlayer()
	if pl == nil {
		return true
	}
	ind := pl.PlayerIndex()
	if ind < 0 || int(ind) >= len(obj.RecipientSyncFlags) {
		return true
	}
	// Construct the report callbacks only when a special report is pending.
	if obj.RecipientSyncFlags[ind]&server.ObjectSpecialMask527E50 == 0 {
		return false
	}
	return server.ObjectSpecialUpdateForIndexNative527E50(byte(ind), recipient, obj, s.ObjectSpecialRuntimeNative527E50()) != 0
}

func (s *Server) NetUpdateObjectSpecialNative527E50(recipient, obj *server.Object) bool {
	return s.netUpdateObjectSpecialNative527E50(recipient, obj)
}

func (s *Server) netReportXStatusNative4D8230(ind ntype.PlayerInd, obj *server.Object) {
	var packet [7]byte
	packet[0] = byte(netmsg.MSG_REPORT_X_STATUS)
	binary.LittleEndian.PutUint16(packet[1:], uint16(s.GetUnitNetCode(obj)))
	binary.LittleEndian.PutUint32(packet[3:], obj.XStatusFlags)
	s.QueueUnsequencedImportantPacket_4E5420(int(ind), packet[:], nil, 1)
}

func (s *Server) netReportObjectHiddenNative4D8FD0(ind ntype.PlayerInd, obj *server.Object) {
	if !obj.Class().Has(object.ClassVisibleEnable) {
		return
	}
	op := netmsg.MSG_DISABLE_OBJECT
	if obj.Flags().Has(object.FlagEnabled) {
		op = netmsg.MSG_ENABLE_OBJECT
	}
	var packet [3]byte
	packet[0] = byte(op)
	binary.LittleEndian.PutUint16(packet[1:], uint16(s.GetUnitNetCode(obj)))
	s.QueueUnsequencedImportantPacket_4E5420(int(ind), packet[:], nil, 1)
}

func (s *Server) netReportUnitHeightNative4D9020(ind ntype.PlayerInd, obj *server.Object) {
	packet, size := server.ObjectHeightPacketNative4D9020(obj, func(unit *server.Object) uint32 {
		return uint32(s.GetUnitNetCode(unit))
	})
	s.NetList.AddToMsgListCli(ind, netlist.Kind1, packet[:size])
}

func (s *Server) netReportTeamBaseNative4D92D0(ind ntype.PlayerInd, obj *server.Object) {
	attrs := obj.InitDataModifier()
	teamBaseType := int32(s.Types.IndByID("TeamBase"))
	s.S().SendTeamBaseModifierReport4D92D0(int(ind), obj, attrs, teamBaseType)
}

type netEquipPacketHooks4D82F0 struct {
	weaponFlags   func(*server.Object) uint32
	armorFlags    func(*server.Object) uint32
	modifierIndex func(*server.ModifierEff) int
}

// netEquipPacketNative4D82F0 preserves the equipment packets emitted by
// GAME.EXE 004D82F0. NPC ownership is encoded by leaving the high bit of the
// holder net code clear; player equipment sets it. Keeping this builder in Go
// avoids reading ModifierInitData through PE32 pointer-sized fields.
func netEquipPacketNative4D82F0(item *server.Object, hooks netEquipPacketHooks4D82F0) ([11]byte, int, bool) {
	var packet [11]byte
	if item == nil || item.InvHolder == nil {
		return packet, 0, false
	}

	class := item.Class()
	weapon := class.HasAny(object.ClassFlag | object.ClassWeapon | object.ClassWand)
	armor := class.Has(object.ClassArmor)
	if !weapon && !armor {
		return packet, 0, false
	}

	code := uint16(item.InvHolder.NetCode)
	if item.InvHolder.Class().Has(object.ClassPlayer) {
		code |= 0x8000
	}
	binary.LittleEndian.PutUint16(packet[1:], code)

	var equipFlags uint32
	if weapon {
		packet[0] = byte(netmsg.MSG_REPORT_MUNDANE_WEAPON_EQUIP)
		if hooks.weaponFlags != nil {
			equipFlags = hooks.weaponFlags(item)
		}
	} else {
		packet[0] = byte(netmsg.MSG_REPORT_MUNDANE_ARMOR_EQUIP)
		if hooks.armorFlags != nil {
			equipFlags = hooks.armorFlags(item)
		}
	}
	binary.LittleEndian.PutUint32(packet[3:], equipFlags)

	if item.InitData == nil {
		return packet, 7, true
	}
	attrs := item.InitDataModifier()
	if attrs == nil || !attrs.HasModifiers() {
		return packet, 7, true
	}
	if weapon {
		packet[0] = byte(netmsg.MSG_REPORT_MODIFIABLE_WEAPON_EQUIP)
	} else {
		packet[0] = byte(netmsg.MSG_REPORT_MODIFIABLE_ARMOR_EQUIP)
	}
	for i, modifier := range attrs.Modifiers {
		packet[i+7] = 0xff
		if modifier != nil && hooks.modifierIndex != nil {
			packet[i+7] = byte(hooks.modifierIndex(modifier))
		}
	}
	return packet, len(packet), true
}

func (s *Server) netSendReportNPCNative4D93A0(ind ntype.PlayerInd, obj *server.Object) {
	if obj.UpdateData == nil || !obj.Class().Has(object.ClassMonster) {
		return
	}
	var packet [21]byte
	packet[0] = byte(netmsg.MSG_REPORT_NPC)
	code := uint16(s.GetUnitNetCode(obj))
	if obj.PoisonLevel != 0 {
		code |= 0x8000
	}
	binary.LittleEndian.PutUint16(packet[1:], code)
	for i, col := range obj.UpdateDataMonster().Color {
		copy(packet[3+3*i:], []byte{col.R, col.G, col.B})
	}
	s.QueueSequencedImportantPacket_4E5390(int(ind), packet[:], nil, 1)

	// The NPC report resets the client-side NPC record. GAME.EXE immediately
	// follows it with one equipment packet for every equipped inventory item;
	// omitting this replay makes every newly visible NPC render as naked.
	hooks := netEquipPacketHooks4D82F0{
		weaponFlags: s.Weapons.Nox_xxx_weaponInventoryEquipFlags_415820,
		armorFlags:  s.Armor.Nox_xxx_unitArmorInventoryEquipFlags_415C70,
		modifierIndex: func(modifier *server.ModifierEff) int {
			return modifier.Index()
		},
	}
	for item := obj.InvFirstItem; item != nil; item = item.InvNextItem {
		if !item.Flags().Has(object.FlagEquipped) {
			continue
		}
		equipPacket, n, ok := netEquipPacketNative4D82F0(item, hooks)
		if ok {
			s.QueueSequencedImportantPacket_4E5390(int(ind), equipPacket[:n], nil, 0)
		}
	}
}

func objectCoord519410(v float32) uint16 {
	return uint16(int32(math.RoundToEven(float64(v))))
}

// healthDeltaPacketNative4D8760 restores the damage-number report shared by
// the simple, monster and player object update paths. GAME.EXE waits until the
// damage metadata is at least three frames old, updates the recipient's
// health cache for both healing and damage, and only emits a packet for a
// negative delta.
func healthDeltaPacketNative4D8760(frame uint32, obj *server.Object, cached *uint16) ([5]byte, bool) {
	var packet [5]byte
	if obj == nil || obj.HealthData == nil || cached == nil || frame-obj.DamageFrame <= 2 {
		return packet, false
	}
	current := obj.HealthData.Cur
	previous := *cached
	if current == previous {
		return packet, false
	}
	*cached = current
	delta := int16(current - previous)
	if delta >= 0 {
		return packet, false
	}
	packet[0] = byte(netmsg.MSG_REPORT_HEALTH_DELTA)
	binary.LittleEndian.PutUint16(packet[1:], uint16(obj.NetCode))
	binary.LittleEndian.PutUint16(packet[3:], uint16(delta))
	return packet, true
}

func unitHealthSampleNative4D8760(obj *server.Object, player int) *uint16 {
	if obj == nil || obj.UpdateData == nil || player < 0 || player >= 32 {
		return nil
	}
	switch {
	case obj.Class().Has(object.ClassMonsterGenerator):
		return &obj.UpdateDataMonsterGen().HealthSamples[player]
	case obj.Class().Has(object.ClassMonster):
		return &obj.UpdateDataMonster().HealthSamples[player]
	case obj.Class().Has(object.ClassPlayer):
		return &obj.UpdateDataPlayer().HealthSamples[player]
	default:
		return nil
	}
}

func (s *Server) reportUnitHealthDeltaNative4D8760(player int, obj *server.Object) {
	packet, ok := healthDeltaPacketNative4D8760(s.Frame(), obj, unitHealthSampleNative4D8760(obj, player))
	if ok {
		s.QueueUnsequencedImportantPacket_4E5420(player, packet[:], nil, 1)
	}
}

func (s *Server) simpleObjectPacketNative5188A0(obj *server.Object) [9]byte {
	var packet [9]byte
	packet[0] = byte(netmsg.MSG_SIMPLE_OBJ)
	binary.LittleEndian.PutUint16(packet[1:], uint16(s.GetUnitNetCode(obj)))
	binary.LittleEndian.PutUint16(packet[3:], obj.TypeInd)
	binary.LittleEndian.PutUint16(packet[5:], objectCoord519410(obj.WorldPosition.X))
	binary.LittleEndian.PutUint16(packet[7:], objectCoord519410(obj.WorldPosition.Y))
	return packet
}

func (s *Server) phantomObjectPacketNative5187E0(obj *server.Object) [11]byte {
	var packet [11]byte
	packet[0] = byte(netmsg.MSG_COMPLEX_OBJ)
	binary.LittleEndian.PutUint16(packet[1:], uint16(s.GetUnitNetCode(obj)))
	binary.LittleEndian.PutUint16(packet[3:], obj.TypeInd)
	binary.LittleEndian.PutUint16(packet[5:], objectCoord519410(obj.WorldPosition.X))
	binary.LittleEndian.PutUint16(packet[7:], objectCoord519410(obj.WorldPosition.Y))
	packet[9] = playerObjectDirection518C30(obj.FacingDirection) << 4
	packet[10] = 0xff
	if obj.Class().Has(object.ClassMissile) && uint32(obj.SubClass())&0x30 != 0 {
		packet[10] = byte(uint16(obj.FacingDirection) >> 3)
	}
	return packet
}

func (s *Server) monsterAnimationNative533790(obj *server.Object) byte {
	ud := obj.UpdateDataMonster()
	animation := byte(8)
	if ind := int(ud.AIStackIndex); ind >= 0 && ind < len(ud.AIStack) {
		switch ud.AIStack[ind].Action {
		case 7, 8, 0x0a, 0x0d, 0x1d, 0x24, 0x25:
			animation = byte((uint32(ud.StatusFlags)&0x4000 | 0x30000) >> 14)
		case 9:
			animation = 12
		case 0x10:
			animation = 1
		case 0x11:
			animation = 3
		case 0x12, 0x13, 0x14:
			animation = 7
		case 0x15, 0x17:
			animation = 5
		case 0x16:
			animation = 6
		case 0x18:
			animation = 13
		case 0x1e:
			animation = 9
		case 0x1f:
			animation = 10
		case 0x21, 0x23:
			animation = 14
		case 0x22:
			animation = 15
		}
	}
	if animation == 8 && s.IsMimic(obj) && uint32(ud.StatusFlags)&0x40000 != 0 {
		return 0
	}
	if animation == 8 && s.IsPlant(obj) && ud.CurrentEnemy == nil {
		return 14
	}
	if animation == 9 && s.IsZombie(obj) && uint32(ud.StatusFlags)&0x80000 != 0 {
		return 15
	}
	return animation
}

func (s *Server) complexObjectPacketNative518960(obj *server.Object) [11]byte {
	return s.ComplexObjectPacket518960(obj)
}

func playerMapTracksObjectNative519410(recipient *server.Player, worldObject *server.Object) bool {
	return recipient.MinimapTracks(worldObject)
}

func playerTrackedObjectCountNative519710(recipient *server.Player) int {
	return recipient.MinimapTrackCount()
}

func netTrackedObjectRefreshDueNative519710(frame, lastRefreshFrame uint32, trackedObjectCount int) bool {
	return server.TrackedRefreshDue519710(frame, lastRefreshFrame, trackedObjectCount)
}

func (s *Server) netTrackedObjectRefreshDueNative519710(recipientUpdate *server.PlayerUpdateData) bool {
	if recipientUpdate == nil || recipientUpdate.Player == nil {
		return false
	}
	recipient := recipientUpdate.Player
	return server.TrackedRefreshNative519710(recipientUpdate, server.TrackedRefreshRuntime519710{
		MinimapCount: func(int32) int32 { return int32(playerTrackedObjectCountNative519710(recipient)) },
		ServerFrame:  s.Frame,
	}) != 0
}

func (s *Server) netFriendAddRemoveNative4D97A0(ind ntype.PlayerInd, obj *server.Object, add bool) {
	var packet [3]byte
	packet[0] = byte(netmsg.MSG_OBJECT_FRIEND_REMOVE)
	if add {
		packet[0] = byte(netmsg.MSG_OBJECT_FRIEND_ADD)
	}
	binary.LittleEndian.PutUint16(packet[1:], uint16(s.GetUnitNetCode(obj)))
	s.QueueSequencedImportantPacket_4E5390(int(ind), packet[:], nil, 1)
}

type netSpriteUpdateState518AE0 struct {
	opcode netmsg.Op
	value  byte
	direct bool
}

type netSpriteUpdateHooks518AE0 struct {
	typeIndex    func(string) int
	elevatorLink func(*server.Object) *server.Object
}

// netSpriteUpdateStateNative518AE0 implements the fixed-object reports from
// GAME.EXE 00518AE0. Elevator animation uses the low byte of PlatformHeight.
// A shaft reads that height from its linked elevator.
func netSpriteUpdateStateNative518AE0(obj *server.Object, hooks netSpriteUpdateHooks518AE0) (netSpriteUpdateState518AE0, bool) {
	if obj == nil {
		return netSpriteUpdateState518AE0{}, false
	}
	class := obj.Class()
	if class.Has(object.ClassImmobile) && uint32(obj.SubClass())&0x18 != 0 {
		if obj.UpdateData == nil {
			return netSpriteUpdateState518AE0{}, false
		}
		return netSpriteUpdateState518AE0{
			opcode: netmsg.MSG_OBELISK_CHARGE,
			value:  byte(obj.UpdateDataObelisk().Mana),
			direct: true,
		}, true
	}
	if hooks.typeIndex != nil {
		if ind := hooks.typeIndex("TeleportPentagram"); ind != 0 && int(obj.TypeInd) == ind {
			if obj.UpdateData == nil {
				return netSpriteUpdateState518AE0{}, false
			}
			return netSpriteUpdateState518AE0{
				opcode: netmsg.MSG_DRAW_FRAME,
				value:  obj.UpdateDataPentagram().AnimationStep,
			}, true
		}
		if ind := hooks.typeIndex("Spike"); ind != 0 && int(obj.TypeInd) == ind {
			return netSpriteUpdateState518AE0{
				opcode: netmsg.MSG_DRAW_FRAME,
				value:  ^byte(uint32(obj.Flags())>>24) & 1,
			}, true
		}
		if ind := hooks.typeIndex("PressurePlate"); ind != 0 && int(obj.TypeInd) == ind {
			if obj.UpdateData == nil || !class.Has(object.ClassTrigger) {
				return netSpriteUpdateState518AE0{}, false
			}
			return netSpriteUpdateState518AE0{
				opcode: netmsg.MSG_PENTAGRAM_ACTIVATE,
				value:  byte(obj.UpdateDataTrigger().Flags) & 1,
			}, true
		}
	}
	if class.Has(object.ClassElevator) {
		if obj.UpdateData == nil {
			return netSpriteUpdateState518AE0{}, false
		}
		return netSpriteUpdateState518AE0{
			opcode: netmsg.MSG_DRAW_FRAME,
			value:  byte(obj.UpdateDataElevator().PlatformHeight) >> 2,
		}, true
	}
	if class.Has(object.ClassElevatorShaft) {
		var value byte
		if hooks.elevatorLink != nil {
			if elevator := hooks.elevatorLink(obj); elevator != nil && elevator.UpdateData != nil {
				value = byte(elevator.UpdateDataElevator().PlatformHeight) >> 2
			}
		}
		return netSpriteUpdateState518AE0{
			opcode: netmsg.MSG_DRAW_FRAME,
			value:  value,
		}, true
	}
	if class.Has(object.ClassDoor) {
		if obj.UpdateData == nil {
			return netSpriteUpdateState518AE0{}, false
		}
		return netSpriteUpdateState518AE0{
			opcode: netmsg.MSG_DOOR_ANGLE,
			value:  byte(obj.UpdateDataDoor().CurrentDirection),
		}, true
	}
	return netSpriteUpdateState518AE0{}, false
}

func (s *Server) netSpriteUpdateNative518AE0(ind ntype.PlayerInd, obj *server.Object) bool {
	_, ok := netSpriteUpdateStateNative518AE0(obj, netSpriteUpdateHooks518AE0{
		typeIndex:    s.Types.IndByID,
		elevatorLink: (*server.Object).ElevatorLink,
	})
	if !ok {
		return false
	}
	// Keep this convenience path's nil/type guards and typed registry policy.
	// The raw public entry separately retains zero-valued PE32 cache semantics.
	return server.SpriteUpdateNative518AE0(nil, int32(ind), obj, server.SpriteUpdateNativeRuntime518AE0{
		UnitCode: func(unit *server.Object) uint32 { return uint32(s.GetUnitNetCode(unit)) },
		ReadType: func(index int) uint32 {
			id := s.Types.IndByID([3]string{"TeleportPentagram", "PressurePlate", "Spike"}[index])
			if id == 0 {
				return 1 << 16
			}
			return uint32(id)
		},
		ElevatorLink: func(unit *server.Object, data unsafe.Pointer) *server.Object {
			return unit.ElevatorLinkFor(data)
		},
		Important: func(player int32, packet [4]byte, _ int32, reliable int32) int32 {
			return int32(s.QueueSequencedImportantPacket_4E5390(int(player), packet[:], nil, int(reliable)))
		},
		Queue: func(player, kind int32, packet [4]byte) int32 {
			if s.NetList.AddToMsgListCli(ntype.PlayerInd(player), netlist.Kind(kind), packet[:]) {
				return 1
			}
			return 0
		},
	}) != 0
}

// sendWorldObjectToPlayer_519410 binds the ordinary queue and map-loaded
// drawable state services to the GAME.EXE object dispatcher.
func (s *Server) sendWorldObjectToPlayer_519410(recipientUnit, worldObject *server.Object) bool {
	if recipientUnit == nil || worldObject == nil || recipientUnit.Flags().Has(object.FlagDestroyed) ||
		worldObject.Class().Has(object.ClassClientPredict) {
		return false
	}
	recipientPlayer := recipientUnit.ControllingPlayer()
	if recipientPlayer == nil {
		return false
	}
	recipientIndex := recipientPlayer.PlayerIndex()
	if recipientIndex < 0 || recipientIndex >= 32 {
		return false
	}
	runtime := s.ObjectDispatchRuntimeNative519410()
	// The ordinary queue uses the guarded sprite registry.
	runtime.SendImmobileState = func(_ *server.Object, recipientIndex int32, worldObject *server.Object) uint32 {
		if s.netSpriteUpdateNative518AE0(ntype.PlayerInd(recipientIndex), worldObject) {
			return 1
		}
		return 0
	}
	runtime.MinimapTracks = func(_ int32, worldObject *server.Object) uint32 {
		if playerMapTracksObjectNative519410(recipientPlayer, worldObject) {
			return 1
		}
		return 0
	}
	_, sent := server.ObjectDispatchNative519410(recipientUnit, worldObject, runtime)
	return sent
}
