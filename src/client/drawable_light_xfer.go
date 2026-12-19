package client

import (
	"encoding/binary"
	"math"

	"github.com/opennox/opennox/v1/server"
)

// DrawableLightXferSize is the size of GAME.EXE's PE32 drawable fields
// 34..68. The map stream stays 140 bytes even when Go int and pointer fields
// in Drawable widen on a 64-bit host.
const DrawableLightXferSize = server.MapDrawableLightDataSize

// LightXferData returns the fixed-width drawable light block consumed by
// InvisibleLightXfer. RGB values are Go ints at runtime, but GAME.EXE stored
// them as signed 32-bit integers in this block.
func (s *Drawable) LightXferData() [DrawableLightXferSize]byte {
	var out [DrawableLightXferSize]byte
	if s == nil {
		return out
	}
	putU32 := func(off int, v uint32) {
		binary.LittleEndian.PutUint32(out[off:], v)
	}
	putU16 := func(off int, v uint16) {
		binary.LittleEndian.PutUint16(out[off:], v)
	}

	putU32(0, s.LightFlags)
	putU32(4, math.Float32bits(s.LightIntensity))
	putU32(8, s.LightRadius)
	putU32(12, s.LightIntensityFixed16)
	putU32(16, uint32(int32(s.LightColor.R)))
	putU32(20, uint32(int32(s.LightColor.G)))
	putU32(24, uint32(int32(s.LightColor.B)))
	putU16(28, s.LightDir)
	putU16(30, s.LightPenumbra)
	putU32(32, s.LightDirectionMode)
	putU32(36, s.SubtractLight)
	putU32(40, s.ColorLightHeader)
	for i, v := range s.colorLightColors {
		putU32(44+4*i, v)
	}
	for i, v := range s.colorLightColorsAndIntensity {
		putU32(64+4*i, v)
	}
	for i, v := range s.colorLightCurveTail {
		putU32(104+4*i, v)
	}
	putU32(124, s.ColorLightCurveDelays)
	putU32(128, s.ColorLightTargetCode)
	putU32(132, s.ColorLightRotation)
	putU32(136, s.ColorLightRotationEnd)
	return out
}

// ApplyLightXferData restores GAME.EXE's fixed-width PE32 light block into a
// native-width Drawable. In particular, RGB components must be sign-extended
// into Go ints instead of copying the packed bytes over the widened fields.
func (s *Drawable) ApplyLightXferData(in *[DrawableLightXferSize]byte) {
	if s == nil || in == nil {
		return
	}
	u32 := func(off int) uint32 {
		return binary.LittleEndian.Uint32(in[off:])
	}
	u16 := func(off int) uint16 {
		return binary.LittleEndian.Uint16(in[off:])
	}

	s.LightFlags = u32(0)
	s.LightIntensity = math.Float32frombits(u32(4))
	s.LightRadius = u32(8)
	s.LightIntensityFixed16 = u32(12)
	s.LightColor.R = int(int32(u32(16)))
	s.LightColor.G = int(int32(u32(20)))
	s.LightColor.B = int(int32(u32(24)))
	s.LightDir = u16(28)
	s.LightPenumbra = u16(30)
	s.LightDirectionMode = u32(32)
	s.SubtractLight = u32(36)
	s.ColorLightHeader = u32(40)
	for i := range s.colorLightColors {
		s.colorLightColors[i] = u32(44 + 4*i)
	}
	for i := range s.colorLightColorsAndIntensity {
		s.colorLightColorsAndIntensity[i] = u32(64 + 4*i)
	}
	for i := range s.colorLightCurveTail {
		s.colorLightCurveTail[i] = u32(104 + 4*i)
	}
	s.ColorLightCurveDelays = u32(124)
	s.ColorLightTargetCode = u32(128)
	s.ColorLightRotation = u32(132)
	s.ColorLightRotationEnd = u32(136)
}
