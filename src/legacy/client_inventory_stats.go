package legacy

import (
	"image"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/player"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	inventoryItemEnchantmentsOffset_6D7C1C   = 0x6D7C1C - 0x5D4594 // GAME.EXE 00467430 reads the equipped-item enchantment byte.
	inventoryPlayerEnchantmentsOffset_6D7C20 = 0x6D7C20 - 0x5D4594 // GAME.EXE 00467414 stores the player's enchantment flags.
	InventoryExperienceOffset_6D7C24         = 0x6D7C24 - 0x5D4594 // GAME.EXE 00467444 stores the inventory experience total.
	inventoryArmorFactorOffset_6D7C28        = 0x6D7C28 - 0x5D4594 // GAME.EXE 00467454 stores the armor factor bits.
	InventoryStatModifiersOffset_6D7E50      = 0x6D7E50 - 0x5D4594 // GAME.EXE 0046747D stores the indexed stat modifier.
	ClientItemLightEnchantment               = 0x08                // GAME.EXE 0045A8A4 checks this bit for the local player's light.

	inventoryStatIntegerFormatOffset_5A8D40 = 0x5A8D40 - 0x587000  // GAME.EXE 00463B61 selects the WCHAR decimal format.
	inventorySpeedEffectScale_5839D0        = float32(0.000001)    // PE32 file offset 0x1839D0.
	inventorySpeedBarToPercent_5839C8       = float32(0.011111111) // PE32 file offset 0x1839C8.
)

func ClientItemEnchantments_467430() byte {
	return memmap.Uint8(0x5D4594, inventoryItemEnchantmentsOffset_6D7C1C)
}

func inventoryLocalizedString(id string) *uint16 {
	return loadLocalizedString(id, `C:\NoxPost\src\Client\Gui\guiinv.c`)
}

// sumInventoryWeight_46425B scans twenty storage rows at the 21-row column
// stride. GAME.EXE PE32 file offset 0x06425B.
func sumInventoryWeight_46425B() int32 {
	var weight int32
	for row := range inventoryRows - 1 {
		for column := range inventoryColumns {
			cell := saveInventoryCell(row, column)
			if cell.count != 0 {
				weight += int32(cell.count) * int32(cell.drawable.Weight)
			}
		}
	}
	return weight
}

func clientInventoryStatText(id string, _ int32, first, second int) string {
	var out [256]uint16
	formatInventoryWideLine(&out, inventoryLocalizedString(id), formatValue{number: int32(first)}, formatValue{number: int32(second)})
	return alloc.GoString16S(out[:])
}

func formatInventoryWideLine(buffer *[256]uint16, format *uint16, values ...formatValue) *uint16 {
	formatWithArgs(&buffer[0], uintptr(len(buffer)), format, formatArguments{values: values})
	buffer[len(buffer)-1] = 0
	return &buffer[0]
}

func clientInventoryStatInt(value float64) int {
	return int(server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(value)))
}

// drawInventoryStats_463880 draws the original stats, armor, and weight panel.
// GAME.EXE PE32 file offset 0x063880.
func drawInventoryStats_463880(left, top int) {
	render := GetClient().R2()
	small := render.GetFonts().AsFont(inventorySmallFont_6D8068)
	lineHeight := render.FontHeight(nil)
	offsetY := clientInventoryStatInt(float64(lineHeight-render.FontHeight(small))*0.5 + 0.5)
	localPlayer := LocalClientPlayer_853BB0()
	if localPlayer == nil {
		return
	}
	x, y := left+11, top+15
	world := GetServer().S()
	class := localPlayer.PlayerClass()
	maximum := *world.Players.ClassStats(class)
	warrior := *world.Players.ClassStats(player.Warrior)
	info := localPlayer.Info()
	var line [256]uint16
	formatNumbers := func(key string, first, second int) *uint16 {
		return formatInventoryWideLine(&line, inventoryLocalizedString(key), formatValue{number: int32(first)}, formatValue{number: int32(second)})
	}
	draw := func(face font.Face, text *uint16, x, y, width int) {
		drawWrappedTextNative_43FAF0(render, face, text, image.Rect(x, y, x+width, y), noxrender.TextPlain)
	}
	textWidth := func(face font.Face, text *uint16) int {
		size, _ := measureWrappedTextNative_43F840(render, face, text, 0, noxrender.TextPlain)
		return size.X
	}
	fill := func(color uint32, x, y, width, height int) {
		c := noxcolor.RGBA5551(color)
		render.Data().SetColor2(c)
		render.DrawRectFilledOpaque(x, y, width, height, c)
	}
	setTextColor := func(color uint32) {
		render.Data().SetTextColor(noxcolor.RGBA5551(color))
	}
	white := Get_nox_color_white_2523948()
	lightRed := memmap.Uint32(0x85B3FC, 940)
	darkBlue := memmap.Uint32(0x85B3FC, 944)
	blue := Get_nox_color_blue_2650684()
	yellow := Get_nox_color_yellow_2589772()
	setTextColor(white)
	fill(Get_nox_color_black_2650656(), x, y, 200, 200)
	x += 2
	y += 2*lineHeight + 3
	level := int(int8(localPlayer.Level)) // GAME.EXE 0046393B sign-extends the level byte.
	draw(nil, formatNumbers("StatsLevel", level, 0), x, y, 200)
	y += lineHeight + 1
	if noxflags.HasGame(noxflags.GameModeCoop) {
		levelTarget := int(int32(int64(world.Balance.FloatInd("XPTable", level+1))))
		xp := int(memmap.Int32(0x5D4594, InventoryExperienceOffset_6D7C24))
		draw(nil, formatNumbers("StatsEXP", xp, levelTarget), x, y, 200)
	}
	y += 2*lineHeight + 2
	barX := x + 60
	bar := func(color uint32, width int) {
		fill(color, barX, y, width, lineHeight)
	}
	barWidth := func(value int32, max float32) int {
		return clientInventoryStatInt(legacycrt.Div53TowardZero(float64(90*value), float64(max)))
	}
	limitText := func(current, max int) {
		text := formatNumbers("MinMaxFormat", current, max)
		draw(small, text, x-textWidth(small, text)+193, y+offsetY, 200)
	}
	currentText := func(current int) {
		format := memmap.PtrUint16(0x587000, inventoryStatIntegerFormatOffset_5A8D40)
		text := formatInventoryWideLine(&line, format, formatValue{number: int32(current)})
		draw(small, text, x+45, y+offsetY, 200)
	}

	draw(nil, inventoryLocalizedString("StatsHealth"), x, y, 200)
	bar(Get_nox_color_violet_2598268(), 90)
	bar(Get_nox_color_red_2589776(), barWidth(int32(info.MaxHealth()), maximum.Health))
	health := int32(clientTubeMeters[0].current)
	bar(lightRed, barWidth(health, maximum.Health))
	limitText(int(int32(info.MaxHealth())), clientInventoryStatInt(float64(maximum.Health)))
	currentText(int(health))
	y += lineHeight + 1

	if class != player.Warrior {
		bar(darkBlue, 90)
		draw(nil, inventoryLocalizedString("StatsMana"), x, y, 200)
		bar(blue, barWidth(int32(info.MaxMana()), maximum.Mana))
		mana := guiBarStateNative(5, 0, 0)
		bar(Get_nox_color_cyan_2649820(), barWidth(mana, maximum.Mana))
		limitText(int(int32(info.MaxMana())), clientInventoryStatInt(float64(maximum.Mana)))
		currentText(int(mana))
		y += lineHeight + 1
	}

	bar(memmap.Uint32(0x85B3FC, 956), 90)
	draw(nil, inventoryLocalizedString("StatsStrength"), x, y, 200)
	strength := int32(info.Strength())
	bar(memmap.Uint32(0x5D4594, 2597996), barWidth(strength, maximum.Strength))
	limitText(int(strength), clientInventoryStatInt(float64(maximum.Strength)))
	currentText(int(strength))
	y += lineHeight + 1

	bar(Get_nox_color_orange_2614256(), 90)
	speed := int32(info.SpeedStat())
	speedBar := legacycrt.Div53TowardZero(float64(90*speed), float64(maximum.Speed))
	speedBarWidth := clientInventoryStatInt(legacycrt.Add53TowardZero(speedBar, 0.5))
	draw(nil, inventoryLocalizedString("StatsSpeed"), x, y, 200)
	bar(yellow, speedBarWidth)
	setTextColor(white)
	speedEffect := memmap.Float32(0x5D4594, InventoryStatModifiersOffset_6D7E50)
	effectScale := float64(warrior.Speed) * float64(inventorySpeedEffectScale_5839D0)
	speedBonus := legacycrt.Float32TowardZero(legacycrt.Div53TowardZero(float64(speedEffect), effectScale))
	playerEnchantments := memmap.Uint32(0x5D4594, inventoryPlayerEnchantmentsOffset_6D7C20)
	scaleSpeedBonus := func(scale float64) {
		total := legacycrt.Add53TowardZero(float64(speedBarWidth), float64(speedBonus))
		total = legacycrt.Mul53TowardZero(total, scale)
		speedBonus = legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(total, -float64(speedBarWidth)))
	}
	if playerEnchantments&(1<<server.ENCHANT_HASTED) != 0 {
		scaleSpeedBonus(1.25)
	}
	if playerEnchantments&(1<<server.ENCHANT_SLOWED) != 0 {
		scaleSpeedBonus(0.5)
	}
	switch {
	case speedBonus > 0:
		delta := min(90-speedBarWidth, clientInventoryStatInt(float64(speedBonus)))
		fill(yellow, barX+speedBarWidth, y, delta, lineHeight)
		setTextColor(blue)
	case speedBonus < 0:
		delta := clientInventoryStatInt(float64(speedBonus))
		fill(darkBlue, barX+speedBarWidth+delta, y, clientInventoryStatInt(float64(-speedBonus)), lineHeight)
	}
	bonusPercent := legacycrt.Float32TowardZero(legacycrt.Mul53TowardZero(float64(speedBonus)*100, float64(inventorySpeedBarToPercent_5839C8)))
	speedWithBonus := legacycrt.Add53TowardZero(legacycrt.Div53TowardZero(float64(speed)*100, float64(warrior.Speed)), float64(bonusPercent))
	speedPercent := clientInventoryStatInt(legacycrt.Add53TowardZero(speedWithBonus, 0.5))
	maxSpeed := clientInventoryStatInt(legacycrt.Div53TowardZero(float64(maximum.Speed)*100, float64(warrior.Speed)))
	limitText(speedPercent, maxSpeed)
	setTextColor(white)
	currentText(speedPercent)

	y += 2*lineHeight + 2
	if lang := world.Strings().Lang(); lang == 6 || lang == 8 {
		x += 39
	}
	setTextColor(white)
	alloc.StrCopyZero16P(line[:], inventoryLocalizedString("StatsArmorLabel"))
	armorLabel := &line[0]
	armorWidth := textWidth(nil, armorLabel)
	draw(nil, armorLabel, x, y, 0)
	valueX := x + armorWidth + 5
	armorFactor := memmap.Float32(0x5D4594, inventoryArmorFactorOffset_6D7C28)
	armor := clientInventoryStatInt(legacycrt.Add53TowardZero(float64(armorFactor)*1000, 0.5))
	draw(nil, formatNumbers("MinMaxFormat", armor, 1000), valueX, y, 0)

	y += lineHeight + 1
	weight := int(sumInventoryWeight_46425B())
	capacity := int(localPlayer.StatsCapacity())
	setTextColor(white)
	labelWidth := textWidth(nil, inventoryLocalizedString("DollWeight"))
	draw(nil, inventoryLocalizedString("DollWeight"), x+armorWidth-labelWidth, y, 0)
	if weight > capacity {
		setTextColor(lightRed)
	}
	draw(nil, formatNumbers("MinMaxFormat", weight, capacity), valueX, y, 0)
}
