//go:build !cgo

package legacy

func abortWOLStatsReport() { panic("WOL statistics transport is unavailable") }
