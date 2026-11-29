//go:build !cgo

package legacy

func gameFPS() uint32   { return gameFPSHook() }
func gameFrame() uint32 { return gameFrameHook() }
