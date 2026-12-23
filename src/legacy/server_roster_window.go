package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	serverRosterPlayerListID = 10501
	serverRosterTeamListID   = 10502
	serverRosterAssignTeamID = 10503
	serverRosterJoinTeamID   = 10507
	serverRosterRenameTeamID = 10509
)

var serverRosterProcC, serverRosterDrawC unsafe.Pointer

func openServerRoster(parent *gui.Window) *gui.Window {
	language := int32(GetServer().S().Strings().Lang())
	render := GetClient().R2()
	if render.FontHeight(render.GetFonts().AsFont(nil)) > 10 {
		language = 2
	}
	if serverWindows.players != nil {
		return nil
	}
	if language < 0 || language >= 9 {
		language = 0
	}
	resource := alloc.GoString((*byte)(*memmap.PtrPtr(0x587000, 129048+4*uintptr(language))))
	initializer := serverRosterEvent
	if serverRosterProcC != nil {
		initializer = gui.WrapFuncC(serverRosterProcC)
	}
	root := Nox_new_window_from_file(resource, initializer)
	serverWindows.players = root
	if root == nil {
		return nil
	}
	if serverRosterProcC != nil {
		root.SetMessageProcC(serverRosterProcC)
	}
	serverWindows.joinTeam = root.ChildByID(serverRosterJoinTeamID)
	serverWindows.renameTeam = root.ChildByID(serverRosterRenameTeamID)
	root.SetParent(parent)
	if serverRosterDrawC != nil {
		root.SetDrawC(serverRosterDrawC)
	} else {
		root.SetDraw(drawServerRoster_456640)
	}
	accessListNativeClear416720(&serverRoster.players)
	accessListNativeClear416720(&serverRoster.teams)
	slider, lit := Nox_xxx_gLoadImg("UISlider").C(), Nox_xxx_gLoadImg("UISliderLit").C()
	configureServerListScrollbar(root, root.ChildByID(serverRosterPlayerListID), 10517, 10515, 10516, slider, lit)
	configureServerListScrollbar(root, root.ChildByID(serverRosterTeamListID), 10520, 10518, 10519, slider, lit)
	refreshServerRoster_456500()
	if title := root.ChildByID(10504); title != nil && noxflags.HasGame(noxflags.GameModeChat) {
		text := loadLocalizedString("Title1", serverPlayersStringsFile)
		ownedServerWindowText(title, 16385, unsafe.Pointer(text), ^uintptr(0))
	}
	return serverWindows.players
}

func serverRosterSelectedName(index int32, out *uint16) *uint16 {
	root := serverWindows.players
	if out == nil || root == nil || index < 0 {
		return nil
	}
	view := root.ChildByID(serverRosterTeamListID)
	row := (*uint16)(alloc.PointerFromNativeWord(ownedServerWindowEvent(view, 16406, uintptr(index), 0)))
	if row == nil {
		return nil
	}
	buf, free := alloc.Make([]uint16{}, 56)
	defer free()
	copyLegacyWide(&buf[0], row)
	name := nextLegacyWideToken(&buf[0], alloc.InternCString16("\t\n\r"))
	if name == nil {
		return nil
	}
	copyLegacyWide(out, name)
	return out
}

func selectedServerRosterTeam(index int32) (*server.Team, bool) {
	var name [56]uint16
	if serverRosterSelectedName(index, &name[0]) == nil {
		return nil, false
	}
	return serverRosterTeamByName_418A40(&name[0]), true
}

func updateServerRosterButtons(teams *gui.Window) {
	settings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
	selected := int32(ownedServerWindowEvent(teams, 16404, 0, 0))
	join, rename := serverWindows.joinTeam, serverWindows.renameTeam
	if selected < 0 || noxflags.HasGame(noxflags.GameClanLadder) || settings == nil || int16(settings.GameFlags) < 0 {
		join.SetEnabled(false)
		rename.SetEnabled(false)
	} else {
		if noxflags.HasGame(noxflags.GameHost) {
			rename.SetEnabled(true)
		}
		join.SetEnabled(noxflags.HasGame(noxflags.GameModeChat) || memmap.Uint32(0x5D4594, rosterTeamJoinRequestsOffset_6D3A54) == 0)
	}
	if noxflags.HasGame(noxflags.GameHost) && noxflags.HasEngine(noxflags.EngineNoRendering) {
		join.SetEnabled(false)
	}
}

func assignServerRosterPlayers(root, teams *gui.Window) {
	if teams == nil {
		return
	}
	index := int32(ownedServerWindowEvent(teams, 16404, 0, 0))
	if index >= 0 {
		team, ok := selectedServerRosterTeam(index)
		if !ok {
			return
		}
		players := root.ChildByID(serverRosterPlayerListID)
		if players == nil {
			return
		}
		selections := (*int32)(alloc.PointerFromNativeWord(ownedServerWindowEvent(players, 16404, 0, 0)))
		if team != nil {
			for sel := selections; sel != nil && *sel >= 0; sel = (*int32)(unsafe.Add(unsafe.Pointer(sel), 4)) {
				name := (*uint16)(alloc.PointerFromNativeWord(ownedServerWindowEvent(players, 16406, uintptr(*sel), 0)))
				player := serverAccessPlayerByName(name)
				if player == nil || player.StatusFlags&1 != 0 || player.WeaponEquip&1 != 0 {
					continue
				}
				member := teamObjectByNetCode418C80(player.NetCodeVal)
				if member == nil {
					continue
				}
				if member.Has() {
					changeTeamMembership_4196D0(member, team, player.NetCodeVal, 1)
				} else {
					createTeamAt4191D0(team.ID(), member, 1, player.NetCodeVal, 1)
				}
			}
		}
	}
	ownedServerWindowEvent(teams, 16403, ^uintptr(0), 0)
	ownedServerWindowEvent(root.ChildByID(serverRosterPlayerListID), gui.EventListSetSelection, ^uintptr(0), 0)
}

func serverRosterEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if code := event.EventCode(); code == 16391 || code == 16400 {
		first, _ := event.EventArgsC()
		handleServerRosterEvent(code, AsWindowP(alloc.PointerFromNativeWord(first)))
	}
	return gui.RawEventResp(0)
}

func handleServerRosterEvent(event int, sender *gui.Window) {
	root := serverWindows.players
	if root == nil || sender == nil {
		return
	}
	if event == gui.EventListSelection && sender.ID() == serverRosterTeamListID {
		updateServerRosterButtons(sender)
	}
	if event != 16391 && event != 16400 {
		return
	}
	id := sender.ID()
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch id {
	case serverRosterRenameTeamID:
		prompt := alloc.GoString16(loadLocalizedString("NewName", serverPlayersStringsFile))
		title := alloc.GoString16(loadLocalizedString("Rename", serverPlayersStringsFile))
		OpenModalDialog_449A10(root, title, prompt, gui.DialogFlags(163), nil, nil)
	case serverRosterJoinTeamID, 4001:
		teams := root.ChildByID(serverRosterTeamListID)
		if teams == nil {
			return
		}
		index := int32(ownedServerWindowEvent(teams, 16404, 0, 0))
		team, ok := selectedServerRosterTeam(index)
		if !ok {
			return
		}
		if id == serverRosterJoinTeamID {
			if team != nil {
				joinServerRosterTeam_456BB0(team)
			}
		} else {
			name := (*uint16)(alloc.PointerFromNativeWord(ModalDialogEntryTextPointer_449E60(-88)))
			if team != nil && name != nil && serverRosterTeamByName_418A40(name) == nil {
				renameServerRosterTeam_418CD0(team, name)
			}
		}
	case serverRosterAssignTeamID:
		assignServerRosterPlayers(root, root.ChildByID(serverRosterTeamListID))
	}
}
