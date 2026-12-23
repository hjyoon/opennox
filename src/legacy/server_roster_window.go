package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	serverRosterPlayerListID = 10501
	serverRosterTeamListID   = 10502
	serverRosterAssignTeamID = 10503
	serverRosterJoinTeamID   = 10507
	serverRosterRenameTeamID = 10509
	serverRosterRenameOKID   = 4001

	// GAME.EXE 00456ACF passes 4008. 00449E60 checks bit 7 of its low byte.
	serverRosterRenameEntrySelector int8 = -88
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

func serverRosterSelectedName_456D00(index int32, out *uint16) *uint16 {
	root := serverWindows.players
	if out == nil || root == nil || index < 0 {
		return nil
	}
	view := root.ChildByID(serverRosterTeamListID)
	row := (*uint16)(alloc.PointerFromNativeWord(ownedServerWindowEvent(view, gui.EventListGetItemText, uintptr(index), 0)))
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

func selectedServerRosterTeam() *server.Team {
	teams := serverWindows.players.ChildByID(serverRosterTeamListID)
	if teams == nil {
		return nil
	}
	index := int32(ownedServerWindowEvent(teams, gui.EventListGetSelection, 0, 0))
	var name [56]uint16
	if serverRosterSelectedName_456D00(index, &name[0]) == nil {
		return nil
	}
	return serverRosterTeamByName_418A40(&name[0])
}

func updateServerRosterButtons(teams *gui.Window) {
	settings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
	selected := int32(ownedServerWindowEvent(teams, gui.EventListGetSelection, 0, 0))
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

// assignServerRosterPlayers_456930 implements the Assign branch of 004567C0.
func assignServerRosterPlayers_456930() {
	if team := selectedServerRosterTeam(); team != nil {
		players := serverWindows.players.ChildByID(serverRosterPlayerListID)
		selections := (*int32)(alloc.PointerFromNativeWord(ownedServerWindowEvent(players, gui.EventListGetSelection, 0, 0)))
		for sel := selections; sel != nil && *sel >= 0; sel = (*int32)(unsafe.Add(unsafe.Pointer(sel), 4)) {
			name := (*uint16)(alloc.PointerFromNativeWord(ownedServerWindowEvent(players, gui.EventListGetItemText, uintptr(*sel), 0)))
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
	// 00456A43 clears both selections and reloads the roster between events.
	ownedServerWindowEvent(serverWindows.players.ChildByID(serverRosterTeamListID), gui.EventListSetSelection, ^uintptr(0), 0)
	ownedServerWindowEvent(serverWindows.players.ChildByID(serverRosterPlayerListID), gui.EventListSetSelection, ^uintptr(0), 0)
}

func serverRosterEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if code := event.EventCode(); code == gui.EventControlActivated || code == gui.EventListSelection {
		first, _ := event.EventArgsC()
		handleServerRosterEvent_4567C0(code, AsWindowP(alloc.PointerFromNativeWord(first)))
	}
	return gui.RawEventResp(0)
}

func handleServerRosterEvent_4567C0(event int, sender *gui.Window) {
	if serverWindows.players == nil || sender == nil {
		return
	}
	if event == gui.EventListSelection && sender.ID() == serverRosterTeamListID {
		updateServerRosterButtons(sender)
	}
	if event != gui.EventControlActivated && event != gui.EventListSelection {
		return
	}
	id := sender.ID()
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundButtonPress, 100)
	switch id {
	case serverRosterRenameTeamID:
		prompt := alloc.GoString16(loadLocalizedString("NewName", serverPlayersStringsFile))
		title := alloc.GoString16(loadLocalizedString("Rename", serverPlayersStringsFile))
		flags := gui.DialogOKButton | gui.DialogCancelButton | gui.DialogCloseOnResponse | gui.DialogTextEntry2
		OpenModalDialog_449A10(serverWindows.players, title, prompt, flags, nil, nil)
	case serverRosterJoinTeamID:
		if team := selectedServerRosterTeam(); team != nil {
			joinServerRosterTeam_456BB0(team)
		}
	case serverRosterRenameOKID:
		if team := selectedServerRosterTeam(); team != nil {
			name := (*uint16)(alloc.PointerFromNativeWord(ModalDialogEntryTextPointer_449E60(serverRosterRenameEntrySelector)))
			if name != nil && serverRosterTeamByName_418A40(name) == nil {
				renameServerRosterTeam_418CD0(team, name)
			}
		}
	case serverRosterAssignTeamID:
		assignServerRosterPlayers_456930()
	}
}
