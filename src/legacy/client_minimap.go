package legacy

import (
	"image"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	// MinimapFlagsOffset_6E007C addresses the word toggled at GAME.EXE 00473610.
	MinimapFlagsOffset_6E007C = 0x6E007C - 0x5D4594
	MinimapVisibleFlag        = 1
)

const (
	minimapInvisibleWallIndexesOffset_6E0000 = 0x6E0000 - 0x5D4594 // GAME.EXE 00472626 and 00472633 cache two wall indexes.
	minimapCrownTypeIndexOffset_6E0004       = 0x6E0004 - 0x5D4594 // GAME.EXE 00472C0C stores the Crown type index.
	minimapBallTypeIndexOffset_6E0008        = 0x6E0008 - 0x5D4594 // GAME.EXE 00472C19 stores the GameBall type index.
	minimapLayerOffset_6E0010                = 0x6E0010 - 0x5D4594 // GAME.EXE 004725E6 stores the sprite's minimap layer.
	minimapDoorNeighborPairsOffset_5AB6F8    = 0x5AB6F8 - 0x587000 // GAME.EXE 004728AE iterates four adjacent offset pairs.
)

// GAME.EXE 00473920 requests one white world frame. 00475A43 consumes the request.
const WorldWhiteFlashPendingOffset_6E00DC = 0x6E00DC - 0x5D4594

func requestWorldWhiteFlash_473920() {
	*memmap.PtrUint32(0x5D4594, WorldWhiteFlashPendingOffset_6E00DC) = 1
}

func DrawMinimap4Sprite4725C0(drawable *client.Drawable) {
	localPlayer := localPlayerDrawable_852980()
	if drawable == nil || localPlayer == nil || localPlayer.HasEnchant(server.ENCHANT_BLINDED) {
		return
	}
	ApplyViewportRenderClip_437260()
	audioZone := int32(ClientMinimapZoneInWorld_472540(drawable, GetClient().Cli()))
	*memmap.PtrInt32(0x5D4594, minimapLayerOffset_6E0010) = audioZone
	drawClientMinimap_472600(audioZone)
	GetClient().R2().SetFullRenderClip_437290()
}

func Nox_xxx_drawMinimapAndLines_4738E0() { drawMinimapAndMessageLines_4738E0() }

func setMinimapColor(color int32) {
	GetClient().R2().Data().SetColor2Packed(uint32(color))
}
func addMinimapPoint(x, y int32) {
	GetClient().R2().AddPoint(image.Pt(int(x), int(y)))
}
func drawMinimapStroke() int32 {
	render := GetClient().R2()
	return int32(bool2int(render.DrawLineFromPointsPacked(render.Data().Color2Packed())))
}
func drawMinimapPixel(x, y int32) {
	render := GetClient().R2()
	render.DrawPixel(image.Pt(int(x), int(y)), render.Data().Color2())
}
func fillMinimapOpaque(x, y, width, height int32) {
	render := GetClient().R2()
	render.DrawRectFilledOpaquePacked(int(x), int(y), int(width), int(height), render.Data().Color2Packed())
}
func fillMinimapAlpha(x, y, width, height int32) {
	GetClient().R2().DrawRectFilledAlpha(int(x), int(y), int(width), int(height))
}

// readMinimapZoom_472530 reads the signed zoom used by the renderer and zoom controls.
// GAME.EXE PE32 file offset 0x072530.
func readMinimapZoom_472530() int32 {
	return int32(legacyAddressableWords.minimapZoom_5AB6F0)
}

const (
	minimapTopLeft = iota
	minimapTopRight
	minimapBottomLeft
	minimapBottomRight
	minimapCenter
)

// minimapWallSegments_473354 reproduces the eleven shape cases selected by the
// original jump table at PE32 file offset 0x073354.
var minimapWallSegments_473354 = [...][][2]uint8{
	{{minimapBottomLeft, minimapTopRight}},
	{{minimapTopLeft, minimapBottomRight}},
	{{minimapBottomLeft, minimapTopRight}, {minimapTopLeft, minimapBottomRight}},
	{{minimapTopLeft, minimapCenter}, {minimapBottomLeft, minimapTopRight}},
	{{minimapTopLeft, minimapBottomRight}, {minimapCenter, minimapTopRight}},
	{{minimapBottomLeft, minimapTopRight}, {minimapCenter, minimapBottomRight}},
	{{minimapTopLeft, minimapBottomRight}, {minimapBottomLeft, minimapCenter}},
	{{minimapTopLeft, minimapCenter}, {minimapCenter, minimapTopRight}},
	{{minimapCenter, minimapBottomRight}, {minimapCenter, minimapTopRight}},
	{{minimapCenter, minimapBottomRight}, {minimapCenter, minimapBottomLeft}},
	{{minimapTopLeft, minimapCenter}, {minimapBottomLeft, minimapCenter}},
}

func drawMinimapLine(x0, y0, x1, y1 int32) int32 {
	addMinimapPoint(x0, y0)
	addMinimapPoint(x1, y1)
	return drawMinimapStroke()
}

func drawMinimapWallShape_4730D0(at *[2]int32, shape byte, edge int32) int32 {
	color := memmap.Int32(0x85B3FC, DefaultGrayColorOffset_85B7B8)
	if readMinimapZoom_472530() > 2000 {
		setMinimapColor(color)
		drawMinimapPixel(at[0], at[1])
		return at[0] // Both GAME.EXE pixel callbacks leave X in EAX.
	}
	result := int32(shape)
	if int(shape) >= len(minimapWallSegments_473354) {
		return result
	}
	x, y := at[0], at[1]
	half := edge / 2
	corners := [...][2]int32{{x, y}, {x + edge, y}, {x, y + edge}, {x + edge, y + edge}, {x + half, y + half}}
	for _, segment := range minimapWallSegments_473354[shape] {
		start, end := corners[segment[0]], corners[segment[1]]
		result = drawMinimapColoredLine_473380(start[0], start[1], end[0], end[1], color)
	}
	return result
}

func drawMinimapColoredLine_473380(x0, y0, x1, y1, color int32) int32 {
	setMinimapColor(color)
	return drawMinimapLine(x0, y0, x1, y1)
}

func drawMinimapOutline(at *[2]int32, points [][2]int32) int32 {
	x, y := at[0], at[1]
	var result int32
	for i := 1; i < len(points); i++ {
		start, end := points[i-1], points[i]
		result = drawMinimapLine(x+start[0], y+start[1], x+end[0], y+end[1])
	}
	return result
}

func drawMinimapFlag_4733B0(at *[2]int32) int32 {
	points := [...][2]int32{{-2, 4}, {-2, -4}, {2, -4}, {2, 0}, {-2, 0}}
	return drawMinimapOutline(at, points[:])
}

func drawMinimapCrown_473420(at *[2]int32) int32 {
	points := [...][2]int32{{-4, 6}, {-6, -6}, {-2, 0}, {0, -6}, {2, 0}, {6, -6}, {4, 6}, {-4, 6}}
	return drawMinimapOutline(at, points[:])
}

func drawMinimapBall_4734F0(at *[2]int32) {
	r := GetClient().R2()
	r.DrawCircle(int(at[0]), int(at[1]), 3, r.Data().Color2())
}

func drawMinimapBorder_473510(left, top, width, height int32) int32 {
	right, bottom := left+width-1, top+height-1
	drawMinimapLine(left, top, right, top)
	drawMinimapLine(right, top, right, bottom)
	return drawMinimapLine(right, bottom, left, bottom)
}

func minimapDotSize() int32 {
	switch zoom := readMinimapZoom_472530(); {
	case zoom <= 1200:
		return 4
	case zoom < 1750:
		return 3
	default:
		return 2
	}
}

func drawMinimapDot_473570(x, y, radiusBonus int32) {
	render := GetClient().R2()
	render.DrawPointPacked(image.Pt(int(x), int(y)), int(minimapDotSize()+radiusBonus), render.Data().Color2Packed())
}

func drawMinimapLocalPlayerDot_4735C0(x, y int32) {
	drawMinimapDot_473570(x, y, 2)
}

func drawMinimapAndMessageLines_4738E0() int32 {
	if QuestStartOverlayActive_750424() == 1 {
		return 1
	}
	if memmap.Uint32(0x5D4594, MinimapFlagsOffset_6E007C)&MinimapVisibleFlag != 0 {
		drawable := GetClient().Cli().Objs.ByNetCodeDynamic(int(int32(clientPlayerNetCode)))
		DrawMinimap4Sprite4725C0(drawable)
	}
	return drawClientMessageLines_445530()
}

type clientMinimapView struct {
	originX, originY int32
	top, worldSpan   int32
	zoom, audioZone  int32
	polygons         mapPolygonTable
}

func (m clientMinimapView) project(worldX, worldY int32) [2]int32 {
	return [2]int32{100 * (worldX - m.originX) / m.zoom, m.top + 100*(worldY-m.originY)/m.zoom}
}

// projectMarker_472C8C uses the zoom read after the zone lookup. GAME.EXE
// 00472C8C and 00472FF3 use the same zoom for both axes of one marker.
func (m clientMinimapView) projectMarker_472C8C(position image.Point) [2]int32 {
	// Keep the usable frame scale if a zoom reset occurs during the draw.
	if zoom := readMinimapZoom_472530(); zoom != 0 {
		m.zoom = zoom
	}
	return m.project(int32(position.X), int32(position.Y))
}

func (m clientMinimapView) projectDebug(worldX, worldY float32) [2]int32 {
	return m.project(
		server.X87TruncateSignedQwordLow_566DCC(float64(worldX)),
		server.X87TruncateSignedQwordLow_566DCC(float64(worldY)),
	)
}

func drawClientMinimapBackground_472644(top, size int32) {
	applyCurrentRenderClip_49F6F0(0, 0, clientDisplayStorageNative.width, clientDisplayStorageNative.height)
	viewportX := int32(GetClient().Viewport().Screen.Min.X)
	if viewportX <= 0 {
		fillMinimapAlpha(0, top, size, size)
	} else {
		setMinimapColor(int32(clientRenderColors.black))
		width := min(viewportX, size)
		fillMinimapOpaque(0, top, width, size)
		if viewportX < size {
			fillMinimapAlpha(width, top, size-width, size)
		}
	}
	data := GetClient().R2().Data()
	data.SetAlphaEnabled(true)
	setMinimapColor(int32(clientRenderColors.black))
	for i, alpha := range [...]uint8{0x5a, 0x3c, 0x28} {
		extra := int32(i + 1)
		data.SetAlpha(alpha)
		drawMinimapBorder_473510(-extra, top-extra, size+2*extra, size+2*extra)
	}
	data.SetAlphaEnabled(false)
	applyCurrentRenderClip_49F6F0(0, top, size, size)
}

func minimapWallVisible(tile *server.Wall) bool {
	if !noxflags.HasGame(noxflags.GameNotQuest) && tile.Explored == 0 {
		return false
	}
	return (!tile.WallFlags.Has(wall.FlagSecret) || !secretWallHiddenMinimap472600(tile.ServerAttachment)) &&
		!tile.WallFlags.Has(wall.FlagBroken)
}

func minimapWallAt(x, y int32) *server.Wall {
	return GetServer().S().Walls.GetWallAtGrid(image.Pt(int(x), int(y)))
}

func minimapDoorVisible(x, y int32) bool {
	offsets := memmap.PtrT[[4][2]int32](0x587000, minimapDoorNeighborPairsOffset_5AB6F8)
	for _, pair := range offsets {
		dx, dy := pair[0], pair[1]
		if diagonal := minimapWallAt(x+dx, y+dy); diagonal != nil {
			if diagonal.Explored != 0 {
				return true
			}
			continue
		}
		if neighbor := minimapWallAt(x+dx, y); neighbor != nil && neighbor.Explored != 0 {
			return true
		}
		if neighbor := minimapWallAt(x, y+dy); neighbor != nil && neighbor.Explored != 0 {
			return true
		}
	}
	return false
}

func minimapRedColor_85B7A8() int32 { return memmap.Int32(0x85B3FC, 0x85B7A8-0x85B3FC) }

func (m clientMinimapView) drawExploredDoor_47289B(tile *server.Wall) {
	door := AsDrawableP(tile.ClientDoorDrawable)
	if door == nil || !minimapDoorVisible(int32(tile.GridX), int32(tile.GridY)) {
		return
	}
	at := m.project(int32(door.WorldPosition.X), int32(door.WorldPosition.Y))
	dx, dy := client.DoorDirectionVector_5B6E58(uint32(door.AngleOrIdleState))
	setMinimapColor(minimapRedColor_85B7A8())
	addMinimapPoint(at[0], at[1])
	GetClient().R2().AddPointRel(image.Pt(int(100*dx/m.zoom), int(100*dy/m.zoom)))
	drawMinimapStroke()
}

func minimapInvisibleWallIndexes_47260E() [2]byte {
	indexes := memmap.PtrT[[2]byte](0x5D4594, minimapInvisibleWallIndexesOffset_6E0000)
	if indexes[0] == 0 {
		walls := &GetServer().S().Walls
		indexes[0] = byte(walls.DefIndByName("InvisibleWallSet"))
		indexes[1] = byte(walls.DefIndByName("InvisibleBlockingWallSet"))
	}
	return *indexes
}

func (m clientMinimapView) drawVisibleWalls_4727F7(invisible [2]byte) {
	minX, maxX := m.originX/wall.GridStep, (m.originX+m.worldSpan)/wall.GridStep
	minY, maxY := m.originY/wall.GridStep, (m.originY+m.worldSpan)/wall.GridStep
	for y := minY; y <= maxY; y++ {
		for tile := GetServer().S().Walls.IndexByY(int(y)); tile != nil; tile = tile.NextInRow {
			audioZone := int32(byte(tile.AudioZoneWord))
			x := int32(tile.GridX)
			if tile.TileIndex == invisible[0] || tile.TileIndex == invisible[1] ||
				audioZone != 0 && audioZone != m.audioZone || x < minX {
				continue
			}
			if x > maxX {
				break
			}
			if tile.WallFlags.Has(wall.FlagDoor) {
				m.drawExploredDoor_47289B(tile)
			} else if minimapWallVisible(tile) {
				position := m.project(x*wall.GridStep, y*wall.GridStep)
				drawMinimapWallShape_4730D0(&position, tile.Direction, 100*wall.GridStep/m.zoom)
			}
		}
	}
}

func (m clientMinimapView) drawAIDebugOverlay_472A99() {
	points := GetServer().S().AI.Paths.WorkingPathPoints_50CB10()
	if len(points) >= 2 {
		setMinimapColor(int32(worldWordStorage.clientHighlightColor_853BAC))
		for i := 1; i < len(points); i++ {
			previous, next := points[i-1], points[i]
			start, end := m.projectDebug(previous.X, previous.Y), m.projectDebug(next.X, next.Y)
			drawMinimapLine(start[0], start[1], end[0], end[1])
		}
	}
	for monster := minimapMonsterFirstImpl50AAE0(); monster != nil; monster = minimapMonsterNextImpl50AB10() {
		setMinimapColor(minimapRedColor_85B7A8())
		at := m.projectDebug(monster.WorldPosition.X, monster.WorldPosition.Y)
		drawMinimapDot_473570(at[0], at[1], 0)
	}
}

func minimapSetTeamColor(id int32) {
	if team := GetServer().S().Teams.ByID(server.TeamID(id)); team != nil {
		setMinimapColor(int32(noxcolor.ToRGBA5551Color(GetServer().S().Teams.GetTeamColor(team)).Color32()))
	}
}

func showGroundCrown_472CF3() bool {
	if GetServer().S().Teams.First() != nil {
		return true
	}
	for player := GetClient().Cli().Objs.FirstPlayerDrawable_45A000(); player != nil; player = player.NextPlayerDrawable_45A010() {
		if player.HasEnchant(server.ENCHANT_CROWN) {
			return false
		}
	}
	return true
}

func cacheMinimapObjectiveTypeIndexes_472BEC() {
	crownTypeIndex := memmap.PtrUint32(0x5D4594, minimapCrownTypeIndexOffset_6E0004)
	ballTypeIndex := memmap.PtrUint32(0x5D4594, minimapBallTypeIndexOffset_6E0008)
	if *crownTypeIndex == 0 {
		*crownTypeIndex = uint32(GetClient().Cli().Things.IndByID("Crown"))
		*ballTypeIndex = uint32(GetClient().Cli().Things.IndByID("GameBall"))
	}
}

// drawTrackedObjects_472C4A walks the marker list read at GAME.EXE 00472C4A
// (PE32 file offset 0x072C4A).
func (m clientMinimapView) drawTrackedObjects_472C4A() {
	const flagWeaponEquipMask = 0x01 // GAME.EXE 00472E5E tests the carried flag bit.
	crownTypeIndex := memmap.PtrUint32(0x5D4594, minimapCrownTypeIndexOffset_6E0004)
	ballTypeIndex := memmap.PtrUint32(0x5D4594, minimapBallTypeIndexOffset_6E0008)

	for item := GetClient().Cli().Objs.FirstMinimapDrawable_459EB0(); item != nil; item = item.NextMinimapDrawable_459EC0(item) {
		zonePosition := [2]int32{int32(item.WorldPosition.X), int32(item.WorldPosition.Y)}
		audioZone := int32(1)
		if polygon := m.polygons.findAt(&zonePosition, 0, false); polygon != nil {
			audioZone = int32(polygon.AudioZone)
		}
		if audioZone != m.audioZone {
			continue
		}
		at := m.projectMarker_472C8C(item.WorldPosition)
		color := minimapRedColor_85B7A8()
		if DrawableImmobileMinimapMarker_459DB0(item) != 0 {
			color = int32(clientRenderColors.skyBlue)
		}
		setMinimapColor(color)
		typeIndex := item.TypeIDVal
		switch {
		case typeIndex == *crownTypeIndex: // 00472CE2 reads the cache after setting the marker color.
			if showGroundCrown_472CF3() {
				setMinimapColor(int32(worldWordStorage.clientHighlightColor_853BAC))
				if member := teamObjectByNetCode418C80(item.NetCode32); member != nil {
					minimapSetTeamColor(int32(member.ID))
				}
				drawMinimapCrown_473420(&at)
			}
		case typeIndex == *ballTypeIndex:
			member := teamObjectByNetCode418C80(item.NetCode32)
			if member.Has() {
				minimapSetTeamColor(int32(member.ID))
			} else {
				setMinimapColor(int32(clientRenderColors.white))
			}
			drawMinimapBall_4734F0(&at)
		case item.ObjClass.Has(object.ClassFlag):
			if item.ObjFlags.Has(object.FlagEnabled) {
				setMinimapColor(int32(clientRenderColors.white))
				minimapSetTeamColor(flagDrawableTeamColor_4B94E0(item))
				drawMinimapFlag_4733B0(&at)
			}
		case !item.ObjClass.Has(object.ClassPlayer):
			drawMinimapDot_473570(at[0], at[1], 0)
		case !noxflags.HasGame(noxflags.GameModeCTF):
			if item == localPlayerDrawable_852980() { // 00472EC1.
				drawMinimapLocalPlayerDot_4735C0(at[0], at[1])
			} else {
				drawMinimapDot_473570(at[0], at[1], 0)
			}
		default:
			player := lookupPlayerByNetCode417040(item.NetCode32)
			if player != nil && player.WeaponEquip&flagWeaponEquipMask != 0 {
				setMinimapColor(int32(clientRenderColors.white))
				if member := teamObjectByNetCode418C80(item.NetCode32); member != nil {
					opposite := int32(1)
					if member.ID == 1 {
						opposite = 2
					}
					minimapSetTeamColor(opposite)
				}
				drawMinimapFlag_4733B0(&at)
			}
		}
	}
}

func (m clientMinimapView) drawPlayerMarkers_472F0B(localTeam *server.ObjectTeam) {
	playerColor := int32(worldWordStorage.clientHighlightColor_853BAC)
	for drawable := GetClient().Cli().Objs.FirstPlayerDrawable_45A000(); drawable != nil; drawable = drawable.NextPlayerDrawable_45A010() {
		crowned := drawable.HasEnchant(server.ENCHANT_CROWN)
		member := teamObjectByNetCode418C80(drawable.NetCode32)
		player := lookupPlayerByNetCode417040(drawable.NetCode32)
		sameTeam := localTeam.SameAs(member)
		if !sameTeam && !crowned && drawable != localPlayerDrawable_852980() { // 00472F93.
			observer := LocalClientPlayer_853BB0()
			if observer == nil || observer.StatusFlags&server.PlayerStatusObserver == 0 {
				continue
			}
		}
		zonePosition := [2]int32{int32(drawable.WorldPosition.X), int32(drawable.WorldPosition.Y)}
		polygon := m.polygons.findAt(&zonePosition, 0, false)
		if player == nil || player.StatusFlags&server.PlayerStatusObserver != 0 || polygon != nil && int32(polygon.AudioZone) != m.audioZone {
			continue
		}
		at := m.projectMarker_472C8C(drawable.WorldPosition)
		color := minimapRedColor_85B7A8()
		if drawable == localPlayerDrawable_852980() || sameTeam { // 00473026.
			color = playerColor
		}
		setMinimapColor(color)
		if crowned {
			if member != nil {
				minimapSetTeamColor(int32(member.ID))
			}
			drawMinimapCrown_473420(&at)
		} else {
			drawMinimapDot_473570(at[0], at[1], 0)
		}
	}
}

func drawClientMinimap_472600(audioZone int32) int32 {
	zoom := readMinimapZoom_472530()
	if zoom == 0 {
		return 0
	}
	invisibleWallIndexes := minimapInvisibleWallIndexes_47260E()
	size := int32(clientDisplayStorageNative.width / 6)
	worldSpan := size * zoom / 100
	top := (int32(clientDisplayStorageNative.height) - size) / 2
	camera := GetClient().Viewport().World.Max
	view := clientMinimapView{
		originX: int32(camera.X) - worldSpan/2,
		originY: int32(camera.Y) - worldSpan/2,
		top:     top, worldSpan: worldSpan, zoom: zoom, audioZone: audioZone,
		polygons: mapPolygonsInWorld(GetClient().Cli().Server),
	}
	GetClient().R2().Data().SetAlphaEnabled(false)
	saveRenderClip_49F7F0()
	drawClientMinimapBackground_472644(top, size)
	view.drawVisibleWalls_4727F7(invisibleWallIndexes)
	if noxflags.HasEngine(noxflags.EngineShowAI) {
		view.drawAIDebugOverlay_472A99()
	}
	cacheMinimapObjectiveTypeIndexes_472BEC()
	team := teamObjectByNetCode418C80(clientPlayerNetCode)
	if !team.Has() { // 00472C36 records team membership before the marker lists are drawn.
		team = nil
	}
	view.drawTrackedObjects_472C4A()
	view.drawPlayerMarkers_472F0B(team)
	return restoreRenderClip_49F860()
}
