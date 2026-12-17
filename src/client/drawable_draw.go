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

	RegisterDraw("NoDraw", nil, DrawDataNone, nil)
}

// These values are stored at PE32 +0x08 in the DRAW table at 005A3528.
const (
	DrawDataNone = iota
	DrawDataStatic
	DrawDataImageList
	DrawDataAnimated
	DrawDataConditional
	DrawDataVector
	DrawDataPlayer
	DrawDataMonster
	DrawDataAnimationState
)

type drawRegistration struct {
	callback unsafe.Pointer
	parse    ThingFieldFunc
}

var (
	drawRegistrations  = make(map[string]drawRegistration)
	drawKindByCallback = make(map[unsafe.Pointer]int)
	drawFuncsGo        = make(map[unsafe.Pointer]DrawableDrawFunc)
)

type DrawableDrawFunc func(*noxrender.Viewport, *Drawable) int32

func RegisterDraw(name string, callback unsafe.Pointer, dataKind int, parse ThingFieldFunc) {
	if _, exists := drawRegistrations[name]; exists {
		panic("already registered")
	}
	drawRegistrations[name] = drawRegistration{callback: callback, parse: parse}
	// GAME.EXE 0044C669 uses the first registration of a callback to free its data.
	if _, exists := drawKindByCallback[callback]; !exists {
		drawKindByCallback[callback] = dataKind
	}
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
	_, ok := drawKindByCallback[fn]
	return ok
}

func drawableDrawFuncCallable(fn unsafe.Pointer) bool {
	if fn == nil {
		return false
	}
	return fn == ThingDrawDefault || IsRegisteredDrawFunc(fn)
}

func DrawableDataKind(callback unsafe.Pointer) int {
	return drawKindByCallback[callback]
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
	registration, found := drawRegistrations[name]
	if !found {
		thingsLog.Printf("unsupported draw function: %q", name)
		return nil
	}
	var parseErr error
	if registration.parse != nil {
		parseErr = registration.parse(typ, file, value, scratch)
	}
	typ.DrawFunc = registration.callback
	if parseErr != nil {
		return fmt.Errorf("draw %q: %w", name, parseErr)
	}
	return nil
}
