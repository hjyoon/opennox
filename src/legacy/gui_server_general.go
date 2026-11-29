package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const serverGeneralStrings = `C:\NoxPost\src\client\Gui\ServOpts\general.c`

var serverGeneralWindow *gui.Window

func serverConnectionLabelWide(offset uintptr) *uint16 {
	key := (*byte)(*memmap.PtrPtr(0x587000, offset))
	if key == nil {
		return nil
	}
	return loadLocalizedString(alloc.GoString(key), serverGeneralStrings)
}

func markServerGeneralChoice(root *gui.Window, id uint) {
	if control := root.ChildByID(id); control != nil {
		control.DrawData().Field0 |= 4
	}
}

func refreshServerGeneral4AD840() int32 {
	root := serverGeneralWindow
	if root == nil {
		return 0
	}
	if Nox_server_doPlayersAutoRespawn_40A5F0() != 0 {
		if control := root.ChildByID(10301); control != nil {
			control.DrawData().Field0 |= 4
			if noxflags.HasGame(noxflags.GameModeElimination) {
				control.SetEnabled(false)
			}
		}
	}
	if Get_nox_server_sendMotd_108752() != 0 {
		markServerGeneralChoice(root, 10302)
	}
	if Sub_4D0D70() != 0 {
		markServerGeneralChoice(root, 10304)
	}
	if sub409F40Native(2) != 0 {
		markServerGeneralChoice(root, 10305)
	}
	if sub409F40Native(0x2000) != 0 {
		markServerGeneralChoice(root, 10306)
	}
	if serverNetworkMode != 1 {
		return 0
	}
	conn := Get_nox_server_connectionType_3596()
	if conn < 1 || conn > 4 {
		return 0
	}
	kind, rate := root.ChildByID(10316), root.ChildByID(10312)
	if kind == nil || rate == nil {
		return 0
	}
	label := serverConnectionLabelWide(uintptr(173536 + 4*conn))
	if label == nil {
		return 0
	}
	g := GetClient().Cli().GUI
	if g.OwnsWindow(kind) {
		kind.Func94(gui.AsWindowPointerEvent(16385, unsafe.Pointer(label), ^uintptr(0)))
	}
	if g.OwnsWindow(rate) {
		if result := rate.Func94(gui.AsWindowEvent(16394, uintptr(int64(4-headSettingsRate409470())), 0)); result != nil {
			return int32(result.EventRespC())
		}
	}
	return 0
}

func Sub_4AD840() { refreshServerGeneral4AD840() }
