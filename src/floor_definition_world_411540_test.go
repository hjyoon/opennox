//go:build !server

package opennox

import (
	"bytes"
	"encoding/binary"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestFloorArchiveFootstepsUseTheirWorld_411540(t *testing.T) {
	if !runIsolatedClientMapObjectTest(t, "NOX_TEST_FLOOR_DEFINITION_WORLD_CHILD") {
		return
	}
	legacy.InitBlobData()
	previousServer := noxServer
	t.Cleanup(func() { noxServer = previousServer })
	pos := types.Ptf(113, 121)
	newWorld := func() (*Server, *server.Object) {
		t.Helper()
		world := &Server{Server: server.NewHigh(nil, nil, nil)}
		t.Cleanup(world.Close)
		world.Floor.Init()
		t.Cleanup(world.Floor.Free)
		cell := &world.Floor.Columns()[2][2]
		cell.LayerFlags, cell.Lower.TileIndex = 2, 0
		world.Audio.Init(world.Server)
		t.Cleanup(world.Audio.Free)
		cues := []sound.ID{sound.SoundWalkOnWood, sound.SoundRunOnWood, sound.SoundWalkOnWater, sound.SoundRunOnWater}
		data := binary.LittleEndian.AppendUint32(nil, uint32(len(cues)))
		for _, cue := range cues {
			name := cue.String()
			data = append(data, byte(len(name)))
			data = append(data, name...)
			data = append(data, 8, 0, 0, 40, 0, 0, 0, 0, 0, 1, 's', 0)
		}
		if !world.Audio.ReadAUD(luaCompatAudioFile{bytes.NewReader(data)}) {
			t.Fatal("load the footstep event definitions")
		}
		world.Audio.Reset()
		if !world.Objs.InitHigh(1) {
			t.Fatal("initialize footstep objects")
		}
		unit := world.Objs.NewObject(&server.ObjectType{})
		if unit == nil {
			t.Fatal("allocate footstep object")
		}
		unit.WorldPosition = pos
		return world, unit
	}
	first, a := newWorld()
	second, b := newWorld()
	load := func(world *Server, name string, material uint32) {
		t.Helper()
		noxServer = world
		wire := binary.LittleEndian.AppendUint32(nil, 0x464c4f52) // FLOR
		wire = binary.LittleEndian.AppendUint32(wire, 1)
		wire = append(wire, byte(len(name)))
		wire = append(wire, name...)
		wire = append(wire, 255, 0, 255)
		wire = binary.LittleEndian.AppendUint32(wire, material)
		wire = binary.LittleEndian.AppendUint32(wire, 0)
		wire = append(wire, 0, 1, 1, 0, 4)
		data, _ := alloc.CloneSlice(wire)
		file := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
		defer file.Free()
		if err := loadGameDataSections_4154F8(file, make([]byte, 256*1024)); err != nil {
			t.Fatal(err)
		}
	}
	check := func(world *Server, unit *server.Object, walk, run sound.ID) {
		t.Helper()
		world.Audio.Reset()
		world.playPlayerFootstep_4F8460(unit, false)
		world.playPlayerFootstep_4F8460(unit, true)
		var events []sound.ID
		world.Audio.EachEvent(func(ev *server.AudioEvent) { events = append(events, ev.Sound) })
		if want := []sound.ID{run, walk}; !slices.Equal(events, want) {
			t.Errorf("footsteps = %v, want %v", events, want)
		}
	}
	load(first, "Wood", 8)
	check(first, a, sound.SoundWalkOnWood, sound.SoundRunOnWood)
	load(second, "Water", 128)
	check(first, a, sound.SoundWalkOnWood, sound.SoundRunOnWood)
	check(second, b, sound.SoundWalkOnWater, sound.SoundRunOnWater)
}
