package legacy

import (
	"image"
	"strconv"
	"unsafe"

	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const clientMeterSource = `C:\NoxPost\src\Client\Gui\guimeter.c`

const (
	quickHealthPotionDrawableOffset_6DE88C = 0x6DE88C - 0x5D4594 // PE32 drawable pointer cleared at 00471749.
	potionBottleViewportOffset_6DEED8      = 0x6DEED8 - 0x5D4594 // First viewport word written at 00471527.
	poisonMeterColorOffset_6DEF10          = 0x6DEF10 - 0x5D4594 // Bright green written at 00470B37.
	poisonMeterShadowOffset_6DF314         = 0x6DF314 - 0x5D4594 // Dark green written at 00470B47.
	redPotionTypeOffset_6DFFE0             = 0x6DFFE0 - 0x5D4594 // Guards the type lookups at 00471587.
)

const (
	quickHealthPotionSlot = iota
	quickManaPotionSlot
	quickCurePotionSlot
)

const (
	panelHealthTube = iota
	panelManaTube
	floatingHealthTube
	floatingManaTube
	equippedWeaponTube
	weaponChargesTube
	weaponChargeLabel
)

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
	// GAME.EXE 00471676 stores the meter index in the widget-data word at +0x20.
	*(*uintptr)(unsafe.Pointer(&win.WidgetData)) = uintptr(index)
	return win
}

func newMeterBottle(root *gui.Window, x int32, index int, tooltip string) {
	createMeterWindow(root, gui.StatusEnabled, x, 166, 28, 30, index, clientMeterBottleCallbacks,
		func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
			return gui.RawEventResp(handleClientBottleEvent(win, ev.EventCode()))
		}, drawPotionBottleSlot_471A80, tooltip)
}

func newMeterTube(panel *gui.Window, x int32, index int, tooltip string) *gui.Window {
	return createMeterWindow(panel, gui.StatusEnabled, x, 34, 25, 125, index, clientMeterTubeCallbacks,
		func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
			return gui.RawEventResp(handleClientTubeEvent(ev.EventCode()))
		}, drawClientTube, tooltip)
}

func assignMeterPotion(slot int, typeOffset uintptr, typeID uint32) {
	*memmap.PtrUint16(0x5D4594, typeOffset+quickPotionCountAfterType) = 0
	front := GetClient().Cli()
	if thing := front.Things.TypeByInd(int(int32(typeID))); thing != nil {
		drawable := &quickPotionDrawables[slot]
		front.LinkDrawableThing_44D0C0(drawable, thing.Index())
		drawable.ObjFlags |= 0x40000000
	}
	*memmap.PtrUint32(0x5D4594, typeOffset) = typeID
}

func Nox_xxx_guiHealthManaInit_4714E0() int {
	if LocalClientPlayer_853BB0() == nil {
		return 0
	}
	front := GetClient().Cli()
	state := clientTubeState
	state.labelFont = GetClient().R2().GetFonts().FontPtrByName("small")
	state.poisoned, state.iconPhase, state.iconTicks = 0, 0, 0
	initClientOverlayViewport(potionBottleViewportOffset_6DEED8, ntype.Point32{X: clientDisplayStorageNative.width, Y: clientDisplayStorageNative.height})
	for index := range clientHealthManaImages {
		clientHealthManaImages[index] = Nox_xxx_gLoadImg("HealthMana" + strconv.Itoa(index+1))
	}
	if redPotionType := memmap.PtrUint32(0x5D4594, redPotionTypeOffset_6DFFE0); *redPotionType == 0 {
		*redPotionType = uint32(front.Things.IndByID("RedPotion"))
		state.bluePotionType = uint32(front.Things.IndByID("BluePotion"))
		state.curePotionType = uint32(front.Things.IndByID("CurePoisonPotion"))
		state.redAppleType = uint32(front.Things.IndByID("RedApple"))
		state.meatType = uint32(front.Things.IndByID("Meat"))
	}
	const panelStyle = gui.StatusEnabled | gui.StatusImage
	// GAME.EXE 004715DD reloads the canvas dimensions after loading the images and types.
	width, height := clientDisplayStorageNative.width, clientDisplayStorageNative.height
	root := front.GUI.NewWindowRaw(nil, panelStyle, int(width-91), int(height-201), 91, 201, nil)
	storeGUIWindowReference(&clientMeterRoot, root)
	if root == nil {
		return 0
	}
	root.AnchorToCanvas(gui.CanvasEnd, gui.CanvasEnd)
	root.OnCanvasResize(func(_, size image.Point) { resizeClientOverlayViewport(potionBottleViewportOffset_6DEED8, size) })
	root.DrawData().SetBackgroundImage(clientHealthManaImages[0])
	newMeterBottle(root, 6, quickCurePotionSlot, "CurePoisonSlotTT")
	assignMeterPotion(quickCurePotionSlot, quickCureItemTypeOffset_6DECC8, state.curePotionType)
	newMeterBottle(root, 34, quickHealthPotionSlot, "HealthSlotTT")
	*memmap.PtrUint16(0x5D4594, quickHealthItemTypeOffset_6DE898+quickPotionCountAfterType) = 0
	*memmap.PtrUint32(0x5D4594, quickHealthPotionDrawableOffset_6DE88C) = 0
	*memmap.PtrUint32(0x5D4594, quickHealthItemTypeOffset_6DE898) = 0

	hasMana := LocalClientPlayer_853BB0().PlayerClass() != player.Warrior
	parentIcon, poisonIcon := "WarriorHealthTube", "WarriorPoisonTube"
	floatingHealthFlags := gui.StatusEnabled | gui.StatusHidden
	if hasMana {
		newMeterBottle(root, 62, quickManaPotionSlot, "ManaSlotTT")
		assignMeterPotion(quickManaPotionSlot, quickManaItemTypeOffset_6DEAB0, state.bluePotionType)
		parentIcon, poisonIcon = "HealthManaTubes", "PoisonTube"
		floatingHealthFlags = gui.StatusEnabled
	}
	clientPoisonTube = Nox_xxx_gLoadImg(poisonIcon)
	panel := front.GUI.NewWindowRaw(root, panelStyle, 0, 0, 91, 159, nil)
	panel.DrawData().SetBackgroundImage(Nox_xxx_gLoadImg(parentIcon))
	if hasMana {
		storeGUIWindowReference(&clientTubeMeters[panelManaTube].win, newMeterTube(panel, 60, panelManaTube, "ToolTipMana"))
	} else {
		clientTubeMeters[panelManaTube].win = nil
	}
	storeGUIWindowReference(&clientTubeMeters[panelHealthTube].win, newMeterTube(panel, 34, panelHealthTube, "ToolTipHealth"))
	storeGUIWindowReference(&clientTubeMeters[floatingHealthTube].win,
		createMeterWindow(nil, floatingHealthFlags, 0, 0, 0, 0, panelHealthTube, clientMeterFloatingCallbacks, nil, drawClientFloatingMeter, ""))
	if hasMana {
		storeGUIWindowReference(&clientTubeMeters[floatingManaTube].win,
			createMeterWindow(nil, gui.StatusEnabled, 0, 0, 0, 0, panelManaTube, clientMeterFloatingCallbacks, nil, drawClientFloatingMeter, ""))
		*memmap.PtrUint32(0x5D4594, floatingManaTubeCreatedOffset_6DF3CC) = 1
	} else {
		clientTubeMeters[floatingManaTube].win = nil
	}
	refreshPotionShortcutLabels_472280()
	initClientMeterColors()
	state.barsVisible = uint32(bool2int(noxflags.HasGame(noxflags.GameModeQuest)))
	if state.barsVisible == 0 {
		clientTubeMeters[floatingHealthTube].win.SetHidden(true)
		clientTubeMeters[floatingManaTube].win.SetHidden(true)
	}
	return 1
}

func initClientMeterColors() {
	red, darkRed := meterRGB(255, 0, 0), meterRGB(100, 0, 0)
	clientTubeState.healthColor, clientTubeState.healthShadow = red, darkRed
	*memmap.PtrUint32(0x5D4594, poisonMeterColorOffset_6DEF10) = meterRGB(0, 255, 0)
	*memmap.PtrUint32(0x5D4594, poisonMeterShadowOffset_6DF314) = meterRGB(0, 100, 0)
	health, mana := &clientTubeMeters[panelHealthTube], &clientTubeMeters[panelManaTube]
	health.color, health.shadow = red, darkRed
	mana.color, mana.shadow = meterRGB(0, 0, 255), meterRGB(0, 0, 100)
	for i := equippedWeaponTube; i <= weaponChargeLabel; i++ {
		level := int32(255)
		if i == equippedWeaponTube {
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
