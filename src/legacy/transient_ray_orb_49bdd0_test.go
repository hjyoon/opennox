package legacy

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/prand"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

type transientRayReferenceClient struct {
	Client
	game        client.Client
	packet      *[9]byte
	random      *prand.Rand
	editAt      int
	editedRoute [4]uint16
	failMask    uint8
	spawns      [][4]int
	drawables   []*client.Drawable
}

func (c *transientRayReferenceClient) Cli() *client.Client { return &c.game }

func (c *transientRayReferenceClient) LoadAndLinkDrawable_45A360(typ int, position image.Point) *client.Drawable {
	attempt := len(c.spawns)
	c.spawns = append(c.spawns, [4]int{typ, position.X, position.Y, c.random.Index()})
	if attempt+1 == c.editAt {
		for index, coordinate := range c.editedRoute {
			binary.LittleEndian.PutUint16(c.packet[1+2*index:], coordinate)
		}
	}
	var drawable *client.Drawable
	if c.failMask&(1<<attempt) == 0 {
		drawable = new(client.Drawable)
		*drawable.UnionVerticalMotion() = client.DrawableUnionVerticalMotion{
			LastUpdateFrame:   0x11223344,
			HeightBits:        0x55667788,
			VerticalSpeedBits: 0x99aabbcc,
			BounceScaleBits:   0xddeeff00,
		}
	}
	c.drawables = append(c.drawables, drawable)
	return drawable
}

func TestTransientRayOrbRoutesMatchGAMEEXE_49BDD0(t *testing.T) {
	raw, err := os.ReadFile("testdata/ray_orb_49bdd0_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		GameExeSHA256, Entry, Orb string
		Cases                     []struct {
			Input struct {
				Name                       string
				Op, FailMask               uint8
				Route, EditedRoute         [4]uint16
				Seed, InitialCount, EditAt int
			}
			Spawns             [][4]int
			Orbs               [][4]uint32
			Ray                []uint32
			FinalCount, Cursor int
		}
	}
	if err := json.Unmarshal(raw, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		reference.Entry != "0x0049BDD0" || reference.Orb != "0x00499490" || len(reference.Cases) != 21 {
		t.Fatal("unexpected original transient ray reference")
	}

	oldClient, oldServer := GetClient, GetServer
	oldRays := transientRays
	countMirror := memmap.PtrUint32(0x5D4594, transientRayCountOffset_712C88)
	oldCount, oldOrbType := *countMirror, legacyWords.orbRayType_712C9C
	t.Cleanup(func() {
		GetClient, GetServer = oldClient, oldServer
		transientRays = oldRays
		*countMirror = oldCount
		legacyWords.orbRayType_712C9C = oldOrbType
	})
	for index := range 9 {
		slot := dynamicLightningTypeOffset_712C90 + uintptr(index)*4
		if slot == orbRayTypeOffset_712C9C {
			legacyWords.orbRayType_712C9C = legacyUint32(101 + index)
			continue
		}
		word := memmap.PtrUint32(0x5D4594, slot)
		old := *word
		t.Cleanup(func() { *word = old })
		*word = uint32(101 + index)
	}

	for _, tc := range reference.Cases {
		t.Run(tc.Input.Name, func(t *testing.T) {
			input := tc.Input
			packet := [9]byte{input.Op}
			for index, coordinate := range input.Route {
				binary.LittleEndian.PutUint16(packet[1+2*index:], coordinate)
			}
			random := prand.New(input.Seed)
			gameClient := &transientRayReferenceClient{
				packet: &packet, random: random, editAt: input.EditAt,
				editedRoute: input.EditedRoute, failMask: input.FailMask,
			}
			gameServer := &travelingOrbTestServer{}
			gameServer.game.Rand.Other = random
			GetClient = func() Client { return gameClient }
			GetServer = func() Server { return gameServer }
			clearTransientRayRegistry_49C4DB()
			transientRays.count_712C88 = input.InitialCount
			*countMirror = uint32(input.InitialCount)

			drawable := spawnTransientRayFromPacket_49BDD0(&packet)
			if !slices.Equal(gameClient.spawns, tc.Spawns) || random.Index() != tc.Cursor {
				t.Errorf("spawn calls %v and RNG cursor %d, want %v and %d", gameClient.spawns, random.Index(), tc.Spawns, tc.Cursor)
			}
			if transientRays.count_712C88 != tc.FinalCount || *countMirror != uint32(tc.FinalCount) {
				t.Fatalf("registry count %d/%d, want %d", transientRays.count_712C88, *countMirror, tc.FinalCount)
			}

			var orbs [][4]uint32
			for orb := gameClient.game.Objs.EvictableTail_6D3DCC; orb != nil; orb = orb.PreviousEvictableDrawable {
				attempt := slices.Index(gameClient.drawables, orb)
				state := orb.UnionGlowOrb()
				orbs = append(orbs, [4]uint32{uint32(attempt), state.DestinationXY, state.TravelSpeedWord, state.RadiusAndFade})
				if len(orbs) > len(gameClient.spawns) {
					t.Fatalf("evictable list did not terminate: %v", orbs)
				}
			}
			if !slices.Equal(orbs, tc.Orbs) {
				t.Errorf("linked orbs = %x, want %x", orbs, tc.Orbs)
			}

			var ray []uint32
			if drawable != nil {
				if drawable != transientRays.drawables_712988[input.InitialCount] {
					t.Fatal("returned drawable was not registered")
				}
				state := drawable.UnionRay()
				ray = []uint32{
					uint32(slices.Index(gameClient.drawables, drawable)), uint32(state.UsesNetCodes),
					binary.LittleEndian.Uint32(state.EffectParameter[:]), binary.LittleEndian.Uint32(state.SourceEndpoint[:]),
					binary.LittleEndian.Uint32(state.TargetEndpoint[:]),
				}
			}
			if !slices.Equal(ray, tc.Ray) {
				t.Errorf("registered ray = %x, want %x", ray, tc.Ray)
			}
		})
	}
}
