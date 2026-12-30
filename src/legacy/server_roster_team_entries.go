package legacy

import (
	"slices"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	serverPlayersStringsFile                = "C:\\NoxPost\\src\\client\\Gui\\ServOpts\\playrlst.c"
	serverRosterTeamColorTableOffset_5A67C8 = 0x5A67C8 - 0x587000
	serverRosterTeamColorCount              = 10
	serverRosterUnassignedRowColorIndex     = 3
)

type serverRosterTeamColorEntry struct {
	rowColorIndex byte // PE32 +0x00, read by 00457131.
	_             [7]byte
}

// GAME.EXE 0045724B allocates the 0x48-byte PE32 roster record.
type serverRosterTeamEntry struct {
	link           accessListNode416720 // PE32 +0x00, list head at 006D3A38.
	teamName       [24]uint16           // PE32 +0x0C at 00457298.
	teamID         uint32               // PE32 +0x3C at 00457276.
	rowColorIndex  byte                 // PE32 +0x40 at 00457285.
	_              [3]byte              // PE32 +0x41.
	teamColorIndex uint32               // PE32 +0x44. 0045727C copies the color from Team +0x38.
}

func hasServerRosterTeamName_4190F0(name *uint16) bool {
	return serverRosterTeamByName_418A40(name) != nil
}

func serverRosterTeamByName_418A40(name *uint16) *server.Team {
	if name == nil {
		return nil
	}
	teams := &GetServer().S().Teams
	for team := teams.First(); team != nil; team = teams.Next(team) {
		if compareLegacyStringWide(team.NameUTF16(), name) == 0 {
			return team
		}
	}
	return nil
}

func serverRosterTeamColor_457120(team *server.Team) byte {
	if team == nil {
		return serverRosterUnassignedRowColorIndex
	}
	palette := memmap.PtrT[[serverRosterTeamColorCount]serverRosterTeamColorEntry](0x587000, serverRosterTeamColorTableOffset_5A67C8)
	return palette[team.ColorInd%serverRosterTeamColorCount].rowColorIndex
}

func addServerRosterTeam_457230(name *uint16) uintptr {
	root := serverWindows.players
	if root == nil || name == nil {
		return 0
	}
	list := serverOptionChild(root, serverRosterTeamListID)
	if list == nil {
		return 0
	}
	team := serverRosterTeamByName_418A40(name)
	if team == nil {
		return 0
	}
	entry := (*serverRosterTeamEntry)(alloc.CallocC(1, unsafe.Sizeof(serverRosterTeamEntry{})))
	if entry == nil {
		return 0
	}
	entry.teamID, entry.teamColorIndex, entry.rowColorIndex = uint32(team.ID()), uint32(team.ColorInd), serverRosterTeamColor_457120(team)
	accessListNativeInit416720(&entry.link)
	accessListNativeAppend416720(&serverRoster.teams, &entry.link)
	copyLegacyWide(&entry.teamName[0], name)
	var line [56]uint16
	formatServerRosterTeamName(&line[0], name, team, (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0()))
	return ownedServerWindowText(list, 16397, unsafe.Pointer(&line[0]), uintptr(entry.rowColorIndex))
}

func RemoveServerRosterTeam_456EA0(name string) {
	removeServerRosterTeam_456EA0(alloc.InternCString16(name))
}

func removeServerRosterTeam_456EA0(name *uint16) int {
	root := serverWindows.players
	if root == nil {
		return 0
	}
	list := serverOptionChild(root, serverRosterTeamListID)
	if list == nil {
		return 0
	}
	if index := findServerRosterTeam_456F10(name, true); index >= 0 {
		ownedServerWindowEvent(list, gui.EventListGetSelection, 0, 0)
		ownedServerWindowEvent(list, gui.EventListDeleteItem, uintptr(index), 0)
	}
	return refreshServerRoster_456500()
}

func findServerRosterTeam_456F10(name *uint16, remove bool) int {
	if name == nil {
		return -1
	}
	index := 0
	for node := accessListNativeNext416720(&serverRoster.teams); node != nil; node = accessListNativeNext416720(node) {
		entry := (*serverRosterTeamEntry)(unsafe.Pointer(node))
		if matchesServerRosterTeamName_456F32(entry.teamName[:], name) {
			if remove {
				accessListNativeRemove416720(node)
				g2ServerRelease(unsafe.Pointer(node))
			}
			return index
		}
		index++
	}
	return -1
}

// 00456F32 tokenizes only the stored name. The incoming lookup name stays whole.
func matchesServerRosterTeamName_456F32(stored []uint16, name *uint16) bool {
	isSeparator := func(unit uint16) bool {
		return unit == ' ' || unit == '\t' || unit == '\n' || unit == '\r'
	}
	stored = stored[:alloc.StrLenS(stored)]
	for len(stored) != 0 && isSeparator(stored[0]) {
		stored = stored[1:]
	}
	if len(stored) == 0 {
		return false
	}
	if end := slices.IndexFunc(stored, isSeparator); end >= 0 {
		stored = stored[:end]
	}
	var token [len(serverRosterTeamEntry{}.teamName) + 1]uint16
	copy(token[:], stored)
	return compareLegacyStringWide(&token[0], name) == 0
}

func ResetServerRosterTeams_456FA0() { resetServerRosterTeams_456FA0() }

func resetServerRosterTeams_456FA0() int {
	if serverWindows.players == nil {
		return 0
	}
	clearServerRosterList(&serverRoster.teams)
	serverWindows.joinTeam.SetEnabled(false)
	serverWindows.renameTeam.SetEnabled(false)
	return refreshServerRoster_456500()
}

func refreshOpenServerRoster_4573A0(windowExists bool) int {
	if windowExists {
		return refreshServerRoster_456500()
	}
	return 0
}

func refreshServerRoster_456500() int {
	root := serverWindows.players
	if root == nil {
		return 0
	}
	players, teams := serverOptionChild(root, serverRosterPlayerListID), serverOptionChild(root, serverRosterTeamListID)
	if players == nil || teams == nil {
		return 0
	}
	ownedServerWindowEvent(players, gui.EventListClear, 0, 0)
	ownedServerWindowEvent(teams, gui.EventListClear, 0, 0)
	// GAME.EXE clears the visible lists here. Clear the backing lists too so
	// repeated refreshes keep one record per displayed entry.
	clearServerRosterList(&serverRoster.players)
	clearServerRosterList(&serverRoster.teams)
	serverWindows.joinTeam.SetEnabled(false)
	serverWindows.renameTeam.SetEnabled(false)
	world := GetServer().S()
	for team := world.Teams.First(); team != nil; team = world.Teams.Next(team) {
		addServerRosterTeam_457230(team.NameUTF16())
	}
	for player := world.Players.First(); player != nil; player = world.Players.Next(player) {
		if player.Index() == server.HostPlayerIndex && noxflags.HasEngine(noxflags.EngineNoRendering) {
			continue
		}
		addServerRosterPlayer_457140(player.NetCodeVal, &player.NameFinal[0])
		if team := teamObjectByNetCode418C80(player.NetCodeVal); team != nil && team.Has() {
			colorServerRosterPlayer_4571A0(player.NetCodeVal, uint32(team.ID))
		}
	}
	visible := !noxflags.HasGame(noxflags.GameModeQuest)
	players.SetEnabled(visible)
	return teams.SetEnabled(visible)
}

func colorServerRosterPlayer_4571A0(playerNetCode, teamID uint32) int {
	root := serverWindows.players
	if root == nil {
		return 0
	}
	var data *gui.ScrollListBoxData
	if list := serverOptionChild(root, serverRosterPlayerListID); list != nil {
		data = (*gui.ScrollListBoxData)(list.WidgetData)
	}
	index := findServerRosterPlayer_456E40(playerNetCode, false)
	if data == nil || data.Items == nil || index < 0 {
		return 0
	}
	colorIndex := serverRosterUnassignedRowColorIndex
	if teamID != 0 {
		for node := accessListNativeNext416720(&serverRoster.teams); node != nil; node = accessListNativeNext416720(node) {
			if team := (*serverRosterTeamEntry)(unsafe.Pointer(node)); team.teamID == teamID {
				colorIndex = int(team.rowColorIndex)
			}
		}
	}
	color := serverRosterRowColor_457208(colorIndex)
	// GAME.EXE 00457220 colors the allocated row indexed by the roster record.
	rows := data.AllocatedRows()
	if index >= len(rows) {
		return 0
	}
	rows[index].TextColor = color
	return 1
}

func serverRosterRowColor_457208(index int) uint32 {
	if color, ok := DefaultListBoxColor_85B480(index); ok {
		return color
	}
	color, _ := DefaultListBoxColor_85B480(serverRosterUnassignedRowColorIndex)
	return color
}

// GAME.EXE 0045736B and 00457378 narrow the arguments, while 00457371
// compares the full stored team ID.
func remapServerRosterTeamID_457350(oldID, newID uint32) {
	oldID, newID = uint32(uint8(oldID)), uint32(uint8(newID))
	for node := accessListNativeNext416720(&serverRoster.teams); node != nil; node = accessListNativeNext416720(node) {
		entry := (*serverRosterTeamEntry)(unsafe.Pointer(node))
		if entry.teamID == oldID {
			entry.teamID = newID
		}
	}
}
