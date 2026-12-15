package legacy

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

type inventoryStatsTestClient struct {
	Client
	render *inventoryStatsTestRender
}

func (c inventoryStatsTestClient) R2() Render2 { return c.render }

type inventoryStatsTestRender struct {
	Render2
	render *noxrender.NoxRender
	data   noxrender.RenderData
	onRect func(int)
	onText func(string)
}

func (r *inventoryStatsTestRender) Data() *noxrender.RenderData { return &r.data }
func (r *inventoryStatsTestRender) GetFonts() *noxrender.RenderFonts {
	return r.render.GetFonts()
}
func (*inventoryStatsTestRender) FontHeight(font.Face) int { return 12 }
func (*inventoryStatsTestRender) GetStringSizeWrapped(_ font.Face, s string, _ int) image.Point {
	return image.Pt(len(s), 12)
}
func (r *inventoryStatsTestRender) DrawRectFilledOpaque(_, _, width, _ int, _ color.Color) {
	r.onRect(width)
}
func (r *inventoryStatsTestRender) DrawStringWrapped(_ font.Face, s string, _ image.Rectangle) int {
	r.onText(s)
	return 0
}

func TestInventoryStats463880ReadsValuesAtEachDraw(t *testing.T) {
	dir := t.TempDir()
	stringsPath := filepath.Join(dir, "strings.json")
	const labels = `{"lang":0,"entries":[
		{"id":"guiinv.c:StatsLevel","vals":[{"str":"Level %d"}]},
		{"id":"guiinv.c:StatsEXP","vals":[{"str":"Experience %d/%d"}]},
		{"id":"guiinv.c:MinMaxFormat","vals":[{"str":"%d/%d"}]},
		{"id":"guiinv.c:StatsHealth","vals":[{"str":"Health"}]},
		{"id":"guiinv.c:StatsMana","vals":[{"str":"Mana"}]},
		{"id":"guiinv.c:StatsStrength","vals":[{"str":"Strength"}]},
		{"id":"guiinv.c:StatsSpeed","vals":[{"str":"Speed"}]},
		{"id":"guiinv.c:StatsArmorLabel","vals":[{"str":"Armor"}]},
		{"id":"guiinv.c:DollWeight","vals":[{"str":"Weight"}]}
	]}`
	if err := os.WriteFile(stringsPath, []byte(labels), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"default", "large", "number", "small"} {
		if err := os.WriteFile(filepath.Join(dir, name+".ttf"), goregular.TTF, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "gamedata.yml"), []byte("XPTable: [0, 100, 200, 300, 400, 500]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	oldData := datapath.Data()
	datapath.SetData(dir)
	t.Cleanup(func() { datapath.SetData(oldData) })
	sm := strman.New()
	if err := sm.ReadJSON(stringsPath); err != nil {
		t.Fatal(err)
	}
	world := server.NewHigh(nil, nil, sm)
	t.Cleanup(world.Close)
	if err := world.Balance.Read(); err != nil {
		t.Fatal(err)
	}
	handles.InitHigh()
	t.Cleanup(handles.Release)
	render := noxrender.NewRender(nil, nil)
	if err := render.Fonts.Load(0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(render.Fonts.Free)

	local := new(server.Player)
	local.Level = 2
	info := local.Info()
	info.SetPlayerClass(player.Wizard)
	info.SetMaxHealth(80)
	info.SetMaxMana(60)
	info.SetStrength(70)
	info.SetSpeedStat(60)
	caps := world.Players.ClassStats(player.Wizard)
	caps.Health, caps.Mana, caps.Strength, caps.Speed = 100, 100, 100, 100
	world.Players.ClassStats(player.Warrior).Speed = 100
	speedEffect := memmap.PtrUint32(0x5D4594, InventoryStatModifiersOffset_6D7E50)
	enchantments := memmap.PtrUint32(0x5D4594, inventoryPlayerEnchantmentsOffset_6D7C20)
	experience := memmap.PtrUint32(0x5D4594, InventoryExperienceOffset_6D7C24)
	// The game loads the original constants from the data blob on startup.
	integerFormat := memmap.PtrT[[3]uint16](0x587000, inventoryStatIntegerFormatOffset_5A8D40)
	oldFormat := *integerFormat
	oldEffect, oldEnchants, oldXP := *speedEffect, *enchantments, *experience
	oldMeters, oldPlayer := *clientTubeMeters, LocalClientPlayer_853BB0()
	oldClient, oldServer, oldGame := GetClient, GetServer, noxflags.GetGame()
	t.Cleanup(func() {
		*speedEffect, *enchantments, *experience = oldEffect, oldEnchants, oldXP
		*integerFormat = oldFormat
		*clientTubeMeters = oldMeters
		SetLocalClientPlayer_853BB0(oldPlayer)
		GetClient, GetServer = oldClient, oldServer
		noxflags.ResetGame()
		noxflags.SetGame(oldGame)
	})
	*speedEffect, *enchantments, *experience = 0, 0, 17
	*integerFormat = [3]uint16{'%', 'd', 0}
	clientTubeMeters[0].current, clientTubeMeters[1].current = 40, 30
	SetLocalClientPlayer_853BB0(local)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeCoop)

	var widths []int
	var texts []string
	statsRender := &inventoryStatsTestRender{render: render}
	statsRender.onRect = func(width int) {
		widths = append(widths, width)
		switch len(widths) {
		case 4:
			clientTubeMeters[0].current = 25
			caps.Health = 125
		case 7:
			clientTubeMeters[1].current = 42
		}
	}
	statsRender.onText = func(text string) {
		texts = append(texts, text)
		switch text {
		case "Level 2":
			local.Level = 4
		case "Mana":
			info.SetMaxMana(65)
		case "Strength":
			info.SetStrength(80)
		case "80/100":
			info.SetStrength(85)
		case "Speed":
			info.SetSpeedStat(65)
		case "65/100":
			if len(widths) == 11 {
				info.SetSpeedStat(67)
			}
		}
	}
	GetClient = func() Client { return inventoryStatsTestClient{render: statsRender} }
	GetServer = func() Server { return clientInformTestServer{core: world} }
	drawInventoryStats_463880(1, 2)
	wantWidths := []int{200, 90, 72, 36, 90, 54, 27, 90, 63, 90, 54}
	if !slices.Equal(widths, wantWidths) {
		t.Errorf("rectangle widths = %v, want %v", widths, wantWidths)
	}
	wantText := []string{"Level 2", "Experience 17/500", "Health", "80/125", "25", "Mana", "65/100", "42",
		"Strength", "80/100", "85", "Speed", "65/100", "67"}
	if len(texts) < len(wantText) || !slices.Equal(texts[:len(wantText)], wantText) {
		t.Errorf("stat text = %q, want prefix %q", texts, wantText)
	}
}
