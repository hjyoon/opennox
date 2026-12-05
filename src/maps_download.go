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

func clientGetServerMap() string {
	if useSoloSaveMap_751F48 {
		return getSoloSaveMapPath_4DB260()
	}
	return legacy.CurrentMapFilename_409B30()
}
