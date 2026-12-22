package opennox

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client"
)

func TestDurationRayStartMatchesGAMEEXE_49C160(t *testing.T) {
	raw, err := os.ReadFile("testdata/duration_ray_start_49c160_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		GameExeSHA256, Dispatch, Constructor string
		Cases                                []struct {
			Input struct {
				Name, Edit                  string
				Kind, Value                 byte
				Source, Target, Missing     uint16
				Cold, Connected, NoDrawable bool
				Count, Filled               int
			}
			Types          []string
			Lookups        []uint16
			Spawn          [][3]int
			Consumed, Slot int
			Payload        []uint32
		}
	}
	if err := json.Unmarshal(raw, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		reference.Dispatch != "0x00493A1D" || reference.Constructor != "0x0049C160" || len(reference.Cases) != 19 {
		t.Fatal("unexpected original duration ray reference")
	}

	// Type IDs are assigned by the capture in the original cache order.
	typeNames := []string{
		"DynamicLightning", "DynamicChainLightning", "DynamicEnergyBolt", "OrbRay",
		"PlasmaRay", "DrainManaRay", "HealRay", "CharmRay",
		"DrainManaOrb", "HealOrb", "CharmOrb", "HarpoonRope",
	}
	for _, tc := range reference.Cases {
		t.Run(tc.Input.Name, func(t *testing.T) {
			in := tc.Input
			var cache [12]int
			if !in.Cold {
				for i := range cache {
					cache[i] = 101 + i
				}
			}
			packet := [8]byte{0x9e}
			write := func(kind, value byte, source, target uint16) {
				packet[1], packet[2] = kind, value
				binary.LittleEndian.PutUint16(packet[3:5], source)
				binary.LittleEndian.PutUint16(packet[5:7], target)
			}
			write(in.Kind, in.Value, in.Source, in.Target)
			packet[7] = 0x20
			objects := map[uint16]*client.Drawable{
				0x0123: {WorldPosition: image.Pt(10, 20)},
				0x8123: {WorldPosition: image.Pt(-21, 31)},
				0x0246: {WorldPosition: image.Pt(151, -83)},
				0x8246: {WorldPosition: image.Pt(51, 61)},
				0x0357: {WorldPosition: image.Pt(603, 549)},
				0x8357: {WorldPosition: image.Pt(606, 552)},
				0x0468: {WorldPosition: image.Pt(761, 943)},
				0x8468: {WorldPosition: image.Pt(763, 945)},
			}
			var slots [96]clientDurationRay48EA70
			for i := range in.Filled {
				slots[i].drawable = new(client.Drawable)
			}
			claim := new(client.Drawable)
			ray := new(client.Drawable)
			var lookups []uint16
			var names []string
			var positions [][3]int
			connected := func() bool {
				if in.Edit == "connected" {
					write(7, 21, 0x8357, 0x0468)
				}
				return in.Connected
			}
			lookup := func(name string) int {
				names = append(names, name)
				if in.Edit == "cache" && len(names) == 1 {
					write(4, 22, 0x0357, 0x8468)
				}
				idx := slices.Index(typeNames, name)
				if idx < 0 {
					t.Fatalf("unknown object type %q", name)
				}
				return 101 + idx
			}
			byCode := func(code uint16) *client.Drawable {
				lookups = append(lookups, code)
				if in.Edit == "source lookup" && len(lookups) == 1 {
					write(2, 23, 0x8357, 0x0468)
				}
				if code == in.Missing {
					return nil
				}
				drawable := objects[code]
				if drawable == nil {
					t.Fatalf("unexpected drawable code %#x", code)
				}
				return drawable
			}
			spawn := func(typeID int, position image.Point) *client.Drawable {
				positions = append(positions, [3]int{typeID, position.X, position.Y})
				switch in.Edit {
				case "allocate":
					write(2, 24, 0x0357, 0x8468)
				case "claim slot":
					slots[in.Filled].drawable = claim
				}
				if in.NoDrawable {
					return nil
				}
				return ray
			}
			start := func(packet *[7]byte) *client.Drawable {
				return createDurationRay_49C160(packet, &slots, &cache, int32(in.Count), durationRayConstructor49C160{
					lookupType: lookup,
					byCode:     byCode,
					spawn:      spawn,
				})
			}
			hooks := durationRayHooks48EA70{connected: connected, start: start}
			got := handleDurationRayNative48EA70(packet[:], &slots, hooks)
			slot := slices.IndexFunc(slots[:], func(s clientDurationRay48EA70) bool { return s.drawable == ray })
			var payload []uint32
			if slot >= 0 {
				r := ray.UnionRay()
				payload = []uint32{
					uint32(r.UsesNetCodes), binary.LittleEndian.Uint32(r.EffectParameter[:]),
					binary.LittleEndian.Uint32(r.SourceEndpoint[:]), binary.LittleEndian.Uint32(r.TargetEndpoint[:]),
				}
				if uint32(slots[slot].source) != payload[2] || uint32(slots[slot].target) != payload[3] {
					t.Errorf("stop lookup codes differ from stored codes: %+v, payload %v", slots[slot], payload)
				}
			}
			if got != tc.Consumed || packet[7] != 0x20 {
				t.Errorf("consumed %d bytes; want %d and untouched trailing byte", got, tc.Consumed)
			}
			if !slices.Equal(names, tc.Types) {
				t.Errorf("type lookups = %v; want %v", names, tc.Types)
			}
			if !slices.Equal(lookups, tc.Lookups) || !slices.Equal(positions, tc.Spawn) {
				t.Errorf("endpoint lookups/spawns = %v/%v; want %v/%v", lookups, positions, tc.Lookups, tc.Spawn)
			}
			if slot != tc.Slot || !slices.Equal(payload, tc.Payload) {
				t.Errorf("registered slot/payload = %d/%v; want %d/%v", slot, payload, tc.Slot, tc.Payload)
			}
			if in.Edit == "claim slot" && slots[in.Filled].drawable != claim {
				t.Error("overwrote the slot occupied by the allocation callback")
			}
		})
	}
}
