package opennox

import (
	"encoding/binary"

	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type spellCastByBookNativeDeps4FCB80 struct {
	loadHead      func() *server.MagicEntityClass
	storeHead     func(*server.MagicEntityClass)
	loadAllocator func() alloc.ClassT[server.MagicEntityClass]
	freeFirst     func(alloc.ClassT[server.MagicEntityClass], *server.MagicEntityClass)
	loadFrame     func() uint32
	reportStart   func(ntype.PlayerInd, uint8, uint8)
	loadSettings  func() *server.Settings
	loadPhonemes  func(spell.ID) []spell.Phoneme
	loadSuppress  func() uint32
	broadcast     func(*server.Object, int8)
	advanceLeaf   func(*server.PhonemeLeaf, spell.Phoneme) *server.PhonemeLeaf
	phonemeRoot   func() *server.PhonemeLeaf
	informResult  func(ntype.PlayerInd, uint8, int32)
	chargeMana    func(*server.Object, spell.ID, int32) int32
	audioEvent    func(sound.ID, *server.Object, int32, uint32)
	playerSpell   func(*server.Object)
	castByUser    func(spell.ID, int, *server.Object, *server.SpellAcceptArg)
}

// spellBookSpellNative4FCB80 maps the PE32 record's contiguous spell dwords
// onto the native-width record. Slot five aliases the packed control dword at
// original offset 28; later slots would cross a widened pointer and therefore
// deliberately fault instead of truncating it.
func spellBookSpellNative4FCB80(node *server.MagicEntityClass, index int) int32 {
	if index >= 0 && index < len(node.SpellIDs) {
		return node.SpellIDs[index]
	}
	if index == len(node.SpellIDs) {
		return int32(uint32(node.SpellIndex) | uint32(node.GlyphMode)<<8 | uint32(node.SpellIndexPadding)<<16)
	}
	panic("spell-book spell index crosses a native pointer")
}

// spellBookPreparedSpellNative4FCB80 preserves the original one-past-array alias:
// prepared-spell slot five aliases the PreparedSpellCount word at PE32 +0xD4.
// Larger indices fault to preserve the boundary with other update fields.
func spellBookPreparedSpellNative4FCB80(update *server.PlayerUpdateData, index int) int32 {
	if index >= 0 && index < len(update.PreparedSpellIDs) {
		return int32(update.PreparedSpellIDs[index])
	}
	if index == len(update.PreparedSpellIDs) {
		return int32(update.PreparedSpellCount)
	}
	panic("prepared spell index exceeds the count alias")
}

func spellBookStorePreparedSpellNative4FCB80(update *server.PlayerUpdateData, index int, value int32) {
	if index >= 0 && index < len(update.PreparedSpellIDs) {
		update.PreparedSpellIDs[index] = uint32(value)
		return
	}
	if index == len(update.PreparedSpellIDs) {
		update.PreparedSpellCount = uint32(value)
		return
	}
	panic("prepared spell index exceeds the count alias")
}

func spellCastByBookNativeHooks4FCB80(deps spellCastByBookNativeDeps4FCB80) spellCastByBookHooks4FCB80[
	*server.MagicEntityClass,
	*server.Object,
	*server.PlayerUpdateData,
	*server.Player,
	*server.PhonemeLeaf,
	*server.Settings,
	[]spell.Phoneme,
	alloc.ClassT[server.MagicEntityClass],
	*server.SpellAcceptArg,
] {
	return spellCastByBookHooks4FCB80[
		*server.MagicEntityClass,
		*server.Object,
		*server.PlayerUpdateData,
		*server.Player,
		*server.PhonemeLeaf,
		*server.Settings,
		[]spell.Phoneme,
		alloc.ClassT[server.MagicEntityClass],
		*server.SpellAcceptArg,
	]{
		loadHead: deps.loadHead,
		loadObject: func(node *server.MagicEntityClass) *server.Object {
			return node.Caster
		},
		loadObjectFlags: func(object *server.Object) uint32 {
			return uint32(object.ObjFlags)
		},
		loadNext: func(node *server.MagicEntityClass) *server.MagicEntityClass {
			return node.Next
		},
		loadPrev: func(node *server.MagicEntityClass) *server.MagicEntityClass {
			return node.Prev
		},
		storePrev: func(node, previous *server.MagicEntityClass) {
			node.Prev = previous
		},
		storeHead: deps.storeHead,
		storeNext: func(node, next *server.MagicEntityClass) {
			node.Next = next
		},
		loadAllocator: deps.loadAllocator,
		freeFirst:     deps.freeFirst,
		loadFrame:     deps.loadFrame,
		loadDeadline: func(node *server.MagicEntityClass) uint32 {
			return node.NextGestureFrame
		},
		loadObjectClass: func(object *server.Object) uint32 {
			return uint32(object.ObjClass)
		},
		loadUpdate: func(object *server.Object) *server.PlayerUpdateData {
			return (*server.PlayerUpdateData)(object.UpdateData)
		},
		loadProgress: func(node *server.MagicEntityClass) uint8 {
			return node.PhonemeIndex
		},
		loadSpellIndex: func(node *server.MagicEntityClass) uint8 {
			return node.SpellIndex
		},
		loadSpellLow: func(node *server.MagicEntityClass, index int) uint8 {
			return uint8(spellBookSpellNative4FCB80(node, index))
		},
		loadSpell: spellBookSpellNative4FCB80,
		loadPlayer: func(update *server.PlayerUpdateData) *server.Player {
			return update.Player
		},
		loadPlayerIndex: func(player *server.Player) uint8 {
			return player.PlayerInd
		},
		reportStart: func(index, message, spellLow uint8) {
			deps.reportStart(ntype.PlayerInd(index), message, spellLow)
		},
		loadLeaf: func(node *server.MagicEntityClass) *server.PhonemeLeaf {
			return node.PhonemeNode
		},
		loadLeafSpell: func(leaf *server.PhonemeLeaf) int32 {
			return leaf.SpellID
		},
		loadSettings: deps.loadSettings,
		loadPhonemeSequence: func(id int32) []spell.Phoneme {
			return deps.loadPhonemes(spell.ID(id))
		},
		loadPhoneme: func(sequence []spell.Phoneme, progress uint8) uint8 {
			return uint8(sequence[progress])
		},
		loadGestureSuppress: deps.loadSuppress,
		loadBroadcastGesture: func(settings *server.Settings) uint32 {
			return binary.LittleEndian.Uint32(settings.BroadcastGestures[:])
		},
		broadcastPhoneme: func(object *server.Object, phoneme uint8) {
			deps.broadcast(object, int8(phoneme))
		},
		advanceLeaf: func(leaf *server.PhonemeLeaf, phoneme uint8) *server.PhonemeLeaf {
			return deps.advanceLeaf(leaf, spell.Phoneme(phoneme))
		},
		storeLeaf: func(node *server.MagicEntityClass, leaf *server.PhonemeLeaf) {
			node.PhonemeNode = leaf
		},
		storePlayerLeaf: func(update *server.PlayerUpdateData, leaf *server.PhonemeLeaf) {
			update.SpellPhonemeLeaf = leaf
		},
		storeProgress: func(node *server.MagicEntityClass, progress uint8) {
			node.PhonemeIndex = progress
		},
		loadGlyphMode: func(node *server.MagicEntityClass) uint8 {
			return node.GlyphMode
		},
		phonemeRoot: deps.phonemeRoot,
		loadDelay: func(node *server.MagicEntityClass) uint32 {
			return node.GestureDelay
		},
		storeDeadline: func(node *server.MagicEntityClass, deadline uint32) {
			node.NextGestureFrame = deadline
		},
		storeSpellIndex: func(node *server.MagicEntityClass, index uint8) {
			node.SpellIndex = index
		},
		loadPreparedSpellCountLow: func(update *server.PlayerUpdateData) uint8 {
			return uint8(update.PreparedSpellCount)
		},
		loadPreparedSpell: spellBookPreparedSpellNative4FCB80,
		informResult: func(index, code uint8, result int32) {
			deps.informResult(ntype.PlayerInd(index), code, result)
		},
		chargeMana: func(object *server.Object, id, mode int32) int32 {
			return deps.chargeMana(object, spell.ID(id), mode)
		},
		audioEvent: func(id int32, object *server.Object, kind int32, code uint32) {
			deps.audioEvent(sound.ID(id), object, kind, code)
		},
		storePreparedSpell: spellBookStorePreparedSpellNative4FCB80,
		storePreparedSpellCountLow: func(update *server.PlayerUpdateData, count uint8) {
			update.PreparedSpellCount = update.PreparedSpellCount&^0xff | uint32(count)
		},
		loadTargetMode: func(node *server.MagicEntityClass) uint32 {
			return node.TargetMode
		},
		loadCursorX: func(player *server.Player) int32 {
			return int32(player.CursorVec.X)
		},
		loadCursorY: func(player *server.Player) int32 {
			return int32(player.CursorVec.Y)
		},
		storeCastX: func(update *server.PlayerUpdateData, x int32) {
			update.SpellTargetX = int(x)
		},
		storeCastY: func(update *server.PlayerUpdateData, y int32) {
			update.SpellTargetY = int(y)
		},
		storePlayerTarget: func(player *server.Player, object *server.Object) {
			player.SpellTarget = object
		},
		loadCursorObject: func(update *server.PlayerUpdateData) *server.Object {
			return update.CursorTarget
		},
		playerSpell: deps.playerSpell,
		loadCasting: func(update *server.PlayerUpdateData) uint8 {
			return update.BookCastInProgress
		},
		storeCastStart: func(update *server.PlayerUpdateData, value uint32) {
			update.SpellCastStartFrame = value
		},
		storeCasting: func(update *server.PlayerUpdateData, value uint8) {
			update.BookCastInProgress = value
		},
		castByUser: func(id int32, object *server.Object, arg *server.SpellAcceptArg) {
			deps.castByUser(spell.ID(id), -1, object, arg)
		},
	}
}

func spellCastByBookNative4FCB80(deps spellCastByBookNativeDeps4FCB80) {
	spellCastByBook4FCB80(spellCastByBookNativeHooks4FCB80(deps))
}

// processSpellGestureQueue_4FCB80 is the sole active native-width spell-book
// queue processor. The obsolete PE32 C body and CGo entrypoint are absent.
// GAME.EXE VA 0x4FCB80, PE32 file offset 0x0FCB80.
//
//go:noinline
func processSpellGestureQueue_4FCB80() {
	s := noxServer
	spellCastByBookNative4FCB80(spellCastByBookNativeDeps4FCB80{
		loadHead: func() *server.MagicEntityClass {
			return spellGestureQueueHead_75391C
		},
		storeHead: func(value *server.MagicEntityClass) {
			spellGestureQueueHead_75391C = value
		},
		loadAllocator: func() alloc.ClassT[server.MagicEntityClass] {
			return spellGesturePool_753918
		},
		freeFirst: func(class alloc.ClassT[server.MagicEntityClass], node *server.MagicEntityClass) {
			class.FreeObjectFirst(node)
		},
		loadFrame: s.Frame,
		reportStart: func(index ntype.PlayerInd, message, spellLow uint8) {
			packet := [...]byte{message, spellLow}
			s.NetList.AddToMsgListCli(index, netlist.Kind1, packet[:])
		},
		loadSettings: getServerSettings,
		loadPhonemes: func(id spell.ID) []spell.Phoneme {
			return s.Spells.DefByInd(id).Def.Phonemes
		},
		loadSuppress: func() uint32 {
			return uint32(legacy.InternetGameFlag_85B7B0())
		},
		broadcast: func(object *server.Object, phoneme int8) {
			s.PlayerPhonemeBroadcast4FC960(object, phoneme)
		},
		advanceLeaf: func(leaf *server.PhonemeLeaf, phoneme spell.Phoneme) *server.PhonemeLeaf {
			return leaf.Next(phoneme)
		},
		phonemeRoot: s.Spells.PhonemeTree,
		informResult: func(index ntype.PlayerInd, code uint8, result int32) {
			s.NetInformTextMsg(index, code, int(result))
		},
		chargeMana: func(object *server.Object, id spell.ID, mode int32) int32 {
			return magicEntityChargeMana(object, id, mode)
		},
		audioEvent: func(id sound.ID, object *server.Object, kind int32, code uint32) {
			s.Audio.EventObj(id, object, int(kind), code)
		},
		playerSpell: s.PlayerSpell,
		castByUser: func(id spell.ID, _ int, object *server.Object, arg *server.SpellAcceptArg) {
			s.CastSpellByUser4FDD20(id, object, arg)
		},
	})
}
