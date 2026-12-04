package opennox

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
)

func setRandomMapNameFromDebugValue_57C490(key string) {
	// GAME.EXE 004D44F2 looks up the theme and passes the value to 004D42E0.
	if values := noxServer.Map.Debug.Get(key); len(values) > 0 {
		legacy.SetMapgenAreaName_4D42E0(values[0])
	}
}

func nox_server_mapRWDebugData_5060D0(cf *cryptfile.CryptFile, _ unsafe.Pointer) error {
	return noxServer.Map.Debug.ReadWriteDebugData(cf)
}
