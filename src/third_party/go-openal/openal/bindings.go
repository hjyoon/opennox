package openal

import (
	"reflect"
	"unsafe"

	"github.com/ebitengine/purego"
)

// OpenAL 1.1 entry points, using the fixed widths from al.h and alc.h.
// Opaque ALC handles remain native words, including on the macOS framework.
var openAL struct {
	AlBuffer3f             func(uint32, int32, float32, float32, float32)
	AlBuffer3i             func(uint32, int32, int32, int32, int32)
	AlBufferData           func(uint32, int32, unsafe.Pointer, int32, int32)
	AlBufferf              func(uint32, int32, float32)
	AlBufferfv             func(uint32, int32, *float32)
	AlBufferi              func(uint32, int32, int32)
	AlBufferiv             func(uint32, int32, *int32)
	AlDeleteBuffers        func(int32, *uint32)
	AlDeleteSources        func(int32, *uint32)
	AlDistanceModel        func(int32)
	AlDopplerFactor        func(float32)
	AlDopplerVelocity      func(float32)
	AlGenBuffers           func(int32, *uint32)
	AlGenSources           func(int32, *uint32)
	AlGetBoolean           func(int32) uint8
	AlGetBooleanv          func(int32, *uint8)
	AlGetBuffer3f          func(uint32, int32, *float32, *float32, *float32)
	AlGetBuffer3i          func(uint32, int32, *int32, *int32, *int32)
	AlGetBufferf           func(uint32, int32, *float32)
	AlGetBufferfv          func(uint32, int32, *float32)
	AlGetBufferi           func(uint32, int32, *int32)
	AlGetBufferiv          func(uint32, int32, *int32)
	AlGetDoublev           func(int32, *float64)
	AlGetError             func() int32
	AlGetFloatv            func(int32, *float32)
	AlGetInteger           func(int32) int32
	AlGetIntegerv          func(int32, *int32)
	AlGetListener3f        func(int32, *float32, *float32, *float32)
	AlGetListener3i        func(int32, *int32, *int32, *int32)
	AlGetListenerf         func(int32, *float32)
	AlGetListenerfv        func(int32, *float32)
	AlGetListeneri         func(int32, *int32)
	AlGetListeneriv        func(int32, *int32)
	AlGetSource3f          func(uint32, int32, *float32, *float32, *float32)
	AlGetSource3i          func(uint32, int32, *int32, *int32, *int32)
	AlGetSourcef           func(uint32, int32, *float32)
	AlGetSourcefv          func(uint32, int32, *float32)
	AlGetSourcei           func(uint32, int32, *int32)
	AlGetSourceiv          func(uint32, int32, *int32)
	AlGetString            func(int32) *byte
	AlListener3f           func(int32, float32, float32, float32)
	AlListener3i           func(int32, int32, int32, int32)
	AlListenerf            func(int32, float32)
	AlListenerfv           func(int32, *float32)
	AlListeneri            func(int32, int32)
	AlListeneriv           func(int32, *int32)
	AlSource3f             func(uint32, int32, float32, float32, float32)
	AlSource3i             func(uint32, int32, int32, int32, int32)
	AlSourcePause          func(uint32)
	AlSourcePausev         func(int32, *uint32)
	AlSourcePlay           func(uint32)
	AlSourcePlayv          func(int32, *uint32)
	AlSourceQueueBuffers   func(uint32, int32, *uint32)
	AlSourceRewind         func(uint32)
	AlSourceRewindv        func(int32, *uint32)
	AlSourceStop           func(uint32)
	AlSourceStopv          func(int32, *uint32)
	AlSourceUnqueueBuffers func(uint32, int32, *uint32)
	AlSourcef              func(uint32, int32, float32)
	AlSourcefv             func(uint32, int32, *float32)
	AlSourcei              func(uint32, int32, int32)
	AlSourceiv             func(uint32, int32, *int32)
	AlSpeedOfSound         func(float32)
	AlcCaptureCloseDevice  func(uintptr) uint8
	AlcCaptureOpenDevice   func(*byte, uint32, int32, int32) uintptr
	AlcCaptureSamples      func(uintptr, unsafe.Pointer, int32)
	AlcCaptureStart        func(uintptr)
	AlcCaptureStop         func(uintptr)
	AlcCloseDevice         func(uintptr) uint8
	AlcCreateContext       func(uintptr, *int32) uintptr
	AlcDestroyContext      func(uintptr)
	AlcGetContextsDevice   func(uintptr) uintptr
	AlcGetCurrentContext   func() uintptr
	AlcGetError            func(uintptr) int32
	AlcGetIntegerv         func(uintptr, int32, int32, *int32)
	AlcGetProcAddress      func(uintptr, *byte) uintptr
	AlcIsExtensionPresent  func(uintptr, *byte) uint8
	AlcMakeContextCurrent  func(uintptr) uint8
	AlcOpenDevice          func(*byte) uintptr
	AlcProcessContext      func(uintptr)
	AlcSuspendContext      func(uintptr)
}

var openALLoadError error

func init() {
	openALLoadError = bindOpenAL()
	if openALLoadError != nil {
		// A missing platform driver prevents opening a device. Calls such as
		// CurrentContext and cleanup remain usable without an audio device.
		fields := reflect.ValueOf(&openAL).Elem()
		for i := range fields.NumField() {
			field := fields.Field(i)
			typ := field.Type()
			field.Set(reflect.MakeFunc(typ, func([]reflect.Value) []reflect.Value {
				if typ.NumOut() == 0 {
					return nil
				}
				return []reflect.Value{reflect.Zero(typ.Out(0))}
			}))
		}
	}
}

func bindOpenAL() error {
	lookup, err := loadOpenALLibrary()
	if err != nil {
		return err
	}
	fields := reflect.ValueOf(&openAL).Elem()
	symbols := make([]uintptr, fields.NumField())
	for i := range symbols {
		name := fields.Type().Field(i).Name
		symbols[i], err = lookup("a" + name[1:])
		if err != nil {
			return err
		}
	}
	for i, symbol := range symbols {
		purego.RegisterFunc(fields.Field(i).Addr().Interface(), symbol)
	}
	return nil
}

func cString(value string) *byte {
	return &append([]byte(value), 0)[0]
}

func goString(value *byte) string {
	if value == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(value), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(value, n))
}

func callDevicePause(symbol, device uintptr) {
	var call func(uintptr)
	purego.RegisterFunc(&call, symbol)
	call(device)
}
