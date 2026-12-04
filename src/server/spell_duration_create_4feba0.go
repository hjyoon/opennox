package server

const (
	spellDurationCreateInactiveMask4FEBA0 = uint32(0x8020)
	spellDurationCreateTargeted4FEBA0     = uint32(4)
	spellDurationCreatePlasma4FEBA0       = int32(59)
	spellDurationCreateChain4FEBA0        = int32(43)
)

// SpellDurationCreateHooks4FEBA0 exposes every observable argument, cache,
// object, record, and callback access in GAME.EXE 004FEBA0. Comparable tokens
// model native null values without imposing the original PE32 pointer width.
type SpellDurationCreateHooks4FEBA0[Record, Object, AcceptArg, Callback comparable] struct {
	LoadGlyphCache  func() uint32
	LookupGlyph     func() uint32
	StoreGlyphCache func(uint32)

	LoadCastingObjectArg func() Object
	LoadCasterArg        func() Object
	LoadObjectFlags      func(Object) uint32
	LoadObjectType       func(Object) uint16
	LoadSpellArg         func() int32

	FindDuplicate func(int32, Object) int32
	CancelFor     func(int32, Object)
	BeforeCreate  func()
	NewRecord     func() Record

	LoadLevelArg         func() int32
	LoadSourceArg        func() Object
	StoreSpell           func(Record, uint32)
	StoreLevel           func(Record, uint32)
	StoreCaster          func(Record, Object)
	StoreSource          func(Record, Object)
	StoreCurrentRayHead  func(Record, Record)
	StorePreviousRayHead func(Record, Record)
	StoreMode            func(Record, uint32)
	StoreAnchor          func(Record, Object)
	LoadPositionX        func(Object) float32
	StoreCastOriginX     func(Record, float32)
	LoadPositionY        func(Object) float32

	LoadAcceptArg            func() AcceptArg
	StorePlasmaRayTargetPE32 func(Record, uint32)
	StoreCastOriginY         func(Record, float32)
	LoadTarget               func(AcceptArg) Object
	LoadCreateArg            func() Callback
	StoreTarget              func(Record, Object)
	LoadAcceptX              func(AcceptArg) float32
	StoreAcceptX             func(Record, float32)
	LoadUpdateArg            func() Callback
	LoadAcceptY              func(AcceptArg) float32
	StoreCreate              func(Record, Callback)
	StoreAcceptY             func(Record, float32)
	LoadDestroyArg           func() Callback
	StoreUpdate              func(Record, Callback)
	StoreDestroy             func(Record, Callback)

	LoadFrame                 func() uint32
	LoadDurationFrames        func() uint32
	StoreStartFrame           func(Record, uint32)
	StoreInitializationMarker func(Record, uint32)
	StoreFlagsLowByte         func(Record, byte)
	StoreExpirationFrame      func(Record, uint32)
	AddRecord                 func(Record)

	SpellHasFlags func(int32, uint32) int32
	SpellAudio    func(int32, int32) int32
	AudioEvent    func(int32, Object, int32, int32)
	CallCreate    func(Callback, Record) int32
	CancelSpell   func(Record)
}

// SpellDurationCreate4FEBA0 preserves GAME.EXE 004FEBA0's exact branch,
// access, write, and callback order. A missing or inactive caster is rejected
// only when a non-Glyph casting object is present; a Glyph may therefore carry
// a nil caster. Plasma and Chain Lightning return early only when the duplicate
// probe returns exactly one. The record's flag field receives a low-byte-only
// clear, all three frame values are loaded independently, and any nonzero
// create result cancels the newly linked record.
func SpellDurationCreate4FEBA0[Record, Object, AcceptArg, Callback comparable](
	h SpellDurationCreateHooks4FEBA0[Record, Object, AcceptArg, Callback],
) int32 {
	glyph := h.LoadGlyphCache()
	if glyph == 0 {
		glyph = h.LookupGlyph()
		h.StoreGlyphCache(glyph)
	}

	castingObject := h.LoadCastingObjectArg()
	caster := h.LoadCasterArg()
	var nilObject Object
	if caster == nilObject || h.LoadObjectFlags(caster)&spellDurationCreateInactiveMask4FEBA0 != 0 {
		if castingObject != nilObject && uint32(h.LoadObjectType(castingObject)) != glyph {
			return 0
		}
	}

	spellID := h.LoadSpellArg()
	if caster != nilObject {
		if (spellID == spellDurationCreatePlasma4FEBA0 || spellID == spellDurationCreateChain4FEBA0) &&
			h.FindDuplicate(spellID, caster) == 1 {
			return 1
		}
		h.CancelFor(spellID, caster)
	}

	h.BeforeCreate()
	record := h.NewRecord()
	var nilRecord Record
	if record == nilRecord {
		return 0
	}

	level := h.LoadLevelArg()
	source := h.LoadSourceArg()
	h.StoreSpell(record, uint32(spellID))
	h.StoreLevel(record, uint32(level))
	h.StoreCaster(record, caster)
	h.StoreSource(record, source)
	h.StoreCurrentRayHead(record, nilRecord)
	h.StorePreviousRayHead(record, nilRecord)

	var positionY float32
	isGlyph := false
	if castingObject != nilObject {
		liveGlyph := h.LoadGlyphCache()
		isGlyph = uint32(h.LoadObjectType(castingObject)) == liveGlyph
	}
	if isGlyph {
		h.StoreMode(record, 1)
		h.StoreAnchor(record, castingObject)
		h.StoreCastOriginX(record, h.LoadPositionX(castingObject))
		positionY = h.LoadPositionY(castingObject)
	} else {
		h.StoreMode(record, 0)
		h.StoreAnchor(record, nilObject)
		h.StoreCastOriginX(record, h.LoadPositionX(caster))
		positionY = h.LoadPositionY(caster)
	}

	arg := h.LoadAcceptArg()
	h.StorePlasmaRayTargetPE32(record, 0)
	h.StoreCastOriginY(record, positionY)
	target := h.LoadTarget(arg)
	create := h.LoadCreateArg()
	h.StoreTarget(record, target)
	h.StoreAcceptX(record, h.LoadAcceptX(arg))
	update := h.LoadUpdateArg()
	acceptY := h.LoadAcceptY(arg)
	h.StoreCreate(record, create)
	h.StoreAcceptY(record, acceptY)
	destroy := h.LoadDestroyArg()
	h.StoreUpdate(record, update)
	h.StoreDestroy(record, destroy)

	startFrame := h.LoadFrame()
	durationFrames := h.LoadDurationFrames()
	h.StoreStartFrame(record, startFrame)
	h.StoreInitializationMarker(record, h.LoadFrame())
	expirationFrame := h.LoadFrame() + durationFrames
	h.StoreFlagsLowByte(record, 0)
	h.StoreExpirationFrame(record, expirationFrame)
	h.AddRecord(record)

	targeted := int32(0)
	if h.SpellHasFlags(spellID, spellDurationCreateTargeted4FEBA0) != 0 {
		targeted = 1
	}
	audio := h.SpellAudio(spellID, targeted)
	h.AudioEvent(audio, caster, 0, 0)
	var nilCallback Callback
	if create == nilCallback || h.CallCreate(create, record) == 0 {
		return 1
	}
	h.CancelSpell(record)
	return 0
}
