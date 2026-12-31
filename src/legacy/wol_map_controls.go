package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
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

// UpdateLobbyHostCursor follows GAME.EXE 00438D8A after popup dismissal.
func UpdateLobbyHostCursor(mouse image.Point) {
	if LobbyHostSelectionActive_69B55C() != 0 && lobbyMapPanelContainsPoint_438DD0(uint32(mouse.X), uint32(mouse.Y)) {
		GetClient().Nox_client_setCursorType(gui.CursorCreateGame)
	} else if HasModalDialog_44A4A0() == 0 {
		GetClient().Nox_client_setCursorType(gui.CursorSelect)
	}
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

func loadLobbyMapGeometry_49FDB0(region int32) {
	if legacyWords.lobbyMapGeometryLoaded_713250 != 0 {
		return
	}
	const base = 0x587000
	const recordSize = 16
	const vertexSize = 8
	vertexBase := 0x5AF4F0 - base
	recordStart := 0x5AF770 - base
	recordCount := (0x5AF880 - 0x5AF770) / recordSize
	if ConnectionMode_43AF70() != 0 {
		const regionCount = 4
		const recordsPerRegion = 5
		const verticesPerRegion = 12
		if uint32(region) >= regionCount {
			return
		}
		recordCount = int(memmap.Int32(base, uintptr(0x5AF880-base+4*region)))
		recordStart = 0x5AF890 - base + int(region)*recordsPerRegion*recordSize
		vertexBase = 0x5AF5F0 - base + int(region)*verticesPerRegion*vertexSize
	}
	for index := range recordCount {
		record := uintptr(recordStart + index*recordSize)
		for i := range int(memmap.Int8(base, record)) {
			index := int(memmap.Int8(base, record+1+uintptr(i)))
			vertex := uintptr(vertexBase + vertexSize*index)
			appendMapPolygonDraftVertex_420DA0(memmap.Float32(base, vertex), memmap.Float32(base, vertex+4))
		}
		name := alloc.GoString((*byte)(*memmap.PtrPtr(base, record+12)))
		var polygon mapPolygonRecord
		alloc.StrCopyZero(polygon.Name[:], name)
		loadMapPolygonEditorFields_4211D0(&polygon)
		commitMapPolygonDraft_4214D0()
	}
	legacyWords.lobbyMapGeometryLoaded_713250 = 1
}

func clearWOLMapGeometry() *mapPolygonVertexRemap {
	if legacyWords.lobbyMapGeometryLoaded_713250 == 0 {
		return nil
	}
	result := resetMapPolygonStorage()
	legacyWords.lobbyMapGeometryLoaded_713250 = 0
	return result
}
