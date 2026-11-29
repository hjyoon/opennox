package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Frozen typed reads and actual call boundaries precede the raw checker
// engine. Optional observers are nil in ordinary production.
var inversionInventoryObserveMemory4FA4F0 func(complete bool, base unsafe.Pointer, kind int, value modifierPredicateValue4E03D0)

func inversionInventoryRead4FA4F0(base unsafe.Pointer, kind, index int) (value modifierPredicateValue4E03D0) {
	if kind < 6 {
		return modifierPredicateRead4E03D0(base, kind, index)
	}
	if inversionInventoryObserveMemory4FA4F0 != nil {
		inversionInventoryObserveMemory4FA4F0(false, base, kind, value)
	}
	o := (*server.Object)(base)
	switch kind {
	case 6:
		value.Pointer = unsafe.Pointer(o.InvFirstItem)
	case 7:
		value.Pointer = unsafe.Pointer(o.InvNextItem)
	case 8:
		value.Pointer = unsafe.Pointer(o.ObjOwner)
	case 9:
		value.Word = uint32(o.ObjFlags)
	case 10:
		value.Word = uint32(uint8(o.ObjClass))
	default:
		panic("undeclared raw inventory field")
	}
	if inversionInventoryObserveMemory4FA4F0 != nil {
		inversionInventoryObserveMemory4FA4F0(true, base, kind, value)
	}
	return
}

type inversionInventoryCall4FA4F0 struct {
	Function      unsafe.Pointer
	Kind          string
	Complete      bool
	Args          [6]uintptr
	Before, After int32
	Word          int32
	Pointer       unsafe.Pointer
}

var inversionInventoryObserveCall4FA4F0 func(inversionInventoryCall4FA4F0)

func inversionInventoryParentRuntime4FA4F0(target unsafe.Pointer) unsafe.Pointer {
	call := inversionInventoryCall4FA4F0{Function: inversionInventoryParentIdentity4FA4F0, Kind: "parent", Args: [6]uintptr{uintptr(target)}}
	if inversionInventoryObserveCall4FA4F0 != nil {
		inversionInventoryObserveCall4FA4F0(call)
	}
	result := unsafe.Pointer((*server.Object)(target).FindOwnerChainPlayer())
	if inversionInventoryObserveCall4FA4F0 != nil {
		call.Complete, call.Pointer = true, result
		inversionInventoryObserveCall4FA4F0(call)
	}
	return result
}

func inversionInventoryInvoke4FA4F0(fn, effect unsafe.Pointer, args [4]uintptr, output *int32) int32 {
	call := inversionInventoryCall4FA4F0{Function: fn, Kind: "inversion", Args: [6]uintptr{uintptr(effect), args[0], args[1], args[2], args[3], uintptr(unsafe.Pointer(output))}}
	if inversionInventoryObserveCall4FA4F0 != nil {
		call.Before = *output
		inversionInventoryObserveCall4FA4F0(call)
	}
	result := callModifierPredicateNative4E03D0(fn, effect, args, output)
	if inversionInventoryObserveCall4FA4F0 != nil {
		call.Complete, call.Word, call.After = true, result, *output
		inversionInventoryObserveCall4FA4F0(call)
	}
	return result
}

func inversionInventoryCore4FA4F0(base, other unsafe.Pointer) int32 {
	for item := inversionInventoryRead4FA4F0(base, 6, 0).Pointer; item != nil; item = inversionInventoryRead4FA4F0(item, 7, 0).Pointer {
		if inversionInventoryRead4FA4F0(item, 9, 0).Word&0x100 == 0 {
			continue
		}
		if inversionInventoryRead4FA4F0(item, 1, 0).Word&0x13001000 == 0 {
			continue
		}
		data := inversionInventoryRead4FA4F0(item, 2, 0).Pointer
		for slot := 2; slot < 4; slot++ {
			effect := inversionInventoryRead4FA4F0(data, 3, slot).Pointer
			var output int32
			if effect == nil {
				continue
			}
			function := inversionInventoryRead4FA4F0(effect, 4, 0).Pointer
			if function != modifierPredicatesCallback4E03D0(0) {
				continue
			}
			// Original 4FA54C calls the real parent service even for weak or
			// negative effects. 4FA561 then reloads the actual callback.
			parent := inversionInventoryParentRuntime4FA4F0(other)
			function = inversionInventoryRead4FA4F0(effect, 4, 0).Pointer
			inversionInventoryInvoke4FA4F0(function, effect, [4]uintptr{uintptr(item), uintptr(base), uintptr(other), uintptr(parent)}, &output)
			if output == 1 {
				return 1
			}
		}
	}
	return 0
}
