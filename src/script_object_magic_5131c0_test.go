package opennox

import (
	"bytes"
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/noxscript/ns/asm"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var scriptMagicTestActors = [...]struct {
	name        string
	class       object.Class
	playerIndex uint8
}{
	{"destroyed", object.ClassPlayer, 1},
	{"first", object.ClassPlayer, 2},
	{"second", object.ClassPlayer, 3},
	{"parent_a", object.ClassPlayer, 4},
	{"parent_b", object.ClassMonster, 0},
	{"ancestor", object.ClassPlayer, 5},
	{"unowned", object.ClassClientPersist, 0},
	{"matching_extent", object.ClassMonster, 0},
}

type scriptMagicTestPacket struct {
	recipient int
	sequence  int
	payload   []byte
}

type classicScriptMagicFixture struct {
	*classicScriptOwnershipFixture
	players map[string]*server.Player
	packets []scriptMagicTestPacket
}

func newClassicScriptMagicFixture(t *testing.T) *classicScriptMagicFixture {
	t.Helper()
	f := &classicScriptMagicFixture{
		classicScriptOwnershipFixture: newClassicScriptOwnershipFixture(t),
		players:                       make(map[string]*server.Player),
	}
	registerClassicMapTargetTestGroups(t, f.engine, []classicMapTargetTestGroup{
		{21, server.MapGroupGroups, "MissingThenObjects", []uint32{1888, 12, 8}},
		{22, server.MapGroupGroups, "WaypointsThenObjects", []uint32{13, 8}},
	})
	for index, actor := range scriptMagicTestActors {
		unit := f.objects[actor.name]
		unit.ObjClass = actor.class
		unit.ObjFlags |= object.FlagActive
		unit.NetCode = uint32(0x2320 + index)
		unit.TypeInd = uint16(100 + index)
		unit.PendingSyncMask = 0x11223344
		if actor.class == object.ClassPlayer {
			player, freePlayer := alloc.NewHigh(server.Player{})
			update, freeUpdate := alloc.NewHigh(server.PlayerUpdateData{})
			t.Cleanup(freePlayer)
			t.Cleanup(freeUpdate)
			player.PlayerUnit, player.PlayerInd = unit, actor.playerIndex
			update.Player = player
			unit.UpdateData = unsafe.Pointer(update)
			f.players[actor.name] = player
		}
	}
	f.engine.NetSendPacketXxx = func(recipient int, payload []byte, related *server.Object, remove, sequence int) int {
		if related != nil || remove != 1 {
			t.Fatalf("unexpected packet queue parameters related=%p remove=%d", related, remove)
		}
		f.packets = append(f.packets, scriptMagicTestPacket{recipient, sequence, bytes.Clone(payload)})
		return 1
	}
	return f
}

func TestClassicGroupAwardSpellSetsCoopShopFlagOnFirstGrant(t *testing.T) {
	f := newClassicScriptMagicFixture(t)
	noxflags.SetGame(noxflags.GameModeCoop)
	runClassicMapTargetBuiltin(t, f.engine, "AwardProbe", "SPELL_LESSER_HEAL", asm.BuiltinGroupAwardSpell, 0, 22, 0)
	id := spell.SPELL_LESSER_HEAL
	if first, second := f.players["first"].SpellLvl[id], f.players["second"].SpellLvl[id]; first != 2 || second != 1 {
		t.Fatalf("group grant levels = %d/%d, want 2/1", first, second)
	}
	var awards []int
	for _, packet := range f.packets {
		if packet.payload[0] == byte(netmsg.MSG_REPORT_SPELL_AWARD) {
			awards = append(awards, packet.recipient, int(packet.payload[2]), int(packet.payload[3]))
		}
	}
	want := []int{2, 1, 0x81, 3, 1, 0x81, 2, 2, 1}
	if !slices.Equal(awards, want) {
		t.Fatalf("award recipient, level, notify triples = %v, want %v", awards, want)
	}
}

func TestClassicScriptEnchantmentVisitsMixedGroup(t *testing.T) {
	f := newClassicScriptMagicFixture(t)
	f.engine.SetTickRate(30)
	runClassicMapTargetBuiltin(t, f.engine, "EnchantProbe", "ENCHANT_LIGHT", asm.BuiltinGroupEnchant, 0, 22, 0, math.Float32bits(1.125))
	for _, name := range []string{"first", "second"} {
		unit := f.objects[name]
		if unit.Buffs != 1<<server.ENCHANT_LIGHT || unit.BuffsDur[server.ENCHANT_LIGHT] != 33 || unit.BuffsPower[server.ENCHANT_LIGHT] != 5 {
			t.Fatalf("%s enchantment = %#x/%d/%d", name, unit.Buffs, unit.BuffsDur[server.ENCHANT_LIGHT], unit.BuffsPower[server.ENCHANT_LIGHT])
		}
	}
	if f.objects["parent_a"].Buffs != 0 || f.objects["destroyed"].Buffs != 0 {
		t.Fatal("the enchantment reached the waypoint group's item or a destroyed object")
	}
}

func TestClassicScriptEnchantmentUsesOriginalDurationWord(t *testing.T) {
	f := newClassicScriptMagicFixture(t)
	f.engine.SetTickRate(30)
	runClassicMapTargetBuiltin(t, f.engine, "EnchantProbe", "ENCHANT_LIGHT", asm.BuiltinEnchant, 0, 21, 0, math.Float32bits(1e10))
	first := f.objects["first"]
	if timer := first.BuffsDur[server.ENCHANT_LIGHT]; timer != 0xb800 {
		t.Fatalf("duration timer = %#x, want 0xb800", timer)
	}
}
