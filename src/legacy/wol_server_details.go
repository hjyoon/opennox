package legacy

import (
	"encoding/binary"
	"image"
	"strconv"
	"unsafe"

	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func constrainWOLDetails(pos image.Point) image.Point {
	x, y := int32(pos.X)-65, int32(pos.Y)-20
	if x+130 > 600 {
		x = 470
	}
	if y+120 > 451 {
		y = 331
	}
	minY := uint32(27)
	if Get_dword_587000_87408() == 1 {
		minY = 55
	}
	return image.Pt(int(max(x, 216)), int(int32(max(uint32(y), minY))))
}

func showWOLServerDetails(pos image.Point, record *Nox_gui_server_ent_t) image.Point {
	pos = constrainWOLDetails(pos)
	panel := wolWindowStorage.serverInfo
	panel.SetParent(nil)
	panel.ShowModal()
	panel.StackPush()
	panel.SetPos(pos)
	populateWOLServerDetails(record)
	Set_dword_5d4594_815056(1)
	*memmap.PtrUint16(0x5D4594, 814604) = uint16(record.Port())
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		wolWindowStorage.serverInfoButton.SetEnabled(false)
	}
	return pos
}

func wolDetailsString(key string) *uint16 {
	return loadLocalizedString(key, `C:\NoxPost\src\client\shell\noxworld.c`)
}

func wolInfoAppend(text *uint16, style int) {
	wolWindowStorage.serverDetails.Func94(gui.AsWindowPointerEvent(16397, unsafe.Pointer(text), uintptr(style)))
}

func wolInfoSeparator(offset uintptr) {
	wolInfoAppend((*uint16)(memmap.PtrOff(0x587000, offset)), -1)
}

func wolInfoSpellRules(record *Nox_gui_server_ent_t) {
	wolInfoAppend(wolDetailsString("DisabledSpells"), 14)
	found := false
	spells := &GetServer().S().Spells
	for id := int32(1); id <= 136; id++ {
		if !spells.DefByInd(spell.ID(id)).IsValid() {
			continue
		}
		mask := binary.LittleEndian.Uint32(record.Field_33_3[4*(id/32):])
		if mask&(1<<uint32(id%32)) == 0 && spells.Flags(spell.ID(id))&0x7000000 != 0 {
			wolInfoAppend(spellTitleWide(int(id)), 4)
			found = true
		}
	}
	if !found {
		wolInfoAppend(wolDetailsString("None"), 4)
	}
}

func wolInfoEquipmentRules(mask uint32, count int, title string, lookup func(uint32) *uint16) {
	wolInfoAppend(wolDetailsString(title), 14)
	found := false
	for i := range count {
		bit := uint32(1) << i
		if mask&bit == 0 {
			if name := lookup(bit); name != nil {
				wolInfoAppend(name, -1)
				found = true
			}
		}
	}
	if !found {
		wolInfoAppend(wolDetailsString("None"), 4)
	}
}

func populateWOLServerDetails(record *Nox_gui_server_ent_t) {
	if record == nil {
		return
	}
	resolution := int32(record.Field_25_2 & 0x7f)
	buffer, release := alloc.New([512]uint16{})
	defer release()
	wolWindowStorage.serverDetails.Func94(gui.AsWindowEvent(16399, 0, 0))
	wolInfoAppend(wolDetailsString("Name"), 14)
	name := record.ServerName()
	if name == "" {
		name = wolRowAddress(record)
	}
	wolInfoAppend(wolCopyBytesToWide(buffer[:], name), -1)
	wolInfoSeparator(89396)
	wolInfoAppend(wolDetailsString("Ping"), 14)
	ping := "--"
	if record.Ping() != 9999 {
		ping = strconv.Itoa(record.Ping())
	}
	wolInfoAppend(wolCopyBytesToWide(buffer[:], ping), -1)
	wolInfoSeparator(89464)
	wolInfoAppend(wolDetailsString("GameType"), 14)
	wolInfoAppend(wolGameModeLabel(noxflags.GameFlag(uint16(record.Flags()))), -1)
	if record.Flags().Has(noxflags.GameModeQuest) {
		wolInfoSeparator(89520)
		wolInfoAppend(wolDetailsString("Stage"), 14)
		wolInfoAppend(wolCopyBytesToWide(buffer[:], strconv.Itoa(record.QuestLevel())), -1)
	}
	wolInfoSeparator(89580)
	wolInfoAppend(wolDetailsString("Map"), 14)
	wolInfoAppend(wolCopyBytesToWide(buffer[:], record.MapName()), -1)
	wolInfoSeparator(89636)
	if flags := record.Flags(); flags&(noxflags.GameFlag15|noxflags.GameFlag16) != 0 {
		id := "Clan"
		if flags.Has(noxflags.GameFlag15) {
			id = "Individual"
		}
		wolInfoAppend(wolDetailsString(id), 6)
		wolInfoAppend(wolDetailsString("Ladder"), 6)
	}
	wolInfoSeparator(89788)
	wolInfoAppend(wolDetailsString("Occupancy"), 14)
	players := strconv.Itoa(record.Players()) + "/" + strconv.Itoa(record.MaxPlayers()) + "\n"
	wolInfoAppend(wolCopyBytesToWide(buffer[:], players), -1)
	if !record.Flags().Has(noxflags.GameOnline) {
		return
	}
	wolInfoSeparator(89860)
	wolInfoAppend(wolDetailsString("Resolution"), 14)
	wolInfoAppend(alloc.InternCString16(Get_video_mode_string(int(resolution))), -1)
	wolInfoSeparator(89916)
	wolInfoSpellRules(record)
	wolInfoSeparator(90024)
	wolInfoEquipmentRules(binary.LittleEndian.Uint32(record.Field_38_3[:]), 27, "DisabledWeapons", func(mask uint32) *uint16 { return (*uint16)(titleFromMask415960(titleWeapon415960, mask)) })
	wolInfoSeparator(90132)
	wolInfoEquipmentRules(binary.LittleEndian.Uint32(record.Field_39_3[:]), 26, "DisabledArmor", func(mask uint32) *uint16 { return (*uint16)(titleFromMask415960(titleArmor415960, mask)) })
}
