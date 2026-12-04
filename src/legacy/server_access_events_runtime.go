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
	return (*uint16)(alloc.PointerFromNativeWord(ownedServerWindowEvent(win, 16413, 0, 0)))
}

func drawServerAccessTab(win *gui.Window, draw *gui.WindowData) int {
	s := serverAccessWindows
	drawServerTabBackground(win, draw, false)
	if s.wnd_10111.Flags.Has(gui.StatusEnabled) {
		p := accessInputText(s.wnd_10111)
		hasName := p != nil && *p != 0
		if hasName != s.wnd_10112.Flags.Has(gui.StatusEnabled) {
			s.wnd_10112.SetEnabled(hasName)
		}
	}
	selected := int32(ownedServerWindowEvent(s.active_list, 16404, 0, 0))
	if enabled := selected >= 0; enabled != s.wnd_10113.Flags.Has(gui.StatusEnabled) {
		s.wnd_10113.SetEnabled(enabled)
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
	case 16415:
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
	s.wnd_10109.SetHidden(!allowed)
	hideServerOptionRange(s.root, 10188, 10190, !allowed)
	s.wnd_10105.SetHidden(allowed)
	hideServerOptionRange(s.root, 10185, 10187, allowed)
	if setActive {
		s.active_list = s.wnd_10105
		if allowed {
			s.active_list = s.wnd_10109
		}
	}
}

func pressServerAccessControl(id uint) {
	s := serverAccessWindows
	switch id {
	case 10102:
		controls := (*byte)(serverAccessFlagsAddress_416630())
		*controls ^= 0x10
		ban := serverOptionChild(s.root, 10206)
		if *controls&0x10 != 0 {
			ban.SetEnabled(true)
		} else {
			ban.SetEnabled(false)
			setOptionRadio(ban, false)
			setOptionRadio(serverOptionChild(s.root, 10207), true)
			showServerAccessList(s, false, false)
		}
	case 10103:
		controls := (*byte)(serverAccessFlagsAddress_416630())
		s.wnd_10104.SetEnabled(s.wnd_10103.DrawData().Field0&4 == 0)
		*controls ^= 0x20
	case 10112:
		text := unsafe.Pointer(accessInputText(s.wnd_10111))
		if s.wnd_10105 == nil || s.wnd_10105.GetFlags().IsHidden() {
			sub4168A0Native(text)
		} else {
			sub416770Native(0, text, nil)
		}
		ownedServerWindowText(s.wnd_10111, 16414, memmap.PtrOff(0x5D4594, 1045600), 0)
	case 10113:
		if s.wnd_10102.DrawData().Field0&4 != 0 {
			selected := int32(ownedServerWindowEvent(s.wnd_10109, 16404, 0, 0))
			ownedServerWindowEvent(s.wnd_10109, 16398, uintptr(selected), 0)
			sub416860Native(selected)
		} else {
			selected := int32(ownedServerWindowEvent(s.wnd_10105, 16404, 0, 0))
			ownedServerWindowEvent(s.wnd_10105, 16398, uintptr(selected), 0)
			sub416820Native(selected)
		}
	case 10124:
		control := (*byte)(unsafe.Add(serverAccessFlagsAddress_416630(), 2))
		*control ^= 0x80
	case 10125, 10127:
		check, edit, mask := s.wnd_10125, s.wnd_10126, byte(0x0f)
		if id == 10127 {
			check, edit, mask = s.wnd_10127, s.wnd_10128, 0xf0
		}
		value := (*byte)(unsafe.Add(serverAccessFlagsAddress_416630(), 1))
		if check.DrawData().Field0&4 != 0 {
			edit.SetEnabled(false)
			*value |= mask
			return
		}
		edit.SetEnabled(true)
		if text := accessInputText(edit); text != nil && *text != 0 {
			*value = byte(uint32(*value&^mask) | uint32(readServerOptionDecimal(text)))
		}
	case 10129, 10131:
		check, edit, offset := s.wnd_10129, s.wnd_10130, uintptr(5)
		if id == 10131 {
			check, edit, offset = s.wnd_10131, s.wnd_10132, 7
		}
		value := unsafe.Slice((*byte)(unsafe.Add(serverAccessFlagsAddress_416630(), offset)), 2)
		if check.DrawData().Field0&4 != 0 {
			edit.SetEnabled(false)
			binary.LittleEndian.PutUint16(value, 0xffff)
			return
		}
		edit.SetEnabled(true)
		if text := accessInputText(edit); text != nil && *text != 0 {
			binary.LittleEndian.PutUint16(value, uint16(readServerOptionDecimal(text)))
		}
	case 10191, 10192:
		disconnectServerAccessSelection(s.wnd_10200, id == 10192)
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
			sub416770Native(0, unsafe.Pointer(name), unsafe.Pointer(&player.SerialBuf[0]))
		}
	}
}
