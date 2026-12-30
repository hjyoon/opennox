package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type serverAccessWindowState struct {
	root                         *gui.Window // GAME.EXE 0x454210 stores the Access tab root at 006D39A0.
	closedCheckbox_6D39A4        *gui.Window // access.wnd control 10102
	privateCheckbox_6D39A8       *gui.Window // access.wnd control 10103
	passwordEntry_6D39C8         *gui.Window // access.wnd control 10104
	bannedUsers_6D39AC           *gui.Window // access.wnd control 10105
	allowedUsers_6D39B0          *gui.Window // access.wnd control 10109
	accessNameEntry_6D39B8       *gui.Window // access.wnd control 10111
	addUserButton_6D39BC         *gui.Window // access.wnd control 10112
	removeUserButton_6D39C0      *gui.Window // access.wnd control 10113
	restrictedClasses_6D39C4     *gui.Window // access.wnd control 10123
	minExperienceCheckbox_6D39CC *gui.Window // access.wnd control 10125
	minExperienceEntry_6D39DC    *gui.Window // access.wnd control 10126
	maxExperienceCheckbox_6D39D0 *gui.Window // access.wnd control 10127
	maxExperienceEntry_6D39E0    *gui.Window // access.wnd control 10128
	minPingCheckbox_6D39D4       *gui.Window // access.wnd control 10129
	minPingEntry_6D39E4          *gui.Window // access.wnd control 10130
	maxPingCheckbox_6D39D8       *gui.Window // access.wnd control 10131
	maxPingEntry_6D39E8          *gui.Window // access.wnd control 10132
	maxPlayersEntry_6D39EC       *gui.Window // access.wnd control 10133
	connectedUsers_6D39B4        *gui.Window // access.wnd control 10200
	selectedAccessList_6D39F0    *gui.Window // Active edit list. GAME.EXE 0045490F initializes it to Banned List.
}

var serverAccessWindows, _ = alloc.New(serverAccessWindowState{})

type serverRosterState struct {
	players, teams accessListNode416720
}

var serverRoster, _ = alloc.New(serverRosterState{})

type serverOptionWindowChildren struct {
	mapList_6D3D74                 *gui.Window // GAME.EXE 006D3D74, control 10114.
	mapListPanel_6D3D78            *gui.Window // GAME.EXE 006D3D78, control 10183.
	matchSettingsPanel_6D3D7C      *gui.Window // Control 10197.
	teamSettingsPanel_6D3D80       *gui.Window // Control 10199.
	scoreLimitEntry_6D3D88         *gui.Window // GAME.EXE 006D3D88, control 10134.
	timeLimitEntry_6D3D8C          *gui.Window // GAME.EXE 006D3D8C, control 10135.
	gamePanel_6D3D90               *gui.Window // Control 10150.
	accessTab                      *gui.Window // GAME.EXE 006D3D94, allocated at 004594CC.
	playersTab                     *gui.Window // GAME.EXE 006D3D98, allocated at 0045946C.
	generalGameOptionsPanel_6D3D9C *gui.Window // Control 10153.
	generalTab                     *gui.Window // GAME.EXE 006D3DA0, allocated at 0045954C.
}

var serverOptionChildren serverOptionWindowChildren
var serverOptionsNameEntry_6D3D84 *gui.Window

func closeServerAccess_4557D0(destroy int32) int32 {
	root := serverAccessWindows.root
	result := destroy
	if destroy != 0 && root != nil {
		result = destroyClientWindow(root)
	}
	*serverAccessWindows = serverAccessWindowState{}
	return result
}

func clearServerRosterList(head *accessListNode416720) {
	for item := accessListNativeNext416720(head); item != nil; {
		next := accessListNativeNext416720(item)
		accessListNativeRemove416720(item)
		g2ServerRelease(unsafe.Pointer(item))
		item = next
	}
	accessListNativeClear416720(head)
}

func closeServerRoster_456D60(destroy bool) {
	if destroy && serverWindows.players != nil {
		destroyClientWindow(serverWindows.players)
	}
	clearServerRosterList(&serverRoster.players)
	clearServerRosterList(&serverRoster.teams)
	serverWindows.players, serverWindows.joinTeam, serverWindows.renameTeam = nil, nil, nil
}

func Nox_xxx_guiServerOptionsHide_4597E0(save int) { closeServerOptionsWindow_4597E0(int32(save) != 0) }

func Nox_xxx_guiServerOptionsTryHide_4574D0() int {
	if serverWindows.options == nil {
		return 0
	}
	closeServerOptionsWindow_4597E0(false)
	serverWindows.options = nil
	return 1
}

func closeServerOptionsWindow_4597E0(save bool) *intrusiveListNode425760 {
	if serverWindows.options != nil {
		g := GetClient().Cli().GUI
		if serverWindows.options.IsChild(g.Focused()) {
			g.Focus(nil)
		}
		// 0045980D reloads the window after the focus-loss callback.
		if root := serverWindows.options; root != nil {
			destroyClientWindow(root)
		}
		serverWindows.options = nil
		closeServerRoster_456D60(false)
		CloseServerPerformanceOptions_4BE610()
		serverOptionChildren.playersTab = nil
		closeServerAccess_4557D0(0)
		serverOptionChildren.accessTab = nil
		closeServerGeneral_4AD820()
		serverOptionChildren = serverOptionWindowChildren{}
		serverOptionsNameEntry_6D3D84 = nil
	}
	if save {
		result := clearMapRuleNotes_57ADF0(serverOptionsRuleNotes_6D3B58)
		legacyWords.serverOptionRulesNeedInit_5A6A78 = 1
		return result
	}
	return nil
}

func setServerOptionsHidden_459D80(hidden bool) int32 {
	if root := serverWindows.options; root != nil {
		root.SetHidden(hidden)
	}
	return 0
}

func clearMapRuleNotes_57ADF0(notes *intrusiveListNode425760) *intrusiveListNode425760 {
	first := intrusiveListFirstSafe425890(notes)
	for item := first; item != nil; {
		next := intrusiveListNextSafe4258A0(item)
		intrusiveListRemove425920(item)
		alloc.FreeWithCRT(unsafe.Pointer(item))
		item = next
	}
	return first
}
