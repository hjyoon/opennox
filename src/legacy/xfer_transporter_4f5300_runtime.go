package legacy

import (
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type transporterXferNativeDeps4F5300 struct {
	hasTarget         func(*server.Object, *server.TransporterUpdateData) bool
	transferInventory func(uint16, *server.Object, int32) int32
}

func transporterXferRuntimeDeps4F5300() transporterXferNativeDeps4F5300 {
	return transporterXferNativeDeps4F5300{
		hasTarget: func(object *server.Object, data *server.TransporterUpdateData) bool {
			return object.TransporterTargetFor(data) != nil
		},
		transferInventory: transferMapObjectInventory,
	}
}

func transporterXferNative4F5300(
	cf *cryptfile.CryptFile,
	object *server.Object,
	deps transporterXferNativeDeps4F5300,
) int32 {
	return transporterXfer4F5300(
		object,
		transporterXferDeps4F5300[*server.Object, *server.TransporterUpdateData]{
			mapObjectTransferDeps: mapObjectTransferRuntimeDeps(cf, deps.transferInventory),
			loadUpdateData: func(object *server.Object) *server.TransporterUpdateData {
				// Preserve the entry pointer without allocation or class validation.
				return object.UpdateDataTransporter()
			},
			rwTargetExtent: func(data *server.TransporterUpdateData) {
				data.TargetExtent = transferMapUint32_426AC0(cf, data.TargetExtent)
			},
			hasTarget: func(data *server.TransporterUpdateData) bool {
				return deps.hasTarget(object, data)
			},
			loadTargetExtent: func(data *server.TransporterUpdateData) uint32 {
				return data.TargetExtent
			},
			rwLocalTargetExtent: func(value uint32) {
				transferMapUint32_426AC0(cf, value)
			},
		},
	)
}

func Nox_xxx_XFerTransporterNative4F5300(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return transporterXferNative4F5300(cf, object, transporterXferRuntimeDeps4F5300())
}
