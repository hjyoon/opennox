package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

const lobbyRegionBoundsOffset_59C5E8 = 87528

func SetLobbyMapMarkersEnabled_4375C0(enabled int) {
	count := LobbyServerResultCount_69B584()
	for id := int32(10070); id <= int32(count+10069); id++ {
		legacyWindowChildByID(wolWindowStorage.root, id).SetEnabled(int32(enabled) != 0)
	}
}

func LobbyMapRegionAt_437860(x, y int) int {
	px, py := int32(x), int32(y)
	bounds := memmap.PtrT[[4][4]int16](0x587000, lobbyRegionBoundsOffset_59C5E8)
	for index, rect := range bounds {
		if int32(rect[0]) < px && px < int32(rect[2]) && int32(rect[1]) < py && py < int32(rect[3]) {
			return index
		}
	}
	return 0
}

func ClearLobbyServerListRows_4379C0() {
	if LobbyListMode_59C570() == 1 && wolWindowStorage.gameList != nil {
		wolWindowStorage.gameList.DispatchWindowMessage(gui.AsWindowEvent(16399, 0, 0))
	}
}

func ClearLobbyMapGeometry_49FF20() { clearWOLMapGeometry() }

func clearWOLMapGeometry() *mapPolygonVertexRemap {
	if legacyWords.lobbyMapGeometryLoaded_713250 == 0 {
		return nil
	}
	result := resetMapPolygonStorage()
	legacyWords.lobbyMapGeometryLoaded_713250 = 0
	return result
}
