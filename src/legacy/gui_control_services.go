package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/server"
)

func Nox_client_invokeSpellSlot_45DA50(slotIndex int) {
	clientInvokeSpellSlot45DA50(slotIndex)
}

func CallDrawFunc(s *client.Drawable, vp *noxrender.Viewport) int {
	return s.CallDraw(vp)
}

// ClientQuickbarSnapshot observes the PE32 numeric entries through the live
// native-width base. Flags includes reserved bytes so E2E can check preservation.
func ClientQuickbarSnapshot() (entries [25][2]uint32, row int, ok bool) {
	base := quickBarBase45DA50()
	if base == nil {
		return entries, 0, false
	}
	data := unsafe.Slice((*byte)(base), quickBarSelected45DA50+1)
	for i := range entries {
		entries[i][0] = binary.LittleEndian.Uint32(data[8*i:])
		entries[i][1] = binary.LittleEndian.Uint32(data[8*i+4:])
	}
	row = int(data[quickBarSelected45DA50])
	return entries, row, row < quickBarRows45DA50
}

// CyclePlayerWeapons_10001EE0 selects the next weapon in the GameEx.dll cycle direction.
func CyclePlayerWeapons_10001EE0(playerUnit *server.Object, direction int8) int {
	return int(weaponRollNative10001EE0(playerUnit, direction, weaponRollNativeDeps10001EE0{
		loadWeaponFlags: objectNPCWeaponEquipFlags,
		classCanUse:     PlayerClassCanUseItem_57B3D0,
		checkStrength:   PlayerMeetsItemStrength_4F3180,
		tryDequip:       Nox_xxx_playerTryDequip_4F2FB0,
		tryEquip:        Nox_xxx_playerTryEquip_4F2F70,
	}))
}

// DropPlayerTrap_10002030 drops the first eligible trap in playerUnit's GameEx inventory scan.
func DropPlayerTrap_10002030(playerUnit *server.Object) {
	playerDropATrapNative10002030(playerUnit, func(owner, item *server.Object, point *types.Pointf) {
		objectDropBoundedCall4ED810(owner, item, point)
	})
}

func GetFlagValueFromFlagIndex(index int) uint32 {
	exponent := int32(index)
	if exponent < 0 {
		return 0
	}
	return uint32(1) << uint32(exponent)
}

func Nox_xxx_wndEditProc_487D70(window *gui.Window, event gui.WindowEvent) gui.RawEventResp {
	return gui.RawEventResp(gui.EventRespInt(gui.EntryFieldProc(window, event)))
}

func InventoryScrollOffset() int {
	return int(int32(legacyWords.inventoryPanelScrollY_6D7C04))
}

func SetMinimapZoom(zoom uint32) {
	legacyAddressableWords.nox_xxx_minimap_587000_149232 = uint32(zoom)
}

func Nox_gui_newScrollListBox_4A4310(par *gui.Window, status gui.StatusFlags, px, py, w, h int, draw *gui.WindowData, tdata *gui.ScrollListBoxData) *gui.Window {
	var g *gui.GUI
	if par != nil {
		g = par.GUI()
	} else if GetClient != nil {
		if cl := GetClient(); cl != nil {
			g = cl.Cli().GUI
		}
	}
	var assets gui.ScrollListBoxAssets
	if GetClient != nil {
		if cl := GetClient(); cl != nil {
			assets.LoadImage = Nox_xxx_gLoadImg
			assets.UpText = cl.Strings().GetStringInFile("WindowDir:Up", "listbox.c")
			assets.DownText = cl.Strings().GetStringInFile("WindowDir:Down", "listbox.c")
		}
	}
	return gui.NewScrollListBoxRaw(g, par, status, px, py, w, h, draw, tdata, assets)
}

func Nox_gui_newEntryField_488500(par *gui.Window, status gui.StatusFlags, px, py, w, h int, draw *gui.WindowData, tdata *gui.EntryFieldData) *gui.Window {
	var g *gui.GUI
	if par != nil {
		g = par.GUI()
	} else {
		g = GetClient().Cli().GUI
	}
	return gui.NewEntryFieldRaw(g, par, status, px, py, w, h, draw, tdata)
}

func Nox_gui_newSlider_4B4EE0(par *gui.Window, status gui.StatusFlags, px, py, w, h int, draw *gui.WindowData, tdata *gui.SliderData) *gui.Window {
	var g *gui.GUI
	if par != nil {
		g = par.GUI()
	} else {
		g = GetClient().Cli().GUI
	}
	return gui.NewSliderRaw(g, par, status, px, py, w, h, draw, tdata)
}

func Nox_gui_newProgressBar_4CAF10(par *gui.Window, status gui.StatusFlags, px, py, w, h int, draw *gui.WindowData) *gui.Window {
	var g *gui.GUI
	if par != nil {
		g = par.GUI()
	} else if GetClient != nil {
		if cl := GetClient(); cl != nil {
			g = cl.Cli().GUI
		}
	}
	return gui.NewProgressBarRaw(g, par, status, px, py, w, h, draw)
}

func Nox_xxx_wnd_46ABB0(p *gui.Window, v int) int {
	if p == nil {
		return -2
	}
	return p.SetEnabled(v != 0)
}
