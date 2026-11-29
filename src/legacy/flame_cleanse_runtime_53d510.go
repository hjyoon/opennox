package legacy

import "github.com/opennox/opennox/v1/server"

func flameCleanseUpdateNative53D510(obj *server.Object) {
	outer := GetServer()
	outer.S().FlameCleanseUpdate53D510(obj, server.FlameCleanseUpdateRuntime53D510{
		DelayedDelete: outer.DelayedDelete,
	})
}

var flameCleanseUpdateCall53D510 = flameCleanseUpdateNative53D510

func init() {
	// The cast assigns this callback dynamically; retain its legacy identity
	// while dispatching Object.CallUpdate through the native implementation.
	server.RegisterObjectUpdateGo("FlameCleanseUpdate", Get_nox_xxx_updateFlameCleanse_53D510(), func(obj *server.Object) {
		flameCleanseUpdateCall53D510(obj)
	}, 0)
}
