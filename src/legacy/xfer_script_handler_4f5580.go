package legacy

import (
	"bytes"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

const (
	scriptHandlerXferVersion4F5580   = uint16(1)
	scriptHandlerXferMaxName4F5580   = uint32(1024)
	scriptHandlerMapBuildMask_4F5580 = uint32(noxflags.GameMapEditor | noxflags.GameMapGeneration)
)

type scriptHandlerXferDeps4F5580[H any, C comparable] struct {
	rwVersion       func(uint16) uint16
	readOnly        func() int32
	rwNameLength    func(uint32) uint32
	rwNameBytes     func([]byte)
	gameFlagCheck   func(uint32) int32
	storeContext    func(C, []byte) bool
	indexByName     func([]byte) int32
	storeFunc       func(H, int32)
	loadFunc        func(H) int32
	loadContextName func(C) ([]byte, bool)
	callbackName    func(int32) []byte
	rwFlags         func(H)
}

func scriptHandlerNamePrefix4F5580(name []byte) []byte {
	if end := bytes.IndexByte(name, 0); end >= 0 {
		return name[:end]
	}
	return name
}

// scriptHandlerXfer4F5580 preserves GAME.EXE 004F5580, including its signed
// version gate, exact-one read-mode branch, and zero-length transfers. A name
// rejected by the fixed-width context still leaves the flags in wire order.
func scriptHandlerXfer4F5580[H any, C comparable](
	handler H,
	context C,
	deps scriptHandlerXferDeps4F5580[H, C],
) int32 {
	version := deps.rwVersion(scriptHandlerXferVersion4F5580)
	if int16(version) > int16(scriptHandlerXferVersion4F5580) {
		return 0
	}

	result := int32(1)
	if deps.readOnly() == 1 {
		nameLength := deps.rwNameLength(0)
		if nameLength >= scriptHandlerXferMaxName4F5580 {
			return 0
		}
		name := make([]byte, int(nameLength))
		deps.rwNameBytes(name)
		if nameLength != 0 {
			// The original copies and looks up a C string after consuming the whole record name.
			name = scriptHandlerNamePrefix4F5580(name)
			if deps.gameFlagCheck(scriptHandlerMapBuildMask_4F5580) != 0 {
				if !deps.storeContext(context, name) {
					result = 0
				}
			} else {
				deps.storeFunc(handler, deps.indexByName(name))
			}
		}
		deps.rwFlags(handler)
		return result
	}

	if deps.gameFlagCheck(scriptHandlerMapBuildMask_4F5580) != 0 {
		var nilContext C
		if context != nilContext {
			name, terminated := deps.loadContextName(context)
			if terminated {
				deps.rwNameLength(uint32(len(name)))
				deps.rwNameBytes(name)
				deps.rwFlags(handler)
				return 1
			}
			result = 0
		}
	} else {
		function := deps.loadFunc(handler)
		if function != -1 {
			length := len(scriptHandlerNamePrefix4F5580(deps.callbackName(function)))
			deps.rwNameLength(uint32(length))

			// 004F56F4 reloads the function before transferring the name bytes.
			var name []byte
			function = deps.loadFunc(handler)
			if function != -1 {
				name = deps.callbackName(function)
			}
			if len(name) < length {
				// Keep the declared size if the replacement name is shorter.
				body := make([]byte, length)
				copy(body, name)
				name = body
			}
			deps.rwNameBytes(name[:length])
			deps.rwFlags(handler)
			return 1
		}
	}

	deps.rwNameLength(0)
	deps.rwFlags(handler)
	return result
}
