package server

import (
	"math"
	"runtime"
	"testing"
	"unsafe"
)

func TestSpellBookInsertNative4FE340Layouts(t *testing.T) {
	wantObjectClass := uintptr(8)
	wantObjectFlags := uintptr(16)
	wantObjectUpdate := uintptr(748)
	wantCasting := uintptr(188)
	wantCastStart := uintptr(216)
	wantCurTraps := uintptr(244)
	wantUpdatePlayer := uintptr(276)
	wantUpdateTrade := uintptr(280)
	wantPlayerIndex := uintptr(2064)
	wantSpellLevels := uintptr(3696)
	wantEntitySize := uintptr(60)
	wantEntityObject := uintptr(4)
	wantEntitySpells := uintptr(8)
	wantEntitySpellIndex := uintptr(28)
	wantEntityGlyphMode := uintptr(29)
	wantEntityDefinitions := uintptr(32)
	wantPhonemeIndex := uintptr(36)
	wantEntityFrame := uintptr(40)
	wantEntityDelay := uintptr(44)
	wantEntityTargetMode := uintptr(48)
	wantEntityNext := uintptr(52)
	wantEntityPrev := uintptr(56)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		wantObjectClass = 12
		wantObjectFlags = 20
		wantObjectUpdate = 872
		wantCasting = 240
		wantCastStart = 268
		wantCurTraps = 304
		wantUpdatePlayer = 336
		wantUpdateTrade = 344
		wantPlayerIndex = 2068
		wantSpellLevels = 4992
		wantEntitySize = 80
		wantEntityObject = 8
		wantEntitySpells = 16
		wantEntitySpellIndex = 36
		wantEntityGlyphMode = 37
		wantEntityDefinitions = 40
		wantPhonemeIndex = 48
		wantEntityFrame = 52
		wantEntityDelay = 56
		wantEntityTargetMode = 60
		wantEntityNext = 64
		wantEntityPrev = 72
	}

	for _, check := range []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"Object.ObjClass", unsafe.Offsetof(Object{}.ObjClass), wantObjectClass},
		{"Object.ObjFlags", unsafe.Offsetof(Object{}.ObjFlags), wantObjectFlags},
		{"Object.UpdateData", unsafe.Offsetof(Object{}.UpdateData), wantObjectUpdate},
		{"PlayerUpdateData.BookCastInProgress", unsafe.Offsetof(PlayerUpdateData{}.BookCastInProgress), wantCasting},
		{"PlayerUpdateData.SpellCastStartFrame", unsafe.Offsetof(PlayerUpdateData{}.SpellCastStartFrame), wantCastStart},
		{"PlayerUpdateData.ActiveGlyphCount", unsafe.Offsetof(PlayerUpdateData{}.ActiveGlyphCount), wantCurTraps},
		{"PlayerUpdateData.Player", unsafe.Offsetof(PlayerUpdateData{}.Player), wantUpdatePlayer},
		{"PlayerUpdateData.Trade70", unsafe.Offsetof(PlayerUpdateData{}.TradeSession), wantUpdateTrade},
		{"Player.PlayerInd", unsafe.Offsetof(Player{}.PlayerInd), wantPlayerIndex},
		{"Player.SpellLvl", unsafe.Offsetof(Player{}.SpellLvl), wantSpellLevels},
		{"MagicEntityClass size", unsafe.Sizeof(MagicEntityClass{}), wantEntitySize},
		{"MagicEntityClass.Caster", unsafe.Offsetof(MagicEntityClass{}.Caster), wantEntityObject},
		{"MagicEntityClass.SpellIDs", unsafe.Offsetof(MagicEntityClass{}.SpellIDs), wantEntitySpells},
		{"MagicEntityClass.SpellIndex", unsafe.Offsetof(MagicEntityClass{}.SpellIndex), wantEntitySpellIndex},
		{"MagicEntityClass.GlyphMode", unsafe.Offsetof(MagicEntityClass{}.GlyphMode), wantEntityGlyphMode},
		{"MagicEntityClass.PhonemeNode", unsafe.Offsetof(MagicEntityClass{}.PhonemeNode), wantEntityDefinitions},
		{"MagicEntityClass.PhonemeIndex", unsafe.Offsetof(MagicEntityClass{}.PhonemeIndex), wantPhonemeIndex},
		{"MagicEntityClass.NextGestureFrame", unsafe.Offsetof(MagicEntityClass{}.NextGestureFrame), wantEntityFrame},
		{"MagicEntityClass.GestureDelay", unsafe.Offsetof(MagicEntityClass{}.GestureDelay), wantEntityDelay},
		{"MagicEntityClass.TargetMode", unsafe.Offsetof(MagicEntityClass{}.TargetMode), wantEntityTargetMode},
		{"MagicEntityClass.Next", unsafe.Offsetof(MagicEntityClass{}.Next), wantEntityNext},
		{"MagicEntityClass.Prev", unsafe.Offsetof(MagicEntityClass{}.Prev), wantEntityPrev},
		{"spell width", unsafe.Sizeof(int32(0)), 4},
	} {
		if check.got != check.want {
			t.Errorf("%s on %s/%s = %d, want %d", check.name, runtime.GOOS, runtime.GOARCH, check.got, check.want)
		}
	}
}

func TestSpellBookInsertNative4FE340PreservesPointersAndFields(t *testing.T) {
	spells := [5]int32{spellBookInsertGlyph4FE340, 0, 0, 0, 0}
	player := &Player{PlayerInd: 0xe1}
	player.SpellLvl[spellBookInsertGlyph4FE340] = 1
	update := &PlayerUpdateData{
		Player:           player,
		ActiveGlyphCount: 0xffffff01,
	}
	unit := &Object{
		ObjClass:   0x80000004,
		UpdateData: unsafe.Pointer(update),
	}
	definitions := new(PhonemeLeaf)
	oldHead := new(MagicEntityClass)
	entity := &MagicEntityClass{
		SpellIDs:     [5]int32{-1, -1, -1, -1, -1},
		SpellIndex:   0xff,
		GlyphMode:    0xff,
		PhonemeIndex: 0xff,
		Prev:         oldHead,
	}
	currentHead := oldHead

	if unsafe.Sizeof(uintptr(0)) == 8 {
		for name, pointer := range map[string]uintptr{
			"unit":        uintptr(unsafe.Pointer(unit)),
			"sequence":    uintptr(unsafe.Pointer(&spells[0])),
			"player":      uintptr(unsafe.Pointer(player)),
			"update":      uintptr(unsafe.Pointer(update)),
			"entity":      uintptr(unsafe.Pointer(entity)),
			"definitions": uintptr(unsafe.Pointer(definitions)),
			"old head":    uintptr(unsafe.Pointer(oldHead)),
		} {
			if pointer <= math.MaxUint32 {
				t.Fatalf("%s pointer %#x does not exercise the native-width path", name, pointer)
			}
		}
	}

	var (
		state             int32 = -1
		frameLoads        int
		headLoads         int
		manaSequence      *int32
		manaCount         int32
		prechecked        []int32
		castGateSpell     int32
		castGateGlyphMode int32
		balanceKeys       []string
	)
	deps := spellBookInsertNativeDeps4FE340{
		manaPreflight: func(gotUnit *Object, sequence *int32, count int32) int32 {
			if gotUnit != unit {
				t.Fatalf("mana unit = %p, want %p", gotUnit, unit)
			}
			manaSequence, manaCount = sequence, count
			return 1
		},
		checkSummoned: func(*Object, int32) int32 {
			t.Fatal("non-conjurer path checked summoned-creature limit")
			return 0
		},
		countSlaves: func(*Object, uint32, uint32) int32 {
			t.Fatal("non-conjurer path counted slaves")
			return 0
		},
		balanceFloat: func(key string) float64 {
			balanceKeys = append(balanceKeys, key)
			return 2
		},
		spellPrecheck: func(gotUnit *Object, spellID int32) int32 {
			if gotUnit != unit {
				t.Fatalf("precheck unit = %p, want %p", gotUnit, unit)
			}
			prechecked = append(prechecked, spellID)
			return 0
		},
		spellCastGate: func(gotUnit *Object, spellID, glyphMode int32) int32 {
			if gotUnit != unit {
				t.Fatalf("cast-gate unit = %p, want %p", gotUnit, unit)
			}
			castGateSpell, castGateGlyphMode = spellID, glyphMode
			return 0
		},
		informResult: func(uint8, uint8, int32) {
			t.Fatal("successful insertion informed a failure")
		},
		audioEvent: func(int32, *Object, int32, uint32) {
			t.Fatal("successful insertion emitted a failure sound")
		},
		setPlayerState: func(gotUnit *Object, gotState int32) {
			if gotUnit != unit {
				t.Fatalf("state unit = %p, want %p", gotUnit, unit)
			}
			state = gotState
		},
		loadFrame: func() uint32 {
			frameLoads++
			if frameLoads == 1 {
				return 0x89abcdef
			}
			return 0x10203040
		},
		loadAllocator: func() SpellBookInsertAllocator4FE340 {
			if state != spellBookInsertState4FE340 || update.BookCastInProgress != 1 || update.SpellCastStartFrame != 0x89abcdef {
				t.Fatalf("allocator loaded before cast state mutation: state=%d casting=%d start=%#x", state, update.BookCastInProgress, update.SpellCastStartFrame)
			}
			return func() *MagicEntityClass { return entity }
		},
		loadDefinitions: func() *PhonemeLeaf {
			return definitions
		},
		loadHead: func() *MagicEntityClass {
			headLoads++
			return currentHead
		},
		storeHead: func(head *MagicEntityClass) {
			currentHead = head
		},
	}

	if got := spellBookInsertNative4FE340(unit, &spells[0], 1, -2, -3, deps); got != 1 {
		t.Fatalf("result = %d, want 1", got)
	}
	if manaSequence != &spells[0] || manaCount != 1 {
		t.Fatalf("mana args = (%p, %d), want (%p, 1)", manaSequence, manaCount, &spells[0])
	}
	if len(balanceKeys) != 1 || balanceKeys[0] != spellBookInsertMaxTrapKey4FE340 {
		t.Fatalf("balance keys = %v, want [%q]", balanceKeys, spellBookInsertMaxTrapKey4FE340)
	}
	if len(prechecked) != 1 || prechecked[0] != spellBookInsertGlyph4FE340 {
		t.Fatalf("prechecks = %v, want [%d]", prechecked, spellBookInsertGlyph4FE340)
	}
	if castGateSpell != spellBookInsertGlyph4FE340 || castGateGlyphMode != 1 {
		t.Fatalf("cast gate = (%d, %d), want (%d, 1)", castGateSpell, castGateGlyphMode, spellBookInsertGlyph4FE340)
	}
	if state != spellBookInsertState4FE340 || frameLoads != 2 {
		t.Fatalf("state/frame loads = (%d, %d), want (%d, 2)", state, frameLoads, spellBookInsertState4FE340)
	}
	if update.BookCastInProgress != 1 || update.SpellCastStartFrame != 0x89abcdef || update.Player != player {
		t.Fatalf("update mutated incorrectly: casting=%d start=%#x player=%p", update.BookCastInProgress, update.SpellCastStartFrame, update.Player)
	}
	if entity.Caster != unit || entity.PhonemeNode != definitions {
		t.Fatalf("entity pointers = (%p, %p), want (%p, %p)", entity.Caster, entity.PhonemeNode, unit, definitions)
	}
	if entity.SpellIDs != spells || entity.SpellIndex != 0 || entity.GlyphMode != 1 || entity.PhonemeIndex != 0 {
		t.Fatalf("entity gesture = (%v, %d, %d, %d), want (%v, 0, 1, 0)", entity.SpellIDs, entity.SpellIndex, entity.GlyphMode, entity.PhonemeIndex, spells)
	}
	if entity.NextGestureFrame != 0x10203040 || entity.GestureDelay != math.MaxUint32-1 || entity.TargetMode != math.MaxUint32-2 {
		t.Fatalf("entity scalars = (%#x, %#x, %#x)", entity.NextGestureFrame, entity.GestureDelay, entity.TargetMode)
	}
	if headLoads != 2 || entity.Next != oldHead || entity.Prev != nil || oldHead.Prev != entity || currentHead != entity {
		t.Fatalf("queue mismatch: loads=%d next=%p prev=%p old.prev=%p head=%p", headLoads, entity.Next, entity.Prev, oldHead.Prev, currentHead)
	}
}
