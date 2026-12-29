package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/client"
)

// The slot order follows the original pointer table starting at 0069F980.
const (
	questPreviewBeholderGenerator = iota
	questPreviewGauntletExit
	questPreviewAnkh
	questPreviewSoulGate
	questPreviewSilverKey
	questPreviewGoldKey
	questPreviewGoldChest
	questPreviewGoldPile
	questPreviewDunMirChest
	questPreviewWarHammer
	questPreviewHastePotion
	questPreviewConjurerSpellBook
	questPreviewSlotCount
)

type questPreviewSpec44E110 struct {
	slot int
	name string
}

// The original factory visits the exit before the generator.
var questPreviewSpecs44E110 = [...]questPreviewSpec44E110{
	{questPreviewGauntletExit, "GauntletExitB"},
	{questPreviewBeholderGenerator, "BeholderGenerator"},
	{questPreviewAnkh, "Ankh"},
	{questPreviewSoulGate, "SoulGate"},
	{questPreviewSilverKey, "SilverKey"},
	{questPreviewGoldKey, "GoldKey"},
	{questPreviewGoldChest, "QuestGoldChest"},
	{questPreviewGoldPile, "QuestGoldPile"},
	{questPreviewDunMirChest, "DunMirChest4"},
	{questPreviewWarHammer, "WarHammer"},
	{questPreviewHastePotion, "HastePotion"},
	{questPreviewConjurerSpellBook, "ConjurerSpellBook"},
}

type questPreviewHooks44E110[D, F comparable] struct {
	loadFont    func() F
	fontByName  func(string) F
	storeFont   func(F)
	load        func(int) D
	thingByName func(string) int32
	create      func(int32) D
	store       func(int, D)
	mark        func(D)
}

// questPreview44E110 is the complete sealed 0044E110..0044E31E body.
// Each slot is loaded only when reached; callbacks can change later caches.
// A newly created value is published before its flag write, including nil.
// Cached drawables get the same flag write on every call.
func questPreview44E110[D, F comparable](h questPreviewHooks44E110[D, F]) D {
	var zeroF F
	if h.loadFont() == zeroF {
		h.storeFont(h.fontByName("default"))
	}
	var zeroD, last D
	for _, spec := range questPreviewSpecs44E110 {
		d := h.load(spec.slot)
		if d == zeroD {
			d = h.create(h.thingByName(spec.name))
			h.store(spec.slot, d)
		}
		h.mark(d)
		last = d
	}
	return last
}

// The constructor, renderer and cleanup use the same live drawable cache.
var questPreviewDrawables [questPreviewSlotCount]*client.Drawable

func questPreviewFontSlot44E110() *unsafe.Pointer { return &briefingStorage.previewFont }

func questPreviewNativeHooks44E110() questPreviewHooks44E110[*client.Drawable, unsafe.Pointer] {
	return questPreviewHooks44E110[*client.Drawable, unsafe.Pointer]{
		loadFont:   func() unsafe.Pointer { return *questPreviewFontSlot44E110() },
		fontByName: func(name string) unsafe.Pointer { return GetClient().R2().GetFonts().FontPtrByName(name) },
		storeFont:  func(font unsafe.Pointer) { *questPreviewFontSlot44E110() = font },
		load:       func(slot int) *client.Drawable { return questPreviewDrawables[slot] },
		thingByName: func(name string) int32 {
			return int32(GetClient().Cli().Things.IndByID(name))
		},
		create: func(typ int32) *client.Drawable {
			return GetClient().NewDrawableForThing_45A240(int(typ))
		},
		store: func(slot int, dr *client.Drawable) { questPreviewDrawables[slot] = dr },
		mark:  func(dr *client.Drawable) { dr.ObjFlags |= object.Flags(0x1000000) },
	}
}

var questPreviewCall44E110 = func() *client.Drawable {
	return questPreview44E110(questPreviewNativeHooks44E110())
}
