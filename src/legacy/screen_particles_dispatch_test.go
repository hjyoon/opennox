//go:build cgo

package legacy

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

type screenParticleTestClient struct {
	Client
	core client.Client
}

func (c *screenParticleTestClient) Cli() *client.Client { return &c.core }

func TestScreenParticleDispatchPreservesTraversalAndCEntry(t *testing.T) {
	handles.Init()
	t.Cleanup(handles.Release)
	pool := alloc.NewClass("TestScreenParticleDispatch", unsafe.Sizeof(ScreenParticle{}), 2)
	t.Cleanup(pool.Free)
	oldPool, oldHead, oldTail := screenParticles.pool_699230, screenParticles.head_699234, screenParticles.tail_699238
	oldClient := GetClient
	oldLeft, oldTop := legacyWords.viewportClipLeft_975D38, legacyWords.viewportClipTop_975D34
	oldRight, oldBottom := legacyWords.viewportClipRight_975D20, legacyWords.viewportClipBottom_975D44
	t.Cleanup(func() {
		GetClient = oldClient
		screenParticles.pool_699230, screenParticles.head_699234, screenParticles.tail_699238 = oldPool, oldHead, oldTail
		legacyWords.viewportClipLeft_975D38, legacyWords.viewportClipTop_975D34 = oldLeft, oldTop
		legacyWords.viewportClipRight_975D20, legacyWords.viewportClipBottom_975D44 = oldRight, oldBottom
	})
	screenParticles.pool_699230, screenParticles.head_699234, screenParticles.tail_699238 = pool.UPtr(), nil, nil
	c := &screenParticleTestClient{core: client.Client{GUI: &gui.GUI{}}}
	GetClient = func() Client { return c }
	vp := &noxrender.Viewport{Screen: image.Rect(3, 5, 103, 85), Size: image.Pt(100, 80)}

	cParticle := nox_client_newScreenParticle_431540(0, 0, 4, 0, 0, 0, 1, 1, 1, 0)
	if cParticle == nil || cParticle.draw_fnc != screenParticleDrawCallback_489700 {
		t.Fatal("producer did not install the stock draw address")
	}
	if got := ccall.CallIntPtr2(unsafe.Pointer(cParticle.draw_fnc), vp.C(), unsafe.Pointer(cParticle)); got != 0 || pool.HasActiveObject(unsafe.Pointer(cParticle)) {
		t.Fatalf("public C draw result = %d, particle still active = %t", got, pool.HasActiveObject(unsafe.Pointer(cParticle)))
	}

	first := nox_client_newScreenParticle_431540(0, 0, 4, 0, 0, 0, 1, 1, 1, 0)
	second := nox_client_newScreenParticle_431540(0, 100, 4, 0, 0, 0, 1, 1, 1, 0)
	if first == nil || second == nil || unsafe.Pointer(screenParticles.head_699234) != unsafe.Pointer(second) || second.field_44 != first {
		t.Fatal("producer did not link both particles")
	}
	drawScreenParticles_431720(vp)
	if screenParticles.head_699234 != nil || screenParticles.tail_699238 != nil ||
		pool.HasActiveObject(unsafe.Pointer(first)) || pool.HasActiveObject(unsafe.Pointer(second)) {
		t.Fatal("draw loop did not release both out-of-bounds particles")
	}
	if c.core.GUI.ViewportMarginsDirty_973F78 != 1 || legacyWords.viewportClipLeft_975D38 != 3 || legacyWords.viewportClipTop_975D34 != 5 ||
		legacyWords.viewportClipRight_975D20 != 103 || legacyWords.viewportClipBottom_975D44 != 85 {
		t.Fatal("draw loop did not publish the GUI flag and viewport bounds")
	}
}
