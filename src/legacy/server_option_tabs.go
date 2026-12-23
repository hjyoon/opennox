package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

const (
	serverOptionsTabImage1Offset_6D3CE4 = 1046352 // GAME.EXE 0x4577C0 caches the first tab image handle.
	serverOptionServerTabID             = 10159
	serverOptionGameTabID               = 10160
	serverOptionAccessTabID             = 10161
	serverOptionPlayersTabID            = 10162
	serverOptionGeneralTabID            = 10163
	serverOptionGameBorderID            = 10196
)

const (
	serverOptionGeneralTab = iota
	serverOptionAccessTab
	serverOptionPlayersTab
)

var serverOptionsTabImage2, serverOptionsTabImage3 noxrender.ImageHandle

func selectServerOptionTab_4593B0(tab int32) int {
	root := serverWindows.options
	if root == nil {
		return 0
	}
	general, access, players := root.ChildByID(serverOptionGeneralTabID), root.ChildByID(serverOptionAccessTabID), root.ChildByID(serverOptionPlayersTabID)
	if general == nil || access == nil || players == nil {
		return 0
	}
	switch tab {
	case serverOptionAccessTab:
		general.DrawData().BgImageHnd = serverOptionsTabImage3
		players.DrawData().BgImageHnd = serverOptionsTabImage2
		if serverOptionChildren.playersTab != nil {
			closeServerRoster_456D60(true)
			serverOptionChildren.playersTab = nil
		}
		if serverOptionChildren.generalTab != nil {
			closeServerGeneral_4AD820()
			serverOptionChildren.generalTab = nil
		}
		// 004594BC reads the active options window after closing the old tab.
		serverOptionChildren.accessTab = openServerAccess_4541D0(serverWindows.options)
		return orderServerOptionTabs_459560(serverOptionAccessTabID)
	case serverOptionPlayersTab:
		general.DrawData().BgImageHnd = serverOptionsTabImage3
		if noxflags.HasGame(noxflags.GameHost) {
			access.DrawData().BgImageHnd = serverOptionsTabImage3
		} else {
			access.DrawData().DisImageHnd = serverOptionsTabImage3
		}
		if serverOptionChildren.accessTab != nil {
			closeServerAccess_4557D0(1)
			serverOptionChildren.accessTab = nil
		}
		if serverOptionChildren.generalTab != nil {
			closeServerGeneral_4AD820()
			serverOptionChildren.generalTab = nil
		}
		serverOptionChildren.playersTab = openServerRoster_456270(serverWindows.options)
		return orderServerOptionTabs_459560(serverOptionPlayersTabID)
	case serverOptionGeneralTab:
		if noxflags.HasGame(noxflags.GameHost) {
			access.DrawData().BgImageHnd = serverOptionsTabImage2
		} else {
			access.DrawData().DisImageHnd = serverOptionsTabImage2
		}
		players.DrawData().BgImageHnd = serverOptionsTabImage2
		if serverOptionChildren.playersTab != nil {
			closeServerRoster_456D60(true)
			serverOptionChildren.playersTab = nil
		} else if serverOptionChildren.accessTab != nil {
			closeServerAccess_4557D0(1)
			serverOptionChildren.accessTab = nil
		}
		if serverOptionChildren.generalTab == nil {
			serverOptionChildren.generalTab = openServerGeneral(serverWindows.options)
		}
		return orderServerOptionTabs_459560(serverOptionGeneralTabID)
	default:
		return int(tab - serverOptionPlayersTab)
	}
}

// 004587E9 opens the Server panel. 00458923 switches back to the Game panel.
func switchServerOptionPanel_4587E9(tab *gui.Window, showServer bool) {
	parent := tab.Parent()
	tab.SetParent(nil)
	tab.SetParent(parent)
	if showServer {
		root := serverWindows.options
		if noxflags.HasGame(noxflags.GameHost) {
			serverOptionChild(root, serverOptionGameBorderID).SetHidden(false)
			hideServerOptionRange(root, serverOptionAccessTabID, serverOptionGeneralTabID, false)
			enableServerOptionRange(root, serverOptionAccessTabID, serverOptionGeneralTabID, true)
			selectServerOptionTab_4593B0(serverOptionGeneralTab)
			root = serverWindows.options
			setOptionRadio(serverOptionChild(root, serverOptionGeneralTabID), true)
			setOptionRadio(serverOptionChild(root, serverOptionAccessTabID), false)
			setOptionRadio(serverOptionChild(root, serverOptionPlayersTabID), false)
		} else {
			serverOptionChild(root, serverOptionGameBorderID).SetHidden(true)
			serverOptionChildren.playersTab = openServerRoster_456270(serverWindows.options)
		}
		serverOptionChild(serverWindows.options, serverOptionResetRulesButtonID).SetHidden(true)
		serverOptionChildren.gamePanel_6D3D90.SetHidden(true)
		return
	}
	if serverOptionChildren.playersTab != nil {
		closeServerRoster_456D60(true)
		serverOptionChildren.playersTab = nil
	}
	if serverOptionChildren.accessTab != nil {
		closeServerAccess_4557D0(1)
		serverOptionChildren.accessTab = nil
	}
	if serverOptionChildren.generalGameOptionsPanel_6D3D9C != nil {
		closeServerGeneral_4AD820()
		serverOptionChildren.generalTab = nil
	}
	root := serverWindows.options
	hideServerOptionRange(root, serverOptionAccessTabID, serverOptionGeneralTabID, true)
	if noxflags.HasGame(noxflags.GameHost) {
		serverOptionChild(root, serverOptionResetRulesButtonID).SetHidden(false)
	}
	serverOptionChild(root, serverOptionGameBorderID).SetHidden(true)
	serverOptionChildren.gamePanel_6D3D90.SetHidden(false)
}
