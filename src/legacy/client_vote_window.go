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
	return gui.RawEventResp(handleClientVoteWindowEvent(event.EventCode(), AsWindowP(alloc.PointerFromNativeWord(sender))))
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
	root, players, topics *gui.Window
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

func closeClientVoteWindow() int32 {
	window := voteWindow.root
	if window == nil || window.GetFlags().IsHidden() {
		return 0
	}
	window.StackPop()
	window.Hide()
	return 1
}

func Sub_48D000_initGuiKick() int {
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
		root.SetFunc94C(voteWindowProcC)
	}
	storeGUIWindowReference(&voteWindow.players, root.ChildByID(4320))
	storeGUIWindowReference(&voteWindow.topics, root.ChildByID(4321))
	root.SetPos(image.Pt(int((clientDisplayStorageNative.width-int32(root.Size().X))/2), int(int32(root.Offs().Y))))
	root.Hide()
	legacyWords.dword_5d4594_1197324, legacyWords.dword_5d4594_1197328 = 0, 0
	clearClientVoteOverlay()
	return 1
}

func handleClientVoteWindowEvent(event int, control *gui.Window) int {
	if event != 16391 {
		return 0
	}
	switch control.ID() {
	case 4311:
		switch legacyWords.dword_5d4594_1197308 {
		case 0, 1, 3:
			collectClientVoteSelection()
			closeClientVoteWindow()
		case 2:
			submitClientResetVote()
			closeClientVoteWindow()
		case 4:
			submitClientVoteTopic()
		}
	case 4312:
		closeClientVoteWindow()
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
	return 1
}

func voteCurrentNames() *voteNames {
	return memmap.PtrT[voteNames](0x5D4594, 1193720)
}

func collectClientVoteSelection() int32 {
	live := voteCurrentNames()
	previous := memmap.PtrT[voteNames](0x5D4594, 1195512)
	legacyWords.dword_5d4594_1197328 = legacyWords.dword_5d4594_1197324
	*previous = *live
	legacyWords.dword_5d4594_1197324 = 0
	win := voteWindow.players
	selected := ownedServerWindowEvent(win, 16404, 0, 0)
	if data := voteWindowListData(win); selected != 0 && data != nil && data.MultiSelect != 0 {
		indices := unsafe.Slice((*uint32)(alloc.PointerFromNativeWord(selected)), int(data.Capacity))
		for _, index := range indices {
			if index == ^uint32(0) || legacyWords.dword_5d4594_1197324 == legacyUint32(len(live)) {
				break
			}
			if name := (*uint16)(alloc.PointerFromNativeWord(ownedServerWindowEvent(win, 16406, uintptr(index), 0))); name != nil {
				entry := &live[legacyWords.dword_5d4594_1197324]
				alloc.StrCopyZero16P(entry[:], name)
				legacyWords.dword_5d4594_1197324++
			}
		}
	}

	before := previous[:voteNameCount(legacyWords.dword_5d4594_1197328)]
	after := live[:voteNameCount(legacyWords.dword_5d4594_1197324)]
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
	return int32(legacyWords.dword_5d4594_1197324)
}

func sendPlayerVote(name *uint16, command uint8) int32 {
	players := &GetServer().S().Players
	for p := players.First(); p != nil; p = players.Next(p) {
		final := &p.NameFinal[0]
		if voteCompareNames(final, name) != 0 {
			continue
		}
		message := [26]uint16{uint16(netmsg.MSG_VOTE) | uint16(command)<<8}
		alloc.StrCopy16P(message[1:], name)
		return int32(bool2int(GetServer().S().NetList.AddToMsgListCli(31, netlist.Kind0,
			unsafe.Slice((*byte)(unsafe.Pointer(&message[0])), int(unsafe.Sizeof(message))))))
	}
	return 0
}

func sendQuestResetVote(command uint8) int32 {
	message := [2]byte{byte(netmsg.MSG_VOTE), command}
	return int32(Nox_xxx_netClientSend2_4E53C0(31, message[:], nil, 1))
}

func submitClientResetVote() int32 {
	vote := ownedServerWindowEvent(voteWindow.topics, 16404, 0, 0) == 0
	next := legacyUint32(bool2int(vote))
	prior := legacyWords.dword_5d4594_1197336
	legacyWords.dword_5d4594_1197332 = next
	result := int32(next)
	if vote && prior == 0 {
		result = sendQuestResetVote(4)
	} else if !vote && prior == 1 {
		result = sendQuestResetVote(5)
	}
	legacyWords.dword_5d4594_1197336 = legacyWords.dword_5d4594_1197332
	return result
}

func submitClientVoteTopic() uintptr {
	selection := ownedServerWindowEvent(voteWindow.topics, 16404, 0, 0)
	switch selection {
	case 0:
		return openClientVoteWindow(2)
	case 1:
		return openClientVoteWindow(3)
	default:
		return selection
	}
}

func Sub_48D450() {
	root := voteWindow.root
	root.StackPop()
	root.Capture(false)
	destroyClientWindow(root)
	voteWindow.root, voteWindow.players, voteWindow.topics = nil, nil, nil
	legacyWords.dword_5d4594_1197324, legacyWords.dword_5d4594_1197328 = 0, 0
	clearClientVoteOverlay()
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
	currentPlayer := Get_dword_8531A0_2576()
	players := &GetServer().S().Players
	names := voteCurrentNames()[:voteNameCount(legacyWords.dword_5d4594_1197324)]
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

func openClientVoteWindow(mode int32) uintptr {
	root := voteWindow.root
	players, topics := voteWindow.players, voteWindow.topics
	ownedServerWindowEvent(players, 16399, 0, 0)
	ownedServerWindowEvent(topics, 16399, 0, 0)
	legacyWords.dword_5d4594_1197308 = legacyUint32(mode)
	switch mode {
	case 4:
		if p := Get_dword_8531A0_2576(); p != nil && p.QuestParticipation == 0 {
			message := voteText("GUIVote.c:NotAllowedVote", 452)
			title := voteText("guiquit.c:Vote", 451)
			Nox_xxx_dialogMsgBoxCreate_449A10(nil, alloc.GoString16(title), alloc.GoString16(message), 33, nil, nil)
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
		ownedServerWindowEvent(topics, 16403, uintptr(bool2int(legacyWords.dword_5d4594_1197332 != 1)), 0)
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
