package legacy

import (
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_XFerSpellPagePedestalNative4F4A20(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return spellPagePedestalXfer4F4A20(
		object,
		spellPagePedestalXferDeps4F4A20[*server.Object, *server.AwardSpellCollideData]{
			mapObjectTransferDeps: mapObjectTransferRuntimeDeps(cf, transferMapObjectInventory),
			loadCollideData: func(object *server.Object) *server.AwardSpellCollideData {
				return (*server.AwardSpellCollideData)(object.CollideData)
			},
			rwSpellPayload: func(data *server.AwardSpellCollideData) {
				data.Spell = transferMapUint32_426AC0(cf, data.Spell)
			},
		},
	)
}
