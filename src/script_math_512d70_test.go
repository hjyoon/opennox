package opennox

import (
	"testing"

	"github.com/opennox/libs/prand"
	"github.com/opennox/noxscript/ns/asm"
)

func TestClassicScriptMathMatchesGAMEEXE(t *testing.T) {
	// Word results and logic cursors from GAME.EXE's classic dispatch table.
	cases := []struct {
		name       string
		builtin    asm.Builtin
		operands   []uint32
		cursor     int
		nextCursor int
		want       uint32
	}{
		{"signed range", asm.BuiltinRandom, []uint32{0xfffffffd, 8}, 0, 1, 5},
		{"full DWORD range", asm.BuiltinRandom, []uint32{0x80000000, 0x7fffffff}, 4095, 4095, 0x7fffffff},
		{"reversed adjacent bounds", asm.BuiltinRandom, []uint32{4, 3}, 4095, 4095, 3},
		{"reversed bounds wrap cursor", asm.BuiltinRandom, []uint32{25, 3}, 4095, 0, 42},
		{"integer result wraps", asm.BuiltinRandom, []uint32{0x7fffffff, 0xfffffff8}, 4095, 0, 0x8000561d},
		{"float store rounds toward zero", asm.BuiltinRandomFloat, []uint32{0xc048f5c3, 0x4048f5c3}, 1, 2, 0xc01be50c},
		{"float equal bounds", asm.BuiltinRandomFloat, []uint32{0x3f800000, 0x3f800000}, 4095, 4095, 0x3f800000},
		{"float negative zero bound", asm.BuiltinRandomFloat, []uint32{0, 0x80000000}, 0, 0, 0x80000000},
		{"float quiets upper bound", asm.BuiltinRandomFloat, []uint32{0x80000000, 0xff854123}, 4095, 4095, 0xffc54123},
		{"distance rounds toward zero", asm.BuiltinDistance, []uint32{0, 0, 0x3f800000, 0x40000000}, 4095, 4095, 0x400f1bbc},
		{"distance overflow stays finite", asm.BuiltinDistance, []uint32{0x7f7fffff, 0, 0xff7fffff, 0}, 4095, 4095, 0x7f7fffff},
		{"distance subnormal operands", asm.BuiltinDistance, []uint32{0x80000002, 3, 1, 0x80000002}, 4095, 4095, 5},
		{"distance invalid subtraction", asm.BuiltinDistance, []uint32{0x7f800000, 0, 0x7f800000, 0}, 4095, 4095, 0xffc00000},
		{"distance quiets source before subtraction", asm.BuiltinDistance, []uint32{0x7fba4123, 0x40000000, 0xffc01110, 0x40800000}, 3053, 3053, 0x7ffa4123},
		{"distance target is a memory operand", asm.BuiltinDistance, []uint32{0xffc01110, 0x40000000, 0x7fba4123, 0x40800000}, 3053, 3053, 0xffc01110},
	}
	host := newClassicMapTargetTestServer(t)
	host.Rand.Logic = prand.New(0)
	host.Rand.Other = prand.New(2345)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			host.Rand.Logic.Reset(tc.cursor)
			got := runClassicMapTargetBuiltin(t, host, "ScriptMath", "", tc.builtin, 1, tc.operands...)
			if got != tc.want || host.Rand.Logic.Index() != tc.nextCursor || host.Rand.Other.Index() != 2345 {
				t.Fatalf("result %#08x, cursors %d/%d; want %#08x, cursors %d/2345",
					got, host.Rand.Logic.Index(), host.Rand.Other.Index(), tc.want, tc.nextCursor)
			}
		})
	}
}
