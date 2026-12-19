package legacy

import (
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type goldXferNativeDeps4F6EC0 struct {
	transferInventory func(uint16, *server.Object, int32) int32
}

func goldXferRuntimeDeps4F6EC0() goldXferNativeDeps4F6EC0 {
	return goldXferNativeDeps4F6EC0{
		transferInventory: transferMapObjectInventory,
	}
}

func goldXferNative4F6EC0(
	cf *cryptfile.CryptFile,
	object *server.Object,
	deps goldXferNativeDeps4F6EC0,
) int32 {
	return goldXfer4F6EC0(
		object,
		goldXferDeps4F6EC0[*server.Object, *server.GoldInitData]{
			mapObjectTransferDeps: mapObjectTransferRuntimeDeps(cf, deps.transferInventory),
			loadInitData:          (*server.Object).InitDataGold,
			rwGoldAmount: func(data *server.GoldInitData) {
				data.Amount = transferMapUint32_426AC0(cf, data.Amount)
			},
		},
	)
}

func Nox_xxx_XFerGoldNative4F6EC0(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return goldXferNative4F6EC0(cf, object, goldXferRuntimeDeps4F6EC0())
}
