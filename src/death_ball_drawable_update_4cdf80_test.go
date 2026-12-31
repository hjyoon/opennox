package opennox

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
)

func TestUpdateDeathBallCharge4CE0C0HighAddress(t *testing.T) {
	source := &client.Drawable{WorldPosition: image.Pt(65530, 65534)}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(source)) <= uintptr(^uint32(0)) {
		t.Skipf("allocator returned a low address: %p", source)
	}
	spawned, activated, randomCalls := 0, 0, 0
	hooks := projectileSparkRuntime{
		projectileTrailRuntime: projectileTrailRuntime{
			typeID: func(name string) int {
				if name != "CharmOrb" {
					t.Fatalf("type name = %q", name)
				}
				return 93
			},
			spawn: func(typ int, pos image.Point) *client.Drawable {
				spawned++
				if typ != 93 || pos != image.Pt(31, 65527) {
					t.Fatalf("orb %d = type %d, pos %v", spawned, typ, pos)
				}
				return &client.Drawable{WorldPosition: pos}
			},
			activate: func(orb *client.Drawable) {
				activated++
				effect := orb.UnionGlowOrb()
				if effect.DestinationXY != 0xfffefffa || effect.TravelSpeedWord != 0x08000000 || effect.RadiusAndFade != 4 {
					t.Fatalf("orb %d union = (%#x, %#x, %#x)", activated,
						effect.DestinationXY, effect.TravelSpeedWord, effect.RadiusAndFade)
				}
			},
		},
		random: func(min, max int) int {
			randomCalls++
			switch {
			case min == 0 && max == 255:
				return 0
			case min == 2 && max == 8:
				return 2
			case min == 0 && max == 100:
				return 0
			case min == 6 && max == 10:
				return 8
			case min == -20 && max == 20:
				if randomCalls%7 == 5 {
					return -7 // Y offset is sampled before X.
				}
				return 5
			case min == 3 && max == 10:
				return 4
			default:
				t.Fatalf("unexpected random range (%d, %d)", min, max)
				return 0
			}
		},
	}
	if got := updateDeathBallCharge4CE0C0(source, new(int), hooks); got != 1 {
		t.Fatalf("update = %d, want 1", got)
	}
	if spawned != 10 || activated != 10 || randomCalls != 70 {
		t.Fatalf("spawned=%d activated=%d random calls=%d", spawned, activated, randomCalls)
	}
}

func TestUpdateDeathBallSparks4CDF80HighAddress(t *testing.T) {
	source := &client.Drawable{WorldPosition: image.Pt(1551, 987)}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(source)) <= uintptr(^uint32(0)) {
		t.Skipf("allocator returned a low address: %p", source)
	}
	spawned, activated, frames := 0, 0, 0
	hooks := projectileSparkRuntime{
		projectileTrailRuntime: projectileTrailRuntime{
			typeID: func(name string) int {
				if name != "DeathBallSpark" {
					t.Fatalf("type name = %q", name)
				}
				return 94
			},
			spawn: func(typ int, pos image.Point) *client.Drawable {
				spawned++
				if typ != 94 || pos != source.WorldPosition {
					t.Fatalf("spark %d = type %d, pos %v", spawned, typ, pos)
				}
				if spawned == 2 {
					return nil
				}
				return &client.Drawable{WorldPosition: pos}
			},
			activate: func(spark *client.Drawable) {
				activated++
				effect := spark.UnionSpark()
				wantFrame := uint32(500 + 2*(activated-1))
				if effect.PositionXFixed12 != uint32(source.WorldPosition.X)<<12 ||
					effect.PositionYFixed12 != uint32(source.WorldPosition.Y)<<12 ||
					effect.Speed != 1500 || effect.StartFrame != wantFrame+1 ||
					effect.ExpireFrame != wantFrame+25 || spark.AngleOrIdleState != 41 ||
					spark.Elevation != 22 || spark.VerticalSpeed != 3 {
					t.Fatalf("spark %d is not initialized: %+v, %+v", activated, spark, effect)
				}
			},
		},
		random: func(min, max int) int {
			switch {
			case min == 0 && max == 255:
				return 41
			case min == 1000 && max == 3000:
				return 1500
			case min == 10 && max == 40:
				return 25
			case min == 0 && max == 4:
				return 3
			default:
				t.Fatalf("unexpected random range (%d, %d)", min, max)
				return 0
			}
		},
		frame: func() uint32 {
			frame := uint32(500 + frames)
			frames++
			return frame
		},
	}
	if got := updateDeathBallSparks4CDF80(source, 3, new(int), hooks); got != 1 {
		t.Fatalf("update = %d, want 1", got)
	}
	if spawned != 3 || activated != 2 || frames != 4 {
		t.Fatalf("spawned=%d activated=%d frames=%d", spawned, activated, frames)
	}
}

func TestLinearOrbStep4CA650HighAddress(t *testing.T) {
	orb := &client.Drawable{WorldPosition: image.Pt(120, 100)}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(orb)) <= uintptr(^uint32(0)) {
		t.Skipf("allocator returned a low address: %p", orb)
	}
	orb.UnionGlowOrb().DestinationXY = 100 | 100<<16
	orb.UnionGlowOrb().TravelSpeedWord = 8 << 24
	if next, done := linearOrbStep4CA650(orb); next != image.Pt(113, 100) || done {
		t.Fatalf("first step = %v, done %v", next, done)
	}
	orb.WorldPosition = image.Pt(109, 100)
	if _, done := linearOrbStep4CA650(orb); !done {
		t.Fatal("orb within 10 pixels was not removed")
	}
	orb.WorldPosition = image.Pt(111, 100)
	orb.UnionGlowOrb().TravelSpeedWord = 20 << 24
	if next, done := linearOrbStep4CA650(orb); next.X >= 100 || !done {
		t.Fatalf("overshoot = %v, done %v", next, done)
	}
}

func TestDrawableUpdateRejectsUnknownLegacyCallbacks(t *testing.T) {
	marker := new(byte)
	dr := &client.Drawable{
		ClientUpdateFuncPtr:          unsafe.Pointer(marker),
		SecondaryClientUpdateFuncPtr: unsafe.Pointer(marker),
	}
	c := new(Client)

	if got := c.callDrawableUpdate49BD70(nil, dr); got != 1 {
		t.Fatalf("unknown primary update = %d, want 1", got)
	}
	// The secondary dispatcher must also ignore unknown native callbacks.
	// This call is primarily a regression assertion that it does not enter C.
	c.callDrawableSecondaryUpdate49BD70(nil, dr)

	// An unrecognized primary must not suppress a registered secondary or
	// stop the walk before the next drawable.
	if noxflags.HasGame(noxflags.GamePause) {
		noxflags.UnsetGame(noxflags.GamePause)
		t.Cleanup(func() { noxflags.SetGame(noxflags.GamePause) })
	}
	c.Client = new(client.Client)
	next := &client.Drawable{}
	for _, particle := range []*client.Drawable{next, dr} {
		particle.SecondaryClientUpdateFuncPtr = legacy.CloudParticleRiseCallback_4CE340()
		particle.UnionCloudParticle().RiseStepWord = 3
		c.Objs.LinkUpdatingDrawable_49BC80(particle)
	}
	c.updateClientDrawables_49BD70(nil)
	if dr.Elevation != 3 || next.Elevation != 3 {
		t.Fatalf("secondary callback elevations = %d, %d, want 3, 3", dr.Elevation, next.Elevation)
	}
}
