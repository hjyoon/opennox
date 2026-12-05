package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func serverAccessEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	first, second := event.EventArgsC()
	handleServerAccessEvent(event.EventCode(), first, second)
	return gui.RawEventResp(0)
}

func accessInputText(win *gui.Window) *uint16 {
	return (*uint16)(alloc.PointerFromNativeWord(ownedServerWindowEvent(win, gui.EventEntryGetData, 0, 0)))
}

func drawServerAccessTab(win *gui.Window, draw *gui.WindowData) int {
	s := serverAccessWindows
	drawServerTabBackground(win, draw, false)
	if s.accessNameEntry_6D39B8.Flags.Has(gui.StatusEnabled) {
		p := accessInputText(s.accessNameEntry_6D39B8)
		hasName := p != nil && *p != 0
		if hasName != s.addUserButton_6D39BC.Flags.Has(gui.StatusEnabled) {
			s.addUserButton_6D39BC.SetEnabled(hasName)
		}
	}
	selected := int32(ownedServerWindowEvent(s.selectedAccessList_6D39F0, 16404, 0, 0))
	if enabled := selected >= 0; enabled != s.removeUserButton_6D39C0.Flags.Has(gui.StatusEnabled) {
		s.removeUserButton_6D39C0.SetEnabled(enabled)
	}
	return 1
}

func handleServerAccessEvent(event int, a, b uintptr) {
	s := serverAccessWindows
	switch event {
	case 16387:
		if uint16(a) != 1 {
			if entry := serverOptionChild(s.root, uint(int32(b))); entry != nil {
				editServerAccessSetting(entry, uint(b))
			}
		}
	case gui.EventEntryCommit:
		if entry := AsWindowP(alloc.PointerFromNativeWord(a)); entry != nil {
			editServerAccessSetting(entry, entry.ID())
		}
	case 16400:
		if control := AsWindowP(alloc.PointerFromNativeWord(a)); control != nil {
			switch control.ID() {
			case 10200:
				enableServerOptionRange(s.root, 10191, 10192, serverAccessHasRemoteSelection())
			case 10123:
				flags := (*byte)(unsafe.Add(serverSettingsAddress_416640(), 100))
				*flags ^= byte(uint32(1) << (uint32(b) & 31))
			}
		}
	case 16391:
		if control := AsWindowP(alloc.PointerFromNativeWord(a)); control != nil {
			Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
			pressServerAccessControl(control.ID())
		}
	}
}

func hideServerOptionRange(root *gui.Window, first, last uint, hidden bool) {
	for id := first; id <= last; id++ {
		serverOptionChild(root, id).SetHidden(hidden)
	}
}

func showServerAccessList(s *serverAccessWindowState, allowed bool, setActive bool) {
	s.allowedUsers_6D39B0.SetHidden(!allowed)
	hideServerOptionRange(s.root, 10188, 10190, !allowed)
	s.bannedUsers_6D39AC.SetHidden(allowed)
	hideServerOptionRange(s.root, 10185, 10187, allowed)
	if setActive {
		s.selectedAccessList_6D39F0 = s.bannedUsers_6D39AC
		if allowed {
			s.selectedAccessList_6D39F0 = s.allowedUsers_6D39B0
		}
	}
}

func pressServerAccessControl(id uint) {
	s := serverAccessWindows
	switch id {
	case 10102:
		settings := (*server.Settings)(serverSettingsAddress_416640())
		settings.AccessFlags ^= server.ServerClosed
		ban := serverOptionChild(s.root, 10206)
		if settings.AccessFlags.Has(server.ServerClosed) {
			ban.SetEnabled(true)
		} else {
			ban.SetEnabled(false)
			setOptionRadio(ban, false)
			setOptionRadio(serverOptionChild(s.root, 10207), true)
			showServerAccessList(s, false, false)
		}
	case 10103:
		settings := (*server.Settings)(serverSettingsAddress_416640())
		s.passwordEntry_6D39C8.SetEnabled(s.privateCheckbox_6D39A8.DrawData().StateFlags&4 == 0)
		settings.AccessFlags ^= server.ServerPrivate
	case 10112:
		text := unsafe.Pointer(accessInputText(s.accessNameEntry_6D39B8))
		if s.bannedUsers_6D39AC == nil || s.bannedUsers_6D39AC.GetFlags().IsHidden() {
			addAllowedUser_4168A0(text)
		} else {
			addServerBan_416770(0, text, nil)
		}
		ownedServerWindowText(s.accessNameEntry_6D39B8, gui.EventEntrySetText, memmap.PtrOff(0x5D4594, 1045600), 0)
	case 10113:
		if s.closedCheckbox_6D39A4.DrawData().StateFlags&4 != 0 {
			selected := int32(ownedServerWindowEvent(s.allowedUsers_6D39B0, 16404, 0, 0))
			ownedServerWindowEvent(s.allowedUsers_6D39B0, 16398, uintptr(selected), 0)
			removeAllowedUserAt_416860(selected)
		} else {
			selected := int32(ownedServerWindowEvent(s.bannedUsers_6D39AC, 16404, 0, 0))
			ownedServerWindowEvent(s.bannedUsers_6D39AC, 16398, uintptr(selected), 0)
			removeBannedUserAt_416820(selected)
		}
	case 10124:
		settings := (*server.Settings)(serverSettingsAddress_416640())
		settings.DisplayModeAndFlags ^= server.ServerLimitMaxRes
	case 10125, 10127:
		check, edit, mask := s.minExperienceCheckbox_6D39CC, s.minExperienceEntry_6D39DC, byte(0x0f)
		if id == 10127 {
			check, edit, mask = s.maxExperienceCheckbox_6D39D0, s.maxExperienceEntry_6D39E0, 0xf0
		}
		value := &(*server.Settings)(serverSettingsAddress_416640()).ExperienceLimits
		if check.DrawData().StateFlags&4 != 0 {
			edit.SetEnabled(false)
			*value |= mask
			return
		}
		edit.SetEnabled(true)
		if text := accessInputText(edit); text != nil && *text != 0 {
			*value = byte(uint32(*value&^mask) | uint32(readServerOptionDecimal(text)))
		}
	case 10129, 10131:
		settings := (*server.Settings)(serverSettingsAddress_416640())
		check, edit, limit := s.minPingCheckbox_6D39D4, s.minPingEntry_6D39E4, &settings.RestrictedPingMin
		if id == 10131 {
			check, edit, limit = s.maxPingCheckbox_6D39D8, s.maxPingEntry_6D39E8, &settings.RestrictedPingMax
		}
		if check.DrawData().StateFlags&4 != 0 {
			edit.SetEnabled(false)
			binary.LittleEndian.PutUint16(limit[:], noServerAccessPingLimit)
			return
		}
		edit.SetEnabled(true)
		if text := accessInputText(edit); text != nil && *text != 0 {
			binary.LittleEndian.PutUint16(limit[:], uint16(readServerOptionDecimal(text)))
		}
	case 10191, 10192:
		disconnectServerAccessSelection(s.connectedUsers_6D39B4, id == 10192)
	case 10206, 10207:
		showServerAccessList(s, id == 10206, true)
	}
}

func disconnectServerAccessSelection(list *gui.Window, ban bool) {
	selected := (*int32)(alloc.PointerFromNativeWord(ownedServerWindowEvent(list, 16404, 0, 0)))
	for row := selected; row != nil && *row >= 0; row = (*int32)(unsafe.Add(unsafe.Pointer(row), 4)) {
		name := (*uint16)(alloc.PointerFromNativeWord(ownedServerWindowEvent(list, 16406, uintptr(*row), 0)))
		player := serverAccessPlayerByName(name)
		if player == nil || player.Index() == server.HostPlayerIndex {
			continue
		}
		if noxflags.HasGame(noxflags.GameModeQuest) {
			SaveAndDisconnectQuestPlayer_4DCFB0(player.PlayerUnit)
		} else if ban {
			Nox_xxx_playerDisconnByPlrID_4DEB00(ntype.PlayerInd(player.Index()))
		} else {
			Nox_xxx_playerCallDisconnect_4DEAB0(ntype.PlayerInd(player.Index()), 4)
		}
		if ban {
			addServerBan_416770(0, unsafe.Pointer(name), unsafe.Pointer(&player.SerialBuf[0]))
		}
	}
}
