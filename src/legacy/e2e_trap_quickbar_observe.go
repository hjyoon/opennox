package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

// ClientTrapQuickbarSnapshot only reads the packed numeric entries, including
// reserved slots/flag bytes. Native window pointers stay in the sidecar.
func ClientTrapQuickbarSnapshot() (entries [25][2]uint32, row int, open bool) {
	data := unsafe.Slice((*byte)(trapQuickbarData_6D4318()), 201)
	for i := range entries {
		entries[i][0] = binary.LittleEndian.Uint32(data[8*i:])
		entries[i][1] = binary.LittleEndian.Uint32(data[8*i+4:])
	}
	return entries, int(data[200]), quickbarControlStorage.trapVisible != 0
}

func ClientTrapQuickbarRoot() *gui.Window {
	return quickbarRoot(trapQuickbarData_6D4318())
}

func ClientTrapQuickbarButton(slot int) *gui.Window {
	return quickbarButton(trapQuickbarData_6D4318(), int32(slot))
}

func ClientTrapQuickbarControl(control int) *gui.Window {
	control = int(int32(control))
	if control == 0 {
		return quickbarControlStorage.trapConstruct
	}
	root := quickbarRoot(trapQuickbarData_6D4318())
	if root == nil || (control != 3 && control != 4) {
		return nil
	}
	for win := root.LastChild(); win != nil; win = win.Prev() {
		if win.UserDataWord() == uint32(control) {
			return win
		}
	}
	return nil
}

func ClientQuickbarButton(slot int) *gui.Window {
	return quickbarButton(quickBarBase45DA50(), int32(slot))
}

// ClientQuickbarNugget observes the real self/other target toggle window.
func ClientQuickbarNugget(slot int) *gui.Window {
	return quickbarNugget(quickBarBase45DA50(), int32(slot))
}
