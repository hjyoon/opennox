package legacy

import (
	"image"
	"strconv"
	"unsafe"

	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const clientMeterSource = `C:\NoxPost\src\Client\Gui\guimeter.c`

type clientMeterCallbacks struct {
	event, draw unsafe.Pointer
}

var clientMeterBottleCallbacks, clientMeterTubeCallbacks, clientMeterFloatingCallbacks clientMeterCallbacks

func createMeterWindow(parent *gui.Window, flags gui.StatusFlags, x, y, width, height int32,
	index int, native clientMeterCallbacks, event gui.WindowFunc, draw gui.WindowDrawFunc, tooltip string) *gui.Window {
	front := GetClient().Cli()
	win := front.GUI.NewWindowRaw(parent, flags, int(x), int(y), int(width), int(height), nil)
	if win == nil {
		return nil
	}
	if native.draw != nil {
		win.SetInputProcC(native.event)
		win.SetDrawC(native.draw)
	} else {
		win.SetAllFuncs(event, draw, nil)
	}
	if tooltip != "" {
		text := loadLocalizedString(tooltip, clientMeterSource)
		win.DrawData().SetTooltip(front.Strings(), alloc.GoString16(text))
	}
	*(*uintptr)(unsafe.Pointer(&win.WidgetData)) = uintptr(index)
	return win
}

func newMeterBottle(root *gui.Window, x int32, index int, tooltip string) {
	createMeterWindow(root, 8, x, 166, 28, 30, index, clientMeterBottleCallbacks,
		func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
			return gui.RawEventResp(handleClientBottleEvent(win, ev.EventCode()))
		}, drawPotionBottleSlot_471A80, tooltip)
}

func newMeterTube(panel *gui.Window, x int32, index int, tooltip string) *gui.Window {
	return createMeterWindow(panel, 8, x, 34, 25, 125, index, clientMeterTubeCallbacks,
		func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
			return gui.RawEventResp(handleClientTubeEvent(ev.EventCode()))
		}, drawClientTube, tooltip)
}

func assignMeterPotion(slot int, countOffset, typeOffset uintptr, typeID uint32) {
	*memmap.PtrUint16(0x5D4594, countOffset) = 0
	front := GetClient().Cli()
	if thing := front.Things.TypeByInd(int(int32(typeID))); thing != nil {
		drawable := &quickPotionDrawables[slot]
		front.LinkDrawableThing_44D0C0(drawable, thing.Index())
		drawable.ObjFlags |= 0x40000000
	}
	*memmap.PtrUint32(0x5D4594, typeOffset) = typeID
}

func Nox_xxx_guiHealthManaInit_4714E0() int {
	p := LocalClientPlayer_853BB0()
	if p == nil {
		return 0
	}
	front := GetClient().Cli()
	state := clientTubeState
	state.font = GetClient().R2().GetFonts().FontPtrByName("small")
	state.poisoned, state.iconPhase, state.iconTicks = 0, 0, 0
	width, height := clientDisplayStorageNative.width, clientDisplayStorageNative.height
	*memmap.PtrT[[6]uint32](0x5D4594, 1091908) = [6]uint32{0, 0, uint32(width), uint32(height), 0, 0}
	*memmap.PtrUint32(0x5D4594, 1091940) = uint32(width)
	*memmap.PtrUint32(0x5D4594, 1091944) = uint32(height)
	for i := range clientHealthManaImages {
		clientHealthManaImages[i] = Nox_xxx_gLoadImg("HealthMana" + strconv.Itoa(i+1))
	}
	if red := memmap.PtrUint32(0x5D4594, 1096268); *red == 0 {
		*red = uint32(front.Things.IndByID("RedPotion"))
		state.bluePotion = uint32(front.Things.IndByID("BluePotion"))
		state.curePotion = uint32(front.Things.IndByID("CurePoisonPotion"))
		state.apple = uint32(front.Things.IndByID("RedApple"))
		state.meat = uint32(front.Things.IndByID("Meat"))
	}
	root := front.GUI.NewWindowRaw(nil, 136, int(width-91), int(height-201), 91, 201, nil)
	storeGUIWindowReference(&clientMeterRoot, root)
	if root == nil {
		return 0
	}
	root.AnchorToCanvas(gui.CanvasEnd, gui.CanvasEnd)
	root.OnCanvasResize(func(_, size image.Point) { resizeClientOverlayViewport(1091908, size) })
	root.DrawData().SetBackgroundImage(clientHealthManaImages[0])
	newMeterBottle(root, 6, 2, "CurePoisonSlotTT")
	assignMeterPotion(2, quickCureItemTypeOffset_6DECC8+quickPotionCountAfterType, quickCureItemTypeOffset_6DECC8, state.curePotion)
	newMeterBottle(root, 34, 0, "HealthSlotTT")
	*memmap.PtrUint16(0x5D4594, quickHealthItemTypeOffset_6DE898+quickPotionCountAfterType) = 0
	*memmap.PtrUint32(0x5D4594, 1090296) = 0
	*memmap.PtrUint32(0x5D4594, quickHealthItemTypeOffset_6DE898) = 0

	mana := p.PlayerClass() != player.Warrior
	parentIcon, poisonIcon := "WarriorHealthTube", "WarriorPoisonTube"
	floatingFlags := gui.StatusFlags(24)
	if mana {
		newMeterBottle(root, 62, 1, "ManaSlotTT")
		assignMeterPotion(1, quickManaItemTypeOffset_6DEAB0+quickPotionCountAfterType, quickManaItemTypeOffset_6DEAB0, state.bluePotion)
		parentIcon, poisonIcon = "HealthManaTubes", "PoisonTube"
		floatingFlags = 8
	}
	clientPoisonTube = Nox_xxx_gLoadImg(poisonIcon)
	panel := front.GUI.NewWindowRaw(root, 136, 0, 0, 91, 159, nil)
	panel.DrawData().SetBackgroundImage(Nox_xxx_gLoadImg(parentIcon))
	if mana {
		storeGUIWindowReference(&clientTubeMeters[1].win, newMeterTube(panel, 60, 1, "ToolTipMana"))
	} else {
		clientTubeMeters[1].win = nil
	}
	storeGUIWindowReference(&clientTubeMeters[0].win, newMeterTube(panel, 34, 0, "ToolTipHealth"))
	storeGUIWindowReference(&clientTubeMeters[2].win,
		createMeterWindow(nil, floatingFlags, 0, 0, 0, 0, 0, clientMeterFloatingCallbacks, nil, drawClientFloatingMeter, ""))
	if mana {
		storeGUIWindowReference(&clientTubeMeters[3].win,
			createMeterWindow(nil, 8, 0, 0, 0, 0, 1, clientMeterFloatingCallbacks, nil, drawClientFloatingMeter, ""))
		*memmap.PtrUint32(0x5D4594, floatingManaTubeCreatedOffset_6DF3CC) = 1
	} else {
		clientTubeMeters[3].win = nil
	}
	refreshPotionShortcutLabels_472280()
	initClientMeterColors()
	state.barsVisible = uint32(bool2int(noxflags.HasGame(noxflags.GameModeQuest)))
	if state.barsVisible == 0 {
		clientTubeMeters[2].win.SetHidden(true)
		clientTubeMeters[3].win.SetHidden(true)
	}
	return 1
}

func initClientMeterColors() {
	red, darkRed := meterRGB(255, 0, 0), meterRGB(100, 0, 0)
	clientTubeState.healthColor, clientTubeState.healthShadow = red, darkRed
	*memmap.PtrUint32(0x5D4594, 1091964) = meterRGB(0, 255, 0)
	*memmap.PtrUint32(0x5D4594, 1092992) = meterRGB(0, 100, 0)
	health, mana := &clientTubeMeters[0], &clientTubeMeters[1]
	health.color, health.shadow = red, darkRed
	mana.color, mana.shadow = meterRGB(0, 0, 255), meterRGB(0, 0, 100)
	for i := 4; i <= 6; i++ {
		level := int32(255)
		if i == 4 {
			level = 240
		}
		meter := &clientTubeMeters[i]
		meter.color, meter.shadow = meterRGB(level, 0, level), meterRGB(50, 0, 50)
	}
	bubbles := clientTubeBubbles_6DF3D0()
	for i := range bubbles[0] {
		// GAME.EXE 00470BFC and 00470C06 clear the paired active words.
		bubbles[0][i].active = 0
		bubbles[1][i].active = 0
	}
}

func Nox_xxx_cliPrepareGameplay2_4721D0() { rebuildClientMeters() }

func rebuildClientMeters() int32 {
	destroyClientWindow(clientMeterRoot)
	destroyClientWindow(clientTubeMeters[2].win)
	if win := clientTubeMeters[3].win; win != nil {
		destroyClientWindow(win)
	}
	Nox_xxx_guiHealthManaInit_4714E0()
	refreshQuickPotionItems()
	return setClientMeterVisibility_4721A0(Nox_client_getRenderGUI() != 0)
}

type GUIHealthManaState struct {
	Current         uint32
	Maximum         uint32
	PrimaryColor    uint32
	SecondaryColor  uint32
	Poisoned        bool
	MeterX          int
	MeterY          int
	RootX           int
	RootY           int
	PoisonTubeReady bool
}

func Nox_client_guiHealthManaState(index int) (GUIHealthManaState, bool) {
	root := clientMeterRoot
	if root == nil || index < 0 || index >= 2 {
		return GUIHealthManaState{}, false
	}
	meter := &clientTubeMeters[index]
	if meter.win == nil {
		return GUIHealthManaState{}, false
	}
	origin, local := root.GlobalPos(), meter.win.GlobalPos()
	return GUIHealthManaState{
		Current: meter.current, Maximum: meter.maximum,
		PrimaryColor: meter.color, SecondaryColor: meter.shadow,
		Poisoned: clientTubeState.poisoned != 0,
		MeterX:   local.X, MeterY: local.Y, RootX: origin.X, RootY: origin.Y,
		PoisonTubeReady: clientPoisonTube != nil,
	}, true
}
