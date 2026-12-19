package legacy

import (
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type toxicCloudXferNativeDeps4F70A0 struct {
	transferInventory func(uint16, *server.Object, int32) int32
}

func toxicCloudXferRuntimeDeps4F70A0() toxicCloudXferNativeDeps4F70A0 {
	return toxicCloudXferNativeDeps4F70A0{
		transferInventory: transferMapObjectInventory,
	}
}

func toxicCloudXferNative4F70A0(
	cf *cryptfile.CryptFile,
	object *server.Object,
	deps toxicCloudXferNativeDeps4F70A0,
) int32 {
	return toxicCloudXfer4F70A0(
		object,
		toxicCloudXferDeps4F70A0[*server.Object, *server.ToxicCloudUpdateData]{
			mapObjectTransferDeps: mapObjectTransferRuntimeDeps(cf, deps.transferInventory),
			loadUpdateData: func(object *server.Object) *server.ToxicCloudUpdateData {
				// Cache the raw native-width field at entry. Do not add class or
				// liveness checks that the original PE32 routine did not perform.
				return (*server.ToxicCloudUpdateData)(object.UpdateData)
			},
			rwDuration: func(data *server.ToxicCloudUpdateData) {
				data.Duration = transferMapInt32_426AC0(cf, data.Duration)
			},
		},
	)
}

func Nox_xxx_XFerToxicCloudNative4F70A0(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return toxicCloudXferNative4F70A0(cf, object, toxicCloudXferRuntimeDeps4F70A0())
}
