package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type scriptHandlerXferNativeDeps4F5580 = scriptHandlerXferDeps4F5580[*server.ScriptCallback, *server.MapScriptCallbackName]

func scriptHandlerXferRuntimeDeps4F5580(
	cf *cryptfile.CryptFile,
	world *server.Server,
) scriptHandlerXferNativeDeps4F5580 {
	scriptVM := func() *server.NoxScriptVM {
		if world != nil {
			return &world.NoxScriptVM
		}
		return &GetServer().S().NoxScriptVM
	}
	return scriptHandlerXferNativeDeps4F5580{
		rwVersion: func(value uint16) uint16 {
			value, _ = cf.ReadWriteU16(value)
			return value
		},
		readOnly: func() int32 {
			if cf.ReadOnly() {
				return 1
			}
			return 0
		},
		rwNameLength: func(value uint32) uint32 {
			value, _ = cf.ReadWriteU32(value)
			return value
		},
		rwNameBytes: func(value []byte) {
			_, _ = cf.ReadWrite(value)
		},
		gameFlagCheck: func(flag uint32) int32 {
			if noxflags.HasGame(noxflags.GameFlag(flag)) {
				return 1
			}
			return 0
		},
		storeContext: func(context *server.MapScriptCallbackName, name []byte) bool {
			if context == nil || len(name) >= len(context) {
				return false
			}
			copy(context[:], name)
			context[len(name)] = 0
			return true
		},
		indexByName: func(name []byte) int32 {
			return int32(scriptVM().ScriptIndexByName(string(name)))
		},
		storeFunc: func(handler *server.ScriptCallback, value int32) {
			handler.Func = value
		},
		loadFunc: func(handler *server.ScriptCallback) int32 {
			return handler.Func
		},
		loadContextName: func(context *server.MapScriptCallbackName) ([]byte, bool) {
			name := scriptHandlerNamePrefix4F5580(context[:])
			return name, len(name) < len(context)
		},
		callbackName: func(function int32) []byte {
			return []byte(scriptVM().ScriptNameByIndex(int(function)))
		},
		rwFlags: func(handler *server.ScriptCallback) {
			handler.Flags = transferMapUint32_426AC0(cf, handler.Flags)
		},
	}
}

func scriptHandlerXferNative4F5580(
	handler *server.ScriptCallback,
	context *server.MapScriptCallbackName,
	deps scriptHandlerXferNativeDeps4F5580,
) int32 {
	return scriptHandlerXfer4F5580(handler, context, deps)
}

func scriptHandlerXferRuntime4F5580(
	handler *server.ScriptCallback,
	context *server.MapScriptCallbackName,
) int32 {
	return transferMapScriptHandler4F5580(cryptfile.Global(), nil, handler, context)
}

func transferMapScriptHandler4F5580(
	cf *cryptfile.CryptFile, world *server.Server, handler *server.ScriptCallback, context *server.MapScriptCallbackName,
) int32 {
	return scriptHandlerXferNative4F5580(handler, context, scriptHandlerXferRuntimeDeps4F5580(cf, world))
}
