package legacy

import (
	"encoding/json"
	"image"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestTeamFlagLabelDrawAgainstGAMEEXE(t *testing.T) {
	const packed = 0x001F7FFF
	type flagLabelCase struct {
		Chat, Enabled, IsFlag, Change bool
		Material                      int32
		Geometry                      [8]int64
		Highlight, Ink                uint32
		Events                        []shopTradeDrawEvent
		Result                        int32
	}
	cases := []flagLabelCase{{
		Chat: true, Enabled: true, IsFlag: true, Change: true, Material: 1,
		Geometry:  [8]int64{19, -11, -85, 412, 22, -40, 9, 0x4F800001},
		Highlight: packed, Ink: packed, Result: 1,
		Events: []shopTradeDrawEvent{{"measure", [4]int{}, "Red 이름", packed}, {"text", [4]int{111, -984}, "New 팀 이름", packed}},
	}}
	if path := os.Getenv("NOX_ORIGINAL_FLAG_LABEL_DRAW"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE team flag label fixture")
		}
	}

	render := newHUDTextTestRender(t)
	front := clientMeterWindowTestClient{render: render}
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	const materialTable = 0x5B2550 - 0x587000
	firstMaterial := memmap.PtrPtr(0x587000, materialTable)
	sentinel := memmap.PtrPtr(0x587000, materialTable+8)
	color := memmap.PtrInt32(0x587000, materialTable+4)
	highlight := ClientHighlightColorPtr_853BAC()
	name, free := alloc.CString("MaterialFixture")
	t.Cleanup(free)
	oldMaterial, oldSentinel, oldColor, oldHighlight := *firstMaterial, *sentinel, *color, *highlight
	oldGame, oldClient, oldServer := noxflags.GetGame(), GetClient, GetServer
	t.Cleanup(func() {
		*firstMaterial, *sentinel, *color, *highlight = oldMaterial, oldSentinel, oldColor, oldHighlight
		noxflags.ResetGame()
		noxflags.SetGame(oldGame)
		GetClient, GetServer = oldClient, oldServer
	})
	*firstMaterial, *sentinel = unsafe.Pointer(name), nil
	GetClient = func() Client { return front }
	GetServer = func() Server { return clientInformTestServer{core: world} }
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeCoopTeam)
	teams := [2]*server.Team{world.Teams.Create(1), world.Teams.Create(2)}
	noxflags.ResetGame()
	drawable := &client.Drawable{}
	differences, events := 0, 0
	for i, tc := range cases {
		noxflags.UnsetGame(noxflags.GameModeChat)
		if tc.Chat {
			noxflags.SetGame(noxflags.GameModeChat)
		}
		teams[0].SetNameAndMode_418800("Red 이름", 0)
		teams[1].SetNameAndMode_418800("Blue", 0)
		drawable.ObjFlags, drawable.ObjClass = 0, 0
		if tc.Enabled {
			drawable.ObjFlags = 0x1000000
		}
		if tc.IsFlag {
			drawable.ObjClass = 0x10000000
			drawable.UnionItem().MaterialModifier = nil
			if tc.Material != 0 {
				drawable.UnionItem().MaterialModifier = unsafe.Pointer(&name)
			}
		}
		geom := tc.Geometry
		view := noxrender.Viewport{
			Screen: image.Rectangle{Min: image.Pt(int(geom[0]), int(geom[1]))},
			World:  image.Rectangle{Min: image.Pt(int(geom[2]), int(geom[3]))},
		}
		drawable.SetPos(image.Pt(int(geom[4]), int(geom[5])))
		drawable.Elevation, drawable.ZSizeMax = uint16(geom[6]), math.Float32frombits(uint32(geom[7]))
		*color, *highlight = tc.Material, tc.Highlight
		render.Data().SetTextColorPacked(0x07770777)
		render.events, render.afterMeasure = nil, nil
		if tc.Change && tc.Material > 0 && int(tc.Material) <= len(teams) {
			render.afterMeasure = func() { teams[tc.Material-1].SetNameAndMode_418800("New 팀 이름", 0) }
		}
		got := drawTeamFlag_4B9500(&view, drawable)
		events += len(tc.Events)
		if got != tc.Result || render.Data().TextColorPacked() != tc.Ink || !slices.Equal(render.events, tc.Events) {
			if differences == 0 {
				t.Logf("case %d: result/ink = %d/%#08x, want %d/%#08x\n got %v\nwant %v",
					i, got, render.Data().TextColorPacked(), tc.Result, tc.Ink, render.events, tc.Events)
			}
			differences++
		}
	}
	if differences != 0 {
		t.Fatalf("%d/%d flag label draws differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("GAME.EXE team flag captions: %d calls and %d draw events", len(cases), events)
}
