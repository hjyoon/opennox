package opennox

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func newFireWandTestServer(t *testing.T) *Server {
	t.Helper()
	s := newSpellBalanceTestServer(t, "{}\n")
	s.FreeObjectTypes()
	t.Cleanup(s.FreeObjectTypes)
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:      "Spark",
		Class:     []things.Class{"FIRE"},
		OnUpdate:  &things.ProcFunc{Name: "SparkUpdate"},
		OnCollide: &things.ProcFunc{Name: "SparkCollide"},
	}); err != nil {
		t.Fatal(err)
	}
	if !s.Objs.Init(1) {
		t.Fatal("initialize the spark pool")
	}
	s.Audio.Init(s.Server)
	t.Cleanup(s.Audio.Free)
	mapCleanup := noxflags.GetGame() & noxflags.GameMapCleanup
	noxflags.UnsetGame(mapCleanup)
	t.Cleanup(func() { noxflags.SetGame(mapCleanup) })
	name := sound.SoundCleansingFlameCast.String()
	wire := binary.LittleEndian.AppendUint32(nil, 1)
	wire = append(wire, byte(len(name)))
	wire = append(wire, name...)
	wire = append(wire, 8, 0, 0, 40, 0, 0, 0, 0, 0, 1, 's', 0)
	if !s.Audio.ReadAUD(luaCompatAudioFile{bytes.NewReader(wire)}) {
		t.Fatal("load the fire-wand audio descriptor")
	}
	return s
}

func TestFireWand53F670UsesOriginalRandomStreamAndEffect(t *testing.T) {
	s := newFireWandTestServer(t)
	caster := &server.Object{
		ObjClass: object.ClassMonster, WorldPosition: types.Ptf(342.9858, 848.6401), FacingDirection: 7,
	}
	caster.Shape.SetCircleRadius(11.84)
	for _, tc := range []struct {
		name        string
		frame, last uint32
		wantLast    uint32
		seed        int
		wantLogic   int
		wantSounds  int
		wantEffect  [4]uint32
	}{
		{
			name: "sound at cooldown boundary", frame: 130, last: 100, wantLast: 100, seed: 0, wantLogic: 3,
			wantEffect: [4]uint32{0x43b43dfe, 0x4454eb49, 0x41ae4078, 0x407c2020},
		},
		{
			name: "sound after frame rollover", frame: 15, last: 0xfffffff0, wantLast: 15, seed: 4094, wantLogic: 1, wantSounds: 1,
			wantEffect: [4]uint32{0x43b43dfe, 0x4454eb49, 0x41a504b9, 0x40a1b6f3},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s.Rand.Logic.Reset(tc.seed)
			s.Rand.Other.Reset(333)
			s.SetFrame(tc.frame)
			s.Audio.Reset()
			wand := &server.Object{StateFrame: tc.last}
			if useFireWand_53F670(caster, wand) {
				t.Error("fire wand should keep its original false result")
			}
			spark := s.Objs.Pending
			if spark == nil || spark.ObjNext != nil {
				t.Fatal("fire wand should queue exactly one spark")
			}
			s.Objs.Pending = nil
			defer s.Objs.FreeObject(spark)
			gotEffect := [4]uint32{
				math.Float32bits(spark.WorldPosition.X), math.Float32bits(spark.WorldPosition.Y),
				math.Float32bits(spark.HorizontalVelocity.X), math.Float32bits(spark.HorizontalVelocity.Y),
			}
			if gotEffect != tc.wantEffect {
				t.Errorf("effect = %08x, GAME.EXE = %08x", gotEffect, tc.wantEffect)
			}
			if s.Rand.Logic.Index() != tc.wantLogic || s.Rand.Other.Index() != 333 {
				t.Errorf("random index logic/other = %d/%d, GAME.EXE = %d/333", s.Rand.Logic.Index(), s.Rand.Other.Index(), tc.wantLogic)
			}
			if wand.StateFrame != tc.wantLast {
				t.Errorf("last sound frame = %d, GAME.EXE = %d", wand.StateFrame, tc.wantLast)
			}
			sounds := 0
			s.Audio.EachEvent(func(event *server.AudioEvent) {
				sounds++
				if event.Sound != sound.SoundCleansingFlameCast || event.Obj != caster {
					t.Errorf("audio event = %v on %p, want cleansing flame on %p", event.Sound, event.Obj, caster)
				}
			})
			if sounds != tc.wantSounds {
				t.Errorf("sound events = %d, GAME.EXE = %d", sounds, tc.wantSounds)
			}
		})
	}
}
