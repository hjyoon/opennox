package legacy

import (
	"github.com/opennox/libs/log"
	"github.com/opennox/opennox/v1/client/gui"
)

var guiLog = log.New("gui")

func switchMenuState() int32 {
	return int32(bool2int(GetClient().GameStateSwitch()))
}

func showOptionsAnimation() int32 {
	if NoxGameShowOptionsNative == nil {
		return 0
	}
	return int32(NoxGameShowOptionsNative())
}

func showGameSelectionAnimation() int32 {
	if NoxGameShowGameSelNative == nil {
		return 0
	}
	return int32(NoxGameShowGameSelNative())
}

func drawGeneralAnimation() int32 {
	if err := GetClient().DrawGeneral(false); err != nil {
		guiLog.Println(err)
		return 0
	}
	return 1
}

func menuWindowProc(win *gui.Window, event int, first, second uintptr) uintptr {
	return uintptr(Sub_4A18E0(win, event, int(first), int(second)))
}
