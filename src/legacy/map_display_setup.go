package legacy

import (
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 004B5CD0 writes the five effect gradients at these PE32 offsets.
const (
	MagicTailGradientOffset_714C88         = uintptr(1312500)
	MagicMissileTailGradientOffset_714D88  = uintptr(1312756)
	effectYellowToRedGradientOffset_714E08 = uintptr(1312884)
	ArrowTailGradientOffset_714E88         = uintptr(1313012)
	WeakArrowTailGradientOffset_714F88     = uintptr(1313268)
)

// GAME.EXE 004B64C0 initializes the shared spark and orb palette.
const (
	effectPaletteStartOffset_715088      = uintptr(1313524)
	effectOrangeColorOffset_71508C       = uintptr(1313528)
	effectCyanColorOffset_71509C         = uintptr(1313544)
	effectBrightCyanColorOffset_7150A0   = uintptr(1313548)
	effectPaleMagentaColorOffset_7150A4  = uintptr(1313552)
	effectAmberColorOffset_7150A8        = uintptr(1313556)
	deathBallSparkGlowColorOffset_7150B4 = uintptr(1313568)
	deathBallSparkCoreColorOffset_7150B8 = uintptr(1313572)
	yellowSparkGlowColorOffset_7150BC    = uintptr(1313576)
	effectGreenColorOffset_7150C0        = uintptr(1313580)
	effectPaleGreenColorOffset_7150C4    = uintptr(1313584)
	effectGrayColorOffset_7150C8         = uintptr(1313588)
	effectWhiteColorOffset_7150CC        = uintptr(1313592)
	effectWarmFadeHighOffset_71510C      = uintptr(1313656)
)

// InitLightningEffects_4BAB30 prepares the lightning palette and resolves the
// spark types in the loading client's thing table. GAME.EXE PE32 offset 0x0BAB30.
func InitLightningEffects_4BAB30(thingIndexByName func(string) int) int32 {
	for _, color := range [...]struct {
		offset  uintptr
		r, g, b int
	}{
		{normalLightningCoreColorOffset_715C04, 255, 255, 255},
		{normalLightningHaloColorOffset_715C1C, 128, 128, 255},
		{normalLightningFirstSideColorOffset_715BDC, 128, 128, 255},
		{normalLightningSecondSideColorOffset_715BE0, 64, 64, 255},
		{lightningPaleBluePaletteColorOffset_715C38, 200, 200, 255},
		{lightningMediumBluePaletteColorOffset_715C34, 128, 128, 255},
		{energyBoltCoreColorOffset_715C24, 255, 255, 255},
		{energyBoltHaloColorOffset_715C08, 255, 255, 0},
		{greenBoltFirstSideColorOffset_715C00, 30, 160, 30},
		{greenBoltSecondSideColorOffset_715BF0, 60, 140, 60},
		{greenBoltCoreColorOffset_715C2C, 40, 225, 40},
		{greenBoltHaloColorOffset_715C14, 150, 220, 150},
	} {
		*memmap.PtrUint32(0x5D4594, color.offset) = game3EffectColor(color.r, color.g, color.b)
	}
	var id int32
	for i, name := range [...]string{"BlueSpark", "YellowSpark", "GreenSpark"} {
		id = int32(thingIndexByName(name))
		*memmap.PtrUint32(0x5D4594, lightningBlueSparkTypeOffset_715C3C+4*uintptr(i)) = uint32(id)
	}
	return id
}

func game3EffectColor(r, g, b int) uint32 {
	// The genuine RGB5551 service consumes the low byte of each component.
	// Undefined upper bytes of old LOBYTE temporaries never affect its result.
	return noxcolor.RGB5551Color(byte(r), byte(g), byte(b)).Color32()
}

func initEffectGradient4B5CD0() int32 {
	var result uint32
	for i := 0; i < 64; i++ {
		intensity := i * 255 / 63
		*memmap.PtrUint32(0x5D4594, MagicTailGradientOffset_714C88+uintptr(4*i)) = game3EffectColor(intensity/3, 3*intensity/5, intensity)
	}
	for i := 0; i < 32; i++ {
		intensity := i * 255 / 32
		*memmap.PtrUint32(0x5D4594, MagicMissileTailGradientOffset_714D88+uintptr(4*i)) = game3EffectColor(intensity, intensity, 0)
		*memmap.PtrUint32(0x5D4594, effectYellowToRedGradientOffset_714E08+uintptr(4*i)) = game3EffectColor(255, -1-intensity, 0)
	}
	for i := 0; i < 64; i++ {
		intensity := i * 255 / 63
		*memmap.PtrUint32(0x5D4594, ArrowTailGradientOffset_714E88+uintptr(4*i)) = game3EffectColor(intensity, intensity, intensity)
	}
	for i := 0; i < 64; i++ {
		result = game3EffectColor(i*255/63, 50, 50)
		*memmap.PtrUint32(0x5D4594, WeakArrowTailGradientOffset_714F88+uintptr(4*i)) = result
	}
	return int32(result)
}

func initEffectPalette4B64C0() int32 {
	colors := [...][3]int{
		{255, 255, 0}, {255, 100, 0}, {255, 255, 0}, {0, 0, 255},
		{0, 200, 255}, {0, 200, 200}, {50, 255, 255}, {255, 0, 255},
		{255, 200, 255}, {255, 200, 0}, {255, 255, 100}, {100, 255, 50},
		{150, 255, 150}, {255, 255, 0}, {0, 220, 0}, {150, 255, 150},
		{200, 200, 200}, {255, 255, 255},
	}
	for i, rgb := range colors {
		color := game3EffectColor(rgb[0], rgb[1], rgb[2])
		switch i {
		case 2:
			legacyWords.effectYellowColor_715090 = legacyUint32(color)
		case 3:
			legacyWords.effectBlueColor_715094 = legacyUint32(color)
		case 4:
			legacyWords.effectLightBlueColor_715098 = legacyUint32(color)
		case 10:
			legacyWords.effectPaleYellowColor_7150B0 = legacyUint32(color)
		default:
			*memmap.PtrUint32(0x5D4594, effectPaletteStartOffset_715088+uintptr(4*i)) = color
		}
	}
	r, g, b := 255, 255, 255
	for i := 0; i < 16; i++ {
		switch {
		case i <= 3:
			b = (765 - 255*i) / 3
		case i <= 7:
			g = (600-200*i)/4 - 1
		default:
			r = (1085-155*i)/9 - 1
		}
		*memmap.PtrUint32(0x5D4594, effectWarmFadeHighOffset_71510C-uintptr(4*i)) = game3EffectColor(r, g, b)
	}
	return initEffectGradient4B5CD0()
}

func InitSentryPalette_4C4FD0() uint32 {
	*memmap.PtrUint32(0x5D4594, sentryRayBeamColorOffset_716FD4) = uint32(game3EffectColor(255, 200, 255))
	*memmap.PtrUint32(0x5D4594, sentryRayEdgeColorOffset_7170D8) = uint32(game3EffectColor(255, 0, 255))
	color := game3EffectColor(100, 40, 100)
	*memmap.PtrUint32(0x5D4594, sentryRayGroundColorOffset_716FD0) = color
	return color
}

const (
	bookTextColorOffset_6D3EF4          = 0x6D3EF4 - 0x5D4594 // 0045AC51 stores the regular page text color.
	bookDisabledEntryColorOffset_6D3EF8 = 0x6D3EF8 - 0x5D4594 // 0045BED5 reads it for a disabled book entry.
)

func InitBookTextColors_45AC40() uint32 {
	*memmap.PtrUint32(0x5D4594, bookTextColorOffset_6D3EF4) = uint32(game3EffectColor(15, 15, 15))
	disabledColor := game3EffectColor(115, 100, 100)
	*memmap.PtrUint32(0x5D4594, bookDisabledEntryColorOffset_6D3EF8) = disabledColor
	return disabledColor
}

func legacyWindowChildByID(win *gui.Window, id int32) *gui.Window {
	if win == nil {
		if GetClient == nil {
			return nil
		}
		c := GetClient()
		if c == nil {
			return nil
		}
		cli := c.Cli()
		if cli == nil || cli.GUI == nil {
			return nil
		}
		win = cli.GUI.Last()
	}
	return win.ChildByID(uint(int(id)))
}

func RefreshQuitMenuColors_445FF0() *gui.Window {
	if w := escapeMenuWindow_69DF34; w != nil {
		w.DrawData().BgColorVal = clientRenderColors.black
	}
	var menuItem *gui.Window
	for itemID := int32(9001); itemID <= 9006; itemID++ {
		menuItem = legacyWindowChildByID(escapeMenuWindow_69DF34, itemID)
		if menuItem != nil {
			menuItem.DrawData().TextColorVal = clientRenderColors.orange
		}
	}
	return menuItem
}

// InitEffectPalette_4B64C0 loads spark, orb, and projectile colors at map startup.
func InitEffectPalette_4B64C0() {
	initEffectPalette4B64C0()
}

func Nox_xxx_tileNFromPoint_411160(p types.Pointf) int {
	return int(tileFromPointInWorld411160(&p, activeFloorWorld()))
}

func FloorTileAtPointInWorld_411160(world *server.Server, p types.Pointf) int {
	return int(tileFromPointInWorld411160(&p, world))
}

type clientRenderPalette struct {
	black      uint32 // PE32 0085B7B4, initialized at 004A94B1.
	white      uint32 // PE32 0083C8C0, initialized at 004A9503.
	darkRed    uint32 // PE32 0084EB10, initialized at 004A9510.
	lightRed   uint32 // PE32 0084C9E4, initialized at 004A9542.
	lightGreen uint32 // PE32 00852990, initialized at 004A9581.
	blue       uint32 // PE32 0085B470, initialized at 004A95AD.
	skyBlue    uint32 // PE32 0085B7D0, initialized at 004A95C3.
	orange     uint32 // PE32 00852984, initialized at 004A95D9.
	yellow     uint32 // PE32 0084C9E0, initialized at 004A95F2.
}

var clientRenderColors, _ = alloc.New(clientRenderPalette{})

// GAME.EXE 0047195B sets this word after creating the floating mana tube.
const floatingManaTubeCreatedOffset_6DF3CC = 0x6DF3CC - 0x5D4594

type clientTubeStorage struct {
	labelFont            unsafe.Pointer // GAME.EXE 006DFFF4.
	barsVisible          uint32         // GAME.EXE 00470AAC stores the floating-tube visibility at 006DFFD0.
	iconPhase, iconTicks uint32
	poisoned             uint32
	normalHealthColor    uint32 // GAME.EXE 006DE880, the unpoisoned fill color.
	normalHealthShadow   uint32 // GAME.EXE 006DE87C, the unpoisoned shadow color.
	bluePotionType       uint32 // GAME.EXE 006DFFE4.
	curePotionType       uint32 // GAME.EXE 006DFFE8.
	redAppleType         uint32 // GAME.EXE 006DFFEC.
	meatType             uint32 // GAME.EXE 006DFFF0.
}

type clientTubeRecord struct {
	win              *gui.Window
	current, maximum uint32
	color, shadow    uint32
}

var clientTubeState, _ = alloc.New(clientTubeStorage{})

// GAME.EXE 00470DF0 and 00470DFF read current and maximum health at
// 006DF344 and 006DF348 in the first tube record.
var clientTubeMeters, _ = alloc.New([7]clientTubeRecord{})

func SetFloatingPlayerTubesVisible_470AA0(visible int32) {
	clientTubeState.barsVisible = uint32(visible)
	if memmap.Uint32(0x5D4594, floatingManaTubeCreatedOffset_6DF3CC) == 0 {
		return
	}
	for _, index := range [...]int{2, 3} {
		if meter := clientTubeMeters[index].win; meter != nil {
			if visible == 0 {
				meter.Hide()
			} else {
				meter.Show()
			}
		}
	}
}
