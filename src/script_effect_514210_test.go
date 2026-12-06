package opennox

import (
	"bytes"
	"math"
	"testing"

	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/internal/netlist"
)

func TestClassicEffectUsesOriginalDispatch(t *testing.T) {
	fixture := newClassicScriptMagicFixture(t)
	engine := fixture.engine
	engine.NetList.Init()
	t.Cleanup(engine.NetList.Free)
	player := engine.Players.ByIndRaw(2)
	*player = *fixture.players["first"]
	player.Active = 1
	player.ViewportHalfWidth, player.ViewportHalfHeight = 200, 180
	player.PlayerUnit.WorldPosition = types.Ptf(1000, 1100)
	player.PlayerUnit.UpdateDataPlayer().Player = player
	queue := engine.NetList.ByInd(2, netlist.Kind1)

	operands := []uint32{0, math.Float32bits(1000.75), math.Float32bits(1099.75), math.Float32bits(1204.25), math.Float32bits(1138.75)}
	for _, tc := range []struct {
		name   string
		packet []byte
	}{
		{"LiGhTnInG", []byte{0x8c, 0xe8, 0x03, 0x4b, 0x04, 0xb4, 0x04, 0x72, 0x04}},
		{"SPARK_EXPLOSION", []byte{0x93, 0xe8, 0x03, 0x4b, 0x04, 0xb4}},
		{"ENERGY_BOLT", nil},
		{"PLASMA", nil},
		{"WH\u0131TE_FLASH", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runClassicMapTargetBuiltin(t, engine, "EffectProbe%map%13%-29", tc.name, asm.BuiltinEffect, 0, operands...)
			if got := queue.Get(); !bytes.Equal(got, tc.packet) {
				t.Errorf("effect packet = %x, GAME.EXE %x", got, tc.packet)
			}
			if count := queue.Count(); count != 0 {
				t.Fatalf("Effect queued %d additional packets", count)
			}
		})
	}
}
