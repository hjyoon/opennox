package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const serverPlayersStringsFile = "C:\\NoxPost\\src\\client\\Gui\\ServOpts\\playrlst.c"

type serverRosterTeamEntry struct {
	link         accessListNode416720
	name         [24]uint16
	id           uint32
	color        byte
	_            [3]byte
	defaultIndex uint32
}

func serverRosterTeamByName(name *uint16) *server.Team {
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

func serverRosterTeamColor(team *server.Team) byte {
	if team == nil {
		return 3
	}
	return memmap.Uint8(0x587000, 128968+8*uintptr(team.DefaultIndex()%10))
}

func addServerRosterTeam(name *uint16) uintptr {
	root := serverWindows.players
	if root == nil || name == nil {
		return 0
	}
	list := serverOptionChild(root, 10502)
	if list == nil {
		return 0
	}
	team := serverRosterTeamByName(name)
	if team == nil {
		return 0
	}
	entry := (*serverRosterTeamEntry)(alloc.CallocC(1, unsafe.Sizeof(serverRosterTeamEntry{})))
	if entry == nil {
		return 0
	}
	entry.id, entry.defaultIndex, entry.color = uint32(team.ID()), uint32(team.DefaultIndex()), serverRosterTeamColor(team)
	accessListNativeInit416720(&entry.link)
	accessListNativeAppend416720(&serverRoster.teams, &entry.link)
	copyLegacyWide(&entry.name[0], name)
	var line [56]uint16
	copyLegacyWide(&line[0], name)
	const objectives = noxflags.GameModeCTF | noxflags.GameModeFlagBall
	settings := (*server.Settings2)(sub4165B0Native())
	if (noxflags.HasGame(objectives) || (settings != nil && noxflags.GameFlag(settings.Field52).Has(objectives))) && team.ID() < 3 {
		key := "RedFlag"
		if team.ID() != 1 {
			key = "BlueFlag"
		}
		appendLegacyWide(&line[0], loadLocalizedString(key, serverPlayersStringsFile))
	}
	return ownedServerWindowText(list, 16397, unsafe.Pointer(&line[0]), uintptr(entry.color))
}

func Sub_456EA0(name string) { removeServerRosterTeam(alloc.InternCString16(name)) }

func removeServerRosterTeam(name *uint16) int {
	root := serverWindows.players
	if root == nil {
		return 0
	}
	list := serverOptionChild(root, 10502)
	if list == nil {
		return 0
	}
	if index := findServerRosterTeam(name, true); index >= 0 {
		ownedServerWindowEvent(list, 16404, 0, 0)
		ownedServerWindowEvent(list, 16398, uintptr(index), 0)
	}
	return refreshServerRoster()
}

func findServerRosterTeam(name *uint16, remove bool) int {
	if name == nil {
		return -1
	}
	index := 0
	for node := accessListNativeNext416720(&serverRoster.teams); node != nil; node = accessListNativeNext416720(node) {
		if entry := (*serverRosterTeamEntry)(unsafe.Pointer(node)); compareLegacyStringWide(&entry.name[0], name) == 0 {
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

func Sub_456FA0() { resetServerRosterTeams() }

func resetServerRosterTeams() int {
	if serverWindows.players == nil {
		return 0
	}
	clearServerRosterList(&serverRoster.teams)
	serverWindows.removeTeam.SetEnabled(false)
	serverWindows.renameTeam.SetEnabled(false)
	return refreshServerRoster()
}

func refreshServerRoster() int {
	root := serverWindows.players
	if root == nil {
		return 0
	}
	players, teams := serverOptionChild(root, 10501), serverOptionChild(root, 10502)
	if players == nil || teams == nil {
		return 0
	}
	ownedServerWindowEvent(players, 16399, 0, 0)
	ownedServerWindowEvent(teams, 16399, 0, 0)
	clearServerRosterList(&serverRoster.players)
	clearServerRosterList(&serverRoster.teams)
	serverWindows.removeTeam.SetEnabled(false)
	serverWindows.renameTeam.SetEnabled(false)
	world := GetServer().S()
	for team := world.Teams.First(); team != nil; team = world.Teams.Next(team) {
		addServerRosterTeam(team.NameUTF16())
	}
	for player := world.Players.First(); player != nil; player = world.Players.Next(player) {
		if player.Index() == server.HostPlayerIndex && noxflags.HasEngine(noxflags.EngineNoRendering) {
			continue
		}
		addServerRosterPlayer(player.NetCodeVal, &player.NameFinal[0])
		if team := teamObjectByNetCode418C80(player.NetCodeVal); team != nil && team.Has() {
			colorServerRosterPlayer(player.NetCodeVal, uint32(team.ID))
		}
	}
	visible := !noxflags.HasGame(noxflags.GameModeQuest)
	players.SetEnabled(visible)
	return teams.SetEnabled(visible)
}

func colorServerRosterPlayer(playerID, teamID uint32) int {
	root := serverWindows.players
	if root == nil {
		return 0
	}
	var data *gui.ScrollListBoxData
	if list := serverOptionChild(root, 10501); list != nil {
		data = (*gui.ScrollListBoxData)(list.WidgetData)
	}
	index := findServerRosterPlayer(playerID, false)
	if data == nil || data.Items == nil || index < 0 || index >= int(data.Field_11_0) {
		return 0
	}
	color := 3
	if teamID != 0 {
		for node := accessListNativeNext416720(&serverRoster.teams); node != nil; node = accessListNativeNext416720(node) {
			if team := (*serverRosterTeamEntry)(unsafe.Pointer(node)); team.id == teamID {
				color = int(team.color)
				break
			}
		}
	}
	g2ServerItems(data)[index].Field_129 = g2ServerPlayerColor(color)
	return 1
}

func g2ServerPlayerColor(index int) uint32 {
	switch index {
	case 0:
		return uint32(clientRenderColors.black)
	case 1:
		return memmap.Uint32(0x852978, 4)
	case 2:
		return memmap.Uint32(0x85B3FC, 956)
	case 3:
		return memmap.Uint32(0x5D4594, 2597996)
	case 4:
		return uint32(clientRenderColors.white)
	case 5:
		return uint32(clientRenderColors.violet)
	case 6:
		return memmap.Uint32(0x85B3FC, 940)
	case 7:
		return uint32(clientRenderColors.red)
	case 8:
		return memmap.Uint32(0x85B3FC, 984)
	case 9:
		return uint32(worldWordStorage.local_player_color)
	case 10:
		return uint32(clientRenderColors.green)
	case 11:
		return memmap.Uint32(0x85B3FC, 944)
	case 12:
		return uint32(clientRenderColors.cyan)
	case 13:
		return uint32(clientRenderColors.blue)
	case 14:
		return uint32(clientRenderColors.orange)
	case 15:
		return uint32(clientRenderColors.yellow)
	case 16:
		return memmap.Uint32(0x852978, 0)
	default:
		return memmap.Uint32(0x5D4594, 2597996)
	}
}
