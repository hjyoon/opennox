package client

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
)

func init() {
	RegisterThingParse("DRAW", parseThingDraw_44C200)

	RegisterDraw("NoDraw", nil, 0, nil)
}

type thingsDraw struct {
	Name  string
	Draw  unsafe.Pointer
	Kind  int
	Parse ThingFieldFunc
}

var (
	drawFuncs    = make(map[string]*thingsDraw)
	drawFuncPtrs = make(map[unsafe.Pointer]struct{})
	drawFuncsGo  = make(map[unsafe.Pointer]DrawableDrawFunc)
)

type DrawableDrawFunc func(*noxrender.Viewport, *Drawable) int32

func RegisterDraw(name string, draw unsafe.Pointer, kind int, parse ThingFieldFunc) {
	if _, ok := drawFuncs[name]; ok {
		panic("already registered")
	}
	drawFuncs[name] = &thingsDraw{Name: name, Draw: draw, Kind: kind, Parse: parse}
	drawFuncPtrs[draw] = struct{}{}
}

// BindDrawGo binds a Go implementation to a DRAW callback address. The
// address still needs to be registered by name or set as ThingDrawDefault.
func BindDrawGo(draw unsafe.Pointer, fn DrawableDrawFunc) {
	drawFuncsGo[draw] = fn
}

// IsRegisteredDrawFunc reports whether fn belongs to the DRAW callback
// registry. Drawable callback slots may be damaged by legacy PE32 offset
// writes on native-width builds; callers must not invoke an arbitrary value
// merely because it is non-nil.
func IsRegisteredDrawFunc(fn unsafe.Pointer) bool {
	_, ok := drawFuncPtrs[fn]
	return ok
}

func drawableDrawFuncCallable(fn unsafe.Pointer) bool {
	if fn == nil {
		return false
	}
	return fn == ThingDrawDefault || IsRegisteredDrawFunc(fn)
}

func DrawableDataKind(fnc unsafe.Pointer) int {
	if fnc == nil {
		return 0
	}
	for _, v := range drawFuncs {
		if v.Draw == fnc {
			return v.Kind
		}
	}
	return 0
}

// parseThingDraw_44C200 selects a draw callback by its archive name.
// GAME.EXE 0044C245 consumes the aligned archive block before the lookup.
// 0044C2D9 publishes the registered callback and returns the parser's result.
func parseThingDraw_44C200(typ *ObjectType, file *binfile.MemFile, value string, scratch []byte) error {
	name, err := file.ReadString8()
	if err != nil {
		return err
	}
	name, _, _ = strings.Cut(name, "\x00")
	_ = file.ReadU64Align()
	registration := drawFuncs[name]
	if registration == nil {
		thingsLog.Printf("unsupported draw function: %q", name)
		return nil
	}
	var parseErr error
	if registration.Parse != nil {
		parseErr = registration.Parse(typ, file, value, scratch)
	}
	typ.DrawFunc = registration.Draw
	if parseErr != nil {
		return fmt.Errorf("draw %q: %w", name, parseErr)
	}
	return nil
}
