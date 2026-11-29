package legacy

import (
	"runtime"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func init() {
	damagePredicateRawAttackEngine4E1400 = damagePredicateRawAttackNative4E1400
	damagePredicateRawFriendlyEngine4E1470 = damagePredicateRawFriendlyNative4E1470
}

func damagePredicateRawAttackNative4E1400(source, weapon unsafe.Pointer) int32 {
	if weapon != nil {
		// The original caches weapon class, including the final bit-1 result.
		class := damagePredicateRawRead4E1400(weapon, 2).Word
		if class&0x1000 != 0 {
			if damagePredicateRawRead4E1400(weapon, 3).Word&0x047f0000 == 0 {
				return 1
			}
			use := damagePredicateRawRead4E1400(weapon, 4).Pointer
			if damagePredicateRawRead4E1400(use, 5).Word&2 != 0 {
				return 1
			}
		} else if class&0x1000000 != 0 && damagePredicateRawRead4E1400(weapon, 3).Word&0x047f00fe == 0 {
			return 1
		}
		return int32((class >> 1) & 1)
	}
	// A nil source still reaches the original class read and its fault domain.
	class := damagePredicateRawRead4E1400(source, 0).Word
	if class&4 != 0 {
		return 1
	}
	if class&2 != 0 && damagePredicateRawRead4E1400(source, 1).Word&0x10 != 0 {
		return 1
	}
	return 0
}

func damagePredicateRawFriendlyNative4E1470(weapon unsafe.Pointer) int32 {
	if weapon != nil && damagePredicateRawRead4E1400(weapon, 2).Word&0x1000000 != 0 &&
		damagePredicateRawRead4E1400(weapon, 3).Word&0x4000 != 0 {
		return 1
	}
	return 0
}

type damagePredicateRawValue4E1400 struct {
	Pointer unsafe.Pointer
	Word    uint32
}

// These hooks are nil in ordinary execution. There is no predicate admission,
// class mask, branch result or gameplay algorithm in this transport file.
var damagePredicateRawObserve4E1400 func(complete bool, base unsafe.Pointer, kind int, value damagePredicateRawValue4E1400)

func damagePredicateRawOffset4E1400(kind int) uintptr {
	var object server.Object
	var use server.UseDataPtr
	var wand server.WandUseData
	switch kind {
	case 0, 2:
		return unsafe.Offsetof(object.ObjClass)
	case 1, 3:
		return unsafe.Offsetof(object.ObjSubClass)
	case 4:
		return unsafe.Offsetof(object.UseData) + unsafe.Offsetof(use.Ptr)
	case 5:
		return unsafe.Offsetof(wand.Flags)
	default:
		panic("undeclared raw damage field")
	}
}

func damagePredicateRawRead4E1400(base unsafe.Pointer, kind int) (value damagePredicateRawValue4E1400) {
	if damagePredicateRawObserve4E1400 != nil {
		damagePredicateRawObserve4E1400(false, base, kind, value)
	}
	offset := damagePredicateRawOffset4E1400(kind)
	if base == nil {
		// An actual nil read keeps the recoverable field-fault domain. Avoid
		// fatal checkptr arithmetic from unsafe.Add(nil, namedOffset).
		switch kind {
		case 1, 5:
			value.Word = uint32(*(*uint8)(base))
		case 4:
			value.Pointer = *(*unsafe.Pointer)(base)
		default:
			value.Word = *(*uint32)(base)
		}
	} else {
		address := unsafe.Add(base, offset)
		switch kind {
		case 1, 5:
			value.Word = uint32(*(*uint8)(address))
		case 4:
			if uintptr(address)%unsafe.Alignof(unsafe.Pointer(nil)) == 0 {
				// Actual aligned Go pointer storage retains GC pointer semantics.
				value.Pointer = *(*unsafe.Pointer)(address)
			} else {
				value.Pointer = loadUnalignedNativePointer(address)
			}
		default:
			value.Word = *(*uint32)(address)
		}
	}
	if damagePredicateRawObserve4E1400 != nil {
		damagePredicateRawObserve4E1400(true, base, kind, value)
	}
	runtime.KeepAlive(base)
	return
}

// Both remain nil until separately frozen raw engines are installed. The
// future public exports must call these exact respective engine functions.
var damagePredicateRawAttackEngine4E1400 func(source, weapon unsafe.Pointer) int32
var damagePredicateRawFriendlyEngine4E1470 func(weapon unsafe.Pointer) int32
