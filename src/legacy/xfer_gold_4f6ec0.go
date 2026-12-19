package legacy

const goldXferCurrentVersion4F6EC0 = uint16(60)

// goldXferDeps4F6EC0 exposes every observable object, stream, mode, and
// inventory access in GAME.EXE 004F6EC0. Object and InitData identities stay
// generic so this contract cannot inherit the original PE32 pointer width.
type goldXferDeps4F6EC0[O, D any] struct {
	mapObjectTransferDeps[O]
	loadInitData func(O) D
	rwGoldAmount func(D)
}

// goldXfer4F6EC0 uses the amount from the init data cached before the frame.
func goldXfer4F6EC0[O, D any](object O, deps goldXferDeps4F6EC0[O, D]) int32 {
	initData := deps.loadInitData(object)
	savedStateFrame := deps.loadStateFrame(object)

	version, ok := deps.transferObject(object, goldXferCurrentVersion4F6EC0)
	if !ok {
		return 0
	}

	deps.rwGoldAmount(initData)

	return deps.finish(object, version, savedStateFrame)
}
