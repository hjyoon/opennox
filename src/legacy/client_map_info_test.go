package legacy

import (
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
	"golang.org/x/image/font"
)

type mapInfoTestDraw struct {
	Text string
	X, Y int
}

type mapInfoTestRenderer struct {
	*roundOverlayTestRender
	draws  []mapInfoTestDraw
	onDraw func(int)
}

func (r *mapInfoTestRenderer) DrawString(_ font.Face, text string, pos image.Point) int {
	r.draws = append(r.draws, mapInfoTestDraw{Text: text, X: pos.X, Y: pos.Y})
	if r.onDraw != nil {
		r.onDraw(len(r.draws))
	}
	return pos.X + len([]rune(text))*7
}

type mapInfoTestClient struct {
	clientMeterWindowTestClient
	view noxrender.Viewport
}

func (c *mapInfoTestClient) Viewport() *noxrender.Viewport { return &c.view }

func loadMapInfoTestStrings(t *testing.T, sm *strman.StringManager, format string) {
	t.Helper()
	document := struct {
		Entries []strman.Entry `json:"entries"`
	}{}
	for _, pair := range [][2]string{
		{"client.c:Warrior", "전사"},
		{"client.c:Wizard", "마법사"},
		{"client.c:Conjurer", "소환술사"},
		{"client.c:PlayerInfo", format},
	} {
		document.Entries = append(document.Entries, strman.Entry{ID: strman.ID(pair[0]), Vals: []strman.Variant{{Str: pair[1]}}})
	}
	data, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "map-info.json")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err = sm.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
}

func TestClientMapInfoReadsCurrentProfileAndBoundsText_436F50(t *testing.T) {
	render := &mapInfoTestRenderer{roundOverlayTestRender: newRoundOverlayTestRender(t)}
	front := &mapInfoTestClient{clientMeterWindowTestClient: clientMeterWindowTestClient{render: render}}
	front.view.Screen.Min = image.Pt(-7, 17)
	sm := strman.New()
	loadMapInfoTestStrings(t, sm, "Level %d %s")
	world := server.NewHigh(nil, nil, sm)
	t.Cleanup(world.Close)

	earlier := &server.Player{Level: 2}
	current := &server.Player{Level: 17}
	current.Info().SetPlayerClass(1)
	drawable := &client.Drawable{WorldPosition: image.Pt(-123, 456)}

	oldClient, oldServer, oldPlayer := GetClient, GetServer, LocalClientPlayer_853BB0()
	local := memmap.PtrPtr(0x852978, localPlayerDrawableOffset_852980)
	mapName := (*[currentMapFilenameBufferBytes_409D88]byte)(currentMapFilenamePtr_409B30())
	roundResult := memmap.PtrT[[roundEndOverlayTextUnits]uint16](0x5D4594, roundEndOverlayTextOffset_69A704)
	const infoUnits = (roundEndOverlayTextOffset_69A704 - clientMapInfoTextOffset_69A604) / 2
	info := memmap.PtrT[[infoUnits]uint16](0x5D4594, clientMapInfoTextOffset_69A604)
	oldDrawable, oldMap, oldRound, oldInfo := *local, *mapName, *roundResult, *info
	oldNoText := noxflags.HasEngine(noxflags.EngineNoTextRendering)
	t.Cleanup(func() {
		GetClient, GetServer = oldClient, oldServer
		SetLocalClientPlayer_853BB0(oldPlayer)
		*local, *mapName, *roundResult, *info = oldDrawable, oldMap, oldRound, oldInfo
		if oldNoText {
			noxflags.SetEngine(noxflags.EngineNoTextRendering)
		}
	})
	noxflags.UnsetEngine(noxflags.EngineNoTextRendering)
	GetClient = func() Client { return front }
	SetLocalClientPlayer_853BB0(earlier)
	*local = drawable.C()
	clear(mapName[:])
	copy(mapName[:], "Arena-\xe9.map")
	localizations := 0
	GetServer = func() Server {
		localizations++
		if localizations == 2 {
			current.Level = 42
		}
		return &clientStringsTestServer{game: world}
	}
	render.onDraw = func(count int) {
		if count == 2 {
			SetLocalClientPlayer_853BB0(current)
		}
	}

	drawClientMapInfoOverlay_436F50()
	want := []mapInfoTestDraw{
		{Text: "Arena-é.map", X: 3, Y: 107},
		{Text: "X:-123\tY:456", X: 3, Y: 116},
		{Text: "Level 17 마법사", X: 3, Y: 125},
	}
	if !slices.Equal(render.draws, want) {
		t.Errorf("map info draws = %+v, want %+v", render.draws, want)
	}

	loadMapInfoTestStrings(t, sm, strings.Repeat("A", infoUnits+12)+"%d %s")
	render.draws, render.onDraw = nil, nil
	roundResult[0] = 0x4567
	drawClientMapInfoOverlay_436F50()
	if len(render.draws) != 3 || render.draws[2].Text != strings.Repeat("A", infoUnits-1) || roundResult[0] != 0x4567 {
		t.Errorf("long map info clobbered the round result or exceeded its own buffer: round=%#x, draws=%+v", roundResult[0], render.draws)
	}

	render.draws = nil
	SetLocalClientPlayer_853BB0(nil)
	if got := drawClientMapInfoOverlay_436F50(); got != int32(uintptr(drawable.C())) || len(render.draws) != 1 {
		t.Errorf("missing profile returned %#x with draws %+v, want the drawable word and map line", got, render.draws)
	}

	render.draws = nil
	SetLocalClientPlayer_853BB0(earlier)
	render.onDraw = func(count int) {
		if count == 2 {
			SetLocalClientPlayer_853BB0(nil)
		}
	}
	wantCoordinateEnd := int32(3 + 7*len("X:-123\tY:456"))
	if got := drawClientMapInfoOverlay_436F50(); got != wantCoordinateEnd || len(render.draws) != 2 {
		t.Errorf("profile removed after coordinates returned %d with draws %+v", got, render.draws)
	}
}
