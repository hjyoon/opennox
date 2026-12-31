package opennox

import (
	"bytes"
	"image"
	"image/color"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

// Native consumers retain opaque keys, not Go object addresses. Replacing
// the owner's active map must not resurrect an old key for a new generation.
func TestParticleSlotEpochNativeResetInvalidatesOldHandle(t *testing.T) {
	handles.InitHigh()
	for _, kind := range []string{"Free", "Init"} {
		t.Run(kind, func(t *testing.T) {
			var owner partFXes
			owner.Init(nil)
			defer owner.Free()
			p := owner.newParticleEffect_4AF990(image.Pt(3, 5), 1, 4, color.White)
			assertParticleRegistration4B01B0(t, &owner, p)
			old := p.handle
			dr, free := alloc.NewHigh(client.Drawable{})
			defer free()
			dr.ParticleEffectHandle = old // explicit stale native consumer input
			before := bytes.Clone(unsafe.Slice((*byte)(unsafe.Pointer(dr)), int(unsafe.Sizeof(*dr))))
			if kind == "Free" {
				owner.Free()
			} else {
				owner.Init(nil)
			}
			fresh := owner.newParticleEffect_4AF990(image.Pt(7, 11), 2, 9, color.White)
			assertParticleRegistration4B01B0(t, &owner, fresh)
			if fresh.handle == old || owner.particleForHandle(old) != nil || owner.particleForHandle(dr.ParticleEffectHandle) != nil {
				t.Fatal("owner reset aliased an old native handle to a newly allocated effect")
			}
			if !bytes.Equal(before, unsafe.Slice((*byte)(unsafe.Pointer(dr)), int(unsafe.Sizeof(*dr)))) {
				t.Fatal("allocator changed the stale native consumer record")
			}
		})
	}
}

func TestParticleSlotExpiryRespectsSpriteOwner(t *testing.T) {
	handles.InitHigh()
	var owner partFXes
	owner.Init(nil)
	defer owner.Free()
	other := owner.newParticleEffect_4AF990(image.Point{}, 1, 10, color.White)
	for _, shared := range []bool{false, true} {
		p := owner.newParticleEffect_4AF990(image.Point{}, 1, 0, color.White)
		handle := p.handle
		sprite := &client.Drawable{ParticleEffectHandle: handle}
		if shared {
			sprite.ParticleEffectHandle = other.handle
		}
		emitter := &particleEmitter{emit: func(*particleEmitter) bool { return true }}
		p.spriteDrawable, p.emitter, p.drawFunc = sprite, emitter, nil
		p.drawAndUpdate_4AFD66()
		if owner.particleForHandle(handle) != nil || emitter.emit != nil {
			t.Fatalf("stale particle or emitter, shared=%v", shared)
		}
		if shared && sprite.ParticleEffectHandle != other.handle || !shared && sprite.ParticleEffectHandle != nil {
			t.Fatalf("wrong sprite owner, shared=%v", shared)
		}
	}
}

func TestParticleSlotEpochNativeInitClearsRawRecord(t *testing.T) {
	handles.InitHigh()
	var owner partFXes
	owner.Init(nil)
	defer owner.Free()
	p := owner.newParticleEffect_4AF990(image.Pt(3, 5), 1, 4, color.White)
	p.horizontalOffset, p.horizontalVelocity, p.horizontalScale = 17, 19, 23
	p.freeParticleEffectSlot_4AFA40()
	owner.Init(nil)
	raw := owner.allocateParticleSlot_4B01B0()
	assertParticleRegistration4B01B0(t, &owner, raw)
	if raw.pos != (image.Point{}) || raw.z != 0 || raw.ticksLeft != 0 || raw.flags != 0 || raw.horizontalOffset != 0 || raw.horizontalVelocity != 0 || raw.horizontalScale != 0 || raw.drawFunc != nil || raw.updateFunc != nil {
		t.Fatal("new arena generation retained old raw record contents")
	}
}
