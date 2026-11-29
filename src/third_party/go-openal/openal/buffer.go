// Copyright 2009 Peter H. Froehlich. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package openal

import "unsafe"

// Buffers are storage space for sample data.
type Buffer uint32

// Attributes that can be queried with Buffer.Geti().
const (
	alFrequency = 0x2001
	alBits      = 0x2002
	alChannels  = 0x2003
	alSize      = 0x2004
)

type Buffers []Buffer

// NewBuffers() creates n fresh buffers.
// Renamed, was GenBuffers.
func NewBuffers(n int) (buffers Buffers) {
	buffers = make(Buffers, n)
	openAL.AlGenBuffers(int32(n), (*uint32)(&buffers[0]))
	return
}

// Delete() deletes the given buffers.
func (self Buffers) Delete() {
	n := len(self)
	openAL.AlDeleteBuffers(int32(n), (*uint32)(&self[0]))
}

// Renamed, was Bufferf.
func (self Buffer) setf(param int32, value float32) {
	openAL.AlBufferf(uint32(self), int32(param), float32(value))
}

// Renamed, was Buffer3f.
func (self Buffer) set3f(param int32, value1, value2, value3 float32) {
	openAL.AlBuffer3f(uint32(self), int32(param), float32(value1), float32(value2), float32(value3))
}

// Renamed, was Bufferfv.
func (self Buffer) setfv(param int32, values []float32) {
	openAL.AlBufferfv(uint32(self), int32(param), (*float32)(&values[0]))
}

// Renamed, was Bufferi.
func (self Buffer) seti(param int32, value int32) {
	openAL.AlBufferi(uint32(self), int32(param), int32(value))
}

// Renamed, was Buffer3i.
func (self Buffer) set3i(param int32, value1, value2, value3 int32) {
	openAL.AlBuffer3i(uint32(self), int32(param), int32(value1), int32(value2), int32(value3))
}

// Renamed, was Bufferiv.
func (self Buffer) setiv(param int32, values []int32) {
	openAL.AlBufferiv(uint32(self), int32(param), (*int32)(&values[0]))
}

// Renamed, was GetBufferf.
func (self Buffer) getf(param int32) float32 {
	var value float32
	openAL.AlGetBufferf(uint32(self), int32(param), &value)
	return float32(value)
}

// Renamed, was GetBuffer3f.
func (self Buffer) get3f(param int32) (value1, value2, value3 float32) {
	openAL.AlGetBuffer3f(uint32(self), int32(param), (*float32)(&value1), (*float32)(&value2), (*float32)(&value3))
	return
}

// Renamed, was GetBufferfv.
func (self Buffer) getfv(param int32, values []float32) {
	openAL.AlGetBufferfv(uint32(self), int32(param), (*float32)(&values[0]))
}

// Renamed, was GetBufferi.
func (self Buffer) geti(param int32) int32 {
	var value int32
	openAL.AlGetBufferi(uint32(self), int32(param), &value)
	return int32(value)
}

// Renamed, was GetBuffer3i.
func (self Buffer) get3i(param int32) (value1, value2, value3 int32) {
	openAL.AlGetBuffer3i(uint32(self), int32(param), (*int32)(&value1), (*int32)(&value2), (*int32)(&value3))
	return
}

// Renamed, was GetBufferiv.
func (self Buffer) getiv(param int32, values []int32) {
	openAL.AlGetBufferiv(uint32(self), int32(param), (*int32)(&values[0]))
}

type Format uint32

func (f Format) SampleSize() int {
	switch f {
	case FormatMono8:
		return 1
	case FormatMono16:
		return 2
	case FormatStereo8:
		return 2
	case FormatStereo16:
		return 4
	default:
		return 1
	}
}

// Format of sound samples passed to Buffer.SetData().
const (
	FormatMono8    Format = 0x1100
	FormatMono16   Format = 0x1101
	FormatStereo8  Format = 0x1102
	FormatStereo16 Format = 0x1103
)

// SetData() specifies the sample data the buffer should use.
// For FormatMono16 and FormatStereo8 the data slice must be a
// multiple of two bytes long; for FormatStereo16 the data slice
// must be a multiple of four bytes long. The frequency is given
// in Hz.
// Renamed, was BufferData.
func (self Buffer) SetData(format Format, data []byte, frequency int32) {
	openAL.AlBufferData(uint32(self), int32(format), unsafe.Pointer(&data[0]),
		int32(len(data)), int32(frequency))
}

func (self Buffer) SetDataInt16(format Format, data []int16, frequency int32) {
	openAL.AlBufferData(uint32(self), int32(format), unsafe.Pointer(&data[0]),
		int32(len(data)*2), int32(frequency))
}

func (self Buffer) SetDataMono8(data []byte, frequency int32) {
	openAL.AlBufferData(uint32(self), int32(FormatMono8), unsafe.Pointer(&data[0]),
		int32(len(data)), int32(frequency))
}

func (self Buffer) SetDataMono16(data []int16, frequency int32) {
	openAL.AlBufferData(uint32(self), int32(FormatMono16), unsafe.Pointer(&data[0]),
		int32(len(data)*2), int32(frequency))
}

func (self Buffer) SetDataStereo8(data [][2]byte, frequency int32) {
	openAL.AlBufferData(uint32(self), int32(FormatStereo8), unsafe.Pointer(&data[0]),
		int32(len(data)*2), int32(frequency))
}

func (self Buffer) SetDataStereo16(data [][2]int16, frequency int32) {
	openAL.AlBufferData(uint32(self), int32(FormatStereo16), unsafe.Pointer(&data[0]),
		int32(len(data)*4), int32(frequency))
}

// NewBuffer() creates a single buffer.
// Convenience function, see NewBuffers().
func NewBuffer() Buffer {
	var buffer uint32
	openAL.AlGenBuffers(1, &buffer)
	return Buffer(buffer)
}

// Delete deletes a single buffer.
func (self Buffer) Delete() {
	buffer := uint32(self)
	openAL.AlDeleteBuffers(1, &buffer)
}

// GetFrequency() returns the frequency, in Hz, of the buffer's sample data.
// Convenience method.
func (self Buffer) GetFrequency() uint32 {
	return uint32(self.geti(alFrequency))
}

// GetBits() returns the resolution, either 8 or 16 bits, of the buffer's sample data.
// Convenience method.
func (self Buffer) GetBits() uint32 {
	return uint32(self.geti(alBits))
}

// GetChannels() returns the number of channels, either 1 or 2, of the buffer's sample data.
// Convenience method.
func (self Buffer) GetChannels() uint32 {
	return uint32(self.geti(alChannels))
}

// GetSize() returns the size, in bytes, of the buffer's sample data.
// Convenience method.
func (self Buffer) GetSize() uint32 {
	return uint32(self.geti(alSize))
}
