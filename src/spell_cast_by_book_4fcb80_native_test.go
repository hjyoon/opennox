package opennox

import (
	"encoding/binary"
	"image"
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestSpellCastByBookNative4FCB80Layouts(t *testing.T) {
	wantMagicSize := uintptr(60)
	wantMagicObject := uintptr(4)
	wantMagicSpells := uintptr(8)
	wantMagicIndex := uintptr(28)
	wantMagicLeaf := uintptr(32)
	wantMagicProgress := uintptr(36)
	wantMagicFrame := uintptr(40)
	wantMagicDelay := uintptr(44)
	wantMagicTarget := uintptr(48)
	wantMagicNext := uintptr(52)
	wantMagicPrev := uintptr(56)
	wantObjectClass := uintptr(8)
	wantObjectFlags := uintptr(16)
	wantObjectUpdate := uintptr(748)
	wantUpdateLeaf := uintptr(184)
	wantUpdateProgress := uintptr(188)
	wantUpdateTraps := uintptr(192)
	wantUpdateTrapCount := uintptr(212)
	wantUpdateCastStart := uintptr(216)
	wantUpdateCastX := uintptr(220)
	wantUpdateCastY := uintptr(224)
	wantUpdatePlayer := uintptr(276)
	wantUpdateCursorObject := uintptr(288)
	wantPlayerIndex := uintptr(2064)
	wantPlayerCursor := uintptr(2284)
	wantPlayerTarget := uintptr(3640)
	wantLeafChildren := uintptr(4)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		wantMagicSize = 80
		wantMagicObject = 8
		wantMagicSpells = 16
		wantMagicIndex = 36
		wantMagicLeaf = 40
		wantMagicProgress = 48
		wantMagicFrame = 52
		wantMagicDelay = 56
		wantMagicTarget = 60
		wantMagicNext = 64
		wantMagicPrev = 72
		wantObjectClass = 12
		wantObjectFlags = 20
		wantObjectUpdate = 872
		wantUpdateLeaf = 232
		wantUpdateProgress = 240
		wantUpdateTraps = 244
		wantUpdateTrapCount = 264
		wantUpdateCastStart = 268
		wantUpdateCastX = 272
		wantUpdateCastY = 280
		wantUpdatePlayer = 336
		wantUpdateCursorObject = 360
		wantPlayerIndex = 2068
		wantPlayerCursor = 2288
		wantPlayerTarget = 4928
		wantLeafChildren = 8
	}

	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"MagicEntityClass size", unsafe.Sizeof(server.MagicEntityClass{}), wantMagicSize},
		{"MagicEntityClass.Caster", unsafe.Offsetof(server.MagicEntityClass{}.Caster), wantMagicObject},
		{"MagicEntityClass.SpellIDs", unsafe.Offsetof(server.MagicEntityClass{}.SpellIDs), wantMagicSpells},
		{"MagicEntityClass.SpellIndex", unsafe.Offsetof(server.MagicEntityClass{}.SpellIndex), wantMagicIndex},
		{"MagicEntityClass.GlyphMode", unsafe.Offsetof(server.MagicEntityClass{}.GlyphMode), wantMagicIndex + 1},
		{"MagicEntityClass.SpellIndexPadding", unsafe.Offsetof(server.MagicEntityClass{}.SpellIndexPadding), wantMagicIndex + 2},
		{"MagicEntityClass.PhonemeNode", unsafe.Offsetof(server.MagicEntityClass{}.PhonemeNode), wantMagicLeaf},
		{"MagicEntityClass.PhonemeIndex", unsafe.Offsetof(server.MagicEntityClass{}.PhonemeIndex), wantMagicProgress},
		{"MagicEntityClass.NextGestureFrame", unsafe.Offsetof(server.MagicEntityClass{}.NextGestureFrame), wantMagicFrame},
		{"MagicEntityClass.GestureDelay", unsafe.Offsetof(server.MagicEntityClass{}.GestureDelay), wantMagicDelay},
		{"MagicEntityClass.TargetMode", unsafe.Offsetof(server.MagicEntityClass{}.TargetMode), wantMagicTarget},
		{"MagicEntityClass.Next", unsafe.Offsetof(server.MagicEntityClass{}.Next), wantMagicNext},
		{"MagicEntityClass.Prev", unsafe.Offsetof(server.MagicEntityClass{}.Prev), wantMagicPrev},
		{"Object.ObjClass", unsafe.Offsetof(server.Object{}.ObjClass), wantObjectClass},
		{"Object.ObjFlags", unsafe.Offsetof(server.Object{}.ObjFlags), wantObjectFlags},
		{"Object.UpdateData", unsafe.Offsetof(server.Object{}.UpdateData), wantObjectUpdate},
		{"PlayerUpdateData.SpellPhonemeLeaf", unsafe.Offsetof(server.PlayerUpdateData{}.SpellPhonemeLeaf), wantUpdateLeaf},
		{"PlayerUpdateData.BookCastInProgress", unsafe.Offsetof(server.PlayerUpdateData{}.BookCastInProgress), wantUpdateProgress},
		{"PlayerUpdateData.PreparedSpellIDs", unsafe.Offsetof(server.PlayerUpdateData{}.PreparedSpellIDs), wantUpdateTraps},
		{"PlayerUpdateData.PreparedSpellCount", unsafe.Offsetof(server.PlayerUpdateData{}.PreparedSpellCount), wantUpdateTrapCount},
		{"PlayerUpdateData.SpellCastStartFrame", unsafe.Offsetof(server.PlayerUpdateData{}.SpellCastStartFrame), wantUpdateCastStart},
		{"PlayerUpdateData.SpellTargetX", unsafe.Offsetof(server.PlayerUpdateData{}.SpellTargetX), wantUpdateCastX},
		{"PlayerUpdateData.SpellTargetY", unsafe.Offsetof(server.PlayerUpdateData{}.SpellTargetY), wantUpdateCastY},
		{"PlayerUpdateData.Player", unsafe.Offsetof(server.PlayerUpdateData{}.Player), wantUpdatePlayer},
		{"PlayerUpdateData.CursorObj", unsafe.Offsetof(server.PlayerUpdateData{}.CursorTarget), wantUpdateCursorObject},
		{"Player.PlayerInd", unsafe.Offsetof(server.Player{}.PlayerInd), wantPlayerIndex},
		{"Player.CursorVec", unsafe.Offsetof(server.Player{}.CursorVec), wantPlayerCursor},
		{"Player.SpellTarget", unsafe.Offsetof(server.Player{}.SpellTarget), wantPlayerTarget},
		{"PhonemeLeaf.SpellID", unsafe.Offsetof(server.PhonemeLeaf{}.SpellID), 0},
		{"PhonemeLeaf.Children", unsafe.Offsetof(server.PhonemeLeaf{}.Children), wantLeafChildren},
		{"Settings.BroadcastGestures", unsafe.Offsetof(server.Settings{}.BroadcastGestures), 62},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
}

func TestSpellCastByBookNative4FCB80PreservesOnePastAliases(t *testing.T) {
	node := &server.MagicEntityClass{
		SpellIDs:          [5]int32{1, -2, math.MinInt32, math.MaxInt32, 0x12345678},
		SpellIndex:        0xd4,
		GlyphMode:         0xc3,
		SpellIndexPadding: 0xa1b2,
	}
	for i, want := range node.SpellIDs {
		if got := spellBookSpellNative4FCB80(node, i); got != want {
			t.Fatalf("spell slot %d = %#x, want %#x", i, got, want)
		}
	}
	if got, want := uint32(spellBookSpellNative4FCB80(node, 5)), uint32(0xa1b2c3d4); got != want {
		t.Fatalf("packed control slot = %#x, want %#x", got, want)
	}

	update := &server.PlayerUpdateData{
		PreparedSpellIDs:   [5]uint32{1, 2, 3, 4, 0xfedcba98},
		PreparedSpellCount: 0xaabbcc05,
	}
	if got := uint32(spellBookPreparedSpellNative4FCB80(update, 4)); got != 0xfedcba98 {
		t.Fatalf("trap slot four = %#x", got)
	}
	if got := uint32(spellBookPreparedSpellNative4FCB80(update, 5)); got != 0xaabbcc05 {
		t.Fatalf("trap count alias = %#x", got)
	}
	spellBookStorePreparedSpellNative4FCB80(update, 5, int32(0x11223344))
	if update.PreparedSpellCount != 0x11223344 {
		t.Fatalf("trap count after aliased store = %#x", update.PreparedSpellCount)
	}
	hooks := spellCastByBookNativeHooks4FCB80(spellCastByBookNativeDeps4FCB80{})
	hooks.storePreparedSpellCountLow(update, 0x45)
	if update.PreparedSpellCount != 0x11223345 {
		t.Fatalf("trap count after low-byte increment = %#x", update.PreparedSpellCount)
	}

	for _, call := range []func(){
		func() { spellBookSpellNative4FCB80(node, 6) },
		func() { spellBookPreparedSpellNative4FCB80(update, 6) },
		func() { spellBookStorePreparedSpellNative4FCB80(update, 6, 1) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("native-width boundary crossing did not fault")
				}
			}()
			call()
		}()
	}
}

func spellBookUnexpectedNativeDeps4FCB80(t *testing.T) spellCastByBookNativeDeps4FCB80 {
	t.Helper()
	fail := func(name string) { t.Fatalf("unexpected native dependency: %s", name) }
	return spellCastByBookNativeDeps4FCB80{
		loadHead:  func() *server.MagicEntityClass { fail("loadHead"); return nil },
		storeHead: func(*server.MagicEntityClass) { fail("storeHead") },
		loadAllocator: func() alloc.ClassT[server.MagicEntityClass] {
			fail("loadAllocator")
			return alloc.ClassT[server.MagicEntityClass]{}
		},
		freeFirst: func(alloc.ClassT[server.MagicEntityClass], *server.MagicEntityClass) { fail("freeFirst") },
		loadFrame: func() uint32 { fail("loadFrame"); return 0 },
		reportStart: func(ntype.PlayerInd, uint8, uint8) {
			fail("reportStart")
		},
		loadSettings: func() *server.Settings { fail("loadSettings"); return nil },
		loadPhonemes: func(spell.ID) []spell.Phoneme { fail("loadPhonemes"); return nil },
		loadSuppress: func() uint32 { fail("loadSuppress"); return 0 },
		broadcast:    func(*server.Object, int8) { fail("broadcast") },
		advanceLeaf: func(*server.PhonemeLeaf, spell.Phoneme) *server.PhonemeLeaf {
			fail("advanceLeaf")
			return nil
		},
		phonemeRoot:  func() *server.PhonemeLeaf { fail("phonemeRoot"); return nil },
		informResult: func(ntype.PlayerInd, uint8, int32) { fail("informResult") },
		chargeMana: func(*server.Object, spell.ID, int32) int32 {
			fail("chargeMana")
			return 0
		},
		audioEvent:  func(sound.ID, *server.Object, int32, uint32) { fail("audioEvent") },
		playerSpell: func(*server.Object) { fail("playerSpell") },
		castByUser:  func(spell.ID, int, *server.Object, *server.SpellAcceptArg) { fail("castByUser") },
	}
}

func TestSpellCastByBookNative4FCB80BindsMismatchPointersAndFields(t *testing.T) {
	leafA := &server.PhonemeLeaf{SpellID: 3}
	leafB := &server.PhonemeLeaf{SpellID: 9}
	player := &server.Player{PlayerInd: 0xe7}
	update := &server.PlayerUpdateData{Player: player}
	objectA := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
	objectB := &server.Object{ObjClass: object.ClassPlayer}
	node := &server.MagicEntityClass{
		Caster:       objectA,
		SpellIDs:     [5]int32{0x109},
		PhonemeNode:  leafA,
		GestureDelay: math.MaxUint32,
		SpellIndex:   0,
		PhonemeIndex: 0,
	}
	settings := new(server.Settings)
	binary.LittleEndian.PutUint32(settings.BroadcastGestures[:], 0x01020304)
	phonemes := []spell.Phoneme{spell.Phoneme(5)}

	deps := spellBookUnexpectedNativeDeps4FCB80(t)
	deps.loadHead = func() *server.MagicEntityClass { return node }
	frameCalls := 0
	deps.loadFrame = func() uint32 {
		frameCalls++
		return uint32(99 + frameCalls)
	}
	deps.reportStart = func(index ntype.PlayerInd, message, spellLow uint8) {
		if index != ntype.PlayerInd(0xe7) || message != 112 || spellLow != 9 {
			t.Fatalf("start report = %d/%d/%d", index, message, spellLow)
		}
	}
	deps.loadSettings = func() *server.Settings { return settings }
	deps.loadPhonemes = func(id spell.ID) []spell.Phoneme {
		if id != spell.ID(0x109) {
			t.Fatalf("phoneme spell = %#x", id)
		}
		return phonemes
	}
	deps.loadSuppress = func() uint32 { return 1 }
	deps.broadcast = func(got *server.Object, phoneme int8) {
		if got != objectA || phoneme != 5 {
			t.Fatalf("broadcast = %p/%d, want %p/5", got, phoneme, objectA)
		}
		node.Caster = objectB
	}
	deps.advanceLeaf = func(got *server.PhonemeLeaf, phoneme spell.Phoneme) *server.PhonemeLeaf {
		if got != leafA || phoneme != spell.Phoneme(5) {
			t.Fatalf("advance = %p/%d, want %p/5", got, phoneme, leafA)
		}
		return leafB
	}

	spellCastByBookNative4FCB80(deps)
	if frameCalls != 2 {
		t.Fatalf("frame calls = %d, want 2", frameCalls)
	}
	if node.PhonemeNode != leafB || update.SpellPhonemeLeaf != leafB {
		t.Fatalf("leaf state = %p/%p, want %p", node.PhonemeNode, update.SpellPhonemeLeaf, leafB)
	}
	if node.PhonemeIndex != 1 || node.NextGestureFrame != 100 {
		t.Fatalf("progress/deadline = %d/%d, want 1/100", node.PhonemeIndex, node.NextGestureFrame)
	}
	if node.Caster != objectB {
		t.Fatalf("live object pointer = %p, want %p", node.Caster, objectB)
	}

	assertSpellBookNativePointers4FCB80(t, map[string]unsafe.Pointer{
		"node": unsafe.Pointer(node), "object-a": unsafe.Pointer(objectA), "object-b": unsafe.Pointer(objectB),
		"update": unsafe.Pointer(update), "player": unsafe.Pointer(player), "leaf-a": unsafe.Pointer(leafA),
		"leaf-b": unsafe.Pointer(leafB), "settings": unsafe.Pointer(settings),
	})
	runtime.KeepAlive(node)
	runtime.KeepAlive(objectA)
	runtime.KeepAlive(objectB)
	runtime.KeepAlive(update)
	runtime.KeepAlive(player)
	runtime.KeepAlive(leafA)
	runtime.KeepAlive(leafB)
	runtime.KeepAlive(settings)
}

func TestSpellCastByBookNative4FCB80FinalPlayerAndUnlink(t *testing.T) {
	leaf := &server.PhonemeLeaf{SpellID: int32(spell.SPELL_GLYPH)}
	target := new(server.Object)
	player := &server.Player{PlayerInd: 19, CursorVec: image.Pt(123, -456)}
	if unsafe.Sizeof(uintptr(0)) == 8 {
		largeX, largeY := int64(1)<<32|123, -(int64(1)<<32)-456
		player.CursorVec = image.Pt(int(largeX), int(largeY))
	}
	update := &server.PlayerUpdateData{
		Player:              player,
		CursorTarget:        target,
		SpellCastStartFrame: 0xaabbccdd,
		BookCastInProgress:  0xee,
		PreparedSpellCount:  0x55667788,
	}
	unit := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
	node := &server.MagicEntityClass{
		Caster:       unit,
		SpellIDs:     [5]int32{int32(spell.SPELL_GLYPH)},
		PhonemeNode:  leaf,
		PhonemeIndex: 1,
	}
	allocatorClass := new(alloc.Class)
	allocator := alloc.ClassT[server.MagicEntityClass]{Class: allocatorClass}
	head := node
	freed := false

	deps := spellBookUnexpectedNativeDeps4FCB80(t)
	deps.loadHead = func() *server.MagicEntityClass { return head }
	deps.storeHead = func(value *server.MagicEntityClass) { head = value }
	deps.loadAllocator = func() alloc.ClassT[server.MagicEntityClass] { return allocator }
	deps.freeFirst = func(got alloc.ClassT[server.MagicEntityClass], value *server.MagicEntityClass) {
		if got.Class != allocatorClass || value != node {
			t.Fatalf("free = %p/%p, want %p/%p", got.Class, value, allocatorClass, node)
		}
		freed = true
	}
	deps.loadFrame = func() uint32 { return 100 }
	deps.playerSpell = func(got *server.Object) {
		if got != unit || player.SpellTarget != target || update.SpellTargetX != 123 || update.SpellTargetY != -456 {
			t.Fatalf("player spell state = unit %p target %p pos %d/%d", got, player.SpellTarget, update.SpellTargetX, update.SpellTargetY)
		}
		update.SpellCastStartFrame = 0x11223344
		update.BookCastInProgress = 0x55
		update.PreparedSpellCount = 0x99aabbcc
	}

	spellCastByBookNative4FCB80(deps)
	if head != nil || !freed {
		t.Fatalf("head/freed = %p/%t, want nil/true", head, freed)
	}
	if player.SpellTarget != target {
		t.Fatalf("target = %p, want %p", player.SpellTarget, target)
	}
	if update.SpellTargetX != 123 || update.SpellTargetY != -456 {
		t.Fatalf("stored cast position = %d/%d, want 123/-456", update.SpellTargetX, update.SpellTargetY)
	}
	if update.SpellCastStartFrame != 0 || update.BookCastInProgress != 0 || update.PreparedSpellCount != 0x99aabb00 {
		t.Fatalf("cleared state = start %#x casting %#x trap count %#x", update.SpellCastStartFrame, update.BookCastInProgress, update.PreparedSpellCount)
	}

	assertSpellBookNativePointers4FCB80(t, map[string]unsafe.Pointer{
		"node": unsafe.Pointer(node), "unit": unsafe.Pointer(unit), "update": unsafe.Pointer(update),
		"player": unsafe.Pointer(player), "leaf": unsafe.Pointer(leaf), "target": unsafe.Pointer(target),
		"allocator": unsafe.Pointer(allocatorClass),
	})
	runtime.KeepAlive(node)
	runtime.KeepAlive(unit)
	runtime.KeepAlive(update)
	runtime.KeepAlive(player)
	runtime.KeepAlive(leaf)
	runtime.KeepAlive(target)
	runtime.KeepAlive(allocatorClass)
}

func TestSpellCastByBookNative4FCB80NonPlayerUsesNilCastArgument(t *testing.T) {
	leaf := &server.PhonemeLeaf{SpellID: 9}
	unit := new(server.Object)
	node := &server.MagicEntityClass{Caster: unit, SpellIDs: [5]int32{9}, PhonemeNode: leaf, PhonemeIndex: 1}
	head := node
	deps := spellBookUnexpectedNativeDeps4FCB80(t)
	deps.loadHead = func() *server.MagicEntityClass { return head }
	deps.storeHead = func(value *server.MagicEntityClass) { head = value }
	deps.loadAllocator = func() alloc.ClassT[server.MagicEntityClass] {
		return alloc.ClassT[server.MagicEntityClass]{}
	}
	deps.freeFirst = func(class alloc.ClassT[server.MagicEntityClass], got *server.MagicEntityClass) {
		if class.Class != nil || got != node {
			t.Fatalf("free = %p/%p", class.Class, got)
		}
	}
	deps.loadFrame = func() uint32 { return 1 }
	deps.castByUser = func(id spell.ID, level int, got *server.Object, arg *server.SpellAcceptArg) {
		if id != 9 || level != -1 || got != unit || arg != nil {
			t.Fatalf("cast = %d/%d/%p/%p, want 9/-1/%p/nil", id, level, got, arg, unit)
		}
	}

	spellCastByBookNative4FCB80(deps)
	if head != nil {
		t.Fatalf("head = %p, want nil", head)
	}
	assertSpellBookNativePointers4FCB80(t, map[string]unsafe.Pointer{
		"node": unsafe.Pointer(node), "unit": unsafe.Pointer(unit), "leaf": unsafe.Pointer(leaf),
	})
	runtime.KeepAlive(node)
	runtime.KeepAlive(unit)
	runtime.KeepAlive(leaf)
}

func TestSpellCastByBookNative4FCB80CancelsMissingGesture(t *testing.T) {
	const firstFrame, delay = 100, 3
	root := &server.PhonemeLeaf{SpellID: int32(spell.SPELL_FIREBALL)}
	update := &server.PlayerUpdateData{
		Player:              &server.Player{PlayerInd: 7},
		State:               server.PlayerStateCastSpell,
		SpellPhonemeLeaf:    root,
		SpellCastStartFrame: firstFrame,
		BookCastInProgress:  1,
		PreparedSpellCount:  0xaabbcc02,
		ManaCur:             37,
	}
	unit := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
	next := &server.MagicEntityClass{Caster: new(server.Object), NextGestureFrame: firstFrame + 10}
	node := &server.MagicEntityClass{
		Caster:           unit,
		SpellIDs:         [5]int32{int32(spell.SPELL_ANCHOR)},
		PhonemeNode:      root,
		NextGestureFrame: firstFrame,
		GestureDelay:     delay,
		Next:             next,
	}
	next.Prev = node
	head, frame := node, uint32(firstFrame)
	var notifications, broadcasts, messages, freed int

	deps := spellBookUnexpectedNativeDeps4FCB80(t)
	deps.loadHead = func() *server.MagicEntityClass { return head }
	deps.storeHead = func(value *server.MagicEntityClass) { head = value }
	deps.loadFrame = func() uint32 { return frame }
	deps.reportStart = func(index ntype.PlayerInd, message, id uint8) {
		if index != 7 || message != spellBookStartMessage4FCB80 || id != uint8(spell.SPELL_ANCHOR) {
			t.Fatalf("start report = %d/%d/%d", index, message, id)
		}
		notifications++
	}
	deps.loadSettings = func() *server.Settings { return new(server.Settings) }
	deps.loadSuppress = func() uint32 { return 0 }
	deps.loadPhonemes = func(id spell.ID) []spell.Phoneme {
		if id != spell.SPELL_ANCHOR {
			t.Fatalf("loaded gestures for %v", id)
		}
		return []spell.Phoneme{spell.PhonEnd}
	}
	deps.broadcast = func(object *server.Object, phoneme int8) {
		if object != unit || spell.Phoneme(phoneme) != spell.PhonEnd {
			t.Fatalf("broadcast = caster %p, phoneme %d", object, phoneme)
		}
		broadcasts++
	}
	deps.advanceLeaf = (*server.PhonemeLeaf).Next
	deps.playerSpell = func(object *server.Object) {
		playerSpellNative4FB2A0(object, playerSpellNativeDeps4FB2A0{
			phonemeRoot: root,
			setState: func(got *server.Object, state server.PlayerState) {
				if got != unit || state != server.PlayerStateIdle {
					t.Fatalf("cancel state = caster %p, state %v", got, state)
				}
				update.State = state
			},
			unknownMessage: func() string { return "SpellUnknown" },
			lineMessage: func(got *server.Object, message string) {
				if got != unit || message != "SpellUnknown" {
					t.Fatalf("cancel notice = caster %p, message %q", got, message)
				}
				messages++
			},
		})
	}
	deps.loadAllocator = func() alloc.ClassT[server.MagicEntityClass] { return alloc.ClassT[server.MagicEntityClass]{} }
	deps.freeFirst = func(_ alloc.ClassT[server.MagicEntityClass], got *server.MagicEntityClass) {
		if got != node || head != next || next.Prev != nil || update.BookCastInProgress != 0 {
			t.Fatalf("free before cast and queue cleanup: node %p, head %p, prev %p, casting %d", got, head, next.Prev, update.BookCastInProgress)
		}
		freed++
	}

	spellCastByBookNative4FCB80(deps)
	if notifications != 1 || broadcasts != 1 || node.PhonemeNode != nil || node.PhonemeIndex != 1 || node.NextGestureFrame != firstFrame+delay {
		t.Fatalf("first frame = reports %d, broadcasts %d, node %+v", notifications, broadcasts, node)
	}
	frame += delay - 1
	spellCastByBookNative4FCB80(deps)
	if head != node || freed != 0 || messages != 0 {
		t.Fatalf("cancel before the next frame: head %p, frees %d, messages %d", head, freed, messages)
	}
	frame++
	spellCastByBookNative4FCB80(deps)
	if notifications != 1 || broadcasts != 1 || messages != 1 || freed != 1 || head != next {
		t.Fatalf("cancel = reports %d, broadcasts %d, messages %d, frees %d, head %p", notifications, broadcasts, messages, freed, head)
	}
	if update.SpellCastStartFrame != 0 || update.BookCastInProgress != 0 || update.PreparedSpellCount != 0xaabbcc00 ||
		update.State != server.PlayerStateIdle || update.SpellPhonemeLeaf != nil || update.ManaCur != 37 {
		t.Fatalf("cancelled player state: frame %d, casting %d, prepared %#x, state %v, leaf %p, mana %d",
			update.SpellCastStartFrame, update.BookCastInProgress, update.PreparedSpellCount, update.State, update.SpellPhonemeLeaf, update.ManaCur)
	}
}

func TestSpellCastByBookNative4FCB80KeepsManualGesture(t *testing.T) {
	manual := &server.PhonemeLeaf{SpellID: int32(spell.SPELL_MAGIC_MISSILE)}
	update := &server.PlayerUpdateData{
		State:               server.PlayerStateCastSpell,
		SpellPhonemeLeaf:    manual,
		SpellCastStartFrame: 81,
		PreparedSpellCount:  2,
	}
	unit := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
	node := &server.MagicEntityClass{Caster: unit, PhonemeIndex: 1}
	head, freed := node, false
	deps := spellBookUnexpectedNativeDeps4FCB80(t)
	deps.loadHead = func() *server.MagicEntityClass { return head }
	deps.storeHead = func(value *server.MagicEntityClass) { head = value }
	deps.loadFrame = func() uint32 { return 100 }
	deps.loadAllocator = func() alloc.ClassT[server.MagicEntityClass] { return alloc.ClassT[server.MagicEntityClass]{} }
	deps.freeFirst = func(_ alloc.ClassT[server.MagicEntityClass], got *server.MagicEntityClass) {
		if got != node {
			t.Fatalf("freed %p, want %p", got, node)
		}
		freed = true
	}

	spellCastByBookNative4FCB80(deps)
	if head != nil || !freed {
		t.Fatalf("stale book state = head %p, freed %t", head, freed)
	}
	if update.SpellPhonemeLeaf != manual || update.SpellCastStartFrame != 81 || update.State != server.PlayerStateCastSpell || update.PreparedSpellCount != 2 {
		t.Fatalf("manual gesture state: leaf %p, frame %d, state %v, prepared %d",
			update.SpellPhonemeLeaf, update.SpellCastStartFrame, update.State, update.PreparedSpellCount)
	}
}

func assertSpellBookNativePointers4FCB80(t *testing.T, pointers map[string]unsafe.Pointer) {
	t.Helper()
	if unsafe.Sizeof(uintptr(0)) != 8 {
		return
	}
	for name, pointer := range pointers {
		if value := uintptr(pointer); value <= math.MaxUint32 {
			t.Fatalf("%s pointer = %#x, want native address above 4 GiB", name, value)
		}
	}
}
