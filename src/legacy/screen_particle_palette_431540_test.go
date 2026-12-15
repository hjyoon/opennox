//go:build !server

package legacy

import (
	"testing"
	"time"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/platform"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

type screenParticleAllocationClock struct {
	platform.Platform
	onTick func()
}

func (c screenParticleAllocationClock) Ticks() time.Duration {
	c.onTick()
	return c.Platform.Ticks()
}

func TestScreenParticlePalette431540ReadsBeforeAllocation(t *testing.T) {
	const paletteStart = 0x699208 - 0x5D4594
	palette := memmap.Slice(0x5D4594, paletteStart)[:40]
	previousPalette := append([]byte(nil), palette...)
	previousParticles := *screenParticles
	previousPlatform := platform.Get()
	t.Cleanup(func() {
		platform.Set(previousPlatform)
		*screenParticles = previousParticles
		copy(palette, previousPalette)
	})
	handles.Init()
	t.Cleanup(handles.Release)
	pool := alloc.NewClass("ScreenParticlePalette", unsafe.Sizeof(ScreenParticle{}), 5)
	t.Cleanup(pool.Free)
	screenParticles.pool_699230, screenParticles.head_699234, screenParticles.tail_699238 = pool.UPtr(), nil, nil
	LoadScreenParticlePalette_4313E0()

	// These are the glow/core pairs from the original jump table at 00431660.
	wantRGB := [...][2][3]byte{
		{{128, 128, 255}, {200, 255, 255}},
		{{0, 0, 255}, {50, 150, 255}},
		{{0, 255, 0}, {200, 255, 200}},
		{{255, 255, 0}, {255, 255, 200}},
		{{255, 128, 64}, {255, 200, 100}},
	}
	const changedGlow, changedCore = 0xAABBCCDD, 0x11223344
	clockCalled := false
	platform.Set(screenParticleAllocationClock{Platform: previousPlatform, onTick: func() {
		clockCalled = true
		*memmap.PtrUint32(0x5D4594, 0x699214-0x5D4594) = changedGlow
		*memmap.PtrUint32(0x5D4594, 0x699228-0x5D4594) = changedCore
	}})
	for index, colors := range wantRGB {
		particle := createScreenParticle_431540(int32(index), 10, 20, 0, 0, 1, 2, 3, 2, 1)
		if index == 0 && !clockCalled {
			t.Fatal("pool allocation did not change the palette during the test")
		}
		if particle == nil {
			t.Fatalf("selector %d did not produce a particle", index)
		}
		got := [2]uint32{particle.GlowColor, particle.CoreColor}
		want := [2]uint32{
			noxcolor.RGB5551Color(colors[0][0], colors[0][1], colors[0][2]).Color32(),
			noxcolor.RGB5551Color(colors[1][0], colors[1][1], colors[1][2]).Color32(),
		}
		if got != want {
			t.Fatalf("selector %d glow/core = %#x, want %#x", index, got, want)
		}
	}
	oldest := screenParticles.tail_699238
	if got := createScreenParticle_431540(0, 10, 20, 0, 0, 1, 2, 3, 2, 1); got == nil || got != oldest || got.GlowColor != changedGlow || got.CoreColor != changedCore {
		t.Fatal("recycled particle did not use the current palette and oldest slot")
	}
}
