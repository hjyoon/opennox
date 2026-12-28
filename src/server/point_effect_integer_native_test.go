package server

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"image"
	"math"
	"os"
	"reflect"
	"strconv"
	"testing"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/v4/effect"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
)

type pointEffectObservedPosition5143F0 struct {
	value types.Pointf
	reads *int
}

func (p *pointEffectObservedPosition5143F0) Pos() types.Pointf {
	*p.reads++
	return p.value
}

func TestPointEffectOriginal5143F0Native(t *testing.T) {
	raw, err := os.ReadFile("testdata/point_effect_integer_5143f0_522ff0.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		OriginalSHA string   `json:"original_sha256"`
		Unchanged   bool     `json:"original_unchanged"`
		Startup     uint32   `json:"actual_startup_control_word"`
		Names       []string `json:"effect_names"`
		Rows        []struct {
			Name   string `json:"name"`
			Effect string `json:"effect"`
			Opcode byte   `json:"opcode"`
			Mode   string `json:"mode"`
			X      string `json:"x_bits"`
			Y      string `json:"y_bits"`
			Send   struct {
				Packet string `json:"packet"`
			} `json:"send"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if !fixture.Unchanged || fixture.OriginalSHA != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || fixture.Startup != 0xe3f || len(fixture.Names) != 15 || len(fixture.Rows) != 1920 {
		t.Fatal("incomplete independent original point-effect observations")
	}
	fromBits := func(value string) float32 {
		t.Helper()
		bits, err := strconv.ParseUint(value, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		return math.Float32frombits(uint32(bits))
	}
	pointBits := func(p types.Pointf) [2]uint32 {
		return [2]uint32{math.Float32bits(p.X), math.Float32bits(p.Y)}
	}
	nl := netlist.New()
	nl.Init()
	t.Cleanup(nl.Free)
	s := &Server{NetList: nl}
	s.Players.list = make([]Player, common.MaxPlayers)
	const index = ntype.PlayerInd(0)
	pl := &s.Players.list[index]
	pl.Active = 1
	pl.PlayerInd = byte(index)
	pl.ViewportHalfWidth = 4096
	pl.ViewportHalfHeight = 4096
	update := &PlayerUpdateData{Player: pl}
	unit := &Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
	pl.PlayerUnit = unit
	if unsafe.Sizeof(uintptr(0)) == 8 {
		for _, ptr := range []unsafe.Pointer{unsafe.Pointer(pl), unsafe.Pointer(unit), unsafe.Pointer(update)} {
			if uintptr(ptr) <= math.MaxUint32 {
				t.Fatalf("native player/unit/update pointer %p is not above UINT32_MAX", ptr)
			}
		}
	}
	selected := 0
	for _, name := range fixture.Names {
		t.Run(name, func(t *testing.T) {
			for _, row := range fixture.Rows {
				if row.Mode != "actual-startup-inherited" || row.Effect != name {
					continue
				}
				selected++
				t.Run(row.Name, func(t *testing.T) {
					position := types.Ptf(fromBits(row.X), fromBits(row.Y))
					unit.WorldPosition = position
					nl.ResetByInd(index, netlist.Kind1)
					reads := 0
					first := &pointEffectObservedPosition5143F0{position, &reads}
					s.NoxScriptNS().Effect(effect.Effect(name), first, nil)
					if reads != 1 || !reflect.DeepEqual(pointBits(unit.WorldPosition), pointBits(position)) || pointBits(first.value) != pointBits(position) {
						t.Fatalf("source reads=%d position=%v", reads, unit.WorldPosition)
					}
					want, err := hex.DecodeString(row.Send.Packet)
					if err != nil || len(want) != 5 || want[0] != row.Opcode {
						t.Fatal("invalid independent original point-effect packet")
					}
					if got := nl.CopyPacketsA(index, netlist.Kind1); !bytes.Equal(got, want) {
						t.Fatalf("actual Effect->packet->view filter->NetList=%x, original=%x", got, want)
					}
				})
			}
		})
	}
	if selected != 480 {
		t.Fatalf("selected startup rows=%d", selected)
	}
}

func TestPointAndRayEffectsUseOriginalFollowViewport(t *testing.T) {
	list := netlist.New()
	list.Init()
	t.Cleanup(list.Free)
	s := &Server{NetList: list}
	s.Players.list = make([]Player, common.MaxPlayers)
	const index = ntype.PlayerInd(13)
	p := &s.Players.list[index]
	p.Active, p.PlayerInd, p.StatusFlags = 1, byte(index), 1
	p.ViewportHalfWidth, p.ViewportHalfHeight = 320, 240
	p.CameraFollowTarget = &Object{WorldPosition: types.Ptf(650, math.Float32frombits(0x447fffff))}
	update := &PlayerUpdateData{Player: p}
	p.PlayerUnit = &Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}

	point := []byte{0xaa, 0xfe, 0x91, 0x01, 0x75}
	bottom := math.Float32frombits(0x44a43fff)
	s.QueuePointFXForVisiblePlayers_523030(types.Ptf(650, bottom), point)
	if got := list.CopyPacketsA(index, netlist.Kind1); len(got) != 0 {
		t.Fatalf("point on the lower edge was queued: %x", got)
	}
	s.QueuePointFXForVisiblePlayers_523030(types.Ptf(650, math.Nextafter32(bottom, 0)), point)
	if got := list.CopyPacketsA(index, netlist.Kind1); !bytes.Equal(got, point) {
		t.Fatalf("point immediately inside the lower edge = %x, want %x", got, point)
	}

	list.ResetByInd(index, netlist.Kind1)
	ray := []byte{0xaa, 1, 2, 3, 4, 5, 6, 7, 8}
	s.QueueRayFXForVisiblePlayers_523340(image.Pt(278, 1314), image.Pt(1022, 1314), ray)
	if got := list.CopyPacketsA(index, netlist.Kind1); len(got) != 0 {
		t.Fatalf("ray below the lower edge was queued: %x", got)
	}
	s.QueueRayFXForVisiblePlayers_523340(image.Pt(278, 1313), image.Pt(1022, 1313), ray)
	if got := list.CopyPacketsA(index, netlist.Kind1); !bytes.Equal(got, ray) {
		t.Fatalf("ray crossing the view = %x, want %x", got, ray)
	}
}

func TestGreenBoltEffectUsesOriginalSignedMidpoint(t *testing.T) {
	list := netlist.New()
	list.Init()
	t.Cleanup(list.Free)
	s := &Server{NetList: list}
	s.Players.list = make([]Player, common.MaxPlayers)
	const index = ntype.PlayerInd(0)
	player := &s.Players.list[index]
	player.Active = 1
	player.ViewportHalfWidth, player.ViewportHalfHeight = 1, 1
	update := &PlayerUpdateData{Player: player}
	// GAME.EXE 00523802 stores this X after a wrapping signed subtraction.
	player.PlayerUnit = &Object{
		ObjClass:      object.ClassPlayer,
		UpdateData:    unsafe.Pointer(update),
		WorldPosition: types.Ptf(math.Float32frombits(0x4effffff), 105.5),
	}

	s.SendGreenBoltFX_523790(image.Pt(math.MaxInt32, 100), image.Pt(math.MinInt32, 111), 10)
	want := []byte{0x98, 0xff, 0xff, 100, 0, 0, 0, 111, 0, 10, 0}
	if got := list.CopyPacketsA(index, netlist.Kind1); !bytes.Equal(got, want) {
		t.Fatalf("Green Bolt sent %x, want %x", got, want)
	}
}
