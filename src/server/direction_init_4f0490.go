package server

type directionInitHooks4F0490[O, I any] struct {
	loadInitData             func(O) I
	directionToAngle         func(I) uint32
	storeNextFacingDirection func(O, uint16)
	storeFacingDirection     func(O, uint16)
}

// directionInit4F0490 preserves GAME.EXE 004F0490's observable order. The
// InitData pointer is loaded once before the helper call. The helper's low word
// is written to NextFacingDirection before FacingDirection, while its full 32-bit result is
// returned unchanged. The original has no nil guards.
func directionInit4F0490[O, I any](unit O, hooks directionInitHooks4F0490[O, I]) int32 {
	initData := hooks.loadInitData(unit)
	angle := hooks.directionToAngle(initData)
	hooks.storeNextFacingDirection(unit, uint16(angle))
	hooks.storeFacingDirection(unit, uint16(angle))
	return int32(angle)
}
