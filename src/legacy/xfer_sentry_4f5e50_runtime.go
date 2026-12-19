package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type sentryXferNativeDeps4F5E50 struct {
	gameFlags         func(uint32) int32
	transferInventory func(uint16, *server.Object, int32) int32
}

func sentryXferRuntimeDeps4F5E50() sentryXferNativeDeps4F5E50 {
	return sentryXferNativeDeps4F5E50{
		gameFlags: func(mask uint32) int32 {
			if noxflags.HasGame(noxflags.GameFlag(mask)) {
				return 1
			}
			return 0
		},
		transferInventory: transferMapObjectInventory,
	}
}

func sentryXferNative4F5E50(
	cf *cryptfile.CryptFile,
	object *server.Object,
	deps sentryXferNativeDeps4F5E50,
) int32 {
	return sentryXfer4F5E50(
		object,
		sentryXferDeps4F5E50[*server.Object, *server.SentryUpdateData]{
			mapObjectTransferDeps: mapObjectTransferRuntimeDeps(cf, deps.transferInventory),
			loadUpdateData:        (*server.Object).UpdateDataSentry,
			rwRestAngle: func(data *server.SentryUpdateData) {
				data.RestAngleBits = transferMapUint32_426AC0(cf, data.RestAngleBits)
			},
			rwAngleStep: func(data *server.SentryUpdateData) {
				data.AngleStepBits = transferMapUint32_426AC0(cf, data.AngleStepBits)
			},
			rwCurrentAngle: func(data *server.SentryUpdateData) {
				data.CurrentAngleBits = transferMapUint32_426AC0(cf, data.CurrentAngleBits)
			},
			gameFlags: deps.gameFlags,
			loadRestAngle: func(data *server.SentryUpdateData) uint32 {
				return data.RestAngleBits
			},
			storeCurrentAngle: func(data *server.SentryUpdateData, value uint32) {
				data.CurrentAngleBits = value
			},
		},
	)
}

func Nox_xxx_XFerSentryNative4F5E50(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return sentryXferNative4F5E50(cf, object, sentryXferRuntimeDeps4F5E50())
}
