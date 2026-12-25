package legacy

import (
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type holeXferNativeDeps4F51D0 struct {
	transferScript    func(*server.ScriptCallback, *server.MapScriptCallbackName)
	transferInventory func(uint16, *server.Object, int32) int32
}

func holeXferRuntimeDeps4F51D0(cf *cryptfile.CryptFile, world *server.Server) holeXferNativeDeps4F51D0 {
	return holeXferNativeDeps4F51D0{
		transferScript: func(callback *server.ScriptCallback, context *server.MapScriptCallbackName) {
			// GAME.EXE ignores the script-handler transfer result here.
			_ = transferMapScriptHandler4F5580(cf, world, callback, context)
		},
		transferInventory: transferMapObjectInventory,
	}
}

func holeXferNative4F51D0(
	cf *cryptfile.CryptFile,
	object *server.Object,
	deps holeXferNativeDeps4F51D0,
) int32 {
	return holeXfer4F51D0(
		object,
		holeXferDeps4F51D0[*server.Object, *server.HoleCollideData, *server.MapScriptCallbackNames]{
			mapObjectTransferDeps: mapObjectTransferRuntimeDeps(cf, deps.transferInventory),
			loadScriptData: func(object *server.Object) *server.MapScriptCallbackNames {
				return object.MapScriptCallbackNames()
			},
			loadCollideData: func(object *server.Object) *server.HoleCollideData {
				// Preserve the entry pointer without allocation/class validation.
				return (*server.HoleCollideData)(object.CollideData)
			},
			rwActivation: func(data *server.HoleCollideData) {
				data.Activated = transferMapUint32_426AC0(cf, data.Activated)
			},
			storeActivation: func(data *server.HoleCollideData, value uint32) {
				data.Activated = value
			},
			transferScript: func(data *server.HoleCollideData, scriptData *server.MapScriptCallbackNames, nameSlot server.MapScriptCallbackNameSlot) {
				deps.transferScript(&data.Script, scriptData.Entry(nameSlot))
			},
			rwDestinationXY: func(data *server.HoleCollideData) {
				data.DestinationX, data.DestinationY = transferMapInt32Pair_426AC0(cf, data.DestinationX, data.DestinationY)
			},
			rwDestinationExtent: func(data *server.HoleCollideData) {
				data.DestinationExtent = transferMapUint32_426AC0(cf, data.DestinationExtent)
			},
			rwDestinationNetCode: func(data *server.HoleCollideData) {
				data.DestinationNetCode = transferMapUint16_426AC0(cf, data.DestinationNetCode)
			},
			storeScriptFunc: func(data *server.HoleCollideData, value int32) {
				data.Script.Func = value
			},
			storeScriptFlags: func(data *server.HoleCollideData, value uint32) {
				data.Script.Flags = value
			},
			storeDestinationExtent: func(data *server.HoleCollideData, value uint32) {
				data.DestinationExtent = value
			},
			storeDestinationNetCode: func(data *server.HoleCollideData, value uint16) {
				data.DestinationNetCode = value
			},
		},
	)
}

func Nox_xxx_XFerHoleNative4F51D0(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return holeXferNative4F51D0(cf, object, holeXferRuntimeDeps4F51D0(cf, object.Server()))
}
