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
	pool := alloc.NewClass("TestScreenParticleDispatch", unsafe.Sizeof(Nox_screenParticle{}), 2)
	t.Cleanup(pool.Free)
	oldPool, oldHead, oldTail := legacyPointers.screenParticleAllocator, legacyPointers.screenParticleHead, legacyPointers.screenParticleTail
	oldClient := GetClient
	oldLeft, oldTop := legacyWords.dword_5d4594_3807140, legacyWords.dword_5d4594_3807136
	oldRight, oldBottom := legacyWords.dword_5d4594_3807116, legacyWords.dword_5d4594_3807152
	t.Cleanup(func() {
		GetClient = oldClient
		legacyPointers.screenParticleAllocator, legacyPointers.screenParticleHead, legacyPointers.screenParticleTail = oldPool, oldHead, oldTail
		legacyWords.dword_5d4594_3807140, legacyWords.dword_5d4594_3807136 = oldLeft, oldTop
		legacyWords.dword_5d4594_3807116, legacyWords.dword_5d4594_3807152 = oldRight, oldBottom
	})
	legacyPointers.screenParticleAllocator, legacyPointers.screenParticleHead, legacyPointers.screenParticleTail = pool.UPtr(), nil, nil
	c := &screenParticleTestClient{core: client.Client{GUI: &gui.GUI{}}}
	GetClient = func() Client { return c }
	vp := &noxrender.Viewport{Screen: image.Rect(3, 5, 103, 85), Size: image.Pt(100, 80)}

	cParticle := nox_client_newScreenParticle_431540(0, 0, 4, 0, 0, 0, 1, 1, 1, 0)
	if cParticle == nil || cParticle.draw_fnc != screenParticleDrawCallback {
		t.Fatal("producer did not install the stock draw address")
	}
	if got := ccall.CallIntPtr2(unsafe.Pointer(cParticle.draw_fnc), vp.C(), unsafe.Pointer(cParticle)); got != 0 || pool.HasActiveObject(unsafe.Pointer(cParticle)) {
		t.Fatalf("public C draw result = %d, particle still active = %t", got, pool.HasActiveObject(unsafe.Pointer(cParticle)))
	}

	first := nox_client_newScreenParticle_431540(0, 0, 4, 0, 0, 0, 1, 1, 1, 0)
	second := nox_client_newScreenParticle_431540(0, 100, 4, 0, 0, 0, 1, 1, 1, 0)
	if first == nil || second == nil || legacyPointers.screenParticleHead != second || second.field_44 != first {
		t.Fatal("producer did not link both particles")
	}
	drawScreenParticles(vp)
	if legacyPointers.screenParticleHead != nil || legacyPointers.screenParticleTail != nil ||
		pool.HasActiveObject(unsafe.Pointer(first)) || pool.HasActiveObject(unsafe.Pointer(second)) {
		t.Fatal("draw loop did not release both out-of-bounds particles")
	}
	if c.core.GUI.ValYYY != 1 || legacyWords.dword_5d4594_3807140 != 3 || legacyWords.dword_5d4594_3807136 != 5 ||
		legacyWords.dword_5d4594_3807116 != 103 || legacyWords.dword_5d4594_3807152 != 85 {
		t.Fatal("draw loop did not publish the GUI flag and viewport bounds")
	}
}
