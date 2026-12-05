package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var voteWindowEventProcC_48D0A0 unsafe.Pointer

const (
	voteTitleControlID      = 4301 // GAME.EXE 0048CBE6 selects the title in GuiKick.wnd.
	voteConfirmControlID    = 4311 // 0048D0A0 handles the confirm and cancel buttons.
	voteCancelControlID     = 4312
	votePlayerListControlID = 4320 // 0048D022 looks up the player list.
	voteTopicListControlID  = 4321 // 0048D037 looks up the topic and confirmation list.
	voteTitleSetTextEvent   = 0x4001

	voteTopicSelectionMode_48CB55 = 4
	voteTopicResetQuestRow        = 0 // 0048D410 dispatches these rows in the order populated by 0048CB10.
	voteTopicKickPlayerRow        = 1
	voteResetQuestYesRow          = 0 // 0048CDB7 selects Yes after a prior reset vote.
	voteResetQuestYes             = 1

	selectedVoteTargetNamesOffset_6F7C8C = 0x6F7C8C - 0x5D4594 // 0048D120 rebuilds this selection from the list box.
	priorVoteTargetNamesOffset_6F838C    = 0x6F838C - 0x5D4594 // 0048D120 copies the old selection here.
	voteRosterTeamTextColorOffset_5AD2F0 = 0x5AD2F0 - 0x587000 // 0048CED6 reads a color at an eight-byte stride.
)

func voteWindowEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	controlWord, _ := event.EventArgsC()
	return gui.RawEventResp(handleClientVoteWindowEvent_48D0A0(event.EventCode(), AsWindowP(alloc.PointerFromNativeWord(controlWord))))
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
	ownedServerWindowText(legacyWindowChildByID(root, voteTitleControlID), voteTitleSetTextEvent, unsafe.Pointer(voteText(key, line)), 0)
}

// Each PE32 record occupies 0x38 bytes. 0048D120 advances by this stride.
type voteTargetNameList [maxVoteVoters][28]uint16

var voteWindow struct {
	root_6F8A94       *gui.Window // 0048D017 stores the GuiKick.wnd root.
	playerList_6F8A98 *gui.Window // 0048D02D stores the player selection list.
	topicList_6F8A9C  *gui.Window // 0048D048 stores the topic and confirmation list.
}

func hasVoteTargetName(name *uint16, names [][28]uint16) bool {
	for i := range names {
		if voteCompareNames(name, &names[i][0]) == 0 {
			return true
		}
	}
	return false
}

func clampVoteSelectionCount(count legacyUint32) int {
	return min(len(voteTargetNameList{}), max(0, int(int32(count))))
}

func closeClientVoteWindow_48CAD0() int32 {
	window := voteWindow.root_6F8A94
	if window == nil || window.GetFlags().IsHidden() {
		return 0
	}
	window.StackPop()
	window.Hide()
	return 1
}

// InitVoteWindow_48D000 loads GuiKick.wnd at PE32 file offset 0x8D000.
func InitVoteWindow_48D000() int {
	initialize := voteWindowEvent
	if voteWindowEventProcC_48D0A0 != nil {
		initialize = gui.WrapFuncC(voteWindowEventProcC_48D0A0)
	}
	root := Nox_new_window_from_file("GuiKick.wnd", initialize)
	storeGUIWindowReference(&voteWindow.root_6F8A94, root)
	if root == nil {
		return 0
	}
	if voteWindowEventProcC_48D0A0 != nil {
		root.SetMessageProcC(voteWindowEventProcC_48D0A0)
	}
	storeGUIWindowReference(&voteWindow.playerList_6F8A98, root.ChildByID(votePlayerListControlID))
	storeGUIWindowReference(&voteWindow.topicList_6F8A9C, root.ChildByID(voteTopicListControlID))
	root.SetPos(image.Pt(int((clientDisplayStorageNative.width-int32(root.Size().X))/2), int(int32(root.Offs().Y))))
	root.Hide()
	legacyWords.selectedVotePlayerCount_6F8AA0, legacyWords.previousVotePlayerCount_6F8AA4 = 0, 0
	resetClientQuestVoteChoice_48D4A0()
	return 1
}

func handleClientVoteWindowEvent_48D0A0(event int, control *gui.Window) int {
	if event != gui.EventControlActivated {
		return 0
	}
	switch control.ID() {
	case voteConfirmControlID:
		switch legacyWords.voteWindowMode_6F8A90 {
		case server.VoteTypeArenaKick, server.VoteTypeArenaKickOverride, server.VoteTypeQuestKick:
			submitPlayerVoteSelection_48D120()
			closeClientVoteWindow_48CAD0()
		case server.VoteTypeQuestReset:
			submitClientResetVote_48D340()
			closeClientVoteWindow_48CAD0()
		case voteTopicSelectionMode_48CB55:
			submitClientVoteTopic_48D410()
		}
	case voteCancelControlID:
		closeClientVoteWindow_48CAD0()
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundShellClick, 100)
	return 1
}

// selectedVoteTargetNames_6F7C8C returns the current kick-vote selection.
func selectedVoteTargetNames_6F7C8C() *voteTargetNameList {
	return memmap.PtrT[voteTargetNameList](0x5D4594, selectedVoteTargetNamesOffset_6F7C8C)
}

// GAME.EXE 0048D120 (PE32 file offset 0x8D120) withdraws removed votes before submitting new votes.
func submitPlayerVoteSelection_48D120() int32 {
	selectedNames := selectedVoteTargetNames_6F7C8C()
	previousNames := memmap.PtrT[voteTargetNameList](0x5D4594, priorVoteTargetNamesOffset_6F838C)
	legacyWords.previousVotePlayerCount_6F8AA4 = legacyWords.selectedVotePlayerCount_6F8AA0
	*previousNames = *selectedNames
	legacyWords.selectedVotePlayerCount_6F8AA0 = 0
	playerList := voteWindow.playerList_6F8A98
	selectedRowsWord := ownedServerWindowEvent(playerList, gui.EventListGetSelection, 0, 0)
	if data := voteWindowListData(playerList); selectedRowsWord != 0 && data != nil && data.MultiSelect != 0 {
		selectedRows := unsafe.Slice((*uint32)(alloc.PointerFromNativeWord(selectedRowsWord)), int(data.Capacity))
		for _, row := range selectedRows {
			if row == ^uint32(0) || legacyWords.selectedVotePlayerCount_6F8AA0 == legacyUint32(len(selectedNames)) {
				break
			}
			nameWord := ownedServerWindowEvent(playerList, gui.EventListGetItemText, uintptr(row), 0)
			if targetName := (*uint16)(alloc.PointerFromNativeWord(nameWord)); targetName != nil {
				entry := &selectedNames[legacyWords.selectedVotePlayerCount_6F8AA0]
				alloc.StrCopyZero16P(entry[:], targetName)
				legacyWords.selectedVotePlayerCount_6F8AA0++
			}
		}
	}

	before := previousNames[:clampVoteSelectionCount(legacyWords.previousVotePlayerCount_6F8AA4)]
	after := selectedNames[:clampVoteSelectionCount(legacyWords.selectedVotePlayerCount_6F8AA0)]
	for i := range before {
		name := &before[i][0]
		if !hasVoteTargetName(name, after) {
			sendPlayerVote(name, server.VotePacketWithdrawKick)
		}
	}
	for i := range after {
		name := &after[i][0]
		if !hasVoteTargetName(name, before) {
			sendPlayerVote(name, server.VotePacketSubmitKick)
		}
	}
	return int32(legacyWords.selectedVotePlayerCount_6F8AA0)
}

// 0048D260 withdraws a named vote and 0048D2D0 submits one.
func sendPlayerVote(targetName *uint16, command uint8) int32 {
	players := &GetServer().S().Players
	for player := players.First(); player != nil; player = players.Next(player) {
		displayName := &player.NameFinal[0]
		if voteCompareNames(displayName, targetName) != 0 {
			continue
		}
		packet := [server.NetworkVoteNamedPacketSize51BAD0 / 2]uint16{uint16(netmsg.MSG_VOTE) | uint16(command)<<8}
		alloc.StrCopy16P(packet[1:], targetName)
		return int32(bool2int(GetServer().S().NetList.AddToMsgListCli(server.HostPlayerIndex, netlist.Kind0,
			unsafe.Slice((*byte)(unsafe.Pointer(&packet[0])), int(unsafe.Sizeof(packet))))))
	}
	return 0
}

// 0048D3B0 submits a Quest reset vote and 0048D3E0 withdraws it.
func sendQuestResetVote(command uint8) int32 {
	packet := [server.NetworkVoteControlPacketSize51BAD0]byte{byte(netmsg.MSG_VOTE), command}
	return int32(Nox_xxx_netClientSend2_4E53C0(server.HostPlayerIndex, packet[:], nil, 1))
}

func submitClientResetVote_48D340() int32 {
	yesSelected := ownedServerWindowEvent(voteWindow.topicList_6F8A9C, gui.EventListGetSelection, 0, 0) == voteResetQuestYesRow
	selection := legacyUint32(bool2int(yesSelected))
	previousSelection := legacyWords.previousQuestResetVote_6F8AAC
	legacyWords.questResetVoteSelected_6F8AA8 = selection
	result := int32(selection)
	if yesSelected && previousSelection == 0 {
		result = sendQuestResetVote(server.VotePacketSubmitQuestReset)
	} else if !yesSelected && previousSelection == voteResetQuestYes {
		result = sendQuestResetVote(server.VotePacketWithdrawQuestReset)
	}
	legacyWords.previousQuestResetVote_6F8AAC = legacyWords.questResetVoteSelected_6F8AA8
	return result
}

func submitClientVoteTopic_48D410() uintptr {
	selection := ownedServerWindowEvent(voteWindow.topicList_6F8A9C, gui.EventListGetSelection, 0, 0)
	switch selection {
	case voteTopicResetQuestRow:
		return openClientVoteWindow_48CB10(server.VoteTypeQuestReset)
	case voteTopicKickPlayerRow:
		return openClientVoteWindow_48CB10(server.VoteTypeQuestKick)
	default:
		return selection
	}
}

func DestroyVoteWindow_48D450() {
	root := voteWindow.root_6F8A94
	root.StackPop()
	root.Capture(false)
	destroyClientWindow(root)
	voteWindow.root_6F8A94, voteWindow.playerList_6F8A98, voteWindow.topicList_6F8A9C = nil, nil, nil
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

func populateVotePlayerList_48CE46(playerList *gui.Window) {
	textColor := uintptr(4)
	var team *server.Team
	if uint8(GetServer().S().Teams.Count()) != 0 {
		membership := teamObjectByNetCode418C80(uint32(ClientPlayerNetCode()))
		if membership != nil {
			team = GetServer().S().Teams.ByID(membership.ID)
		}
		if team == nil {
			return
		}
		textColor = uintptr(memmap.Uint32(0x587000, voteRosterTeamTextColorOffset_5AD2F0+8*uintptr(team.IDVal%10)))
	}
	currentPlayer := LocalClientPlayer_853BB0()
	players := &GetServer().S().Players
	names := selectedVoteTargetNames_6F7C8C()[:clampVoteSelectionCount(legacyWords.selectedVotePlayerCount_6F8AA0)]
	row := uintptr(0)
	for candidate := players.First(); candidate != nil; candidate = players.Next(candidate) {
		if candidate == currentPlayer {
			continue
		}
		if team != nil {
			membership := teamObjectByNetCode418C80(uint32(candidate.NetCode()))
			if membership == nil || Nox_xxx_teamCompare2_419180(membership, team.IDVal) == 0 {
				continue
			}
		}
		name := &candidate.NameFinal[0]
		ownedServerWindowText(playerList, gui.EventListAddText, unsafe.Pointer(name), textColor)
		if hasVoteTargetName(name, names) {
			ownedServerWindowEvent(playerList, gui.EventListToggleSelection, row, 0)
		}
		row++
	}
}

// openClientVoteWindow_48CB10 selects the view at PE32 file offset 0x8CB10.
func openClientVoteWindow_48CB10(mode int32) uintptr {
	root := voteWindow.root_6F8A94
	playerList, topicList := voteWindow.playerList_6F8A98, voteWindow.topicList_6F8A9C
	ownedServerWindowEvent(playerList, gui.EventListClear, 0, 0)
	ownedServerWindowEvent(topicList, gui.EventListClear, 0, 0)
	legacyWords.voteWindowMode_6F8A90 = legacyUint32(mode)
	switch mode {
	case voteTopicSelectionMode_48CB55:
		if p := LocalClientPlayer_853BB0(); p != nil && p.QuestParticipation == 0 {
			message := voteText("GUIVote.c:NotAllowedVote", 452)
			title := voteText("guiquit.c:Vote", 451)
			OpenModalDialog_449A10(nil, alloc.GoString16(title), alloc.GoString16(message), 33, nil, nil)
			return 0
		}
		playerList.Hide()
		topicList.Show()
		setClientVoteTitle(root, "SelectVoteTopic", 465)
		ownedServerWindowText(topicList, gui.EventListAddText, unsafe.Pointer(voteTopic(468, 470, "VoteResetServer")), 4)
		ownedServerWindowText(topicList, gui.EventListAddText, unsafe.Pointer(voteTopic(474, 476, "VoteKickPlayer")), 4)
	case server.VoteTypeQuestReset:
		playerList.Hide()
		topicList.Show()
		setClientVoteTitle(root, "Vote:ResetQuest", 491)
		ownedServerWindowText(topicList, gui.EventListAddText, unsafe.Pointer(voteText("WindowDir:Yes", 495)), 4)
		ownedServerWindowText(topicList, gui.EventListAddText, unsafe.Pointer(voteText("WindowDir:No", 498)), 4)
		ownedServerWindowEvent(topicList, gui.EventListSetSelection, uintptr(bool2int(legacyWords.questResetVoteSelected_6F8AA8 != voteResetQuestYes)), 0)
	case server.VoteTypeArenaKick, server.VoteTypeArenaKickOverride, server.VoteTypeQuestKick:
		playerList.Show()
		topicList.Hide()
		setClientVoteTitle(root, "VoteKickPlayer", 520)
		populateVotePlayerList_48CE46(playerList)
	default:
		return uintptr(mode)
	}
	return uintptr(int32(root.ShowModal()))
}
