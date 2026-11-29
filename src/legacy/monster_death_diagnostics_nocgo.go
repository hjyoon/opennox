//go:build !cgo

package legacy

import "github.com/opennox/opennox/v1/server"

// These diagnostics enter a real public C symbol. A Go-only build reports
// the C transport as unavailable, including when game dispatch is available.
func GolemDeathActualDefaultC549E90(bool, *server.Object) (int32, bool) {
	return 0, false
}

func SimplePolypDeathActualDefaultC54CAE0(int, *server.Object) (uint32, bool) {
	return 0, false
}

func SkeletonDeathActualDefaultC54A310(int, *server.Object, string, [4]string, int32) (int32, bool) {
	return 0, false
}

func SkullRawActualDefaultC54F9A0(int, *server.Object, *server.Object, uint32) (uint32, bool) {
	return 0, false
}

func SpecialDeathActualDefaultC54E460(int, *server.Object) bool {
	return false
}

func TrollDeathActualDefaultC54A270(*server.Object) (int32, bool) {
	return 0, false
}

func SpecialDeathActualPlayerWords54E460(unit *server.Object) [4]uint32 {
	return unit.ObserveSpecialDeathPlayer54E460()
}
