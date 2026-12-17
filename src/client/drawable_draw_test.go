package client

import (
	"errors"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
)

func TestDrawableCallDrawRejectsInvalidCallback(t *testing.T) {
	marker := 0
	dr := &Drawable{DrawFuncPtr: unsafe.Pointer(&marker)}
	if drawableDrawFuncCallable(dr.DrawFuncPtr) {
		t.Fatal("unregistered pointer was accepted as a drawable callback")
	}
	if got := dr.CallDraw(&noxrender.Viewport{}); got != 0 {
		t.Fatalf("invalid drawable callback result = %d, want 0", got)
	}
	if got := (*Drawable)(nil).CallDraw(&noxrender.Viewport{}); got != 0 {
		t.Fatalf("nil drawable callback result = %d, want 0", got)
	}
	if got := dr.CallDraw(nil); got != 0 {
		t.Fatalf("nil viewport callback result = %d, want 0", got)
	}
}

func TestDrawableDrawCallableAcceptsRegistryAndDefault(t *testing.T) {
	registeredMarker, defaultMarker := 0, 0
	registered := unsafe.Pointer(&registeredMarker)
	defaultDraw := unsafe.Pointer(&defaultMarker)
	drawKindByCallback[registered] = DrawDataNone
	t.Cleanup(func() { delete(drawKindByCallback, registered) })

	oldDefault := ThingDrawDefault
	ThingDrawDefault = defaultDraw
	t.Cleanup(func() { ThingDrawDefault = oldDefault })

	if !drawableDrawFuncCallable(registered) {
		t.Fatal("registered drawable callback was rejected")
	}
	if !drawableDrawFuncCallable(defaultDraw) {
		t.Fatal("default drawable callback was rejected")
	}
	if drawableDrawFuncCallable(nil) {
		t.Fatal("nil drawable callback was accepted")
	}
}

func TestDrawableCallDrawUsesRegisteredGoCallback(t *testing.T) {
	marker, payload := 0, 42
	addr := unsafe.Pointer(&marker)
	vp := &noxrender.Viewport{}
	dr := &Drawable{DrawFuncPtr: addr, DrawData: unsafe.Pointer(&payload)}
	const result = -1 << 31
	BindDrawGo(addr, func(gotVP *noxrender.Viewport, gotDR *Drawable) int32 {
		if gotVP != vp || gotDR != dr || gotDR.DrawData != unsafe.Pointer(&payload) {
			t.Fatalf("wrong callback arguments: %p, %p", gotVP, gotDR)
		}
		return result
	})
	t.Cleanup(func() { delete(drawFuncsGo, addr) })

	if got := dr.CallDraw(vp); got != 0 {
		t.Fatalf("unregistered draw result = %d, want 0", got)
	}
	if got := dr.CallDrawUnchecked(vp); got != result {
		t.Fatalf("unchecked draw result = %d, want %d", got, result)
	}
	const name = "TestDrawableCallDrawUsesRegisteredGoCallback"
	RegisterDraw(name, addr, DrawDataMonster, nil)
	t.Cleanup(func() {
		delete(drawRegistrations, name)
		delete(drawKindByCallback, addr)
	})
	if got := dr.CallDraw(vp); got != result {
		t.Fatalf("registered draw result = %d, want %d", got, result)
	}
	if got := DrawableDataKind(addr); got != DrawDataMonster {
		t.Fatalf("registered draw kind = %d, want 7", got)
	}
}

func TestDrawableDataKindUsesFirstCallbackRegistration_44C669(t *testing.T) {
	var marker byte
	callback := unsafe.Pointer(&marker)
	const first, alias = "FirstCleanupDraw", "AliasCleanupDraw"
	RegisterDraw(first, callback, DrawDataStatic, nil)
	RegisterDraw(alias, callback, DrawDataConditional, nil)
	t.Cleanup(func() {
		delete(drawRegistrations, first)
		delete(drawRegistrations, alias)
		delete(drawKindByCallback, callback)
	})
	if got := DrawableDataKind(callback); got != DrawDataStatic {
		t.Fatalf("cleanup kind = %d, want %d from the first registration", got, DrawDataStatic)
	}
}

func TestThingDrawParserResult_44C200(t *testing.T) {
	const name = "FixtureDrawParser"
	var previous, registered, temporary byte
	rejected := errors.New("fixture rejected its draw data")
	parseResult := rejected
	calls := 0
	RegisterDraw(name, unsafe.Pointer(&registered), DrawDataMonster, func(typ *ObjectType, file *binfile.MemFile, _ string, _ []byte) error {
		calls++
		if typ.DrawFunc != unsafe.Pointer(&previous) {
			t.Fatal("draw callback was published before its parser ran")
		}
		typ.DrawFunc = unsafe.Pointer(&temporary)
		return parseResult
	})
	t.Cleanup(func() {
		delete(drawRegistrations, name)
		delete(drawKindByCallback, unsafe.Pointer(&registered))
	})
	appendSelector := func(prefix []byte, token string) []byte {
		wire := append(append(prefix, byte(len(token))), token...)
		for len(wire)%8 != 0 {
			wire = append(wire, 0x55)
		}
		return append(wire, 0xde, 0xab, 0xc4, 0x13, 0x01, 0x24, 0x73, 0x7f)
	}
	for _, test := range []struct {
		token string
		draw  unsafe.Pointer
		err   error
		calls int
	}{
		{name + "\x00annotation", unsafe.Pointer(&registered), rejected, 1},
		{name, unsafe.Pointer(&registered), nil, 2},
		{"UnlistedFixtureDraw", unsafe.Pointer(&previous), nil, 2},
		{"NoDraw", nil, nil, 2},
	} {
		typ := ObjectType{DrawFunc: unsafe.Pointer(&previous)}
		wire := append(appendSelector([]byte{1, 2, 3}, test.token), 0x67)
		file := newAnimationMemFile(t, wire)
		file.Skip(3)
		parseResult = test.err
		if got := parseThingDraw_44C200(&typ, file, "", nil); !errors.Is(got, test.err) {
			t.Errorf("DRAW %q error = %v, want %v", test.token, got, test.err)
		}
		if typ.DrawFunc != test.draw || calls != test.calls || string(file.Data()) != "g" {
			t.Errorf("DRAW %q callback = %p, calls = %d, suffix = %x", test.token, typ.DrawFunc, calls, file.Data())
		}
	}

	// GAME.EXE 0044CED6 ignores the parser result and continues reading attributes.
	typ := ObjectType{DrawFunc: unsafe.Pointer(&previous)}
	wire := append(appendSelector([]byte("\x04DRAW"), name), "\x0cSIZE = 90 92\x00"...)
	file := newAnimationMemFile(t, wire)
	parseResult = rejected
	parseThingAttributes_44CE00(&typ, file, nil)
	if typ.DrawFunc != unsafe.Pointer(&registered) || calls != 3 || typ.HalfWidth != 45 || typ.HalfHeight != 46 || len(file.Data()) != 0 {
		t.Fatalf("attribute stream callback = %p, calls = %d, size = %dx%d, suffix = %x", typ.DrawFunc, calls, typ.HalfWidth, typ.HalfHeight, file.Data())
	}
}
