package server

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/sound"
)

type materialSoundOriginal532930 struct {
	OriginalSHA256 string
	Targets        []uint16
	Sources        []uint16
	Impact         [][]sound.ID
	Breakable      [][2]uint16
	Units          []struct {
		Name                           string
		TargetMaterial, SourceMaterial uint16
		Class                          object.Class
		Holder, Target, Source         bool
		Health                         *uint16
		DamageType                     int32
		Sound                          sound.ID
	}
}

func loadMaterialSoundOriginal532930(t *testing.T) materialSoundOriginal532930 {
	t.Helper()
	var original materialSoundOriginal532930
	data, err := os.ReadFile("testdata/material_impact_original_532930.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.OriginalSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(original.Targets) != 9 || len(original.Sources) != 7 || len(original.Impact) != len(original.Targets) ||
		len(original.Breakable) != 6 || len(original.Units) != 40 {
		t.Fatal("incomplete original material sound observations")
	}
	return original
}

func takeMaterialSound532930(t *testing.T, audio *serverAudio, emitter *Object) sound.ID {
	t.Helper()
	switch len(audio.delayedObj) {
	case 0:
		return sound.SoundNone
	case 1:
		event := audio.delayedObj[0]
		clear(audio.delayedObj)
		audio.delayedObj = audio.delayedObj[:0]
		if event.ID == sound.SoundNone || event.Obj != emitter || event.Kind != 0 || event.Code != 0 {
			t.Fatalf("wrong object audio arguments: %+v, want emitter %p and zero kind and code", event, emitter)
		}
		return event.ID
	default:
		t.Fatalf("submitted %d audio events, want at most one", len(audio.delayedObj))
		return sound.SoundNone
	}
}

// Compare the submission at 00501960. The original selector handles each
// complete 16-bit material value, including combined and unrecognized flags.
func TestMaterialImpactOriginal532930(t *testing.T) {
	original := loadMaterialSoundOriginal532930(t)
	s := new(Server)
	emitter := &Object{}
	matrix := make(map[uint16]map[uint16]sound.ID, len(original.Targets))
	for i, target := range original.Targets {
		row := original.Impact[i]
		if len(row) != len(original.Sources) {
			t.Fatalf("original material %x has an incomplete source row", target)
		}
		sounds := make(map[uint16]sound.ID, len(row))
		for j, source := range original.Sources {
			sounds[source] = row[j]
		}
		matrix[target] = sounds
		for value := range 1 << 16 {
			source := uint16(value)
			s.PlayMaterialImpact_532930(emitter, target, source)
			if got, want := takeMaterialSound532930(t, &s.Audio, emitter), sounds[source]; got != want {
				t.Fatalf("impact target=%#x source=%#x: got %d, original %d", target, source, got, want)
			}
		}
	}
	for value := range 1 << 16 {
		target, source := uint16(value), original.Sources[0]
		s.PlayMaterialImpact_532930(emitter, target, source)
		if got, want := takeMaterialSound532930(t, &s.Audio, emitter), matrix[target][source]; got != want {
			t.Fatalf("impact target=%#x source=%#x: got %d, original %d", target, source, got, want)
		}
	}

	for _, target := range append(original.Targets, 0, 3, 128, 256, 512, 2048, 4096, 16384, 65535) {
		for _, source := range append(original.Sources, 0, 3, 64, 1024, 65535) {
			emitter.Material = source
			if got := s.PlaySolidWallHit_532FE0(target, emitter); got != 1 {
				t.Fatalf("solid wall emitted result %d, original 1", got)
			}
			if got, want := takeMaterialSound532930(t, &s.Audio, emitter), matrix[target][source]; got != want {
				t.Fatalf("solid wall target=%#x source=%#x: got %d, original %d", target, source, got, want)
			}
		}
		if s.PlaySolidWallHit_532FE0(target, nil) != 1 || takeMaterialSound532930(t, &s.Audio, nil) != sound.SoundNone ||
			s.PlayBreakableWallHit_533010(target, nil) != 1 || takeMaterialSound532930(t, &s.Audio, nil) != sound.SoundNone {
			t.Fatalf("wall material %#x submitted a hit without an emitter", target)
		}
	}

	breakable := make(map[uint16]sound.ID, len(original.Breakable))
	for _, pair := range original.Breakable {
		breakable[pair[0]] = sound.ID(pair[1])
	}
	for value := range 1 << 16 {
		material := uint16(value)
		if result := s.PlayBreakableWallHit_533010(material, emitter); result != 1 {
			t.Fatalf("breakable wall emitted result %d, original 1", result)
		}
		if got, want := takeMaterialSound532930(t, &s.Audio, emitter), breakable[material]; got != want {
			t.Fatalf("breakable wall material=%#x: got %d, original %d", material, got, want)
		}
	}
}

func TestDefaultMaterialDamageSoundOriginal532E20(t *testing.T) {
	original := loadMaterialSoundOriginal532930(t)
	s := New(nil, nil, strman.New())
	t.Cleanup(s.Close)
	for _, sample := range original.Units {
		t.Run(sample.Name, func(t *testing.T) {
			var target, source *Object
			if sample.Source {
				source = &Object{Material: sample.SourceMaterial}
			}
			if sample.Target {
				target = &Object{
					serverHandle: s.handle,
					ObjClass:     sample.Class,
					Material:     sample.TargetMaterial,
					DamageType:   uint32(sample.DamageType),
				}
				if sample.Health != nil {
					target.HealthData = &HealthData{Max: *sample.Health}
				}
				if sample.Holder {
					target.InvHolder = source
				}
			}
			if result := Nox_xxx_soundDefaultDamageSound_532E20(target, source); result != 1 {
				t.Fatalf("default damage sound returned %d, original 1", result)
			}
			if got := takeMaterialSound532930(t, &s.Audio, target); got != sample.Sound {
				t.Fatalf("submitted sound %d, original %d", got, sample.Sound)
			}
		})
	}
}
