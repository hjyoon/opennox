package gui

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	AnimSpeed = 1

	menuAnimationHead_69B600  *Anim
	menuAnimationState_69B5F8 AnimState
	animationProcs            = make(map[unsafe.Pointer]func() int32)
	slideOutDoneHandlers      = make(map[*Anim]func())
)

// RegisterAnimationProcC associates a legacy signed-int animation callback
// address with its Go implementation.
func RegisterAnimationProcC(addr unsafe.Pointer, proc func() int32) {
	animationProcs[addr] = proc
}

// RegisterGoAnimationProc gives a process-wide Go callback an address usable
// by an animation record without changing the record's ABI.
func RegisterGoAnimationProc(proc func() int32) unsafe.Pointer {
	token, _ := alloc.New(byte(0))
	address := unsafe.Pointer(token)
	RegisterAnimationProcC(address, proc)
	return address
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

// AnimTick advances the linked menu animations at GAME.EXE 0043C380.
func AnimTick() {
	var nextAnimation *Anim
	for animation := menuAnimationHead_69B600; animation != nil; animation = nextAnimation {
		nextAnimation = animation.next
		if animation.State() == AnimOut {
			animation.advanceSlideOut()
		} else if animation.State() == AnimIn {
			animation.advanceSlideIn()
		}
	}
}

// FindAnimForStateID finds the first animation for a menu at GAME.EXE 0043C520.
func FindAnimForStateID(stateID StateID) *Anim {
	for animation := menuAnimationHead_69B600; animation != nil; animation = animation.next {
		if animation.StateID == stateID {
			return animation
		}
	}
	return nil
}

// NewAnim initializes the window positions and slide steps from GAME.EXE 0043C5B0.
func NewAnim(win *Window, shownPosition, hiddenPosition, slideInStep, slideOutStep image.Point) *Anim {
	a := allocateMenuAnimation_43C540(win)
	win.SetPos(hiddenPosition)
	a.shownPosition = shownPosition
	a.hiddenPosition = hiddenPosition
	a.slideInStep = slideInStep
	a.slideOutStep = slideOutStep
	a.SlideOutStartCallback = nil
	a.SlideOutDoneCallback = nil
	a.SlideInDoneCallback = nil
	a.SetState(AnimIn)
	SetAnimGlobalState(AnimIn)
	return a
}

func allocateMenuAnimation_43C540(win *Window) *Anim {
	a, _ := alloc.New(Anim{})
	a.win = win
	a.next = menuAnimationHead_69B600
	if menuAnimationHead_69B600 != nil {
		menuAnimationHead_69B600.prev = a
	}
	menuAnimationHead_69B600 = a
	return a
}

type Anim struct {
	StateID               StateID        // PE32 offset 0x00.
	win                   *Window        // PE32 offset 0x04.
	hiddenPosition        image.Point    // PE32 offset 0x08.
	shownPosition         image.Point    // PE32 offset 0x10.
	slideOutStep          image.Point    // PE32 offset 0x18.
	slideInStep           image.Point    // PE32 offset 0x20.
	next                  *Anim          // PE32 offset 0x28.
	prev                  *Anim          // PE32 offset 0x2C.
	SlideOutStartCallback unsafe.Pointer // PE32 offset 0x30. Called by 0043C205 to start the slide.
	AfterSlideOutCallback unsafe.Pointer // PE32 offset 0x34. Retained at 004A1D87 for the next screen.
	SlideOutDoneCallback  unsafe.Pointer // PE32 offset 0x38. Called at 0043C4DE when the window is hidden.
	SlideInDoneCallback   unsafe.Pointer // PE32 offset 0x3C. Called at 0043C442 when the window is shown.
	state                 AnimState      // PE32 offset 0x40. The original updates a byte.
}

// Free unlinks the animation before freeing it, as at GAME.EXE 0043C570.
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
		menuAnimationHead_69B600 = a.next
	}
	delete(slideOutDoneHandlers, a)
	alloc.Free(a)
}

// SetDoneOut sets a Go completion callback without changing the animation ABI.
func (a *Anim) SetDoneOut(fn func()) {
	slideOutDoneHandlers[a] = fn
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

func (a *Anim) StartSlideOut() int {
	return CallAnimationProc(a.SlideOutStartCallback)
}

func (a *Anim) RunAfterSlideOut() int {
	return CallAnimationProc(a.AfterSlideOutCallback)
}

func (a *Anim) advanceSlideOut() {
	p := a.Window().Offs()
	p = p.Add(a.slideOutStep.Mul(AnimSpeed))

	axesAtDestination := 0

	if destinationX := a.hiddenPosition.X; a.slideOutStep.X >= 0 {
		if p.X >= destinationX {
			p.X = destinationX
			axesAtDestination++
		}
	} else {
		if p.X <= destinationX {
			p.X = destinationX
			axesAtDestination++
		}
	}
	if destinationY := a.hiddenPosition.Y; a.slideOutStep.Y >= 0 {
		if p.Y >= destinationY {
			p.Y = destinationY
			axesAtDestination++
		}
	} else {
		if p.Y <= destinationY {
			p.Y = destinationY
			axesAtDestination++
		}
	}

	a.Window().SetPos(p)
	if axesAtDestination == 2 {
		a.SetState(AnimOutDone)
		SetAnimGlobalState(AnimOutDone)
		if fn := slideOutDoneHandlers[a]; fn != nil {
			fn()
		} else if a.SlideOutDoneCallback != nil {
			CallAnimationProc(a.SlideOutDoneCallback)
		}
	}
}

func (a *Anim) advanceSlideIn() {
	p := a.Window().Offs()
	p = p.Add(a.slideInStep.Mul(AnimSpeed))

	axesAtDestination := 0

	if destinationX := a.shownPosition.X; a.slideInStep.X >= 0 {
		if p.X >= destinationX {
			p.X = destinationX
			axesAtDestination++
		}
	} else {
		if p.X <= destinationX {
			p.X = destinationX
			axesAtDestination++
		}
	}
	if destinationY := a.shownPosition.Y; a.slideInStep.Y >= 0 {
		if p.Y >= destinationY {
			p.Y = destinationY
			axesAtDestination++
		}
	} else {
		if p.Y <= destinationY {
			p.Y = destinationY
			axesAtDestination++
		}
	}

	a.Window().SetPos(p)
	if axesAtDestination == 2 {
		a.SetState(AnimInDone)
		SetAnimGlobalState(AnimInDone)
		if a.SlideInDoneCallback != nil {
			callForeignAnimationDoneIn(a.SlideInDoneCallback)
		}
		FocusMainBg()
	}
}
