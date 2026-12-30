package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	inventoryImageUp        = 8
	inventoryImageUpLit     = 9
	inventoryImageDown      = 10
	inventoryImageDownLit   = 11
	inventoryImageSlider    = 12
	inventoryImageSliderLit = 13
	inventoryImageCloseLit  = 16
)

type inventoryWidgetCallbacks struct {
	event, draw, tooltip unsafe.Pointer
}

var inventoryWindowABI struct {
	root, hover, panel, overlay, alternate, hud, toggle               inventoryWidgetCallbacks
	initializer, sliderEvent, thumbEvent, buttonTooltip, identifyDraw unsafe.Pointer
}

func setInventoryCallbacks(win *gui.Window, abi inventoryWidgetCallbacks, event gui.WindowFunc, draw gui.WindowDrawFunc, tooltip gui.WindowTooltipFunc) {
	if win == nil {
		return
	}
	if abi.draw != nil {
		win.SetInputProcC(abi.event)
		win.SetDrawC(abi.draw)
		win.SetTooltipFunc(abi.tooltip)
		return
	}
	win.SetAllFuncs(event, draw, nil)
	win.SetTooltip(tooltip)
}

func Nox_xxx_wndCreateInventoryMB_465E00() unsafe.Pointer { return newInventoryWindow().C() }

func newInventoryWindow() *gui.Window {
	loadInventoryImages()
	UpdateInventoryPlayerTitle_4671E0()
	front := GetClient()
	inventorySmallFont_6D8068 = front.R2().GetFonts().FontPtrByName("small")
	width, height := int(clientDisplayStorageNative.width), int(clientDisplayStorageNative.height)
	initClientOverlayViewport(inventoryViewportOffset_6D4A18, ntype.Point32{X: int32(width), Y: int32(height)})
	g := front.Cli().GUI
	abi := &inventoryWindowABI
	root := g.NewWindowRaw(nil, 552, 0, 0, 563, 264, nil)
	inventoryOwner.root = root
	if root == nil {
		return nil
	}
	setInventoryCallbacks(root, abi.root, nil, drawBlankInventoryWindow, nil)
	hover := g.NewWindowRaw(root, 8, 0, 224, width, 40, nil)
	root.OnCanvasResize(func(_, size image.Point) {
		resizeClientOverlayViewport(inventoryViewportOffset_6D4A18, size)
		hover.SetSize(image.Pt(size.X, 40))
	})
	setInventoryCallbacks(hover, abi.hover,
		func(*gui.Window, gui.WindowEvent) gui.WindowEventResp { return gui.RawEventResp(0) },
		drawBlankInventoryWindow,
		func(_ *gui.Window, _ *gui.WindowData, packed uintptr) { inventoryStatusTooltip_4667E0(uint32(packed)) },
	)

	inventory := g.NewWindowRaw(root, 40, 0, 0, 563, 224, nil)
	if abi.initializer != nil {
		inventory.SetInitializerC(abi.initializer)
	} else {
		inventory.SetMessageProc(inventoryPanelControlEvent)
	}
	inventory.DispatchWindowMessage(gui.WindowInit{})
	inventoryWindowOwner.panel = inventory
	if inventory == nil {
		return nil
	}
	setInventoryCallbacks(inventory, abi.panel, inventoryPointerEvent,
		func(win *gui.Window, _ *gui.WindowData) int { return drawInventoryWindow_463430(win) },
		func(_ *gui.Window, _ *gui.WindowData, packed uintptr) { inventoryPanelTooltip_466620(uint32(packed)) },
	)
	inventory.DrawData().Style |= 0x100
	overlay := g.NewWindowRaw(root, 40, 0, 0, 1, 1, nil)
	setInventoryCallbacks(overlay, abi.overlay, inventoryPointerEvent, drawBlankInventoryWindow, nil)
	alternate := g.NewWindowRaw(inventory, 40, 173, 174, 50, 50, nil)
	inventoryWindowOwner.weapon = alternate
	setInventoryCallbacks(alternate, abi.alternate,
		func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
			packed, _ := ev.EventArgsC()
			return gui.RawEventResp(handleInventoryAlternatePointer_464770(ev.EventCode(), packed))
		},
		func(win *gui.Window, _ *gui.WindowData) int { return drawInventoryAlternateWeapon_4625D0(win) },
		func(*gui.Window, *gui.WindowData, uintptr) { inventoryAlternateTooltip_4661D0() },
	)
	alternate.DrawData().Style |= 0x100

	if !createInventoryScroll_466950(inventory) || !createInventoryPanelButtons_466C40(inventory) || !createInventoryIdentifyWindow_466ED0(inventory) {
		return nil
	}
	hud := g.NewWindowRaw(nil, 0x408|0x40, -1, height-127, 111, 127, nil)
	inventoryWindowOwner.weaponHUD = hud
	if hud == nil {
		return nil
	}
	hud.AnchorToCanvas(gui.CanvasStart, gui.CanvasEnd)
	setInventoryCallbacks(hud, abi.hud, func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		return gui.RawEventResp(handleInventoryFramePointer_464BB0(ev.EventCode()))
	}, drawInventoryHUD_466580, nil)
	hud.DrawData().BgImageHnd = Nox_xxx_gLoadImg("CurrentWeapon").C()
	hud.DrawData().HlImageHnd = Nox_xxx_gLoadImg("CurrentWeaponLit").C()
	windowFieldOffset46AE40(hud, -1, 0)
	initEquippedWeaponMeter(hud, 24, 51, 53, 53)
	initWeaponCharges_471160(hud, 79, 40, 20, 127)
	hideClientCharges_470D70()
	toggle := g.NewWindowRaw(hud, 8, 5, 11, 28, 29, nil)
	setInventoryCallbacks(toggle, abi.toggle, func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		return gui.RawEventResp(handleInventoryToggle_466550(ev.EventCode()))
	}, drawBlankInventoryWindow, func(*gui.Window, *gui.WindowData, uintptr) { inventoryToggleTooltip_466160() })
	clientInventoryInitializeReservedCells()
	return inventory
}

func drawBlankInventoryWindow(*gui.Window, *gui.WindowData) int { return 1 }

func inventoryPointerEvent(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	packed, _ := ev.EventArgsC()
	return gui.RawEventResp(handleInventoryPointer_464BD0(ev.EventCode(), packed))
}

func inventoryPanelControlEvent(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	a, b := ev.EventArgsC()
	var control *gui.Window
	if ev.EventCode() == gui.EventControlActivated {
		if value, ok := ev.(interface{ EventArg1Pointer() unsafe.Pointer }); ok {
			control = AsWindowP(value.EventArg1Pointer())
		} else {
			control = AsWindowP(alloc.PointerFromNativeWord(a))
		}
	}
	return gui.RawEventResp(handleInventoryPanelControl_466220(ev.EventCode(), control, b))
}

func handleInventoryToggle_466550(event int) int32 {
	switch event {
	case 5, 6:
		return 1
	case 7:
		Nox_client_toggleInventory_467C60()
		return 1
	default:
		return 0
	}
}

// drawInventoryHUD_466580 draws the inventory button and its assigned key.
// GAME.EXE PE32 file offset 0x066580.
func drawInventoryHUD_466580(win *gui.Window, draw *gui.WindowData) int {
	render := GetClient().R2()
	pos := win.GlobalPos()
	handle := draw.BgImageHnd
	if Nox_client_inventoryAnimationState() != 0 {
		handle = draw.HlImageHnd
	}
	render.DrawImageAt(render.GetBag().AsImage(handle), pos)
	render.Data().SetTextColorPacked(clientRenderColors.white)
	key := GetClient().GetCtrlEvent().BindingTitle_42E8E0(keybind.Event(35), 1)
	if key != "" {
		render.DrawString(render.GetFonts().AsFont(inventorySmallFont_6D8068), key, pos.Add(image.Pt(19, 102)))
	}
	return 1
}

func inventoryThumbPointer_466BA0(win *gui.Window, event int, a, b uintptr) int32 {
	if clientInventoryDragged != nil {
		return handleInventoryPointer_464BD0(event, a)
	}
	ev := gui.AsWindowEvent(event, uintptr(int32(a)), uintptr(int32(b)))
	return int32(gui.EventRespInt(gui.HandleButtonInput_4A7F50(win, ev)))
}

func inventorySliderPointer_466BF0(win *gui.Window, event int, a, b uintptr) int32 {
	if clientInventoryDragged != nil {
		return handleInventoryPointer_464BD0(event, a)
	}
	return game3SliderInput(win, true, event, a, b)
}

func createInventoryScroll_466950(parent *gui.Window) bool {
	draw := gui.WindowData{Style: 1, Window: parent, TextColorVal: 0x80000000}
	for _, item := range [...]struct {
		out         **gui.Window
		y           int
		id          uint
		normal, lit int
	}{
		{&inventoryWindowOwner.scrollUp, 2, 9102, inventoryImageUp, inventoryImageUpLit},
		{&inventoryWindowOwner.scrollDown, 148, 9103, inventoryImageDown, inventoryImageDownLit},
	} {
		draw.EnImageHnd = inventoryImageHandles[item.normal]
		draw.HlImageHnd = inventoryImageHandles[item.lit]
		draw.SelImageHnd = draw.HlImageHnd
		button := NewButtonOrCheckbox(parent, 1161, 522, item.y, 20, 25, &draw)
		*item.out = button
		if button == nil {
			return false
		}
		button.SetID(item.id)
	}
	draw = gui.WindowData{Style: 8, Window: parent, BgColorVal: 0x80000000, EnColorVal: 0x80000000,
		HlColorVal: 0x80000000, DisColorVal: 0x80000000, SelColorVal: 0x80000000}
	values := game3SliderData{Max: inventoryGridScrollMax_46633E}
	slider := newGame3Slider(parent, 1033, 524, 42, 16, 91, &draw, &values)
	inventoryWindowOwner.slider = slider
	if slider == nil {
		return false
	}
	thumb := slider.LastChild()
	if inventoryWindowABI.sliderEvent != nil {
		slider.SetInputProcC(inventoryWindowABI.sliderEvent)
		thumb.SetInputProcC(inventoryWindowABI.thumbEvent)
	} else {
		slider.SetInputProc(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
			a, b := ev.EventArgsC()
			return gui.RawEventResp(inventorySliderPointer_466BF0(win, ev.EventCode(), a, b))
		})
		thumb.SetInputProc(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
			a, b := ev.EventArgsC()
			return gui.RawEventResp(inventoryThumbPointer_466BA0(win, ev.EventCode(), a, b))
		})
	}
	thumb.SizeVal = image.Pt(16, 16)
	windowFieldOffset46AE40(thumb, 0, -15)
	normal, lit := inventoryImageHandles[inventoryImageSlider], inventoryImageHandles[inventoryImageSliderLit]
	gui.SetChildButtonImages_4B5700(slider, nil, nil, normal, lit, lit)
	return true
}

func createInventoryPanelButtons_466C40(parent *gui.Window) bool {
	for _, item := range [...]struct {
		out        **gui.Window
		x, y, size int
		id         uint
		normal     noxrender.ImageHandle
		lit        int
	}{
		{&inventoryWindowOwner.journal, 243, 170, 34, 9105, nil, inventoryImageJournalLit},
		{&inventoryWindowOwner.stats, 5, 186, 34, 9107, inventoryImageHandles[inventoryImageStats], inventoryImageStatsLit},
		{&inventoryWindowOwner.close, 547, 2, 16, 9111, nil, inventoryImageCloseLit},
	} {
		draw := gui.WindowData{Style: 1, Window: parent, BgImageHnd: item.normal,
			SelImageHnd: inventoryImageHandles[item.lit], ImgPtVal: image.Pt(-item.x, -item.y)}
		button := NewButtonOrCheckbox(parent, 1161, item.x, item.y, item.size, item.size, &draw)
		*item.out = button
		if button == nil {
			return false
		}
		button.SetID(item.id)
		if inventoryWindowABI.buttonTooltip != nil {
			button.SetTooltipFunc(inventoryWindowABI.buttonTooltip)
		} else {
			button.SetTooltip(func(win *gui.Window, _ *gui.WindowData, _ uintptr) {
				inventoryPanelButtonTooltip_466E20(uint32(win.ID()))
			})
		}
	}
	return true
}

func createInventoryIdentifyWindow_466ED0(parent *gui.Window) bool {
	win := Nox_new_window_from_file("identify.wnd", nil)
	inventoryWindowOwner.identify = win
	if win == nil {
		return false
	}
	win.SetSize(image.Pt(200, 200))
	win.SetParent(parent)
	win.SetPos(image.Pt(51, 15))
	gui.SetScrollListBoxTextMode(win.ChildByID(inventoryIdentifyListID))
	child := win.ChildByID(inventoryIdentifyImageID)
	if inventoryWindowABI.identifyDraw != nil {
		child.SetDrawC(inventoryWindowABI.identifyDraw)
	} else {
		child.SetDraw(drawInventoryIdentifyIcon_466F50)
	}
	return true
}

func drawInventoryIdentifyIcon_466F50(win *gui.Window, draw *gui.WindowData) int {
	item := inventoryIdentifyItem_6D7E60
	if item == nil {
		return 1
	}
	if item.ObjClass&0x13001000 != 0 {
		var def *server.Modifier
		modifiers := &GetServer().S().Modif
		if item.ObjClass&0x11001000 != 0 {
			def = modifiers.WeaponDefinitionByType_413250(int(int32(item.TypeIDVal)))
		} else {
			def = modifiers.ArmorDefinitionByType_413270(int(int32(item.TypeIDVal)))
		}
		applyDrawableEquipmentMaterials(def, item)
	}
	render := GetClient().R2()
	render.DrawImageAt(render.GetBag().AsImage(draw.BgImageHnd), win.GlobalPos().Add(draw.ImgPtVal))
	return 1
}
