package legacy

import (
	"encoding/binary"
	"image"
	"strconv"
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// WOLServerInfoPosition_439450 places the detail popup in the original virtual canvas.
func WOLServerInfoPosition_439450(pos image.Point, listMode bool) image.Point {
	x, y := int32(pos.X)-65, int32(pos.Y)-20
	if x+130 > 600 {
		x = 470
	}
	if y+120 > 451 {
		y = 331
	}
	minY := int32(27)
	if listMode {
		minY = 55
	}
	return image.Pt(int(max(x, 216)), int(max(y, minY)))
}

func showWOLServerDetails(pos image.Point, record *Nox_gui_server_ent_t) image.Point {
	pos = WOLServerInfoPosition_439450(pos, LobbyListMode_59C570() == 1)
	panel := wolWindowStorage.serverInfo
	panel.SetParent(nil)
	panel.ShowModal()
	panel.StackPush()
	panel.SetPos(pos)
	populateWOLServerDetails(record)
	SetLobbyServerInfoOpen_69B564(1)
	*memmap.PtrUint16(0x5D4594, LobbySelectedPortOffset_69B3A0) = uint16(record.Port())
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		wolWindowStorage.serverInfoButton.SetEnabled(false)
	}
	return pos
}

func wolDetailsString(key string) *uint16 {
	return loadLocalizedString(key, `C:\NoxPost\src\client\shell\noxworld.c`)
}

func wolInfoAppend(text *uint16, style int) {
	wolWindowStorage.serverDetails.DispatchWindowMessage(gui.AsWindowPointerEvent(16397, unsafe.Pointer(text), uintptr(style)))
}

func wolInfoSeparator(offset uintptr) {
	wolInfoAppend((*uint16)(memmap.PtrOff(0x587000, offset)), -1)
}

// AppendWOLServerRuleDetails adds the advertised allow masks as the original
// three scrollable lists of disabled items.
func AppendWOLServerRuleDetails(win *gui.Window, spellMask [20]byte, weapons, armor [4]byte, localize func(string) string) {
	section := func(title string) {
		gui.AddScrollListBoxLine(win, "")
		gui.AddScrollListBoxLineColor(win, localize(title), 14)
	}
	section("DisabledSpells")
	const classes = things.SpellClassAny | things.SpellClassWizard | things.SpellClassConjurer
	found := false
	spells := &GetServer().S().Spells
	for id := spell.ID(1); id <= 136; id++ {
		def := spells.DefByInd(id)
		if spellMask[id/8]&(1<<uint(id%8)) == 0 && def.IsValid() && spells.Flags(id)&classes != 0 {
			gui.AddScrollListBoxLineColor(win, def.Title, 4)
			found = true
		}
	}
	if !found {
		gui.AddScrollListBoxLineColor(win, localize("None"), 4)
	}
	section("DisabledWeapons")
	wolInfoEquipmentRules(win, binary.LittleEndian.Uint32(weapons[:]), 27, titleWeapon415960, localize)
	section("DisabledArmor")
	wolInfoEquipmentRules(win, binary.LittleEndian.Uint32(armor[:]), 26, titleArmor415960, localize)
}

func wolInfoEquipmentRules(win *gui.Window, mask uint32, count int, titles titleTable415960, localize func(string) string) {
	found := false
	for i := range count {
		bit := uint32(1) << i
		if mask&bit == 0 {
			if name := (*uint16)(titleFromMask415960(titles, bit)); name != nil {
				gui.AddScrollListBoxLine(win, alloc.GoString16(name))
				found = true
			}
		}
	}
	if !found {
		gui.AddScrollListBoxLineColor(win, localize("None"), 4)
	}
}

func populateWOLServerDetails(record *Nox_gui_server_ent_t) {
	if record == nil {
		return
	}
	resolution := int32(server.ServerFlags2(record.ResolutionAndFlags).DisplayMode())
	buffer, release := alloc.New([512]uint16{})
	defer release()
	wolWindowStorage.serverDetails.DispatchWindowMessage(gui.AsWindowEvent(16399, 0, 0))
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
	if flags := record.Flags(); flags&(noxflags.GameIndividualLadder|noxflags.GameClanLadder) != 0 {
		id := "Clan"
		if flags.Has(noxflags.GameIndividualLadder) {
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
	AppendWOLServerRuleDetails(wolWindowStorage.serverDetails, record.AllowedSpellMask, record.AllowedWeaponMask, record.AllowedArmorMask, func(key string) string {
		return alloc.GoString16(wolDetailsString(key))
	})
}
