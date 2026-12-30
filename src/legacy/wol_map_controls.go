package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	lobbyRegionBoundsOffset_59C5E8 = 87528
	lobbyLaunchFlagsOffset_69B588  = 0x69B588 - 0x5D4594
)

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

func lobbyMapPanelContainsPoint_438DD0(x, y uint32) bool {
	if LobbySelectedRegion_59C574() == -1 {
		return x > 216 && x < 600 && y > 27 && y < 451
	}
	return x > 226 && x < 590 && y > 37 && y < 441
}

func LobbyServerInfoPointerOutside(info *gui.Window, mouse image.Point) bool {
	if info == nil || info.GetFlags().IsHidden() || LobbyJoinPending_69B558() != 0 {
		return false
	}
	// GAME.EXE 00438C80 keeps the information box open through its 32px margin.
	margin := image.Pt(32, 32)
	origin := info.GlobalPos()
	lo := origin.Sub(margin)
	hi := origin.Add(info.Size()).Add(margin)
	return mouse.X < lo.X || mouse.X > hi.X || mouse.Y < lo.Y || mouse.Y > hi.Y
}

func lobbyLaunchFlags_43BDB0() uint32 {
	return memmap.Uint32(0x5D4594, lobbyLaunchFlagsOffset_69B588)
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
