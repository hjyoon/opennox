package client

import (
	"math"
	"testing"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestObjectTypeLightIntensityMatchesGAMEEXE(t *testing.T) {
	// Observed binary32 values after GAME.EXE 0044B230 processed each field.
	for _, test := range []struct {
		input string
		want  uint32
	}{
		{"25.5", 0x41cc0000},
		{"  24.25suffix", 0x41c20000},
		{"1e+garbage", 0x3f800000},
		{"-7.5", 0xc0f00000},
		{"0x11", 0x00000000},
		{"nan", 0x418a0000},
		{"", 0x418a0000},
	} {
		typ := ObjectType{LightIntensity: 17.25}
		err := clientThingParseFuncs["LIGHTINTENSITY"](&typ, nil, test.input, nil)
		if got := math.Float32bits(typ.LightIntensity); err != nil || got != test.want {
			t.Errorf("intensity %q = %08x, want %08x (error %v)", test.input, got, test.want, err)
		}
	}
}

func TestObjectTypeLightColorMatchesGAMEEXE(t *testing.T) {
	// GAME.EXE 0044B250 uses the decimal scan format at 005A4E90.
	for _, test := range []struct {
		name  string
		input string
		want  noxrender.RGB
	}{
		{"stock", "255 200 150", noxrender.RGB{R: 255, G: 200, B: 150}},
		{"mixed whitespace", "115  \t235  255", noxrender.RGB{R: 115, G: 235, B: 255}},
		{"signed decimal", "\t+010\t-20\t+30", noxrender.RGB{R: 10, G: -20, B: 30}},
		{"clamp upper bound", "299 256 -7", noxrender.RGB{R: 255, G: 255, B: -7}},
		{"signed DWORD", "10 20 -9999999999999999", noxrender.RGB{R: 10, G: 20, B: -1874919423}},
		{"trailing text", "10 20 30 comment", noxrender.RGB{R: 10, G: 20, B: 30}},
		{"signed separators", "10+20-30", noxrender.RGB{R: 10, G: 20, B: -30}},
		{"leading zero", "010 018 019", noxrender.RGB{R: 10, G: 18, B: 19}},
	} {
		t.Run(test.name, func(t *testing.T) {
			typ := ObjectType{LightFlags: 1, LightIntensity: 20}
			if err := clientThingParseFuncs["LIGHTCOLOR"](&typ, nil, test.input, nil); err != nil {
				t.Fatal(err)
			}
			if typ.LightColor != test.want || typ.LightFlags != 2 || typ.LightIntensity != 20 {
				t.Fatalf("color = %+v, flags = %d, intensity = %v, want %+v, 2, 20",
					typ.LightColor, typ.LightFlags, typ.LightIntensity, test.want)
			}
		})
	}

	for _, input := range []string{"10 20", "10,20,30", "10 20 -"} {
		typ := ObjectType{LightFlags: 1, LightColor: noxrender.RGB{R: 91, G: 92, B: 93}}
		want := typ
		if err := clientThingParseFuncs["LIGHTCOLOR"](&typ, nil, input, nil); err == nil || typ != want {
			t.Fatalf("invalid input %q: error = %v, flags = %d, color = %+v", input, err, typ.LightFlags, typ.LightColor)
		}
	}
}
