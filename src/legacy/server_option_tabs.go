package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

const (
	serverOptionsTabImage1Offset_6D3CE4 = 1046352 // GAME.EXE 0x4577C0 caches the first tab image handle.
)

var serverOptionsTabImage2, serverOptionsTabImage3 noxrender.ImageHandle

func selectServerOptionTab_4593B0(tab int32) int {
	root := serverWindows.options
	if root == nil {
		return 0
	}
	general, access, players := root.ChildByID(10163), root.ChildByID(10161), root.ChildByID(10162)
	if general == nil || access == nil || players == nil {
		return 0
	}
	switch tab {
	case 1:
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
		serverOptionChildren.accessTab = openServerAccess_4541D0(root)
		return orderServerOptionTabs(10161)
	case 2:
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
		serverOptionChildren.playersTab = openServerRoster_456270(root)
		return orderServerOptionTabs(10162)
	case 0:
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
			serverOptionChildren.generalTab = openServerGeneral(root)
		}
		return orderServerOptionTabs(10163)
	default:
		return int(tab - 2)
	}
}

func switchServerOptionPanel(tab *gui.Window, showServer bool) {
	root := serverWindows.options
	parent := tab.Parent()
	tab.SetParent(nil)
	tab.SetParent(parent)
	if showServer {
		if noxflags.HasGame(noxflags.GameHost) {
			serverOptionChild(root, 10196).SetHidden(false)
			hideServerOptionRange(root, 10161, 10163, false)
			enableServerOptionRange(root, 10161, 10163, true)
			selectServerOptionTab_4593B0(0)
			setOptionRadio(serverOptionChild(root, 10163), true)
			setOptionRadio(serverOptionChild(root, 10161), false)
			setOptionRadio(serverOptionChild(root, 10162), false)
		} else {
			serverOptionChild(root, 10196).SetHidden(true)
			serverOptionChildren.playersTab = openServerRoster_456270(root)
		}
		serverOptionChild(root, 10141).SetHidden(true)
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
	hideServerOptionRange(root, 10161, 10163, true)
	if noxflags.HasGame(noxflags.GameHost) {
		serverOptionChild(root, 10141).SetHidden(false)
	}
	serverOptionChild(root, 10196).SetHidden(true)
	serverOptionChildren.gamePanel_6D3D90.SetHidden(false)
}
