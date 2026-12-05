package server

const (
	spellDurationProcessDeadOrDestroyed4FEEF0 = uint32(0x8020)
	spellDurationProcessDestroyed4FEEF0       = byte(0x20)
)

// SpellDurationProcessHooks4FEEF0 exposes every observable list, record,
// object, frame, and callback access in GAME.EXE 004FEEF0. Comparable tokens
// preserve native null and pointer identity without inheriting PE32 width.
type SpellDurationProcessHooks4FEEF0[Record, Object, Update comparable] struct {
	LoadFirst              func() Record
	LoadFlagsLowByte       func(Record) byte
	LoadNext               func(Record) Record
	Destroy                func(Record)
	LoadCaster             func(Record) Object
	LoadObjectFlags        func(Object) uint32
	StoreCaster            func(Record, Object)
	LoadSource             func(Record) Object
	LoadObjectFlagsLowByte func(Object) byte
	StoreSource            func(Record, Object)
	LoadGlyphCastMode      func(Record) uint32
	LoadGlyphAnchor        func(Record) Object
	StoreGlyphAnchor       func(Record, Object)
	LoadExpirationFrame    func(Record) uint32
	LoadStartFrame         func(Record) uint32
	LoadCurrentFrame       func() uint32
	LoadUpdate             func(Record) Update
	CallUpdate             func(Update, Record) int32
	Cancel                 func(Record)
}

func spellDurationProcessLive4FEEF0[Record, Object, Update comparable](
	record Record,
	h SpellDurationProcessHooks4FEEF0[Record, Object, Update],
) {
	var nilObject Object
	caster := h.LoadCaster(record)
	if caster != nilObject && h.LoadObjectFlags(caster)&spellDurationProcessDeadOrDestroyed4FEEF0 != 0 {
		h.StoreCaster(record, nilObject)
	}

	source := h.LoadSource(record)
	if source != nilObject && h.LoadObjectFlagsLowByte(source)&spellDurationProcessDestroyed4FEEF0 != 0 {
		h.StoreSource(record, nilObject)
	}

	if h.LoadCaster(record) == nilObject && h.LoadGlyphCastMode(record) == 0 {
		h.Cancel(record)
		return
	}

	glyphAnchor := h.LoadGlyphAnchor(record)
	if glyphAnchor != nilObject && h.LoadObjectFlagsLowByte(glyphAnchor)&spellDurationProcessDestroyed4FEEF0 != 0 {
		h.StoreGlyphAnchor(record, nilObject)
	}

	expirationFrame := h.LoadExpirationFrame(record)
	startFrame := h.LoadStartFrame(record)
	if expirationFrame != startFrame && expirationFrame <= h.LoadCurrentFrame() {
		h.Cancel(record)
		return
	}

	updateCallback := h.LoadUpdate(record)
	var nilUpdate Update
	if updateCallback != nilUpdate && h.CallUpdate(updateCallback, record) != 0 {
		h.Cancel(record)
	}
}

// SpellDurationProcess4FEEF0 preserves GAME.EXE 004FEEF0's exact traversal
// and short-circuit order. Each record's low flag byte is loaded before its
// Next link is snapshotted. Pending records go directly to destruction.
// Otherwise dead or destroyed casters and destroyed auxiliary objects are
// cleared in original field order. Caster is reloaded before GlyphCastMode, ExpirationFrame
// is cached across the StartFrame/current-frame comparisons, and Update is
// cached across its nil test and call. Expiry uses unsigned dword ordering;
// equal ExpirationFrame/StartFrame skips the current-frame load and still reaches Update.
// Destruction and cancellation cannot redirect traversal from the saved
// successor. No record, object, callback, or cycle guard is added.
func SpellDurationProcess4FEEF0[Record, Object, Update comparable](
	h SpellDurationProcessHooks4FEEF0[Record, Object, Update],
) {
	record := h.LoadFirst()
	var nilRecord Record
	if record == nilRecord {
		return
	}

	for {
		stateFlags := h.LoadFlagsLowByte(record)
		nextRecord := h.LoadNext(record)
		if stateFlags&DurationSpellPendingRemoval != 0 {
			h.Destroy(record)
		} else {
			spellDurationProcessLive4FEEF0(record, h)
		}
		record = nextRecord
		if record == nilRecord {
			return
		}
	}
}
