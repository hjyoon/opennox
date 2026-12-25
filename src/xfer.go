package opennox

import (
	"errors"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type XferFunc func(obj *server.Object, context unsafe.Pointer) error

const (
	shopItemTypeIndexOffset52A840 = 0x00 // Load at GAME.EXE 0052A603.
	shopItemCountOffset52A840     = 0x04 // Byte transferred at 0052A86D.
	shopItemRewardIDOffset52A840  = 0x08 // DWORD written at 0052A934.
	shopItemModifiersOffset52A840 = 0x0C // First PE32 slot, stored at 0052A993.
)

// writeMapObjectAndInventory_51DF90 writes a record before its inventory.
// GAME.EXE PE32 file offset 0x11DF90.
func writeMapObjectAndInventory_51DF90(mapFile *cryptfile.CryptFile, savedObject *server.Object) int {
	if savedObject.Flags().Has(object.FlagDestroyed) {
		return 1
	}
	typeCode := legacy.MapObjectTypeCodeOnFile_42C2E0(mapFile, int(savedObject.TypeInd))
	if typeCode == 0 {
		return 0
	}
	mapFile.WriteU16(typeCode)
	mapFile.SectionStart()
	if err := savedObject.CallXferOnFile(mapFile, nil); err != nil {
		mapLog.Println("write map object:", err)
		return 0
	}
	mapFile.SectionEnd()
	// GAME.EXE 0051DFEA discards the child result and continues the list.
	for item := savedObject.FirstItem(); item != nil; item = item.NextItem() {
		writeMapObjectAndInventory_51DF90(mapFile, item)
	}
	return 1
}

// GAME.EXE VA 0x4F49A0, PE32 file offset 0x0F49A0.
func transferDefaultObject_4F49A0(file *cryptfile.CryptFile, mapObject *server.Object, _ unsafe.Pointer) error {
	if legacy.Nox_xxx_XFerDefaultNative4F49A0(file, mapObject) == 0 {
		return errors.New("default xfer failed")
	}
	return nil
}

// GAME.EXE VA 0x52A840, PE32 file offset 0x12A840.
func readShopItem_52A840(itemRecord unsafe.Pointer, recordVersion int) {
	s := noxServer
	cf := cryptfile.Global()
	if recordVersion < 50 {
		// 0052A85C consumes four bytes into the original stack scratch area.
		_, _ = cf.ReadU32()
	}
	itemCount, _ := cf.ReadU8()
	*(*uint8)(unsafe.Add(itemRecord, shopItemCountOffset52A840)) = itemCount

	typeName, _ := cf.ReadString8()
	var itemType *server.ObjectType
	if typeName != "" {
		itemType = s.Types.ByID(typeName)
		*(*int32)(unsafe.Add(itemRecord, shopItemTypeIndexOffset52A840)) = int32(itemType.Ind())
	}
	if recordVersion >= 47 {
		rewardName, _ := cf.ReadString8()
		if rewardName != "" {
			var rewardID int
			switch itemType.Xfer {
			case legacy.Get_nox_xxx_XFerFieldGuide_4F6390():
				rewardID = s.Types.IndByID(rewardName)
			case legacy.Get_nox_xxx_XFerAbilityReward_4F6240():
				rewardID = int(s.abilities.abilityIDByName_424D80(rewardName))
			default:
				rewardID = int(spell.ParseID(rewardName))
			}
			*(*uint32)(unsafe.Add(itemRecord, shopItemRewardIDOffset52A840)) = uint32(rewardID)
		}
	}
	var modifiers [4]*server.ModifierEff
	for slot := range modifiers {
		modifierName, _ := cf.ReadString8()
		if modifierName == "" {
			continue
		}
		modifierIndex := s.Modif.ModifierEffectIndexByName_413290(modifierName)
		if modifierIndex >= 0 && modifierIndex != 255 {
			modifiers[slot] = s.Modif.ModifierEffectByIndex_413330(modifierIndex)
		}
	}

	*(*unsafe.Pointer)(unsafe.Add(itemRecord, shopItemModifiersOffset52A840)) = modifiers[0].C()
	*(*unsafe.Pointer)(unsafe.Add(itemRecord, shopItemModifiersOffset52A840+4)) = modifiers[1].C()
	*(*unsafe.Pointer)(unsafe.Add(itemRecord, shopItemModifiersOffset52A840+8)) = modifiers[2].C()
	*(*unsafe.Pointer)(unsafe.Add(itemRecord, shopItemModifiersOffset52A840+12)) = modifiers[3].C()
}

// GAME.EXE VA 0x52A5F0, PE32 file offset 0x12A5F0.
func writeShopItem_52A5F0(itemRecord unsafe.Pointer) {
	cf := cryptfile.Global()
	cf.WriteU8(*(*uint8)(unsafe.Add(itemRecord, shopItemCountOffset52A840)))
	itemType := noxServer.Types.ByInd(int(*(*int32)(unsafe.Add(itemRecord, shopItemTypeIndexOffset52A840))))
	cf.WriteString8(itemType.ID())
	rewardID := int(*(*int32)(unsafe.Add(itemRecord, shopItemRewardIDOffset52A840)))
	var rewardName string
	switch itemType.Xfer {
	case legacy.Get_nox_xxx_XFerFieldGuide_4F6390():
		rewardName = noxServer.Types.ByInd(rewardID).ID()
	case legacy.Get_nox_xxx_XFerAbilityReward_4F6240():
		rewardName = server.Ability(rewardID).String()
	default:
		rewardName = spell.ID(rewardID).String()
	}
	cf.WriteString8(rewardName)
	modifiers := [4]*server.ModifierEff{
		*(**server.ModifierEff)(unsafe.Add(itemRecord, shopItemModifiersOffset52A840)),
		*(**server.ModifierEff)(unsafe.Add(itemRecord, shopItemModifiersOffset52A840+4)),
		*(**server.ModifierEff)(unsafe.Add(itemRecord, shopItemModifiersOffset52A840+8)),
		*(**server.ModifierEff)(unsafe.Add(itemRecord, shopItemModifiersOffset52A840+12)),
	}
	for _, modifier := range modifiers {
		if modifier != nil {
			cf.WriteString8(modifier.Name())
		} else {
			cf.WriteString8("")
		}
	}
}
