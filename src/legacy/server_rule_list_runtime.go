package legacy

import (
	"image"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type ruleListControls struct {
	root, list, name, save, replace, load, remove *gui.Window
}

var ruleListWindows ruleListControls
var ruleListProcC, ruleListDrawC unsafe.Pointer

func openServerRuleList(parent *gui.Window, mapName *byte) *gui.Window {
	ruleListWindows = ruleListControls{}
	initializer := serverRuleListEvent
	if ruleListProcC != nil {
		initializer = gui.WrapFuncC(ruleListProcC)
	}
	root := Nox_new_window_from_file("rulelist.wnd", initializer)
	ruleListWindows.root = root
	if root == nil {
		return nil
	}
	if ruleListProcC != nil {
		root.SetMessageProcC(ruleListProcC)
	}
	s := &ruleListWindows
	s.list, s.name = root.ChildByID(10170), root.ChildByID(10171)
	s.save, s.replace, s.load, s.remove = root.ChildByID(10172), root.ChildByID(10173), root.ChildByID(10174), root.ChildByID(10175)
	background, thumb := root.ChildByID(10176), root.ChildByID(10179)
	up, down := root.ChildByID(10177), root.ChildByID(10178)
	if s.list == nil || s.name == nil || s.save == nil || s.replace == nil || s.load == nil || s.remove == nil ||
		background == nil || thumb == nil || up == nil || down == nil || s.list.WidgetData == nil || thumb.LastChild() == nil {
		ruleListWindows = ruleListControls{}
		destroyClientWindow(root)
		return nil
	}
	root.AddCleanup(func() {
		if ruleListWindows.root == root {
			ruleListWindows = ruleListControls{}
		}
	})
	if ruleListDrawC != nil {
		background.SetDrawC(ruleListDrawC)
	} else {
		background.SetDraw(drawServerRuleList)
	}
	root.SetParent(parent)
	slider, lit := Nox_xxx_gLoadImg("UISlider").C(), Nox_xxx_gLoadImg("UISliderLit").C()
	configureServerListScrollbar(root, s.list, 10179, 10177, 10178, slider, lit)
	refreshServerRuleList(mapName)
	return ruleListWindows.root
}

func refreshServerRuleList(mapName *byte) int {
	list := ruleListWindows.list
	if mapName == nil || list == nil {
		return -1
	}
	ownedServerWindowEvent(list, 16399, 0, 0)
	name := alloc.GoString(mapName)
	const separator = "\\"
	path, free := alloc.CString("maps" + separator + name + separator + "*.rul")
	defer free()
	var entry WIN32_FIND_DATAA
	handle := FindFirstFileA(path, &entry)
	if handle == invalidFindFileHandle {
		return -1
	}
	const directoryAttribute = 0x10
	for {
		if entry.FileAttributes&directoryAttribute == 0 {
			if title := listedRuleName(name, ruleListEntryName(&entry)); title != "" {
				wide, free := alloc.Make([]uint16{}, len(title)+1)
				for i := range len(title) {
					wide[i] = uint16(title[i])
				}
				ownedServerWindowText(list, 16397, unsafe.Pointer(&wide[0]), ^uintptr(0))
				free()
			}
		}
		if FindNextFileA(handle, &entry) == 0 {
			break
		}
	}
	return closeFileSearch(handle)
}

func ruleListEntryName(entry *WIN32_FIND_DATAA) string {
	if entry.cAlternateFileName[0] != 0 {
		return alloc.GoStringS(entry.cAlternateFileName[:])
	}
	return alloc.GoStringS(entry.cFileName[:])
}

func listedRuleName(mapName, fileName string) string {
	if len(fileName) <= 4 || !ruleNameEqual(fileName[len(fileName)-4:], ".rul") {
		return ""
	}
	title := fileName[:len(fileName)-4]
	if ruleNameEqual(title, mapName) || ruleNameEqual(title, "user") {
		return ""
	}
	return title
}

func ruleNameEqual(a, b string) bool {
	left, freeLeft := alloc.CString(a)
	defer freeLeft()
	right, freeRight := alloc.CString(b)
	defer freeRight()
	return compareLegacyStringBytes(unsafe.Pointer(left), unsafe.Pointer(right), -1) == 0
}

func setRuleListEnabled(win *gui.Window, enabled bool) {
	if win != nil && win.Flags.Has(gui.StatusEnabled) != enabled {
		win.SetEnabled(enabled)
	}
}

func drawServerRuleList(win *gui.Window, draw *gui.WindowData) int {
	s := &ruleListWindows
	if win == nil || draw == nil || s.list == nil || s.name == nil || s.save == nil || s.replace == nil || s.load == nil || s.remove == nil {
		return 1
	}
	render := GetClient().R2()
	pos := win.GlobalPos()
	pos = image.Pt(int(int32(pos.X)), int(int32(pos.Y)))
	if !win.Flags.Has(gui.StatusImage) {
		if draw.BgColorVal != 0x80000000 {
			render.DrawRectFilledOpaque(pos.X, pos.Y, int(int32(win.SizeVal.X)), int(int32(win.SizeVal.Y)), render.Data().Color2())
		}
	} else if draw.BgImageHnd != nil {
		render.DrawImageAt(render.GetBag().AsImage(draw.BgImageHnd), pos)
	}
	selected := int32(ownedServerWindowEvent(s.list, 16404, 0, 0)) >= 0
	setRuleListEnabled(s.replace, selected)
	setRuleListEnabled(s.load, selected && !noxflags.HasGame(noxflags.GameIndividualLadder|noxflags.GameClanLadder))
	setRuleListEnabled(s.remove, selected)
	text := accessInputText(s.name)
	if focus := GetClient().Cli().GUI.Focused(); focus != nil && focus.ID() == 10171 {
		setRuleListEnabled(s.save, text != nil && *text != 0)
	}
	return 1
}

func encodeRuleListFilename(title *uint16, suffixOffset uintptr) string {
	var filename strings.Builder
	for _, word := range unsafe.Slice(title, alloc.StrLen(title)) {
		filename.WriteByte(byte(word))
	}
	filename.WriteString(alloc.GoStringS(memmap.Slice(0x587000, suffixOffset)))
	return filename.String()
}

func serverRuleListEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	first, second := event.EventArgsC()
	return gui.RawEventResp(handleRuleListEvent(event.EventCode(), first, second))
}

func handleRuleListEvent(event int, control, arg uintptr) int {
	if event > 0x4007 {
		if event == 16400 && control > 1 {
			AsWindowP(alloc.PointerFromNativeWord(control)).ID()
		}
		return 1
	}
	if event == 16387 {
		return editServerRuleListTitle(control, uint(int32(arg)))
	}
	s := &ruleListWindows
	if event != 16391 || control <= 1 || s.list == nil || s.name == nil {
		return 1
	}
	id := AsWindowP(alloc.PointerFromNativeWord(control)).ID()
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	if id == 10172 {
		saveServerRuleListEntry(s)
		return 1
	}
	switch id {
	case 10173, 10174, 10175:
	default:
		return 1
	}
	if id != 10175 {
		activeGameSettingsIndex_416580()
	}
	settings := (*server.Settings2)(activeGameSettingsRecord_4165B0())
	index := int32(ownedServerWindowEvent(s.list, 16404, 0, 0))
	if index < 0 || settings == nil {
		return 1
	}
	title := ruleListRow(s.list, uintptr(index))
	if title == nil {
		return 1
	}
	switch id {
	case 10173:
		name := encodeRuleListFilename(title, 191592)
		readServerGUISettings_459AA0(unsafe.Pointer(settings))
		saveMapRuleFile_57AAA0(name, settings, nil)
		ownedServerWindowEvent(s.list, 16403, ^uintptr(0), 0)
	case 10174:
		name := alloc.InternCString(encodeRuleListFilename(title, 191608))
		loadMapRuleDefaults_57A1E0(settings, name, nil, MapRulesFromMap|MapRulesFromUser|MapRulesFromInternet, settings.GameFlags)
		applyServerFilterSettings(settings)
		applyServerOptionLabels_459880(settings)
		ownedServerWindowEvent(s.list, 16403, ^uintptr(0), 0)
		SetServerOptionsDirty_459D50(1)
	case 10175:
		name := encodeRuleListFilename(title, 191624)
		removeMapRuleFile_57A9F0(settings.MapName(), name)
		ownedServerWindowEvent(s.list, 16398, uintptr(index), 0)
	}
	return 1
}

func ruleListRow(list *gui.Window, index uintptr) *uint16 {
	return (*uint16)(alloc.PointerFromNativeWord(ownedServerWindowEvent(list, 16406, index, 0)))
}

func saveServerRuleListEntry(s *ruleListControls) {
	activeGameSettingsIndex_416580()
	title := accessInputText(s.name)
	settings := (*server.Settings2)(activeGameSettingsRecord_4165B0())
	if title == nil || *title == 0 || settings == nil {
		return
	}
	name := encodeRuleListFilename(title, 191640)
	readServerGUISettings_459AA0(unsafe.Pointer(settings))
	saveMapRuleFile_57AAA0(name, settings, nil)
	if data := (*gui.ScrollListBoxData)(s.list.WidgetData); data != nil {
		for i := range int(data.ItemCount) {
			if item := ruleListRow(s.list, uintptr(i)); item != nil && compareLegacyStringWide(title, item) == 0 {
				ownedServerWindowText(s.name, gui.EventEntrySetText, memmap.PtrOff(0x5D4594, 1523052), 0)
				return
			}
		}
	}
	ownedServerWindowText(s.list, 16397, unsafe.Pointer(title), ^uintptr(0))
	ownedServerWindowText(s.name, gui.EventEntrySetText, memmap.PtrOff(0x5D4594, 1523056), 0)
	setRuleListEnabled(s.save, false)
}

func editServerRuleListTitle(control uintptr, id uint) int {
	s := &ruleListWindows
	if s.root == nil || control == 1 {
		return 0
	}
	edit := s.root.ChildByID(id)
	if edit == nil {
		return 0
	}
	text := accessInputText(edit)
	if id == 10171 && text != nil && *text != 0 && s.save != nil {
		name := alloc.GoString((*byte)(activeGameSettingsRecord_4165B0()))
		wide, free := alloc.Make([]uint16{}, len(name)+1)
		defer free()
		for i := range len(name) {
			wide[i] = uint16(name[i])
		}
		if compareLegacyStringWide(text, &wide[0]) == 0 ||
			compareLegacyStringWide(text, alloc.InternCString16("user")) == 0 {
			setRuleListEnabled(s.save, false)
		}
	}
	return 1
}

func applyServerFilterSettings(settings *server.Settings2) {
	*memmap.PtrT[server.Settings3](0x5D4594, serverSpellFilterMaskOffset_6D3984) = settings.AllowedSpellMask
	*memmap.PtrT[[4]byte](0x5D4594, serverWeaponFilterMaskOffset_6D3960) = settings.AllowedWeaponMask
	*memmap.PtrUint32(0x5D4594, serverArmorFilterMaskOffset_6D3964) = settings.AllowedArmorMask
}
