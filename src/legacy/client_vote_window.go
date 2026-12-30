package legacy

import (
	"encoding/binary"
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
	voteListWhiteText       = 4    // 0048CC6D selects white for unteamed rows.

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

func setClientVoteTitle(key string) {
	title := legacyWindowChildByID(voteWindow.root_6F8A94, voteTitleControlID)
	ownedServerWindowText(title, gui.EventStaticTextSetText, unsafe.Pointer(voteText(key)), 0)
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
			// 0048D166 resolves the list again after the selection query and
			// before every row callback while traversing the returned indices.
			nameWord := ownedServerWindowEvent(voteWindow.playerList_6F8A98, gui.EventListGetItemText, uintptr(row), 0)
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
			withdrawPlayerVote_48D260(name)
		}
	}
	for i := range after {
		name := &after[i][0]
		if !hasVoteTargetName(name, before) {
			submitPlayerVote_48D2D0(name)
		}
	}
	return int32(legacyWords.selectedVotePlayerCount_6F8AA0)
}

func withdrawPlayerVote_48D260(targetName *uint16) int32 {
	return sendPlayerVote(targetName, server.VotePacketWithdrawKick)
}

func submitPlayerVote_48D2D0(targetName *uint16) int32 {
	return sendPlayerVote(targetName, server.VotePacketSubmitKick)
}

func sendPlayerVote(targetName *uint16, command uint8) int32 {
	players := &GetServer().S().Players
	for player := players.First(); player != nil; player = players.Next(player) {
		displayName := &player.NameFinal[0]
		if voteCompareNames(displayName, targetName) != 0 {
			continue
		}
		packet := [server.NetworkVoteNamedPacketSize51BAD0]byte{byte(netmsg.MSG_VOTE), command}
		nameField := packet[server.NetworkVoteControlPacketSize51BAD0:]
		for i, unit := range alloc.String16UnitsN(targetName, len(nameField)/2) {
			binary.LittleEndian.PutUint16(nameField[2*i:], unit)
		}
		return int32(bool2int(GetServer().S().NetList.AddToMsgListCli(server.HostPlayerIndex, netlist.Kind0, packet[:])))
	}
	return 0
}

func sendQuestResetVote_48D3B0() int32 {
	return sendQuestResetVoteCommand(server.VotePacketSubmitQuestReset)
}

func withdrawQuestResetVote_48D3E0() int32 {
	return sendQuestResetVoteCommand(server.VotePacketWithdrawQuestReset)
}

func sendQuestResetVoteCommand(command uint8) int32 {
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
		result = sendQuestResetVote_48D3B0()
	} else if !yesSelected && previousSelection == voteResetQuestYes {
		result = withdrawQuestResetVote_48D3E0()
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

func voteText(id string) *uint16 {
	return loadLocalizedString(id, voteWindowSource)
}

func voteTopic(topic string) *uint16 {
	return alloc.InternCString16(alloc.GoString16(voteText("VoteTopicLabel")) + " " + alloc.GoString16(voteText(topic)))
}

func addClientVoteTopicRow(text *uint16) {
	ownedServerWindowText(voteWindow.topicList_6F8A9C, gui.EventListAddText, unsafe.Pointer(text), voteListWhiteText)
}

func populateVotePlayerList_48CE46() {
	var team *server.Team
	if uint8(GetServer().S().Teams.Count()) != 0 {
		membership := teamObjectByNetCode418C80(uint32(ClientPlayerNetCode()))
		if membership != nil {
			team = GetServer().S().Teams.ByID(membership.ID)
		}
		if team == nil {
			return
		}
	}
	players := &GetServer().S().Players
	names := selectedVoteTargetNames_6F7C8C()
	row := uintptr(0)
	for candidate := players.First(); candidate != nil; candidate = players.Next(candidate) {
		if candidate == LocalClientPlayer_853BB0() {
			continue
		}
		textColor := uintptr(voteListWhiteText)
		if team != nil {
			membership := teamObjectByNetCode418C80(uint32(candidate.NetCode()))
			if membership == nil || Nox_xxx_teamCompare2_419180(membership, team.IDVal) == 0 {
				continue
			}
			textColor = uintptr(memmap.Uint32(0x587000, voteRosterTeamTextColorOffset_5AD2F0+8*uintptr(team.IDVal%10)))
		}
		name := &candidate.NameFinal[0]
		ownedServerWindowText(voteWindow.playerList_6F8A98, gui.EventListAddText, unsafe.Pointer(name), textColor)
		// 0048CEEA and 0048CF7E read the count after insertion, then toggle
		// once per matching name, even when more than one record matches.
		for i := 0; i < clampVoteSelectionCount(legacyWords.selectedVotePlayerCount_6F8AA0); i++ {
			if voteCompareNames(name, &names[i][0]) == 0 {
				ownedServerWindowEvent(voteWindow.playerList_6F8A98, gui.EventListToggleSelection, row, 0)
			}
		}
		row++
	}
}

// openClientVoteWindow_48CB10 selects the view at PE32 file offset 0x8CB10.
func openClientVoteWindow_48CB10(mode int32) uintptr {
	ownedServerWindowEvent(voteWindow.playerList_6F8A98, gui.EventListClear, 0, 0)
	ownedServerWindowEvent(voteWindow.topicList_6F8A9C, gui.EventListClear, 0, 0)
	legacyWords.voteWindowMode_6F8A90 = legacyUint32(mode)
	switch mode {
	case voteTopicSelectionMode_48CB55:
		if p := LocalClientPlayer_853BB0(); p != nil && p.QuestParticipation == 0 {
			message := voteText("GUIVote.c:NotAllowedVote")
			title := voteText("guiquit.c:Vote")
			OpenModalDialog_449A10(nil, alloc.GoString16(title), alloc.GoString16(message), gui.DialogOKButton|gui.DialogCloseOnResponse, nil, nil)
			return 0
		}
		voteWindow.playerList_6F8A98.Hide()
		voteWindow.topicList_6F8A9C.Show()
		setClientVoteTitle("SelectVoteTopic")
		addClientVoteTopicRow(voteTopic("VoteResetServer"))
		addClientVoteTopicRow(voteTopic("VoteKickPlayer"))
	case server.VoteTypeQuestReset:
		voteWindow.playerList_6F8A98.Hide()
		voteWindow.topicList_6F8A9C.Show()
		setClientVoteTitle("Vote:ResetQuest")
		addClientVoteTopicRow(voteText("WindowDir:Yes"))
		addClientVoteTopicRow(voteText("WindowDir:No"))
		ownedServerWindowEvent(voteWindow.topicList_6F8A9C, gui.EventListSetSelection, uintptr(bool2int(legacyWords.questResetVoteSelected_6F8AA8 != voteResetQuestYes)), 0)
	case server.VoteTypeArenaKick, server.VoteTypeArenaKickOverride, server.VoteTypeQuestKick:
		voteWindow.playerList_6F8A98.Show()
		voteWindow.topicList_6F8A9C.Hide()
		setClientVoteTitle("VoteKickPlayer")
		populateVotePlayerList_48CE46()
	default:
		return uintptr(mode)
	}
	return uintptr(int32(voteWindow.root_6F8A94.ShowModal()))
}
