package legacy

import (
	"bytes"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type fieldGuideXferNativeDeps4F6390 struct {
	transferInventory func(uint16, *server.Object, int32) int32
}

func fieldGuideXferRuntimeDeps4F6390() fieldGuideXferNativeDeps4F6390 {
	return fieldGuideXferNativeDeps4F6390{
		transferInventory: transferMapObjectInventory,
	}
}

func fieldGuideCreatureLength4F6390(data *server.FieldGuideUseData) uint32 {
	if length := bytes.IndexByte(data.CreatureBuf[:], 0); length >= 0 {
		return uint32(length)
	}
	// GAME.EXE uses an unbounded strlen here. The native Go record has no
	// addressable storage beyond its exact 64 bytes, so fail explicitly
	// instead of inventing a bounded zero result or reading unrelated memory.
	panic("FieldGuideXfer 004F6390: creature name has no NUL terminator")
}

func fieldGuideXferNative4F6390(
	cf *cryptfile.CryptFile,
	object *server.Object,
	deps fieldGuideXferNativeDeps4F6390,
) int32 {
	return fieldGuideXfer4F6390(
		object,
		fieldGuideXferDeps4F6390[*server.Object, *server.FieldGuideUseData]{
			mapObjectTransferDeps: mapObjectTransferRuntimeDeps(cf, deps.transferInventory),
			rwByte: func(value uint8) uint8 {
				return transferMapByte_426AC0(cf, value)
			},
			loadUseData:    (*server.Object).UseDataFieldGuide,
			creatureLength: fieldGuideCreatureLength4F6390,
			rwCreature: func(data *server.FieldGuideUseData, size uint8) {
				if size == 0 {
					_, _ = cf.ReadWrite(nil)
					return
				}
				_, _ = cf.ReadWrite(data.CreatureBuf[:int(size)])
			},
			storeCreatureTerminator: func(data *server.FieldGuideUseData, index uint8) {
				data.CreatureBuf[index] = 0
			},
		},
	)
}

func Nox_xxx_XFerFieldGuideNative4F6390(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return fieldGuideXferNative4F6390(cf, object, fieldGuideXferRuntimeDeps4F6390())
}
