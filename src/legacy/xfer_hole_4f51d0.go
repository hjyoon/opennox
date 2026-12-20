package legacy

import "github.com/opennox/opennox/v1/server"

const (
	holeXferCurrentVersion4F51D0    = uint16(60)
	holeXferActivationVersion4F51D0 = int16(42)
	holeXferScriptVersion4F51D0     = int16(41)
)

// holeXferDeps4F51D0 exposes every observable object/collide-data access,
// transfer, global-mode read, and external call in GAME.EXE 004F51D0.
// Object, collide-data, and script-data identities remain generic so this
// contract cannot inherit PE32 pointer width.
type holeXferDeps4F51D0[O comparable, D any, S any] struct {
	mapObjectTransferDeps[O]
	loadScriptData          func(O) S
	loadCollideData         func(O) D
	rwActivation            func(D)
	storeActivation         func(D, uint32)
	transferScript          func(D, S, server.MapScriptCallbackNameSlot)
	rwDestinationXY         func(D)
	rwDestinationExtent     func(D)
	rwDestinationNetCode    func(D)
	storeScriptFunc         func(D, int32)
	storeScriptFlags        func(D, uint32)
	storeDestinationExtent  func(D, uint32)
	storeDestinationNetCode func(D, uint16)
}

// holeXfer4F51D0 uses the saved script context and transfers the destination
// pair together.
func holeXfer4F51D0[O comparable, D any, S any](
	object O,
	deps holeXferDeps4F51D0[O, D, S],
) int32 {
	savedStateFrame := deps.loadStateFrame(object)
	scriptData := deps.loadScriptData(object)
	data := deps.loadCollideData(object)

	versionWord, ok := deps.transferObject(object, holeXferCurrentVersion4F51D0)
	if !ok {
		return 0
	}
	version := int16(versionWord)

	if version < holeXferActivationVersion4F51D0 {
		deps.storeActivation(data, 0)
	} else {
		deps.rwActivation(data)
	}

	if version < holeXferScriptVersion4F51D0 {
		deps.rwDestinationXY(data)
		deps.storeScriptFunc(data, -1)
		deps.storeScriptFlags(data, 0)
		deps.storeDestinationExtent(data, 0)
		deps.storeDestinationNetCode(data, 0)
	} else {
		deps.transferScript(data, scriptData, server.MapScriptNameHoleCollision)
		deps.rwDestinationXY(data)
		deps.rwDestinationExtent(data)
		deps.rwDestinationNetCode(data)
	}

	return deps.finish(object, versionWord, savedStateFrame)
}
