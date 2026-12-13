package opennox

import (
	"os"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"

	"github.com/opennox/opennox/v1/legacy"
)

var mapsend struct {
	srv *maps.Server
}

func init() {
	if os.Getenv("NOX_MAPS_HTTP") != "false" {
		registerOnDataPathSet(func() {
			mapsend.srv = maps.NewServer(noxServer.Log, datapath.Maps())
			mapsend.srv.RegisterOnMux(noxServer.HTTP())
		})
	}
}

// clientMapFilenameForLoad_43DED8 chooses the saved map or the announced map.
// GAME.EXE PE32 file offset 0x3DED8.
func clientMapFilenameForLoad_43DED8() string {
	if useSoloSaveMap_4DB250() {
		return getSoloSaveMapPath_4DB260()
	}
	return legacy.CurrentMapFilename_409B30()
}
