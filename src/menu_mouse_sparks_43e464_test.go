//go:build !server

package opennox

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/prand"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

type originalMenuSparkStep struct {
	Name           string     `json:"name"`
	State          [4]int32   `json:"state"`
	Mouse          [3]int32   `json:"mouse"`
	RandomIndex    int        `json:"rng"`
	Disabled       uint32     `json:"disabled"`
	MoveOnParticle []int32    `json:"move_on_particle"`
	MoveOnSound    []int32    `json:"move_on_sound"`
	FinalState     [4]int32   `json:"final_state"`
	FinalRandom    int        `json:"final_rng"`
	Particles      int        `json:"particles"`
	Sounds         [][2]int32 `json:"sounds"`
	FirstParticle  [10]int32  `json:"first_particle"`
	LastParticle   [10]int32  `json:"last_particle"`
	EventSHA       string     `json:"event_sha256"`
}

func TestMenuMouseSparksMatchOriginal43E464(t *testing.T) {
	var original struct {
		SHA  string                  `json:"original_sha256"`
		FPCW int                     `json:"original_startup_fpcw"`
		Rows []originalMenuSparkStep `json:"rows"`
	}
	data, err := os.ReadFile("testdata/menu_mouse_sparks_43e464.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.SHA != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		original.FPCW != 0x0e3f || len(original.Rows) == 0 {
		t.Fatal("incorrect original shell spark trace")
	}
	for _, want := range original.Rows {
		t.Run(want.Name, func(t *testing.T) {
			state := menuMouseSparkState{
				clickLatch:   uint32(want.State[0]),
				trailOriginX: want.State[1],
				trailOriginY: want.State[2],
				trailActive:  uint32(want.State[3]),
			}
			random := prand.New(want.RandomIndex)
			mouse := want.Mouse
			cursor := func() image.Point { return image.Pt(int(mouse[0]), int(mouse[1])) }
			var trace []byte
			addEvent := func(kind int32, args []int32) {
				trace = binary.LittleEndian.AppendUint32(trace, uint32(kind))
				for _, arg := range args {
					trace = binary.LittleEndian.AppendUint32(trace, uint32(arg))
				}
			}
			var particles [][10]int32
			spawn := func(spark menuMouseSpark) {
				args := [10]int32{4, int32(spark.position.X), int32(spark.position.Y),
					int32(spark.velocity.X), int32(spark.velocity.Y), 1,
					int32(spark.radius), int32(spark.resizeInterval), 2, 1}
				addEvent(1, args[:])
				particles = append(particles, args)
				if position := want.MoveOnParticle; len(position) != 0 && len(particles) == 1 {
					mouse = [3]int32{position[0], position[1], position[2]}
					state.trailOriginX, state.trailOriginY = position[3], position[4]
				}
			}
			var sounds [][2]int32
			playSound := func(id sound.ID, volume int) {
				args := [2]int32{int32(id), int32(volume)}
				addEvent(2, args[:])
				sounds = append(sounds, args)
				if position := want.MoveOnSound; len(position) != 0 {
					mouse[0], mouse[1] = position[0], position[1]
				}
			}

			if want.Disabled != 0 {
				mappedState := memmap.PtrT[menuMouseSparkState](0x5D4594, menuMouseSparkStateOffset_69BAB4)
				disabled := memmap.PtrUint32(0x5D4594, legacy.MouseSparksDisabledOffset_69BAAC)
				oldState, oldDisabled := *mappedState, *disabled
				t.Cleanup(func() { *mappedState, *disabled = oldState, oldDisabled })
				*mappedState, *disabled = state, want.Disabled
				(&Client{}).emitMenuMouseSparks_43E464()
				state = *mappedState
			} else {
				state.emitTrail_43E48E(cursor, random, spawn)
				state.emitClickBurst_43E5EE(cursor, mouse[2] == 1, random, playSound, spawn)
			}

			result := [4]int32{int32(state.clickLatch), state.trailOriginX, state.trailOriginY, int32(state.trailActive)}
			if result != want.FinalState || random.Index() != want.FinalRandom {
				t.Errorf("state and RNG index = %v/%d, want %v/%d", result, random.Index(), want.FinalState, want.FinalRandom)
			}
			if len(particles) != want.Particles || !slices.Equal(sounds, want.Sounds) {
				t.Fatalf("particles and sounds = %d/%v, want %d/%v", len(particles), sounds, want.Particles, want.Sounds)
			}
			if len(particles) != 0 && (particles[0] != want.FirstParticle || particles[len(particles)-1] != want.LastParticle) {
				t.Errorf("first/last particle = %v/%v, want %v/%v", particles[0], particles[len(particles)-1], want.FirstParticle, want.LastParticle)
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(trace)); got != want.EventSHA {
				t.Errorf("event digest = %s, want %s", got, want.EventSHA)
			}
		})
	}
}
