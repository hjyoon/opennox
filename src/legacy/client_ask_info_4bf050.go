package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/server"
)

type clientItemTooltipDeps_4BF050 struct {
	scratch, initial, space, prefixFormat *uint16
	copyText, appendText                  func(*uint16, *uint16)
	formatText                            func(*uint16, *uint16, unsafe.Pointer)
	prettyName                            func(uint32) *uint16
	typeName                              func(uint32) *byte
	weaponDef, armorDef                   func(uint32) *server.Modifier
	language                              func() int
	loadString                            func(string, int) *uint16
	spellTitle, creatureName, abilityName func(uint32) *uint16
	unitCode                              func(*client.Drawable) uint16
	send                                  func(int, []byte, *server.Object, int) int
}

// clientItemTooltipWide_4BF050 restores the complete GAME.EXE tooltip contract.
// Drawable identity and modifier/string pointers are native-width; only the
// four-byte book information request is serialized as fixed-width wire data.
func clientItemTooltipWide_4BF050(drawable *client.Drawable, deps clientItemTooltipDeps_4BF050) *uint16 {
	*deps.scratch = 0
	deps.copyText(deps.scratch, deps.initial)
	if drawable == nil {
		return deps.scratch
	}
	class := uint32(drawable.ObjClass)
	appendText := func(p *uint16) { deps.appendText(deps.scratch, p) }
	if class&0x13001000 == 0 {
		if class&0x100 == 0 {
			if p := deps.prettyName(drawable.TypeIDVal); p != nil {
				return p
			}
			return deps.scratch
		}
		subclass := uint32(drawable.ObjSubClass)
		var kind byte
		var pending uint32
		var title func(uint32) *uint16
		switch {
		case subclass&1 != 0:
			kind, pending, title = 1, 137, deps.spellTitle
		case subclass&2 != 0:
			kind, pending, title = 2, 41, deps.creatureName
		case subclass&4 != 0:
			kind, pending, title = 4, 6, deps.abilityName
		default:
			if p := deps.prettyName(drawable.TypeIDVal); p != nil {
				return p
			}
			return deps.scratch
		}
		entryID := *drawable.BookEntryIDWord()
		if entryID == 0 {
			packet := [4]byte{0xE2, 0, 0, kind}
			binary.LittleEndian.PutUint16(packet[1:3], deps.unitCode(drawable))
			// Publish the pending sentinel before the network callback. The
			// callback may synchronously replace it with the server's reply.
			*drawable.BookEntryIDWord() = pending
			deps.send(31, packet[:], nil, 1)
			return deps.scratch
		}
		if entryID == pending {
			return deps.scratch
		}
		lang := deps.language()
		if kind == 2 {
			if lang == 3 || lang == 5 {
				appendText(deps.loadString("LoreScroll", 313))
				appendText(deps.space)
				appendText(title(*drawable.BookEntryIDWord()))
			} else {
				deps.formatText(deps.scratch, deps.prefixFormat, unsafe.Pointer(title(entryID)))
				appendText(deps.loadString("LoreScroll", 320))
			}
		} else if lang == 6 {
			appendText(title(entryID))
			appendText(deps.space)
			line := 288
			if kind == 4 {
				line = 342
			}
			appendText(deps.loadString("BookOf", line))
		} else {
			line := 292
			if kind == 4 {
				line = 346
			}
			deps.formatText(deps.scratch, deps.prefixFormat, unsafe.Pointer(deps.loadString("BookOf", line)))
			appendText(title(*drawable.BookEntryIDWord()))
		}
		return deps.scratch
	}
	var def *server.Modifier
	if class&0x11001000 != 0 {
		def = deps.weaponDef(drawable.TypeIDVal)
	} else {
		def = deps.armorDef(drawable.TypeIDVal)
	}
	if def == nil {
		name := deps.typeName(drawable.TypeIDVal)
		format := deps.loadString("NoArmsInfo", 53)
		deps.formatText(deps.scratch, format, unsafe.Pointer(name))
		return deps.scratch
	}
	var mods [4]*uint16
	weapon := uint32(drawable.ObjClass)&0x1000000 != 0
	// The entry class was already selected above. The definition callback may
	// change the live class; GAME.EXE does not add another class-validity guard.
	item := (*client.DrawableUnionItem)(unsafe.Pointer(&drawable.Union))
	if !weapon || uint32(drawable.ObjSubClass)&0x7800000 == 0 {
		if m := (*server.ModifierEff)(item.EffectivenessModifier); m != nil {
			mods[0] = m.Description16()
		}
		if m := (*server.ModifierEff)(item.MaterialModifier); m != nil {
			mods[1] = m.Description16()
		}
	}
	base := def.Description16()
	if !weapon || uint32(drawable.ObjSubClass)&0x7800000 == 0 {
		if m := (*server.ModifierEff)(item.FirstEnchantment); m != nil {
			mods[2] = m.Description16()
		}
		if m := (*server.ModifierEff)(item.SecondEnchantment); m != nil {
			mods[3] = m.SecondaryDescription16()
		}
	}
	// Presence means a non-null UTF-16 pointer, not a nonempty decoded Go
	// string. Empty descriptions still contribute GAME.EXE's exact spaces.
	prefix := func(p *uint16) {
		if p != nil {
			appendText(p)
			appendText(deps.space)
		}
	}
	suffix := func(p *uint16) {
		if p != nil {
			appendText(deps.space)
			appendText(p)
		}
	}
	switch deps.language() {
	case 2:
		appendText(base)
		suffix(mods[2])
		suffix(mods[3])
		prefix(mods[1])
		suffix(mods[0])
	case 3:
		prefix(mods[0])
		appendText(base)
		suffix(mods[1])
		suffix(mods[2])
		suffix(mods[3])
	case 5:
		appendText(base)
		suffix(mods[1])
		suffix(mods[0])
		suffix(mods[2])
		suffix(mods[3])
	case 6:
		prefix(mods[0])
		prefix(mods[2])
		prefix(mods[3])
		suffix(mods[1])
		appendText(base)
	default:
		prefix(mods[0])
		prefix(mods[1])
		appendText(base)
		suffix(mods[2])
		suffix(mods[3])
	}
	return deps.scratch
}
