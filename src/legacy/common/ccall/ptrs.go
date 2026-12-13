package ccall

import (
	"unsafe"
)

func NewFuncs[
	F any,
](wrap func(cfnc unsafe.Pointer) F) *Funcs[F] {
	return &Funcs[F]{
		wrap:  wrap,
		byPtr: make(map[unsafe.Pointer]F),
	}
}

type Funcs[F any] struct {
	wrap  func(p unsafe.Pointer) F
	byPtr map[unsafe.Pointer]F
}

func (r *Funcs[F]) Register(cfnc unsafe.Pointer, fnc F) {
	r.byPtr[cfnc] = fnc
}

// Lookup returns the registered implementation without wrapping the C pointer.
func (r *Funcs[F]) Lookup(cfnc unsafe.Pointer) (F, bool) {
	fnc, ok := r.byPtr[cfnc]
	return fnc, ok
}

// HasFallback reports whether an unregistered address can be wrapped on call.
func (r *Funcs[F]) HasFallback() bool { return r.wrap != nil }

func (r *Funcs[F]) Get(cfnc unsafe.Pointer) F {
	if cfnc == nil {
		var zero F
		return zero
	}
	fnc, ok := r.Lookup(cfnc)
	if ok {
		return fnc
	}
	if r.wrap == nil {
		panic("unregistered native callback")
	}
	return r.wrap(cfnc)
}
