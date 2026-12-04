package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var modifierDefendPredicateMarkers4E03D0 [2]byte
var modifierDefendPredicateIDs4E03D0 = [2]unsafe.Pointer{
	unsafe.Pointer(&modifierDefendPredicateMarkers4E03D0[0]),
	unsafe.Pointer(&modifierDefendPredicateMarkers4E03D0[1]),
}

type modifierPredicateCall4E03D0 func(unsafe.Pointer, unsafe.Pointer, [4]uintptr, *int32) int32

var modifierPredicateForeignCall4E03D0 modifierPredicateCall4E03D0

func modifierPredicatesCallback4E03D0(which int) unsafe.Pointer {
	if int32(which) != 0 {
		return modifierDefendPredicateIDs4E03D0[1]
	}
	return modifierDefendPredicateIDs4E03D0[0]
}

func InversionEffectPointer4E03D0() unsafe.Pointer {
	return modifierPredicatesCallback4E03D0(0)
}

func traceModifierPredicateCall4E03D0(fn, effect unsafe.Pointer, opaque [4]uintptr, output *int32, invoke modifierPredicateCall4E03D0) int32 {
	var before int32
	if modifierPredicateTraceState4E03D0.enabled {
		before = *output
		recordModifierPredicateCall4E03D0(fn, effect, unsafe.Pointer(output), opaque, 2, before, 0, 0)
	}
	result := invoke(fn, effect, opaque, output)
	if modifierPredicateTraceState4E03D0.enabled {
		recordModifierPredicateCall4E03D0(fn, effect, unsafe.Pointer(output), opaque, 3, before, *output, result)
	}
	return result
}

func callModifierPredicateNative4E03D0(fn, effect unsafe.Pointer, opaque [4]uintptr, output *int32) int32 {
	return traceModifierPredicateCall4E03D0(fn, effect, opaque, output, dispatchModifierPredicate4E03D0)
}

func dispatchModifierPredicate4E03D0(fn, effect unsafe.Pointer, opaque [4]uintptr, output *int32) int32 {
	switch fn {
	case modifierDefendPredicateIDs4E03D0[0]:
		return modifierPredicateNative4E03D0(effect, output, true)
	case modifierDefendPredicateIDs4E03D0[1]:
		return modifierPredicateNative4E03D0(effect, output, false)
	default:
		if modifierPredicateForeignCall4E03D0 == nil {
			panic("foreign modifier predicate requires cgo")
		}
		return modifierPredicateForeignCall4E03D0(fn, effect, opaque, output)
	}
}

// These field accesses and callback transports are frozen before any native
// predicate/traversal engine. The observer is absent in ordinary production.
type modifierPredicateValue4E03D0 struct {
	Word    uint32
	Pointer unsafe.Pointer
}

var modifierPredicateObserve4E03D0 func(write, complete bool, base unsafe.Pointer, kind, index int, value modifierPredicateValue4E03D0)

func modifierPredicateRead4E03D0(base unsafe.Pointer, kind, index int) (value modifierPredicateValue4E03D0) {
	if modifierPredicateObserve4E03D0 != nil {
		modifierPredicateObserve4E03D0(false, false, base, kind, index, value)
	}
	switch kind {
	case 0:
		value.Word = uint32((*server.ModifierEff)(base).DefendCollide.IntArg)
	case 1:
		value.Word = uint32((*server.Object)(base).ObjClass)
	case 2:
		value.Pointer = (*server.Object)(base).InitData
	case 3:
		value.Pointer = unsafe.Pointer((*server.ModifierInitData)(base).Modifiers[index])
	case 4:
		value.Pointer = (*server.ModifierEff)(base).DefendCollide.Callback
	case 5:
		value.Word = *(*uint32)(base)
	default:
		panic("undeclared modifier predicate field")
	}
	if modifierPredicateObserve4E03D0 != nil {
		modifierPredicateObserve4E03D0(false, true, base, kind, index, value)
	}
	return
}

func modifierPredicateStore4E03D0(output *int32, word uint32) {
	value := modifierPredicateValue4E03D0{Word: word}
	if modifierPredicateObserve4E03D0 != nil {
		modifierPredicateObserve4E03D0(true, false, unsafe.Pointer(output), 5, 0, value)
	}
	*output = int32(word)
	if modifierPredicateObserve4E03D0 != nil {
		modifierPredicateObserve4E03D0(true, true, unsafe.Pointer(output), 5, 0, value)
	}
}

type modifierPredicateTrace4E03D0 struct {
	Function              uintptr
	Args                  [6]uintptr
	Phase                 int
	Before, After, Result int32
}

var modifierPredicateTraceState4E03D0 struct {
	enabled bool
	count   int
	records [32]modifierPredicateTrace4E03D0
}

func modifierPredicateTracing4E03D0(enabled bool) {
	state := &modifierPredicateTraceState4E03D0
	if enabled {
		state.count = 0
	}
	state.enabled = enabled
}

func modifierPredicateTraceRecords4E03D0() []modifierPredicateTrace4E03D0 {
	state := &modifierPredicateTraceState4E03D0
	if state.count > len(state.records) {
		panic("modifier predicate trace overflow")
	}
	return append([]modifierPredicateTrace4E03D0(nil), state.records[:state.count]...)
}

func recordModifierPredicateCall4E03D0(fn, first, output unsafe.Pointer, opaque [4]uintptr, phase int, before, after, result int32) {
	state := &modifierPredicateTraceState4E03D0
	if !state.enabled {
		return
	}
	i := state.count
	state.count++
	if i < len(state.records) {
		state.records[i] = modifierPredicateTrace4E03D0{
			Function: uintptr(fn),
			Args:     [6]uintptr{uintptr(first), opaque[0], opaque[1], opaque[2], opaque[3], uintptr(output)},
			Phase:    phase, Before: before, After: after, Result: result,
		}
	}
}

// The original setge/setl predicates read signed strength before writing the
// caller's DWORD. Keep the result cached when output aliases the effect.
func modifierPredicateNative4E03D0(effect unsafe.Pointer, output *int32, inversion bool) int32 {
	strength := int32(modifierPredicateRead4E03D0(effect, 0, 0).Word)
	var result int32
	if (inversion && strength >= 1) || (!inversion && strength < 1) {
		result = 1
	}
	modifierPredicateStore4E03D0(output, uint32(result))
	return result
}

func modifierGripScanNative4E03F0(first, second uintptr, base unsafe.Pointer, context uintptr) int32 {
	if base == nil || modifierPredicateRead4E03D0(base, 1, 0).Word&0x03001000 == 0 {
		return 0
	}
	data := modifierPredicateRead4E03D0(base, 2, 0).Pointer
	output := int32(context)
	for slot := 2; slot < 4; slot++ {
		effect := modifierPredicateRead4E03D0(data, 3, slot).Pointer
		if effect == nil {
			continue
		}
		function := modifierPredicateRead4E03D0(effect, 4, 0).Pointer
		if function != modifierPredicatesCallback4E03D0(1) {
			continue
		}
		// The fourth argument is cached across calls, while its caller slot is
		// reused as output and can change after each actual Grip callback.
		callModifierPredicateNative4E03D0(function, effect, [4]uintptr{uintptr(base), second, context, first}, &output)
		if output == 0 {
			return 1
		}
	}
	return 0
}
