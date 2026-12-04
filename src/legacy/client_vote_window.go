package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var voteWindowProcC unsafe.Pointer

func voteWindowEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	sender, _ := event.EventArgsC()
	return gui.RawEventResp(handleClientVoteWindowEvent_48D0A0(event.EventCode(), AsWindowP(alloc.PointerFromNativeWord(sender))))
}

func voteCompareNames(first, second *uint16) int32 {
	switch {
	case first == second:
		return 0
	case first == nil:
		return -1
	case second == nil:
		return 1
	}
	return compareWOLModeLabels(first, second)
}

func voteWindowListData(win *gui.Window) *gui.ScrollListBoxData {
	if win == nil {
		return nil
	}
	return (*gui.ScrollListBoxData)(win.WidgetData)
}

func setClientVoteTitle(root *gui.Window, key string, line int32) {
	ownedServerWindowText(legacyWindowChildByID(root, 4301), 16385, unsafe.Pointer(voteText(key, line)), 0)
}

type voteNames [32][28]uint16

var voteWindow struct {
	root, playerHead_6D3DDC, topicList *gui.Window // Original globals 006F8A94, 006F8A98, and 006F8A9C.
}

func voteNameIn(name *uint16, names [][28]uint16) bool {
	for i := range names {
		if voteCompareNames(name, &names[i][0]) == 0 {
			return true
		}
	}
	return false
}

func voteNameCount(count legacyUint32) int {
	return min(len(voteNames{}), max(0, int(int32(count))))
}

func closeClientVoteWindow_48CAD0() int32 {
	window := voteWindow.root
	if window == nil || window.GetFlags().IsHidden() {
		return 0
	}
	window.StackPop()
	window.Hide()
	return 1
}

func InitVoteWindow_48D000() int {
	initialize := voteWindowEvent
	if voteWindowProcC != nil {
		initialize = gui.WrapFuncC(voteWindowProcC)
	}
	root := Nox_new_window_from_file("GuiKick.wnd", initialize)
	storeGUIWindowReference(&voteWindow.root, root)
	if root == nil {
		return 0
	}
	if voteWindowProcC != nil {
		root.SetMessageProcC(voteWindowProcC)
	}
	storeGUIWindowReference(&voteWindow.playerHead_6D3DDC, root.ChildByID(4320))
	storeGUIWindowReference(&voteWindow.topicList, root.ChildByID(4321))
	root.SetPos(image.Pt(int((clientDisplayStorageNative.width-int32(root.Size().X))/2), int(int32(root.Offs().Y))))
	root.Hide()
	legacyWords.selectedVotePlayerCount_6F8AA0, legacyWords.previousVotePlayerCount_6F8AA4 = 0, 0
	resetClientQuestVoteChoice_48D4A0()
	return 1
}

func handleClientVoteWindowEvent_48D0A0(event int, control *gui.Window) int {
	if event != 16391 {
		return 0
	}
	switch control.ID() {
	case 4311:
		switch legacyWords.voteWindowMode_6F8A90 {
		case 0, 1, 3:
			submitPlayerVoteSelection_48D120()
			closeClientVoteWindow_48CAD0()
		case 2:
			submitClientResetVote_48D340()
			closeClientVoteWindow_48CAD0()
		case 4:
			submitClientVoteTopic_48D410()
		}
	case 4312:
		closeClientVoteWindow_48CAD0()
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
	return 1
}

// voteCurrentNames returns the selected names at 006F7C8C.
func voteCurrentNames() *voteNames {
	return memmap.PtrT[voteNames](0x5D4594, 1193720)
}

func submitPlayerVoteSelection_48D120() int32 {
	live := voteCurrentNames()
	previous := memmap.PtrT[voteNames](0x5D4594, 1195512) // Previous selection at 006F838C.
	legacyWords.previousVotePlayerCount_6F8AA4 = legacyWords.selectedVotePlayerCount_6F8AA0
	*previous = *live
	legacyWords.selectedVotePlayerCount_6F8AA0 = 0
	win := voteWindow.playerHead_6D3DDC
	selected := ownedServerWindowEvent(win, 16404, 0, 0)
	if data := voteWindowListData(win); selected != 0 && data != nil && data.MultiSelect != 0 {
		indices := unsafe.Slice((*uint32)(alloc.PointerFromNativeWord(selected)), int(data.Capacity))
		for _, index := range indices {
			if index == ^uint32(0) || legacyWords.selectedVotePlayerCount_6F8AA0 == legacyUint32(len(live)) {
				break
			}
			if name := (*uint16)(alloc.PointerFromNativeWord(ownedServerWindowEvent(win, 16406, uintptr(index), 0))); name != nil {
				entry := &live[legacyWords.selectedVotePlayerCount_6F8AA0]
				alloc.StrCopyZero16P(entry[:], name)
				legacyWords.selectedVotePlayerCount_6F8AA0++
			}
		}
	}

	before := previous[:voteNameCount(legacyWords.previousVotePlayerCount_6F8AA4)]
	after := live[:voteNameCount(legacyWords.selectedVotePlayerCount_6F8AA0)]
	for i := range before {
		name := &before[i][0]
		if !voteNameIn(name, after) {
			sendPlayerVote(name, 2)
		}
	}
	for i := range after {
		name := &after[i][0]
		if !voteNameIn(name, before) {
			sendPlayerVote(name, 0)
		}
	}
	return int32(legacyWords.selectedVotePlayerCount_6F8AA0)
}

func sendPlayerVote(targetName *uint16, command uint8) int32 {
	players := &GetServer().S().Players
	for player := players.First(); player != nil; player = players.Next(player) {
		displayName := &player.NameFinal[0]
		if voteCompareNames(displayName, targetName) != 0 {
			continue
		}
		message := [26]uint16{uint16(netmsg.MSG_VOTE) | uint16(command)<<8}
		alloc.StrCopy16P(message[1:], targetName)
		return int32(bool2int(GetServer().S().NetList.AddToMsgListCli(31, netlist.Kind0,
			unsafe.Slice((*byte)(unsafe.Pointer(&message[0])), int(unsafe.Sizeof(message))))))
	}
	return 0
}

func sendQuestResetVote(command uint8) int32 {
	message := [2]byte{byte(netmsg.MSG_VOTE), command}
	return int32(Nox_xxx_netClientSend2_4E53C0(31, message[:], nil, 1))
}

func submitClientResetVote_48D340() int32 {
	selected := ownedServerWindowEvent(voteWindow.topicList, 16404, 0, 0) == 0
	selection := legacyUint32(bool2int(selected))
	previousSelection := legacyWords.previousQuestResetVote_6F8AAC
	legacyWords.questResetVoteSelected_6F8AA8 = selection
	result := int32(selection)
	if selected && previousSelection == 0 {
		result = sendQuestResetVote(4)
	} else if !selected && previousSelection == 1 {
		result = sendQuestResetVote(5)
	}
	legacyWords.previousQuestResetVote_6F8AAC = legacyWords.questResetVoteSelected_6F8AA8
	return result
}

func submitClientVoteTopic_48D410() uintptr {
	selection := ownedServerWindowEvent(voteWindow.topicList, 16404, 0, 0)
	switch selection {
	case 0:
		return openClientVoteWindow_48CB10(2)
	case 1:
		return openClientVoteWindow_48CB10(3)
	default:
		return selection
	}
}

func DestroyVoteWindow_48D450() {
	root := voteWindow.root
	root.StackPop()
	root.Capture(false)
	destroyClientWindow(root)
	voteWindow.root, voteWindow.playerHead_6D3DDC, voteWindow.topicList = nil, nil, nil
	legacyWords.selectedVotePlayerCount_6F8AA0, legacyWords.previousVotePlayerCount_6F8AA4 = 0, 0
	resetClientQuestVoteChoice_48D4A0()
}

const voteWindowSource = `C:\NoxPost\src\client\Gui\GUIVote.c`

func voteText(id string, line int32) *uint16 {
	return loadLocalizedString(id, voteWindowSource)
}

func voteTopic(labelLine, topicLine int32, topic string) *uint16 {
	return alloc.InternCString16(alloc.GoString16(voteText("VoteTopicLabel", labelLine)) + " " + alloc.GoString16(voteText(topic, topicLine)))
}

func addVotePlayers(win *gui.Window) {
	color := uintptr(4)
	var team *server.Team
	if uint8(GetServer().S().Teams.Count()) != 0 {
		membership := teamObjectByNetCode418C80(uint32(ClientPlayerNetCode()))
		if membership != nil {
			team = GetServer().S().Teams.ByID(membership.ID)
		}
		if team == nil {
			return
		}
		color = uintptr(memmap.Uint32(0x587000, 156400+8*uintptr(team.IDVal%10)))
	}
	currentPlayer := LocalClientPlayer_853BB0()
	players := &GetServer().S().Players
	names := voteCurrentNames()[:voteNameCount(legacyWords.selectedVotePlayerCount_6F8AA0)]
	index := uintptr(0)
	for p := players.First(); p != nil; p = players.Next(p) {
		if p == currentPlayer {
			continue
		}
		if team != nil {
			membership := teamObjectByNetCode418C80(uint32(p.NetCode()))
			if membership == nil || Nox_xxx_teamCompare2_419180(membership, team.IDVal) == 0 {
				continue
			}
		}
		name := &p.NameFinal[0]
		ownedServerWindowText(win, 16397, unsafe.Pointer(name), color)
		if voteNameIn(name, names) {
			ownedServerWindowEvent(win, 16405, index, 0)
		}
		index++
	}
}

func openClientVoteWindow_48CB10(mode int32) uintptr {
	root := voteWindow.root
	players, topics := voteWindow.playerHead_6D3DDC, voteWindow.topicList
	ownedServerWindowEvent(players, 16399, 0, 0)
	ownedServerWindowEvent(topics, 16399, 0, 0)
	legacyWords.voteWindowMode_6F8A90 = legacyUint32(mode)
	switch mode {
	case 4:
		if p := LocalClientPlayer_853BB0(); p != nil && p.QuestParticipation == 0 {
			message := voteText("GUIVote.c:NotAllowedVote", 452)
			title := voteText("guiquit.c:Vote", 451)
			OpenModalDialog_449A10(nil, alloc.GoString16(title), alloc.GoString16(message), 33, nil, nil)
			return 0
		}
		players.Hide()
		topics.Show()
		setClientVoteTitle(root, "SelectVoteTopic", 465)
		ownedServerWindowText(topics, 16397, unsafe.Pointer(voteTopic(468, 470, "VoteResetServer")), 4)
		ownedServerWindowText(topics, 16397, unsafe.Pointer(voteTopic(474, 476, "VoteKickPlayer")), 4)
	case 2:
		players.Hide()
		topics.Show()
		setClientVoteTitle(root, "Vote:ResetQuest", 491)
		ownedServerWindowText(topics, 16397, unsafe.Pointer(voteText("WindowDir:Yes", 495)), 4)
		ownedServerWindowText(topics, 16397, unsafe.Pointer(voteText("WindowDir:No", 498)), 4)
		ownedServerWindowEvent(topics, 16403, uintptr(bool2int(legacyWords.questResetVoteSelected_6F8AA8 != 1)), 0)
	case 0, 1, 3:
		players.Show()
		topics.Hide()
		setClientVoteTitle(root, "VoteKickPlayer", 520)
		addVotePlayers(players)
	default:
		return uintptr(mode)
	}
	return uintptr(int32(root.ShowModal()))
}
