package server

import (
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
)

func TestTrapManaCostsUseOriginalSignedConversion4249A0(t *testing.T) {
	s := &Server{}
	spells := serverSpells{s: s}
	for _, tc := range []struct {
		value balance.Float
		want  int
	}{
		{2.99999999, 2},
		{-3.99999999, -3},
		{16777219, 16777218},
		{2147483648, math.MinInt32},
	} {
		s.Balance.file = &balance.File{Global: balance.Config{
			"energybolttrapcost": tc.value,
			"lightningtrapcost":  tc.value,
			"manabombtrapcost":   tc.value,
		}}
		for _, id := range []spell.ID{spell.SPELL_LIGHTNING, spell.SPELL_CHAIN_LIGHTNING, spell.SPELL_MANA_BOMB} {
			if got := spells.ManaCost(id, 2); got != tc.want {
				t.Errorf("trap spell %v at %v: mana cost %d, want %d", id, tc.value, got, tc.want)
			}
		}
	}
}

func TestClassStatsBalanceStore57B200(t *testing.T) {
	s := new(Server)
	s.Balance.file = &balance.File{Global: balance.Config{
		"basehealth":       balance.Float(2.99999999),
		"warriormaxhealth": balance.Float(2.99999999),
	}}
	s.Players.Mult.Warrior.Health = 3
	s.CalcClassStats()
	// GAME.EXE stores the base directly and the warrior's scaled value.
	base := math.Float32bits(s.Players.Stats.Base.Health)
	warrior := math.Float32bits(s.Players.Stats.Warrior.Health)
	if base != 0x403fffff || warrior != 0x410fffff {
		t.Fatalf("base=%08x warrior=%08x want=403fffff/410fffff", base, warrior)
	}
}

func TestGeneratorObeliskAndSpellBookBalanceStores(t *testing.T) {
	s := NewHigh(nil, nil, strman.New())
	t.Cleanup(s.Close)
	s.Balance.file = &balance.File{Global: balance.Config{
		"questhardcorestage":             balance.Float(2.99999999),
		"questhardcorespawnrateincrease": balance.Float(2.99999999),
		"questhardcorespawncap":          balance.Float(99.999999),
		"spawnratehighvalue":             balance.Float(2.99999999),
		"spawnratenormalvalue":           balance.Float(7.9),
		"oblivionstaffrechargerate":      balance.Float(2.99999999),
		"maxtrapcount":                   balance.Float(16777219),
		"maxbombercount":                 balance.Float(2.25),
	}}
	var generator monsterGeneratorState54E930
	monsterGeneratorLoadBalance54E930(&generator, s.monsterGeneratorNativeDeps54E930(MonsterGeneratorRuntime54E930{
		FloatToInt: X87TruncateSignedDWORD419A70,
	}))
	// The balance decimal inputs are stored at 00419C94 before these consumers.
	if generator.hardcoreStage != 2 || generator.hardcoreRateIncrease != 2 ||
		math.Float32bits(generator.hardcoreSpawnCap) != 0x42c7ffff || generator.spawnRates != [5]uint32{2, 7} {
		t.Fatalf("generator stage=%d increment=%d cap=%08x rates=%v", generator.hardcoreStage,
			generator.hardcoreRateIncrease, math.Float32bits(generator.hardcoreSpawnCap), generator.spawnRates)
	}
	staff := &Object{ObjClass: object.ClassWand, ObjSubClass: object.SubClass(object.WeaponStaffOblivionOrb)}
	if got := obeliskRechargeRate53C940(staff, obeliskUpdateServerDeps53C580(s, ObeliskUpdateRuntime53C580{})); got != 2 {
		t.Fatalf("Oblivion Staff recharge rate=%d want=2", got)
	}
	book := spellBookInsertServerDeps4FE340(s, SpellBookInsertRuntime4FE340{})
	traps := x87TruncSignedQwordLow566DCC(book.balanceFloat(spellBookInsertMaxTrapKey4FE340))
	bombers := x87TruncSignedQwordLow566DCC(book.balanceFloat(spellBookInsertMaxBomberKey4FE340))
	if traps != 16777218 || bombers != 2 {
		t.Fatalf("spell book caps traps=%d bombers=%d want=16777218/2", traps, bombers)
	}
}

func TestShopRepairBalanceStore50E75E(t *testing.T) {
	s := new(Server)
	s.Balance.file = &balance.File{Global: balance.Config{
		"repaircoefficient": balance.Float(1.33333333),
	}}
	item := &Object{ObjClass: object.ClassArmor, Worth: 6, HealthData: &HealthData{Cur: 1, Max: 2}}
	// The original 00419C94 and 0050E75E produce 0x407fffff before FISTP.
	if cost := s.ShopItemCostByModeNative50E3D0(2, nil, item); cost != 3 {
		t.Fatalf("repair cost=%d want=3", cost)
	}
}

func TestDefaultDamageFieldGuideBalanceStore4FB066(t *testing.T) {
	s := new(Server)
	s.Balance.file = &balance.File{Global: balance.Config{
		"fieldguidedamagebonus": balance.Float(1.49999999),
	}}
	const creature = "Urchin"
	s.Types.byInd = []*ObjectType{nil, {id: creature, ind: 1}}
	victim := &Object{ObjClass: object.ClassMonster, TypeInd: 1}
	player := &Player{}
	source := &Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(&PlayerUpdateData{Player: player})}
	if result := s.DefaultDamageFieldGuide4E0B30(source, victim, 3); result != 3 {
		t.Fatalf("damage without guide=%d want=3", result)
	}
	player.BeastScrollLvl[slices.Index(rewardFieldGuideNames4F0D20[:], creature)] = 1
	// Expected values captured at 004FB066 with the original balance store.
	for _, tc := range []struct{ damage, want int32 }{
		{3, 4}, {7, 10}, {-7, -9}, {16777219, 25165826}, {math.MaxInt32, math.MinInt32},
	} {
		if result := s.DefaultDamageFieldGuide4E0B30(source, victim, tc.damage); result != tc.want {
			t.Errorf("field guide damage(%d)=%d want=%d", tc.damage, result, tc.want)
		}
	}
}
