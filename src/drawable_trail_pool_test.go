package opennox

import (
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func TestFreeDrawableEffectsSkipsReleasedLink(t *testing.T) {
	handles.Init()
	t.Cleanup(handles.Release)
	if initDrawableEffectPool_495AB0() != 1 {
		t.Fatal("failed to initialize the drawable effect pool")
	}
	t.Cleanup(freeDrawableEffectPool_495AE0)

	pool := drawableEffectPool_6FA430()
	drawable, otherDrawable := &client.Drawable{}, &client.Drawable{}
	effect, otherEffect, released := pool.NewObject(), pool.NewObject(), pool.NewObject()
	legacy.LinkDrawableEffect_495FC0(otherEffect, otherDrawable)
	legacy.LinkDrawableEffect_495FC0(effect, drawable)
	pool.FreeObjectFirst(released)
	effect.NextOnDrawable = released

	(&Client{}).freeDrawableEffects_495B00(drawable)
	if drawable.EffectListHead != nil || pool.HasActiveObject(effect.C()) {
		t.Fatal("the drawable's active effect was not released")
	}
	globalHead := (*client.DrawableFX)(*memmap.PtrPtr(0x5D4594, legacy.DrawableEffectHeadOffset_6FA434))
	if globalHead != otherEffect || otherDrawable.EffectListHead != otherEffect || !pool.HasActiveObject(otherEffect.C()) {
		t.Fatal("releasing the drawable disturbed an unrelated effect")
	}
}
