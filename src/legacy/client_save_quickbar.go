package legacy

import (
	"errors"
	"fmt"
	"unsafe"

	"github.com/opennox/libs/spell"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func saveClientGUISection(cf *cryptfile.CryptFile, _ unsafe.Pointer) error {
	if cf == nil {
		return errors.New("GUI save data requires an open crypt file")
	}
	version, err := cf.ReadWriteU16(3)
	if err != nil {
		return err
	}
	if int16(version) > 3 {
		return fmt.Errorf("unsupported GUI save version %d", version)
	}
	previous := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(previous)
	if transferSavedQuickbarContent_460940(cf) == 0 {
		return errors.New("read or write quickbar data")
	}
	if int16(version) >= 2 {
		row, err := cf.ReadWriteU8(quickbarRow())
		if err != nil {
			return err
		}
		if cf.ReadOnly() {
			setQuickbarRow(int32(row))
		}
		trap, err := cf.ReadWriteU8(memmap.Uint8(0x5D4594, trapQuickbarSelectedRowOffset_6D43E0))
		if err != nil {
			return err
		}
		if cf.ReadOnly() {
			setQuickbarTrapRow(int32(trap))
		}
	}
	if int16(version) >= 3 {
		player := lookupPlayerByNetCode417040(clientPlayerNetCode)
		order := byte(4)
		if player != nil {
			order = byte(player.SummonOrderAll)
		}
		order, err = cf.ReadWriteU8(order)
		if err != nil {
			return err
		}
		if cf.ReadOnly() && noxflags.HasGame(noxflags.GameModeCoop) && player != nil {
			GetServer().Nox_xxx_orderUnitLocal_500C70(player.PlayerIndex(), uint32(order))
		}
	}
	return nil
}

func TransferSaveQuickbar_41C280(cf *cryptfile.CryptFile) error { return saveClientGUISection(cf, nil) }

func transferSavedQuickbarContent_460940(cf *cryptfile.CryptFile) int32 {
	if !cf.ReadOnly() && QuickbarRestorePending_461450() == 1 {
		RestoreQuickbarBackup_461400()
		SetQuickbarRestorePending_461440(0)
	}
	kind := [1]byte{}
	if player := *(**server.Player)(unsafe.Pointer(&worldOwnerStorage.localClientPlayerWord_853BB0)); player != nil {
		kind[0] = byte(player.PlayerClass())
	} else {
		kind[0] = memmap.Uint8(0x5D4594, 807172+66)
	}
	cf.ReadWrite(kind[:])
	main := mainQuickbarData_5A7968()
	result := transferSavedQuickbarRows_460A10(cf, main, 5, 5, kind[0])
	if kind[0] == 0 || result == 0 {
		return result
	}
	result = transferSavedQuickbarRows_460A10(cf, trapQuickbarData_6D4318(), 3, 3, kind[0])
	if result != 0 && quickbarNugget(mainQuickbarData_5A7968(), 0) != nil {
		updateQuickbarIcons(mainQuickbarData_5A7968())
	}
	return result
}

func quickbarSaveName(id uint32, kind byte) *byte {
	if kind == 0 {
		return alloc.InternCString(server.Ability(int32(id)).String())
	}
	name := spell.ID(int32(id)).String()
	if name == "" {
		return nil
	}
	return alloc.InternCString(name)
}

func transferSavedQuickbarRows_460A10(cf *cryptfile.CryptFile, data unsafe.Pointer, rows, slots int32, kind byte) int32 {
	if rows <= 0 {
		return 1
	}
	// Preserve the original length and buffer between records on short reads.
	var length [1]byte
	var name [256]byte
	for row := range rows {
		for slot := range slots {
			p := unsafe.Add(data, uintptr(row*40+slot*8))
			id := (*uint32)(p)
			if cf.ReadOnly() {
				cf.ReadWrite(length[:])
				cf.ReadWrite(name[:length[0]])
				name[length[0]] = 0
				text := alloc.GoStringS(name[:])
				if kind != 0 {
					*id = uint32(spell.ParseID(text))
				} else {
					*id = uint32(abilityIDBySaveName(text))
				}
			} else {
				text := quickbarSaveName(*id, kind)
				if text == nil {
					panic("invalid spell in saved quickbar")
				}
				length[0] = byte(alloc.StrLen(text))
				cf.ReadWrite(length[:])
				text = quickbarSaveName(*id, kind)
				cf.ReadWrite(unsafe.Slice(text, int(length[0])))
			}
			cf.ReadWrite(unsafe.Slice((*byte)(unsafe.Add(p, 4)), 1))
		}
	}
	return 1
}
