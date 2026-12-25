package legacy

import (
	"encoding/binary"
	"io"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type triggerXferNativeDeps4F4E50 struct {
	transferScript    func(*server.ScriptCallback, *server.MapScriptCallbackName)
	initLegacyScript  func(*server.ScriptCallback)
	transferInventory func(uint16, *server.Object, int32) int32
}

func triggerXferRuntimeDeps4F4E50(cf *cryptfile.CryptFile, world *server.Server) triggerXferNativeDeps4F4E50 {
	scriptDeps := scriptHandlerXferRuntimeDeps4F5580(cf, world)
	return triggerXferNativeDeps4F4E50{
		transferScript: func(callback *server.ScriptCallback, context *server.MapScriptCallbackName) {
			// GAME.EXE ignores the handler transfer result in TriggerXfer.
			_ = scriptHandlerXferNative4F5580(callback, context, scriptDeps)
		},
		initLegacyScript: func(callback *server.ScriptCallback) {
			// TriggerXfer ignores the exact 004F5540 return value.
			_ = scriptCallbackInitFile4F5540(cf, callback)
		},
		transferInventory: transferMapObjectInventory,
	}
}

func triggerXferCallbackNative4F4E50(
	update *server.TriggerUpdateData,
	callback triggerXferCallback4F4E50,
) *server.ScriptCallback {
	switch callback {
	case triggerXferActivate4F4E50:
		return &update.ScriptActivate
	case triggerXferDeactivate4F4E50:
		return &update.ScriptDeactivate
	case triggerXferCollide4F4E50:
		return &update.ScriptCollide
	default:
		panic("invalid TriggerXfer callback")
	}
}

func triggerXferNative4F4E50(
	cf *cryptfile.CryptFile,
	object *server.Object,
	deps triggerXferNativeDeps4F4E50,
) int32 {
	return triggerXfer4F4E50(
		object,
		triggerXferDeps4F4E50[*server.Object, *server.TriggerUpdateData, *server.MapScriptCallbackNames]{
			mapObjectTransferDeps: mapObjectTransferRuntimeDeps(cf, deps.transferInventory),
			loadUpdateData: func(object *server.Object) *server.TriggerUpdateData {
				// The original loads this pointer once and does not validate the
				// allocation or object class. Keep the native pointer width.
				return (*server.TriggerUpdateData)(object.UpdateData)
			},
			loadBoxWidth: func(object *server.Object) float32 {
				return object.Shape.Box.Width
			},
			loadBoxHeight: func(object *server.Object) float32 {
				return object.Shape.Box.Height
			},
			truncFloatDword: triggerXferTruncFloatDword4F4E50,
			rwBoxWidth: func(value int32) int32 {
				return transferMapInt32_426AC0(cf, value)
			},
			rwBoxHeight: func(value int32) int32 {
				return transferMapInt32_426AC0(cf, value)
			},
			storeBoxWidth: func(object *server.Object, value float32) {
				object.Shape.Box.Width = value
			},
			storeBoxHeight: func(object *server.Object, value float32) {
				object.Shape.Box.Height = value
			},
			calcBox: func(object *server.Object) {
				object.Shape.Box.Calc()
			},
			rwLegacyScratch3: func(value uint32) uint32 {
				var buffer [4]byte
				binary.LittleEndian.PutUint32(buffer[:], value)
				_, _ = cf.ReadWrite(buffer[:3])
				return binary.LittleEndian.Uint32(buffer[:])
			},
			rwColor: func(update *server.TriggerUpdateData, index int) {
				update.Colors[index] = transferMapByte_426AC0(cf, update.Colors[index])
			},
			rwFlags: func(update *server.TriggerUpdateData) {
				update.Flags = transferMapUint32_426AC0(cf, update.Flags)
			},
			loadScriptData: func(object *server.Object) *server.MapScriptCallbackNames {
				return object.MapScriptCallbackNames()
			},
			transferScript: func(update *server.TriggerUpdateData, callback triggerXferCallback4F4E50, scriptData *server.MapScriptCallbackNames, nameSlot server.MapScriptCallbackNameSlot) {
				deps.transferScript(
					triggerXferCallbackNative4F4E50(update, callback),
					scriptData.Entry(nameSlot),
				)
			},
			initLegacyScript: func(update *server.TriggerUpdateData, callback triggerXferCallback4F4E50) {
				deps.initLegacyScript(triggerXferCallbackNative4F4E50(update, callback))
			},
			rwLegacyCount: func(value uint8) uint8 {
				return transferMapByte_426AC0(cf, value)
			},
			seekCurrent: func(offset int32) {
				_ = cf.Seek(int64(offset), io.SeekCurrent)
			},
			rwClassInclude: func(update *server.TriggerUpdateData) {
				update.ClassInclude = transferMapUint32_426AC0(cf, update.ClassInclude)
			},
			rwClassExclude: func(update *server.TriggerUpdateData) {
				update.ClassExclude = transferMapUint32_426AC0(cf, update.ClassExclude)
			},
			storeTeamInclude: func(update *server.TriggerUpdateData, value uint8) {
				update.TeamInclude = value
			},
			storeTeamExclude: func(update *server.TriggerUpdateData, value uint8) {
				update.TeamExclude = value
			},
			rwTeamInclude: func(update *server.TriggerUpdateData) {
				update.TeamInclude = transferMapByte_426AC0(cf, update.TeamInclude)
			},
			rwTeamExclude: func(update *server.TriggerUpdateData) {
				update.TeamExclude = transferMapByte_426AC0(cf, update.TeamExclude)
			},
			rwState: func(update *server.TriggerUpdateData) {
				update.State = transferMapByte_426AC0(cf, update.State)
			},
			rwSavedStateByte: func(update *server.TriggerUpdateData) {
				update.SavedStateByte = transferMapByte_426AC0(cf, update.SavedStateByte)
			},
			rwAnimationFrame: func(object *server.Object) {
				object.SyncAnimFrame = transferMapUint32_426AC0(cf, object.SyncAnimFrame)
			},
			loadAnimationFrame: func(object *server.Object) uint32 {
				return object.SyncAnimFrame
			},
			markAnimationFrame: func(object *server.Object, frame uint32) {
				object.MarkAnimFrame(frame)
			},
		},
	)
}

func Nox_xxx_UnitTriggerXferNative4F4E50(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return triggerXferNative4F4E50(cf, object, triggerXferRuntimeDeps4F4E50(cf, object.Server()))
}
