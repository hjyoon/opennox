package gui

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	AnimSpeed = 1

	animList                  *Anim
	menuAnimationState_69B5F8 AnimState
	animationProcs            = make(map[unsafe.Pointer]func() int32)
	animDoneOut               = make(map[*Anim]func())
)

// RegisterAnimationProcC associates a legacy signed-int animation callback
// address with its Go implementation.
func RegisterAnimationProcC(addr unsafe.Pointer, proc func() int32) {
	animationProcs[addr] = proc
}

// CallAnimationProc invokes a callback whose address was stored in an
// animation record. The address can outlive the animation itself.
func CallAnimationProc(addr unsafe.Pointer) int {
	if proc := animationProcs[addr]; proc != nil {
		return int(proc())
	}
	return callForeignAnimationProc(addr)
}

func SetAnimGlobalState(st AnimState) {
	menuAnimationState_69B5F8 = st
}

func AnimGlobalState() AnimState {
	return menuAnimationState_69B5F8
}

type AnimState int

const (
	AnimInDone  = AnimState(0)
	AnimOutDone = AnimState(1)
	AnimOut     = AnimState(2)
	AnimIn      = AnimState(3)
)

func AnimTick() {
	var next *Anim
	for a := animList; a != nil; a = next {
		next = a.next
		if a.State() == AnimOut {
			a.doOut()
		} else if a.State() == AnimIn {
			a.doIn()
		}
	}
}

func FindAnimForStateID(dest StateID) *Anim {
	for p := animList; p != nil; p = p.next {
		if p.StateID == dest {
			return p
		}
	}
	return nil
}

func NewAnim(win *Window, p1, p2, dpIn, dpOut image.Point) *Anim {
	a := newAnim(win)
	win.SetPos(p2)
	a.p1 = p1
	a.p2 = p2
	a.dpIn = dpIn
	a.dpOut = dpOut
	a.Func12Ptr = nil
	a.FncDoneOutPtr = nil
	a.FncDoneInPtr = nil
	a.SetState(AnimIn)
	SetAnimGlobalState(AnimIn)
	return a
}

func newAnim(win *Window) *Anim {
	a, _ := alloc.New(Anim{})
	a.win = win
	a.next = animList
	if animList != nil {
		animList.prev = a
	}
	animList = a
	return a
}

type Anim struct {
	StateID       StateID        // 0, 0
	win           *Window        // 1, 4
	p2            image.Point    // 2, 8
	p1            image.Point    // 4, 16
	dpOut         image.Point    // 6, 24
	dpIn          image.Point    // 8, 32
	next          *Anim          // 10, 40
	prev          *Anim          // 11, 44
	Func12Ptr     unsafe.Pointer // // 12, 48; func() int
	Func13Ptr     unsafe.Pointer // 13, 52; func() int
	FncDoneOutPtr unsafe.Pointer // 14, 56; func() int
	FncDoneInPtr  unsafe.Pointer // 15, 60; func()
	state         AnimState      // 16, 64
}

func (a *Anim) Free() {
	if a == nil {
		return
	}
	if next := a.next; next != nil {
		next.prev = a.prev
	}
	if prev := a.prev; prev != nil {
		prev.next = a.next
	} else {
		animList = a.next
	}
	delete(animDoneOut, a)
	alloc.Free(a)
}

// SetDoneOut sets a Go completion callback without changing the animation ABI.
func (a *Anim) SetDoneOut(fn func()) {
	animDoneOut[a] = fn
}

func (a *Anim) State() AnimState {
	if a == nil {
		return -1
	}
	return a.state
}

func (a *Anim) SetState(s AnimState) {
	a.state = s
}

func (a *Anim) Window() *Window {
	if a == nil {
		return nil
	}
	return a.win
}

func (a *Anim) Func12() int {
	return CallAnimationProc(a.Func12Ptr)
}

func (a *Anim) Func13() int {
	return CallAnimationProc(a.Func13Ptr)
}

func (a *Anim) doOut() {
	p := a.Window().Offs()
	p = p.Add(a.dpOut.Mul(AnimSpeed))

	maxed := 0

	if mx := a.p2.X; a.dpOut.X >= 0 {
		if p.X >= mx {
			p.X = mx
			maxed++
		}
	} else {
		if p.X <= mx {
			p.X = mx
			maxed++
		}
	}
	if my := a.p2.Y; a.dpOut.Y >= 0 {
		if p.Y >= my {
			p.Y = my
			maxed++
		}
	} else {
		if p.Y <= my {
			p.Y = my
			maxed++
		}
	}

	a.Window().SetPos(p)
	if maxed == 2 {
		a.SetState(AnimOutDone)
		SetAnimGlobalState(AnimOutDone)
		if fn := animDoneOut[a]; fn != nil {
			fn()
		} else if a.FncDoneOutPtr != nil {
			CallAnimationProc(a.FncDoneOutPtr)
		}
	}
}

func (a *Anim) doIn() {
	p := a.Window().Offs()
	p = p.Add(a.dpIn.Mul(AnimSpeed))

	maxed := 0

	if mx := a.p1.X; a.dpIn.X >= 0 {
		if p.X >= mx {
			p.X = mx
			maxed++
		}
	} else {
		if p.X <= mx {
			p.X = mx
			maxed++
		}
	}
	if my := a.p1.Y; a.dpIn.Y >= 0 {
		if p.Y >= my {
			p.Y = my
			maxed++
		}
	} else {
		if p.Y <= my {
			p.Y = my
			maxed++
		}
	}

	a.Window().SetPos(p)
	if maxed == 2 {
		a.SetState(AnimInDone)
		SetAnimGlobalState(AnimInDone)
		if a.FncDoneInPtr != nil {
			callForeignAnimationDoneIn(a.FncDoneInPtr)
		}
		FocusMainBg()
	}
}
