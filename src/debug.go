package opennox

import (
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func setRandomMapNameFromDebugValue_57C490(key string) {
	// GAME.EXE 004D44F2 looks up the theme and passes the value to 004D42E0.
	if values := noxServer.Map.Debug.Get(key); len(values) > 0 {
		legacy.SetMapgenAreaName_4D42E0(values[0])
	}
}

// transferMapDebugData_5060D0 binds the DebugData section. GAME.EXE PE32 offset 0x1060D0.
func transferMapDebugData_5060D0(mapFile *cryptfile.CryptFile, _ *ntype.MapRegionCorners, world *server.Server) error {
	return mapSectionWorld(world).Map.Debug.ReadWriteDebugData(mapFile)
}
