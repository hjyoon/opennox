package legacy

import (
	"unsafe"

	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const serverSpellFilterStrings = `C:\NoxPost\src\client\Gui\ServOpts\spelllst.c`

var serverSpellFilterProcC, serverSpellFilterDrawC unsafe.Pointer

func openServerSpellFilter_453850(parent *gui.Window) *gui.Window {
	initializer := serverSpellFilterEvent
	if serverSpellFilterProcC != nil {
		initializer = gui.WrapFuncC(serverSpellFilterProcC)
	}
	root := Nox_new_window_from_file("spelllst.wnd", initializer)
	serverWindows.spellFilter = root
	if root == nil {
		return nil
	}
	if serverSpellFilterProcC != nil {
		root.SetMessageProcC(serverSpellFilterProcC)
	}
	root.AddCleanup(func() {
		if serverWindows.spellFilter == root {
			serverWindows.spellFilter, serverWindows.spellNames, serverWindows.spellClasses = nil, nil, nil
		}
	})
	if serverSpellFilterDrawC != nil {
		root.SetDrawC(serverSpellFilterDrawC)
	} else {
		root.SetDraw(drawServerSpellFilter_453B80)
	}
	root.SetParent(parent)
	root.DrawData().Window = parent
	if parent == nil {
		root.DrawData().Window = root
	}
	names, classes := root.ChildByID(1110), root.ChildByID(1112)
	serverWindows.spellNames, serverWindows.spellClasses = names, classes
	if names == nil || classes == nil {
		destroyClientWindow(root)
		serverWindows.spellFilter, serverWindows.spellNames, serverWindows.spellClasses = nil, nil, nil
		return nil
	}
	layoutServerSpellFilter_453B00()
	ownedServerWindowEvent(serverWindows.spellNames, gui.EventListClear, 0, 0)
	ownedServerWindowEvent(serverWindows.spellClasses, gui.EventListClear, 0, 0)
	appendServerSpellRows_4538F8()
	up := serverOptionChild(serverWindows.spellFilter, 1113)
	ownedServerWindowText(serverWindows.spellNames, gui.EventListSetScrollUpButton, up.C(), 0)
	ownedServerWindowText(serverWindows.spellClasses, gui.EventListSetScrollUpButton, up.C(), 0)
	// GAME.EXE 00453A6B finds the down arrow after wiring the up arrow to both lists.
	down := serverOptionChild(serverWindows.spellFilter, 1114)
	ownedServerWindowText(serverWindows.spellNames, gui.EventListSetScrollDownButton, down.C(), 0)
	ownedServerWindowText(serverWindows.spellClasses, gui.EventListSetScrollDownButton, down.C(), 0)
	gameSettingsSpellMask454040(serverSpellAllowanceMask_453F90())
	refreshServerSpellFilter_454120()
	if !noxflags.HasGame(noxflags.GameHost) || noxflags.HasGame(noxflags.GameIndividualLadder|noxflags.GameClanLadder) {
		enableServerOptionRange(serverWindows.spellFilter, 1115, 1133, false)
	}
	return serverWindows.spellFilter
}

func appendServerSpellRows_4538F8() {
	spells := &GetServer().S().Spells
	for id := spell.ID(1); id < server.SpellsMax; id++ {
		if !spells.DefByInd(id).IsValid() {
			continue
		}
		flags := uint32(spells.Flags(id))
		if flags&0x15000 != 0 || flags&0x7000000 == 0 {
			continue
		}
		var key string
		switch {
		case flags&0x1000000 != 0 || flags&0x6000000 == 0x6000000:
			key = "Common"
		case flags&0x2000000 != 0:
			key = "SpellWizard"
		default:
			key = "SpellConjurer"
		}
		classTitle := loadOriginalLocalizedString_40F1D0(key, serverSpellFilterStrings)
		ownedServerWindowText(serverWindows.spellClasses, gui.EventListAddText, unsafe.Pointer(classTitle), ^uintptr(0))
		spellTitle, _ := Nox_xxx_spellTitle_424930(int(id))
		var title [64]uint16
		alloc.StrCopyZero16(title[:], spellTitle)
		ownedServerWindowText(serverWindows.spellNames, gui.EventListAddText, unsafe.Pointer(&title[0]), ^uintptr(0))
	}
}

func layoutServerSpellFilter_453B00() *gui.Window {
	return layoutServerFilterLists(&serverWindows.spellFilter, &serverWindows.spellNames, &serverWindows.spellClasses, 1120)
}

func scrollServerSpellFilter_453EB2(control *gui.Window) {
	ownedServerWindowText(serverWindows.spellNames, gui.EventControlHeld, control.C(), 0)
	// GAME.EXE 00453EC6 and 00453F1D read the class list after the names message.
	ownedServerWindowText(serverWindows.spellClasses, gui.EventControlHeld, control.C(), 0)
	refreshServerSpellFilter_454120()
}

func serverSpellAllowanceMask_453F90() *server.SpellAllowanceMask {
	return memmap.PtrT[server.SpellAllowanceMask](0x5D4594, serverSpellFilterMaskOffset_6D3984)
}

func storeServerSpellAllowanceMask_453F70(mask *server.SpellAllowanceMask) {
	copy(serverSpellAllowanceMask_453F90().Words[:], mask.Words[:])
}

func serverSpellUnavailableInFlagBall(settings *server.GameSettingsRecord, id spell.ID) bool {
	return id == spell.SPELL_WALL && (noxflags.HasGame(noxflags.GameModeFlagBall) ||
		settings != nil && noxflags.GameFlag(settings.GameFlags).Has(noxflags.GameModeFlagBall))
}

func setAllServerSpellFilters_453C50(names *gui.Window, enabled bool) {
	data := (*gui.ScrollListBoxData)(names.WidgetData)
	settings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
	mask := serverSpellAllowanceMask_453F90()
	// GAME.EXE 00453C6B reloads the row storage and 00453CC3 reads the signed capacity.
	for row := 0; data != nil && row < int(int16(data.Capacity)); row++ {
		items := data.AllocatedRows()
		if items == nil {
			break
		}
		title := alloc.GoString16S(items[row].Text[:])
		id := GetServer().S().Spells.ByTitle(title)
		if id != 0 && (!enabled || !serverSpellUnavailableInFlagBall(settings, id)) {
			mask.SetAllowed(id, enabled)
		}
	}
	if internetGameFlag_85B7B0 != 0 {
		var online server.GameSettingsRecord
		loadMapRuleDefaults_57A1E0(&online, nil, nil, MapRulesFromInternet, 6128)
		for i := range mask.Words {
			mask.Words[i] &= online.AllowedSpellMask.Words[i]
		}
	}
	refreshServerSpellFilter_454120()
	SetServerOptionsDirty_459D50(1)
}

func serverSpellFilterNotice(control *gui.Window, key string) {
	control.DrawData().StateFlags ^= 4
	message := GetServer().S().OriginalLocalizedText_40F1D0(key, serverSpellFilterStrings)
	caption := GetServer().S().OriginalLocalizedText_40F1D0("Notice", serverSpellFilterStrings)
	// GAME.EXE 00453DE9 and 00453E64 read the parent after both lookups.
	OpenModalDialog_449A10(serverWindows.spellFilter, caption, message, gui.DialogFlags(33), nil, nil)
	SetModalDialogFont_44A360(1)
}

func setServerSpellFilter_453D39(names, control *gui.Window, row int) {
	data := (*gui.ScrollListBoxData)(names.WidgetData)
	index := int(gui.FirstVisibleListRow_4A4800(data)) + row
	items := data.AllocatedRows()
	if index < 0 || index >= len(items) {
		SetServerOptionsDirty_459D50(1)
		return
	}
	// GAME.EXE 00453D68 looks up the title in this allocated slot even if it is empty.
	title := alloc.GoString16S(items[index].Text[:])
	id := GetServer().S().Spells.ByTitle(title)
	if id == 0 {
		SetServerOptionsDirty_459D50(1)
		return
	}
	if internetGameFlag_85B7B0 != 0 {
		var online server.GameSettingsRecord
		loadMapRuleDefaults_57A1E0(&online, nil, nil, MapRulesFromInternet, 6128)
		if !online.AllowedSpellMask.Allows(id) {
			serverSpellFilterNotice(control, "NotInternet")
			return
		}
	}
	if serverSpellUnavailableInFlagBall((*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0()), id) {
		serverSpellFilterNotice(control, "plyrspel.c:Illegal")
		return
	}
	serverSpellAllowanceMask_453F90().SetAllowed(id, control.DrawData().StateFlags&4 == 0)
	SetServerOptionsDirty_459D50(1)
}

func serverSpellFilterEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if code := event.EventCode(); code == gui.EventControlHeld || code == gui.EventControlActivated {
		first, _ := event.EventArgsC()
		handleServerSpellFilter_453C00(code, AsWindowP(alloc.PointerFromNativeWord(first)))
	}
	return gui.RawEventResp(0)
}

func handleServerSpellFilter_453C00(event int, control *gui.Window) {
	root, names := serverWindows.spellFilter, serverWindows.spellNames
	if root == nil || names == nil || control == nil {
		return
	}
	switch event {
	case gui.EventControlHeld:
		if control == root.ChildByID(1113) || control == root.ChildByID(1114) {
			scrollServerSpellFilter_453EB2(control)
		}
	case gui.EventControlActivated:
		id := control.ID()
		switch id {
		case 1113, 1114:
			scrollServerSpellFilter_453EB2(control)
			return
		case 1115, 1116:
			setAllServerSpellFilters_453C50(names, id == 1115)
		default:
			if id >= 1120 && id <= 1133 {
				setServerSpellFilter_453D39(names, control, int(id-1120))
			}
		}
		Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	}
}
