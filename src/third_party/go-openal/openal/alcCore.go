// Forked by Tim Shannon 2012
// Copyright 2009 Peter H. Froehlich. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// C-level binding for OpenAL's "alc" API.
//
// Please consider using the Go-level binding instead.
//
// Note that "alc" introduces the exact same types as "al"
// but with different names. Check the documentation of
// openal/al for more information about the mapping to
// Go types.
//
// XXX: Sadly we have to returns pointers for both Device
// and Context to avoid problems with implicit assignments
// in clients. It's sad because it makes the overhead a
// lot higher, each of those calls triggers an allocation.
package openal

import "unsafe"

const (
	Frequency     = 0x1007 // int Hz
	Refresh       = 0x1008 // int Hz
	Sync          = 0x1009 // bool
	MonoSources   = 0x1010 // int
	StereoSources = 0x1011 // int
)

// The Specifier string for default device?
const (
	DefaultDeviceSpecifier = 0x1004
	DeviceSpecifier        = 0x1005
	Extensions             = 0x1006
)

// ?
const (
	MajorVersion = 0x1000
	MinorVersion = 0x1001
)

// ?
const (
	AttributesSize = 0x1002
	AllAttributes  = 0x1003
)

// Capture extension
const (
	CaptureDeviceSpecifier        = 0x310
	CaptureDefaultDeviceSpecifier = 0x311
	CaptureSamples                = 0x312
)

type Device struct {
	// Use uintptr instead of uintptr.
	// On Mac OS X, this value is 0x18 and might cause crash with a raw pointer.
	handle uintptr
}

func (self *Device) getError() uint32 {
	return uint32(openAL.AlcGetError(self.handle))
}

// Err() returns the most recent error generated
// in the AL state machine.
func (self *Device) Err() error {
	switch code := self.getError(); code {
	case 0x0000:
		return nil
	case 0xA001:
		return ErrInvalidDevice
	case 0xA002:
		return ErrInvalidContext
	case 0xA003:
		return ErrInvalidEnum
	case 0xA004:
		return ErrInvalidValue
	case 0xA005:
		return ErrOutOfMemory
	default:
		return ErrorCode(code)
	}
}

func OpenDevice(name string) *Device {
	// An empty device name asks OpenAL for the platform default. Passing a
	// pointer to an empty string fails on macOS, where the API expects NULL.
	var p *byte
	if name != "" {
		p = cString(name)
	}
	h := openAL.AlcOpenDevice(p)
	if h == 0 {
		return nil
	}
	return &Device{h}
}

func (self *Device) cHandle() uintptr {
	return self.handle
}

func (self *Device) CloseDevice() bool {
	//TODO: really a method? or not?
	return openAL.AlcCloseDevice(self.cHandle()) != 0
}

// SetPlaybackPaused suspends or resumes the mixer's device output.
// It returns whether the playback device supports the operation.
func (self *Device) SetPlaybackPaused(paused bool) bool {
	device := self.cHandle()
	extension := cString("ALC_SOFT_pause_device")
	supported := openAL.AlcIsExtensionPresent(device, extension) != 0

	if !supported {
		return false
	}

	name := "alcDeviceResumeSOFT"
	if paused {
		name = "alcDevicePauseSOFT"
	}
	cname := cString(name)
	proc := openAL.AlcGetProcAddress(device, cname)

	if proc == 0 {
		return false
	}
	callDevicePause(proc, device)
	return true
}

func (self *Device) CreateContext() *Context {
	// TODO: really a method?
	// TODO: attrlist support
	c := openAL.AlcCreateContext(self.cHandle(), nil)
	if c == 0 {
		return nil
	}
	return &Context{c}
}

func (self *Device) GetIntegerv(param uint32, size uint32) (result []int32) {
	result = make([]int32, size)
	openAL.AlcGetIntegerv(self.cHandle(), int32(param), int32(size), (*int32)(&result[0]))
	return
}

func (self *Device) GetInteger(param uint32) int32 {
	var value int32
	openAL.AlcGetIntegerv(self.cHandle(), int32(param), 1, &value)
	return int32(value)
}

type CaptureDevice struct {
	Device
	sampleSize uint32
}

func CaptureOpenDevice(name string, freq uint32, format Format, size uint32) *CaptureDevice {
	// TODO: turn empty string into nil?
	// TODO: what about an error return?
	p := cString(name)
	h := openAL.AlcCaptureOpenDevice(p, uint32(freq), int32(format), int32(size))

	return &CaptureDevice{Device{h}, uint32(format.SampleSize())}
}

// XXX: Override Device.CloseDevice to make sure the correct
// C function is called even if someone decides to use this
// behind an interface.
func (self *CaptureDevice) CloseDevice() bool {
	return openAL.AlcCaptureCloseDevice(self.cHandle()) != 0
}

func (self *CaptureDevice) CaptureCloseDevice() bool {
	return self.CloseDevice()
}

func (self *CaptureDevice) CaptureStart() {
	openAL.AlcCaptureStart(self.cHandle())
}

func (self *CaptureDevice) CaptureStop() {
	openAL.AlcCaptureStop(self.cHandle())
}

func (self *CaptureDevice) CaptureTo(data []byte) {
	openAL.AlcCaptureSamples(self.cHandle(), unsafe.Pointer(&data[0]), int32(uint32(len(data))/self.sampleSize))
}

func (self *CaptureDevice) CaptureToInt16(data []int16) {
	openAL.AlcCaptureSamples(self.cHandle(), unsafe.Pointer(&data[0]), int32(uint32(len(data))*2/self.sampleSize))
}

func (self *CaptureDevice) CaptureMono8To(data []byte) {
	self.CaptureTo(data)
}

func (self *CaptureDevice) CaptureMono16To(data []int16) {
	self.CaptureToInt16(data)
}

func (self *CaptureDevice) CaptureStereo8To(data [][2]byte) {
	openAL.AlcCaptureSamples(self.cHandle(), unsafe.Pointer(&data[0]), int32(uint32(len(data))*2/self.sampleSize))
}

func (self *CaptureDevice) CaptureStereo16To(data [][2]int16) {
	openAL.AlcCaptureSamples(self.cHandle(), unsafe.Pointer(&data[0]), int32(uint32(len(data))*4/self.sampleSize))
}

func (self *CaptureDevice) CaptureSamples(size uint32) (data []byte) {
	data = make([]byte, size*self.sampleSize)
	self.CaptureTo(data)
	return
}

func (self *CaptureDevice) CaptureSamplesInt16(size uint32) (data []int16) {
	data = make([]int16, size*self.sampleSize/2)
	self.CaptureToInt16(data)
	return
}

func (self *CaptureDevice) CapturedSamples() (size uint32) {
	return uint32(self.GetInteger(CaptureSamples))
}

///// Context ///////////////////////////////////////////////////////

// Context encapsulates the state of a given instance
// of the OpenAL state machine. Only one context can
// be active in a given process.
type Context struct {
	// Use uintptr instead of uintptr
	// On Mac OS X, this value is 0x19 and might cause crash with a raw pointer.
	handle uintptr
}

// A context that doesn't exist, useful for certain
// context operations (see OpenAL documentation for
// details).
var NullContext Context

func (self *Context) cHandle() uintptr {
	return self.handle
}

// Renamed, was MakeContextCurrent.
func (self *Context) Activate() bool {
	return openAL.AlcMakeContextCurrent(self.cHandle()) != alFalse
}

// Renamed, was ProcessContext.
func (self *Context) Process() {
	openAL.AlcProcessContext(self.cHandle())
}

// Renamed, was SuspendContext.
func (self *Context) Suspend() {
	openAL.AlcSuspendContext(self.cHandle())
}

// Renamed, was DestroyContext.
func (self *Context) Destroy() {
	openAL.AlcDestroyContext(self.cHandle())
	self.handle = 0
}

// Renamed, was GetContextsDevice.
func (self *Context) GetDevice() *Device {
	return &Device{openAL.AlcGetContextsDevice(self.cHandle())}
}

// Renamed, was GetCurrentContext.
func CurrentContext() *Context {
	return &Context{openAL.AlcGetCurrentContext()}
}
