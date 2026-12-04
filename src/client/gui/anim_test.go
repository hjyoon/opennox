package gui

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestAnimationDispatchKeepsSignedResultAndCachedCallback(t *testing.T) {
	g := New(nil)
	defer g.alloc.Free()
	win := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 100, 100, nil)
	defer setExt(win, nil)
	savedState := AnimGlobalState()
	defer SetAnimGlobalState(savedState)

	keys, release := alloc.New([2]byte{})
	defer release()
	next, done := unsafe.Pointer(&keys[0]), unsafe.Pointer(&keys[1])
	defer delete(animationProcs, next)
	defer delete(animationProcs, done)

	anim := NewAnim(win, image.Point{}, image.Pt(4, 6), image.Point{}, image.Pt(4, 6))
	defer func() { anim.Free() }()
	anim.SlideOutStartCallback, anim.AfterSlideOutCallback, anim.SlideOutDoneCallback = next, next, done
	RegisterAnimationProcC(next, func() int32 { return -2 })
	if got := anim.StartSlideOut(); got != -2 {
		t.Fatalf("signed callback returned %d, want -2", got)
	}

	var result int
	RegisterAnimationProcC(done, func() int32 {
		if anim.State() != AnimOutDone || AnimGlobalState() != AnimOutDone || win.Offs() != image.Pt(4, 6) {
			t.Fatal("completion callback ran before the final position and state were stored")
		}
		saved := anim.AfterSlideOutCallback
		anim.Free()
		anim = nil
		result = CallAnimationProc(saved)
		return 0
	})
	win.SetPos(image.Point{})
	anim.SetState(AnimOut)
	AnimTick()
	if anim != nil || result != -2 {
		t.Fatalf("completion did not free the record and dispatch its cached callback: %p, %d", anim, result)
	}
}
