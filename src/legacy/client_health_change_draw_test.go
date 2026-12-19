package legacy

import (
	"encoding/json"
	"image"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type healthNumberDrawTestClient struct {
	clientMeterWindowTestClient
	tick uint32
}

func (c *healthNumberDrawTestClient) GetInputSeq() uint { return uint(c.tick) }

func TestHealthNumberDrawAgainstGAMEEXE(t *testing.T) {
	const black, yellow, localDamage, heal = 0x00030400, 0x800003E0, 0x7FFF0000, 0x03E07FFF
	type healthDrawCase struct {
		Layout          [][3]int64
		Geometry        [8]int64
		Frame, Ink      uint32
		Palette         [4]uint32
		Local, Change   bool
		Events          []shopTradeDrawEvent
		Released, Alive []int
	}
	cases := []healthDrawCase{{
		Layout: [][3]int64{{0x1234, -17, 30}}, Geometry: [8]int64{12, 25, 36, 71, 100, 200, 7, 0x414C0000},
		Frame: 2, Palette: [4]uint32{black, yellow, localDamage, heal}, Local: true, Change: true,
		Ink: heal, Alive: []int{0}, Events: []shopTradeDrawEvent{
			{"measure", [4]int{}, "17", 0x07770777},
			{"text", [4]int{70, 74}, "17", black}, {"text", [4]int{70, 76}, "17", black},
			{"text", [4]int{72, 74}, "17", black}, {"text", [4]int{72, 76}, "17", black},
			{"text", [4]int{71, 75}, "17", heal},
		},
	}}
	if path := os.Getenv("NOX_ORIGINAL_HEALTH_DRAW"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE health number fixture")
		}
	}
	render := newHUDTextTestRender(t)
	render.fontHeight = 12
	front := &healthNumberDrawTestClient{clientMeterWindowTestClient: clientMeterWindowTestClient{render: render}}
	display := clientDisplayStorageNative
	local := memmap.PtrPtr(0x852978, 8)
	localInk := memmap.PtrUint32(0x85B3FC, 940)
	healInk := &worldWordStorage.clientHighlightColor_853BAC
	oldClient, oldPalette, oldLocal, oldLocalInk, oldHeal := GetClient, *clientRenderColors, *local, *localInk, *healInk
	oldPool, oldHead, oldFont := display.healthChangeAlloc, display.healthChangeHead, display.healthChangeFont
	t.Cleanup(func() {
		GetClient, *clientRenderColors, *local, *localInk, *healInk = oldClient, oldPalette, oldLocal, oldLocalInk, oldHeal
		display.healthChangeAlloc, display.healthChangeHead, display.healthChangeFont = oldPool, oldHead, oldFont
	})
	GetClient = func() Client { return front }
	display.healthChangeHead = nil
	if Nox_xxx_allocArrayHealthChanges_49A5F0() == 0 {
		t.Fatal("allocating the health number pool failed")
	}
	t.Cleanup(FreeHealthChangeIndicators_49A8C0)
	pool := alloc.AsClass(display.healthChangeAlloc)
	drawable := &client.Drawable{NetCode32: 0x1234}
	differences, events, releaseCount := 0, 0, 0
	for i, tc := range cases {
		resetHealthChanges()
		*local = nil
		if tc.Local {
			*local = drawable.C()
		}
		clientRenderColors.black, clientRenderColors.yellow, *localInk, *healInk =
			tc.Palette[0], tc.Palette[1], tc.Palette[2], tc.Palette[3]
		geom := tc.Geometry
		view := noxrender.Viewport{
			Screen: image.Rectangle{Min: image.Pt(int(geom[0]), int(geom[1]))},
			World:  image.Rectangle{Min: image.Pt(int(geom[2]), int(geom[3]))},
		}
		drawable.SetPos(image.Pt(int(geom[4]), int(geom[5])))
		drawable.Elevation, drawable.ZSizeMax = uint16(geom[6]), math.Float32frombits(uint32(geom[7]))
		nodes := make([]*clientHealthChange, len(tc.Layout))
		var firstVisible *clientHealthChange
		for index := len(tc.Layout) - 1; index >= 0; index-- {
			entry := tc.Layout[index]
			code, delta, age := uint32(entry[0]), int16(entry[1]), uint32(entry[2])
			front.tick = tc.Frame - age
			addHealthChange(code, delta)
			nodes[index] = healthChangeHead()
			if tc.Change && code == drawable.NetCode32 && age <= 30 {
				firstVisible = nodes[index]
			}
		}
		front.tick = tc.Frame
		render.Data().SetTextColorPacked(0x07770777)
		render.events, render.afterMeasure = nil, nil
		if firstVisible != nil {
			render.afterMeasure = func() {
				if firstVisible.delta <= 0 {
					firstVisible.delta = 5
				} else {
					firstVisible.delta = -5
				}
				render.afterMeasure = nil
			}
		}
		DrawHealthChangeIndicators_49A6A0(&view, drawable)
		var alive []int
		var previous *clientHealthChange
		for node := healthChangeHead(); node != nil; node = node.next {
			index := slices.Index(nodes, node)
			if index < 0 || node.prev != previous || len(alive) >= len(nodes) {
				t.Fatalf("case %d: invalid health number list link", i)
			}
			alive, previous = append(alive, index), node
		}
		poolMatches := true
		for index, node := range nodes {
			poolMatches = poolMatches && pool.HasActiveObject(unsafe.Pointer(node)) != slices.Contains(tc.Released, index)
		}
		events, releaseCount = events+len(tc.Events), releaseCount+len(tc.Released)
		if !poolMatches || render.Data().TextColorPacked() != tc.Ink ||
			!slices.Equal(alive, tc.Alive) || !slices.Equal(render.events, tc.Events) {
			if differences == 0 {
				t.Logf("case %d: live nodes=%v pool agrees=%t ink=%#08x, want live=%v ink=%#08x\n got %v\nwant %v",
					i, alive, poolMatches, render.Data().TextColorPacked(), tc.Alive, tc.Ink, render.events, tc.Events)
			}
			differences++
		}
	}
	if differences != 0 {
		t.Fatalf("%d/%d health number draws differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("GAME.EXE health numbers: %d calls, %d draw events and %d releases", len(cases), events, releaseCount)
}
