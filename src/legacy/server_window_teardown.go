package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type serverAccessWindowState struct {
	root, wnd_10102, wnd_10103, wnd_10104, wnd_10105, wnd_10109, wnd_10111, wnd_10112, wnd_10113, wnd_10123, wnd_10125, wnd_10126, wnd_10127, wnd_10128, wnd_10129, wnd_10130, wnd_10131, wnd_10132, wnd_10133, wnd_10200, active_list *gui.Window
}

var serverAccessWindows, _ = alloc.New(serverAccessWindowState{})

type serverRosterState struct {
	players, teams accessListNode416720
}

var serverRoster, _ = alloc.New(serverRosterState{})

type serverOptionWindowChildren struct {
	mapList, mapPanel, pane10197, pane10199, lessonLimit, timeLimit,
	pane10150, accessTab, playersTab, pane10153, generalTab *gui.Window
}

var serverOptionChildren serverOptionWindowChildren
var serverOptionsNameEntry *gui.Window

func clearServerAccessWindows(destroy int32) int32 {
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

func clearServerRosterWindows(destroy bool) {
	if destroy && serverWindows.players != nil {
		destroyClientWindow(serverWindows.players)
	}
	clearServerRosterList(&serverRoster.players)
	clearServerRosterList(&serverRoster.teams)
	serverWindows.players, serverWindows.removeTeam, serverWindows.renameTeam = nil, nil, nil
}

func Nox_xxx_guiServerOptionsHide_4597E0(save int) { closeServerOptionsWindow(int32(save) != 0) }

func Nox_xxx_guiServerOptionsTryHide_4574D0() int {
	if serverWindows.options == nil {
		return 0
	}
	closeServerOptionsWindow(false)
	serverWindows.options = nil
	return 1
}

func closeServerOptionsWindow(save bool) *intrusiveListNode425760 {
	if root := serverWindows.options; root != nil {
		g := GetClient().Cli().GUI
		if root.IsChild(g.Focused()) {
			g.Focus(nil)
		}
		destroyClientWindow(root)
		serverWindows.options = nil
		clearServerRosterWindows(false)
		closeServerPerformanceWindow()
		serverOptionChildren.playersTab = nil
		clearServerAccessWindows(0)
		serverOptionChildren.accessTab = nil
		closeServerGeneralWindow()
		serverOptionChildren = serverOptionWindowChildren{}
		serverOptionsNameEntry = nil
	}
	if save {
		result := clearMapRuleNotes(serverOptionsRules)
		legacyWords.dword_587000_129656 = 1
		return result
	}
	return nil
}

func setServerOptionsHidden(hidden bool) int32 {
	if root := serverWindows.options; root != nil {
		root.SetHidden(hidden)
	}
	return 0
}

func clearMapRuleNotes(notes *intrusiveListNode425760) *intrusiveListNode425760 {
	first := intrusiveListFirstSafe425890(notes)
	for item := first; item != nil; {
		next := intrusiveListNextSafe4258A0(item)
		intrusiveListRemove425920(item)
		alloc.FreeWithCRT(unsafe.Pointer(item))
		item = next
	}
	return first
}
