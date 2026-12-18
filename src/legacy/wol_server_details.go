package legacy

import (
	"encoding/binary"
	"fmt"
	"image"
	"strconv"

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

// WOLServerDetailText supplies display strings and marks which details the
// discovery source actually supplied. The packed record carries the numbers.
type WOLServerDetailText struct {
	Name, Host, Map, Resolution string
	HasStage, HasRules          bool
}

type WOLServerDetailLine struct {
	Text  string
	Color int
}

// WOLServerDetailLines_4394D0 produces the original ordered list of room fields.
// The list widget strips the original trailing newlines before storing rows.
func WOLServerDetailLines_4394D0(record *Nox_gui_server_ent_t, display WOLServerDetailText, localize func(string) string) []WOLServerDetailLine {
	lines := make([]WOLServerDetailLine, 0, 24)
	blank := func() { lines = append(lines, WOLServerDetailLine{"", -1}) }
	field := func(key, value string) {
		lines = append(lines, WOLServerDetailLine{localize(key), 14}, WOLServerDetailLine{value, -1})
	}
	field("Name", display.Name)
	blank()
	if display.Host != "" {
		field("GameHost", display.Host)
		blank()
	}
	ping := "--"
	if record.Ping() != 9999 {
		ping = strconv.Itoa(record.Ping())
	}
	field("Ping", ping)
	blank()
	flags := record.Flags()
	field("GameType", localize(WOLGameModeStringID(flags)))
	if flags.Has(noxflags.GameModeQuest) && display.HasStage {
		blank()
		field("Stage", strconv.Itoa(record.QuestLevel()))
	}
	blank()
	field("Map", display.Map)
	blank()
	if flags&(noxflags.GameIndividualLadder|noxflags.GameClanLadder) != 0 {
		id := "Clan"
		if flags.Has(noxflags.GameIndividualLadder) {
			id = "Individual"
		}
		lines = append(lines, WOLServerDetailLine{localize(id), 6}, WOLServerDetailLine{localize("Ladder"), 6})
	}
	blank()
	field("Occupancy", fmt.Sprintf("%d/%d", record.Players(), record.MaxPlayers()))
	if display.Resolution != "" {
		blank()
		field("Resolution", display.Resolution)
	}
	return lines
}

// PopulateWOLServerDetails_4394D0 rebuilds the visible detail list for a selected room.
func PopulateWOLServerDetails_4394D0(win *gui.Window, record *Nox_gui_server_ent_t, display WOLServerDetailText, localize func(string) string) {
	win.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0))
	for _, line := range WOLServerDetailLines_4394D0(record, display, localize) {
		gui.AddScrollListBoxLineColor(win, line.Text, line.Color)
	}
	if display.HasRules && record.Flags().Has(noxflags.GameOnline) {
		appendWOLServerRuleDetails_439A09(win, record, localize)
	}
}

func appendWOLServerRuleDetails_439A09(win *gui.Window, record *Nox_gui_server_ent_t, localize func(string) string) {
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
		if record.AllowedSpellMask[id/8]&(1<<uint(id%8)) == 0 && def.IsValid() && spells.Flags(id)&classes != 0 {
			gui.AddScrollListBoxLineColor(win, def.Title, 4)
			found = true
		}
	}
	if !found {
		gui.AddScrollListBoxLineColor(win, localize("None"), 4)
	}
	section("DisabledWeapons")
	wolInfoEquipmentRules(win, binary.LittleEndian.Uint32(record.AllowedWeaponMask[:]), 27, titleWeapon415960, localize)
	section("DisabledArmor")
	wolInfoEquipmentRules(win, binary.LittleEndian.Uint32(record.AllowedArmorMask[:]), 26, titleArmor415960, localize)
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
	// The native route supplies single-byte strings for the room and map.
	widen := func(text string) string {
		var buf [32]uint16
		wolCopyBytesToWide(buf[:], text)
		return alloc.GoString16S(buf[:])
	}
	name := record.ServerName()
	if name == "" {
		name = wolRowAddress(record)
	}
	display := WOLServerDetailText{
		Name: widen(name), Map: widen(record.MapName()), HasStage: true, HasRules: true,
	}
	// GAME.EXE 004395AB displays Host in Internet mode. The packed Go record
	// carries an endpoint, so use the browser's fallback when no account is available.
	if ConnectionMode_43AF70() == 1 && record.Addr() != "" {
		display.Host = widen(wolRowAddress(record))
	}
	if record.Flags().Has(noxflags.GameOnline) {
		display.Resolution = Get_video_mode_string(int(server.ServerFlags2(record.ResolutionAndFlags).DisplayMode()))
	}
	PopulateWOLServerDetails_4394D0(wolWindowStorage.serverDetails, record, display, func(key string) string {
		return alloc.GoString16(loadLocalizedString(key, `C:\NoxPost\src\client\shell\noxworld.c`))
	})
}
