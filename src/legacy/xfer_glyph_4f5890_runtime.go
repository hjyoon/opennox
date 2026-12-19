package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type glyphXferNativeDeps4F5890 struct {
	spellID           func(string) uint32
	spellName         func(uint32) string
	transferInventory func(uint16, *server.Object, int32) int32
}

func glyphXferRuntimeDeps4F5890() glyphXferNativeDeps4F5890 {
	return glyphXferNativeDeps4F5890{
		spellID: func(name string) uint32 {
			id := spell.ParseID(name)
			if id <= 0 {
				return 0
			}
			return uint32(id)
		},
		spellName: func(id uint32) string {
			return spell.ID(id).String()
		},
		transferInventory: func(version uint16, object *server.Object, count int32) int32 {
			return xferInventoryCall4F3E30(object, version, count)
		},
	}
}

func glyphXferReadWriteBytesNative4F5890(cf *cryptfile.CryptFile, data []byte) {
	if len(data) == 0 {
		return
	}
	_, _ = cf.ReadWrite(data)
}

func glyphXferNative4F5890(
	cf *cryptfile.CryptFile,
	object *server.Object,
	deps glyphXferNativeDeps4F5890,
) int32 {
	return glyphXfer4F5890(
		object,
		glyphXferDeps4F5890[*server.Object, *server.GlyphInitData, string]{
			loadGlyphData: func(object *server.Object) *server.GlyphInitData {
				// Preserve the entry pointer without allocation or class validation.
				return object.InitDataGlyph()
			},
			loadStateFrame: func(object *server.Object) uint32 {
				return object.StateFrame
			},
			rwVersion: func(value uint16) uint16 {
				return transferMapUint16_426AC0(cf, value)
			},
			mapReadWrite: func(object *server.Object, mapVersion int32) int32 {
				return transferMapObjectRecordRuntime_4F4530(cf, object, mapVersion)
			},
			rwLegacyDword: func() {
				transferMapUint32_426AC0(cf, 0)
			},
			rwDirection1: func(object *server.Object) {
				direction := object.FacingDirection
				low := transferMapByte_426AC0(cf, uint8(direction))
				object.FacingDirection = direction&^0xff | server.Dir16(low)
			},
			rwTargetX: func(data *server.GlyphInitData) {
				data.SpellArg.Pos.X = transferMapFloat32_426AC0(cf, data.SpellArg.Pos.X)
			},
			rwTargetY: func(data *server.GlyphInitData) {
				data.SpellArg.Pos.Y = transferMapFloat32_426AC0(cf, data.SpellArg.Pos.Y)
			},
			rwSpellCount: func(data *server.GlyphInitData) {
				count := data.SpellsCnt
				low := transferMapByte_426AC0(cf, uint8(count))
				data.SpellsCnt = count&^0xff | uint32(low)
			},
			readOnly: func() int32 {
				if cf.ReadOnly() {
					return 1
				}
				return 0
			},
			loadSpellCount: func(data *server.GlyphInitData) uint8 {
				return uint8(data.SpellsCnt)
			},
			rwLegacySpells: func(data *server.GlyphInitData) {
				// The legacy record transfers the five spell IDs as one item.
				const spellIDSize = 4
				var buf [len(data.Spells) * spellIDSize]byte
				for index, id := range data.Spells {
					binary.LittleEndian.PutUint32(buf[index*spellIDSize:], id)
				}
				_, _ = cf.ReadWrite(buf[:])
				for index := range data.Spells {
					data.Spells[index] = binary.LittleEndian.Uint32(buf[index*spellIDSize:])
				}
			},
			rwNameLength: func(value uint8) uint8 {
				return transferMapByte_426AC0(cf, value)
			},
			rwNameBytes: func(value []byte) {
				glyphXferReadWriteBytesNative4F5890(cf, value)
			},
			spellID: deps.spellID,
			storeSpell: func(data *server.GlyphInitData, index int, value uint32) {
				data.Spells[index] = value
			},
			loadSpell: func(data *server.GlyphInitData, index int) uint32 {
				return data.Spells[index]
			},
			spellName: deps.spellName,
			spellNameLength: func(name string) uint8 {
				if name == "" {
					panic("invalid GlyphXfer spell ID")
				}
				return uint8(len(name))
			},
			rwSpellNameBytes: func(name string, length uint8) {
				glyphXferReadWriteBytesNative4F5890(cf, []byte(name)[:int(length)])
			},
			copyDirection: func(object *server.Object) {
				object.NextFacingDirection = object.FacingDirection
			},
			clearSpellTargetObject: func(data *server.GlyphInitData) {
				data.SpellArg.Obj = nil
			},
			transferInventory: deps.transferInventory,
			storeStateFrame: func(object *server.Object, value uint32) {
				object.StateFrame = value
			},
		},
	)
}

func Nox_xxx_XFerGlyphNative4F5890(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return glyphXferNative4F5890(cf, object, glyphXferRuntimeDeps4F5890())
}
