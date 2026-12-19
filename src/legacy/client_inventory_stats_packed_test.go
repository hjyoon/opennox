package legacy

import (
	"encoding/json"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type inventoryStatRectangle struct {
	At    [4]int
	Color uint32
}

type inventoryStatsPackedTestRender struct {
	inventoryStatsTestRender
	rects     []inventoryStatRectangle
	texts     []inventoryPackedText
	swapWhite bool
}

func (*inventoryStatsPackedTestRender) FontHeight(face font.Face) int {
	if face == nil {
		return 12
	}
	return 10
}

func (*inventoryStatsPackedTestRender) GetStringSizeWrapped(_ font.Face, text string, _ int) image.Point {
	return image.Pt(5*len(text), 12)
}

func (r *inventoryStatsPackedTestRender) DrawRectFilledOpaque(x, y, w, h int, col color.Color) {
	r.DrawRectFilledOpaquePacked(x, y, w, h, noxcolor.ToRGBA5551Color(col).Color32())
}

func (r *inventoryStatsPackedTestRender) DrawRectFilledOpaquePacked(x, y, w, h int, col uint32) {
	r.rects = append(r.rects, inventoryStatRectangle{[4]int{x, y, w, h}, col})
}

func (r *inventoryStatsPackedTestRender) DrawStringWrapped(_ font.Face, text string, rect image.Rectangle) int {
	r.texts = append(r.texts, inventoryPackedText{text, [4]int{rect.Min.X, rect.Min.Y, rect.Dx(), rect.Dy()}, r.data.TextColorPacked()})
	if r.swapWhite && text == "Speed" {
		clientRenderColors.white = 0x01FF03E0
	}
	return 1
}

func TestInventoryStatsPackedColorsAgainstGAMEEXE(t *testing.T) {
	type statsCase struct {
		Point        [2]int
		Class        uint8
		Language     int
		SpeedEffect  float32
		Enchantments uint32
		Items        uint8
		Palette      [12]uint32
		MutateWhite  bool
		Texts        []inventoryPackedText
		Rects        []inventoryStatRectangle
		Ink, Line    uint32
	}
	cases := []statsCase{{
		Point: [2]int{4, 12}, SpeedEffect: -0.0015, Items: 21, MutateWhite: true,
		Palette: [12]uint32{0x001F7FFF, 0x80000000, 0x00221C00, 0x00008000, 0x03E07C00, 0x702002A0,
			0x0218029F, 0x03E003FF, 0x001F8000, 0x80004321, 0x7F000015, 0x8000001F},
		Texts: []inventoryPackedText{
			{"Level 4", [4]int{17, 54, 200, 0}, 0x001F7FFF},
			{"Health", [4]int{17, 93, 200, 0}, 0x001F7FFF},
			{"80/125", [4]int{180, 94, 200, 0}, 0x001F7FFF},
			{"46", [4]int{62, 94, 200, 0}, 0x001F7FFF},
			{"Strength", [4]int{17, 106, 200, 0}, 0x001F7FFF},
			{"70/100", [4]int{180, 107, 200, 0}, 0x001F7FFF},
			{"70", [4]int{62, 107, 200, 0}, 0x001F7FFF},
			{"Speed", [4]int{17, 119, 200, 0}, 0x001F7FFF},
			{"43/100", [4]int{180, 120, 200, 0}, 0x01FF03E0},
			{"43", [4]int{62, 120, 200, 0}, 0x01FF03E0},
			{"Armor", [4]int{17, 145, 0, 0}, 0x001F7FFF},
			{"261/1000", [4]int{47, 145, 0, 0}, 0x001F7FFF},
			{"Weight", [4]int{12, 158, 0, 0}, 0x001F7FFF},
			{"105/42", [4]int{47, 158, 0, 0}, 0x03E07C00},
		},
		Rects: []inventoryStatRectangle{
			{[4]int{15, 27, 200, 200}, 0x80000000},
			{[4]int{77, 93, 90, 12}, 0x00221C00},
			{[4]int{77, 93, 57, 12}, 0x00008000},
			{[4]int{77, 93, 33, 12}, 0x03E07C00},
			{[4]int{77, 106, 90, 12}, 0x001F8000},
			{[4]int{77, 106, 63, 12}, 0x80004321},
			{[4]int{77, 119, 90, 12}, 0x7F000015},
			{[4]int{77, 119, 54, 12}, 0x8000001F},
			{[4]int{116, 119, 15, 12}, 0x702002A0},
		},
		Ink: 0x03E07C00, Line: 0x702002A0,
	}}
	if path := os.Getenv("NOX_ORIGINAL_INVENTORY_STAT_COLORS"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE inventory stats fixture")
		}
	}

	const labels = `,"entries":[
		{"id":"guiinv.c:StatsLevel","vals":[{"str":"Level %d"}]},
		{"id":"guiinv.c:MinMaxFormat","vals":[{"str":"%d/%d"}]},
		{"id":"guiinv.c:StatsHealth","vals":[{"str":"Health"}]},
		{"id":"guiinv.c:StatsMana","vals":[{"str":"Mana"}]},
		{"id":"guiinv.c:StatsStrength","vals":[{"str":"Strength"}]},
		{"id":"guiinv.c:StatsSpeed","vals":[{"str":"Speed"}]},
		{"id":"guiinv.c:StatsArmorLabel","vals":[{"str":"Armor"}]},
		{"id":"guiinv.c:DollWeight","vals":[{"str":"Weight"}]}
	]}`
	dir := t.TempDir()
	textFiles := make(map[int]string)
	for _, lang := range []int{0, 6, 8} {
		number := strconv.Itoa(lang)
		path := filepath.Join(dir, "stats-"+number+".json")
		if err := os.WriteFile(path, []byte(`{"lang":`+number+labels), 0600); err != nil {
			t.Fatal(err)
		}
		textFiles[lang] = path
	}
	sm := strman.New()
	world := server.NewHigh(nil, nil, sm)
	t.Cleanup(world.Close)
	r := noxrender.NewRender(nil, nil)
	t.Cleanup(r.Part.Free)
	loadRenderTestFonts(t, r.GetFonts())
	render := &inventoryStatsPackedTestRender{inventoryStatsTestRender: inventoryStatsTestRender{render: r}}
	*world.Players.ClassStats(player.Warrior) = server.ClassStats{Health: 125, Mana: 100, Speed: 100, Strength: 100}
	*world.Players.ClassStats(player.Wizard) = server.ClassStats{Health: 100, Mana: 104, Speed: 109, Strength: 113}
	*world.Players.ClassStats(player.Conjurer) = server.ClassStats{Health: 106, Mana: 122, Speed: 111, Strength: 117}
	local := &server.Player{Level: 4}
	local.SetStatsCapacity(42)
	local.Info().SetMaxHealth(80)
	local.Info().SetMaxMana(60)
	local.Info().SetStrength(70)
	local.Info().SetSpeedStat(60)

	palette := [...]*uint32{
		&clientRenderColors.white, &clientRenderColors.black, &clientRenderColors.darkRed, &clientRenderColors.lightRed,
		memmap.PtrUint32(0x85B3FC, DefaultRedColorOffset_85B7A8), memmap.PtrUint32(0x85B3FC, defaultDarkBlueColorOffset_85B7AC),
		&clientRenderColors.skyBlue, &clientRenderColors.blue, memmap.PtrUint32(0x85B3FC, DefaultGrayColorOffset_85B7B8),
		memmap.PtrUint32(0x5D4594, defaultLightGrayColorOffset_84EA00), &clientRenderColors.orange, &clientRenderColors.yellow,
	}
	var oldPalette [len(palette)]uint32
	for i, color := range palette {
		oldPalette[i] = *color
	}
	speed := memmap.PtrFloat32(0x5D4594, InventoryStatModifiersOffset_6D7E50)
	enchants := memmap.PtrUint32(0x5D4594, inventoryPlayerEnchantmentsOffset_6D7C20)
	armor := memmap.PtrFloat32(0x5D4594, inventoryArmorFactorOffset_6D7C28)
	integerFormat := memmap.PtrT[[3]uint16](0x587000, inventoryStatIntegerFormatOffset_5A8D40)
	oldSpeed, oldEnchants, oldArmor, oldFormat := *speed, *enchants, *armor, *integerFormat
	oldMeters, oldGrid, oldPlayer, oldFont := *clientTubeMeters, *inventoryGrid, LocalClientPlayer_853BB0(), inventorySmallFont_6D8068
	oldClient, oldServer, oldCoop := GetClient, GetServer, noxflags.GetGame()&noxflags.GameModeCoop
	t.Cleanup(func() {
		for i, color := range palette {
			*color = oldPalette[i]
		}
		*speed, *enchants, *armor, *integerFormat = oldSpeed, oldEnchants, oldArmor, oldFormat
		*clientTubeMeters, *inventoryGrid, inventorySmallFont_6D8068 = oldMeters, oldGrid, oldFont
		SetLocalClientPlayer_853BB0(oldPlayer)
		GetClient, GetServer = oldClient, oldServer
		noxflags.SetGame(oldCoop)
	})
	clear(inventoryGrid[:])
	*armor = 0.261
	*integerFormat = [3]uint16{'%', 'd'}
	inventorySmallFont_6D8068 = r.GetFonts().FontPtrByName(noxfont.SmallName)
	GetClient = func() Client { return inventoryStatsTestClient{render: render} }
	GetServer = func() Server { return clientInformTestServer{core: world} }
	SetLocalClientPlayer_853BB0(local)
	noxflags.UnsetGame(noxflags.GameModeCoop)
	clientTubeMeters[0].current, clientTubeMeters[1].current = 46, 30

	differences, rects, texts, lang := 0, 0, 0, -1
	item := &client.Drawable{Weight: 5}
	for _, tc := range cases {
		if tc.Language != lang {
			if err := sm.ReadJSON(textFiles[tc.Language]); err != nil {
				t.Fatal(err)
			}
			lang = tc.Language
		}
		local.Info().SetPlayerClass(player.Class(tc.Class))
		for i, color := range palette {
			*color = tc.Palette[i]
		}
		*speed, *enchants = tc.SpeedEffect, tc.Enchantments
		*saveInventoryCell(0, 0) = inventoryCell{count: tc.Items, drawable: item}
		render.texts, render.rects, render.swapWhite = render.texts[:0], render.rects[:0], tc.MutateWhite
		drawInventoryStats_463880(tc.Point[0], tc.Point[1])
		rects, texts = rects+len(tc.Rects), texts+len(tc.Texts)
		if slices.Equal(render.rects, tc.Rects) && slices.Equal(render.texts, tc.Texts) &&
			render.data.TextColorPacked() == tc.Ink && render.data.Color2Packed() == tc.Line {
			continue
		}
		differences++
		if differences <= 3 {
			t.Logf("class=%d lang=%d speed=%g enchants=%#x colors=%08x/%08x want %08x/%08x", tc.Class, tc.Language,
				tc.SpeedEffect, tc.Enchantments, render.data.TextColorPacked(), render.data.Color2Packed(), tc.Ink, tc.Line)
			t.Logf("rects got %v want %v\ntexts got %v want %v", render.rects, tc.Rects, render.texts, tc.Texts)
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d inventory stats draws differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("matched %d inventory stats draws, %d rectangles and %d text calls", len(cases), rects, texts)
}
