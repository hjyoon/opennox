package client

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestDrawableLightXferDataPE32Layout(t *testing.T) {
	dr := &Drawable{
		LightFlags:            0x01020304,
		LightIntensity:        1.25,
		LightRadius:           0x11121314,
		LightIntensityFixed16: 0x21222324,
		LightColor: noxrender.RGB{
			R: 0x31323334,
			G: -2,
			B: 0x41424344,
		},
		LightDir:              0x5152,
		LightPenumbra:         0x5354,
		LightDirectionMode:    0x61626364,
		SubtractLight:         0x71727374,
		ColorLightHeader:      0x81828384,
		ColorLightCurveDelays: 0x91929394,
		ColorLightTargetCode:  0xa1a2a3a4,
		ColorLightRotation:    0xb1b2b3b4,
		ColorLightRotationEnd: 0xc1c2c3c4,
	}
	for i := range dr.colorLightColors {
		dr.colorLightColors[i] = 0xd0000000 + uint32(i)
	}
	for i := range dr.colorLightColorsAndIntensity {
		dr.colorLightColorsAndIntensity[i] = 0xe0000000 + uint32(i)
	}
	for i := range dr.colorLightCurveTail {
		dr.colorLightCurveTail[i] = 0xf0000000 + uint32(i)
	}

	got := dr.LightXferData()
	u32 := func(off int) uint32 { return binary.LittleEndian.Uint32(got[off:]) }
	u16 := func(off int) uint16 { return binary.LittleEndian.Uint16(got[off:]) }
	checks32 := map[int]uint32{
		0:   dr.LightFlags,
		4:   math.Float32bits(dr.LightIntensity),
		8:   dr.LightRadius,
		12:  dr.LightIntensityFixed16,
		16:  uint32(int32(dr.LightColor.R)),
		20:  uint32(int32(dr.LightColor.G)),
		24:  uint32(int32(dr.LightColor.B)),
		32:  dr.LightDirectionMode,
		36:  dr.SubtractLight,
		40:  dr.ColorLightHeader,
		124: dr.ColorLightCurveDelays,
		128: dr.ColorLightTargetCode,
		132: dr.ColorLightRotation,
		136: dr.ColorLightRotationEnd,
	}
	for off, want := range checks32 {
		if v := u32(off); v != want {
			t.Errorf("u32[%d] = %#x, want %#x", off, v, want)
		}
	}
	if v := u16(28); v != dr.LightDir {
		t.Errorf("direction = %#x, want %#x", v, dr.LightDir)
	}
	if v := u16(30); v != dr.LightPenumbra {
		t.Errorf("penumbra = %#x, want %#x", v, dr.LightPenumbra)
	}
	for i, want := range dr.colorLightColors {
		if v := u32(44 + 4*i); v != want {
			t.Errorf("data45[%d] = %#x, want %#x", i, v, want)
		}
	}
	for i, want := range dr.colorLightColorsAndIntensity {
		if v := u32(64 + 4*i); v != want {
			t.Errorf("data50[%d] = %#x, want %#x", i, v, want)
		}
	}
	for i, want := range dr.colorLightCurveTail {
		if v := u32(104 + 4*i); v != want {
			t.Errorf("data60[%d] = %#x, want %#x", i, v, want)
		}
	}
	if len(got) != 140 {
		t.Fatalf("light block size = %d, want 140", len(got))
	}
}

func TestDrawableApplyLightXferDataPE32RoundTrip(t *testing.T) {
	want := &Drawable{
		LightFlags:            0x01020304,
		LightIntensity:        17.25,
		LightRadius:           0x11121314,
		LightIntensityFixed16: 0x21222324,
		LightColor: noxrender.RGB{
			R: -17,
			G: 257,
			B: -65537,
		},
		LightDir:              0x5152,
		LightPenumbra:         0x5354,
		LightDirectionMode:    0x61626364,
		SubtractLight:         0x71727374,
		ColorLightHeader:      0x81828384,
		ColorLightCurveDelays: 0x91929394,
		ColorLightTargetCode:  0xa1a2a3a4,
		ColorLightRotation:    0xb1b2b3b4,
		ColorLightRotationEnd: 0xc1c2c3c4,
	}
	for i := range want.colorLightColors {
		want.colorLightColors[i] = 0xd0000000 + uint32(i)
	}
	for i := range want.colorLightColorsAndIntensity {
		want.colorLightColorsAndIntensity[i] = 0xe0000000 + uint32(i)
	}
	for i := range want.colorLightCurveTail {
		want.colorLightCurveTail[i] = 0xf0000000 + uint32(i)
	}

	data := want.LightXferData()
	var got Drawable
	got.ApplyLightXferData(&data)
	if roundTrip := got.LightXferData(); roundTrip != data {
		t.Fatalf("light block did not survive native-width round trip:\n got %x\nwant %x", roundTrip, data)
	}
	if got.LightColor != want.LightColor {
		t.Fatalf("signed RGB = %+v, want %+v", got.LightColor, want.LightColor)
	}

	(*Drawable)(nil).ApplyLightXferData(&data)
	got.ApplyLightXferData(nil)
}
