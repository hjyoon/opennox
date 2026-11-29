//go:build 386 || amd64 || arm || arm64 || loong64 || mips || mipsle || mips64 || mips64le || ppc64le || riscv64 || s390x || (linux && ppc64)

package legacy

import (
	"runtime"
	"unsafe"
)

type sysVVariadicArgs struct {
	generalOffset uint32
	floatOffset   uint32
	overflow      unsafe.Pointer
	registers     unsafe.Pointer
}

type aapcs64VariadicArgs struct {
	stack         unsafe.Pointer
	generalTop    unsafe.Pointer
	floatTop      unsafe.Pointer
	generalOffset int32
	floatOffset   int32
}

type s390xVariadicArgs struct {
	generalCount uintptr
	floatCount   uintptr
	overflow     unsafe.Pointer
	registers    unsafe.Pointer
}

func nativeFormatInteger(args *nativeFormatArgs, _ bool) int32 {
	slot := nextNativeFormatWord(args)
	switch runtime.GOARCH {
	case "mips64", "ppc64", "s390x":
		// A 32-bit value occupies the low half of its eight-byte slot.
		slot = unsafe.Add(slot, 4)
	}
	return *(*int32)(slot)
}

func nativeFormatStringPointer(args *nativeFormatArgs, _ bool) unsafe.Pointer {
	return *(*unsafe.Pointer)(nextNativeFormatWord(args))
}

func nextNativeFormatWord(args *nativeFormatArgs) unsafe.Pointer {
	const registerSize = 8
	address := unsafe.Pointer(args)
	// Keep the C va_list cursor live for mixed register and stack arguments.
	switch {
	case runtime.GOARCH == "amd64" && runtime.GOOS != "windows":
		list := (*sysVVariadicArgs)(address)
		if list.generalOffset <= (6-1)*registerSize {
			slot := unsafe.Add(list.registers, list.generalOffset)
			list.generalOffset += registerSize
			return slot
		}
		return nextNativeFormatStackArgument(&list.overflow, unsafe.Sizeof(address))
	case runtime.GOARCH == "arm64" && runtime.GOOS != "darwin" && runtime.GOOS != "ios" && runtime.GOOS != "windows":
		list := (*aapcs64VariadicArgs)(address)
		offset := list.generalOffset
		if offset < 0 {
			list.generalOffset += registerSize
			if list.generalOffset <= 0 {
				return unsafe.Add(list.generalTop, offset)
			}
		}
		return nextNativeFormatStackArgument(&list.stack, unsafe.Sizeof(address))
	case runtime.GOARCH == "s390x":
		list := (*s390xVariadicArgs)(address)
		index := list.generalCount
		list.generalCount++
		if index < 5 {
			return unsafe.Add(list.registers, 16+index*registerSize)
		}
		return nextNativeFormatStackArgument(&list.overflow, registerSize)
	default:
		return nextNativeFormatStackArgument((*unsafe.Pointer)(address), unsafe.Sizeof(address))
	}
}

func nativeFormatDoubleBits(args *nativeFormatArgs) uint64 {
	const doubleSize = 8
	const floatRegisterSize = 16
	address := unsafe.Pointer(args)
	switch {
	case runtime.GOARCH == "amd64" && runtime.GOOS != "windows":
		list := (*sysVVariadicArgs)(address)
		const floatRegisterEnd = 6*8 + 8*floatRegisterSize
		if list.floatOffset < floatRegisterEnd {
			slot := unsafe.Add(list.registers, list.floatOffset)
			list.floatOffset += floatRegisterSize
			return *(*uint64)(slot)
		}
		return *(*uint64)(nextNativeFormatStackArgument(&list.overflow, doubleSize))
	case runtime.GOARCH == "arm64" && runtime.GOOS != "darwin" && runtime.GOOS != "ios" && runtime.GOOS != "windows":
		list := (*aapcs64VariadicArgs)(address)
		offset := list.floatOffset
		if offset < 0 {
			list.floatOffset += floatRegisterSize
			if list.floatOffset <= 0 {
				return *(*uint64)(unsafe.Add(list.floatTop, offset))
			}
		}
		return *(*uint64)(nextNativeFormatStackArgument(&list.stack, doubleSize))
	case runtime.GOARCH == "s390x":
		list := (*s390xVariadicArgs)(address)
		index := list.floatCount
		list.floatCount++
		if index < 4 {
			return *(*uint64)(unsafe.Add(list.registers, 128+index*doubleSize))
		}
		return *(*uint64)(nextNativeFormatStackArgument(&list.overflow, doubleSize))
	default:
		cursor := (*unsafe.Pointer)(address)
		switch runtime.GOARCH {
		case "arm", "mips", "mipsle":
			// The 32-bit ARM and MIPS ABIs align each anonymous double.
			*cursor = unsafe.Add(*cursor, -uintptr(*cursor)&(doubleSize-1))
		}
		return *(*uint64)(nextNativeFormatStackArgument(cursor, doubleSize))
	}
}

func nextNativeFormatStackArgument(cursor *unsafe.Pointer, size uintptr) unsafe.Pointer {
	slot := *cursor
	*cursor = unsafe.Add(slot, size)
	return slot
}
