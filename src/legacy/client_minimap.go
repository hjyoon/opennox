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

// MinimapFlagsOffset_6E007C addresses the word whose bit 0 is toggled at GAME.EXE 00473610.
const MinimapFlagsOffset_6E007C = 1096424

const (
	minimapCrownTypeIndexOffset_6E0004 = 0x6E0004 - 0x5D4594 // GAME.EXE 00472C0C stores the Crown type index.
	minimapBallTypeIndexOffset_6E0008  = 0x6E0008 - 0x5D4594 // GAME.EXE 00472C19 stores the GameBall type index.
	minimapLayerOffset_6E0010          = 0x6E0010 - 0x5D4594 // GAME.EXE 004725E6 stores the sprite's minimap layer.
)

// GAME.EXE 00473920 requests one white world frame. 00475A43 consumes the request.
const WorldWhiteFlashPendingOffset_6E00DC = 0x6E00DC - 0x5D4594

func requestWorldWhiteFlash_473920() {
	*memmap.PtrUint32(0x5D4594, WorldWhiteFlashPendingOffset_6E00DC) = 1
}

func DrawMinimap4Sprite4725C0(drawable *client.Drawable) {
	local := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	if drawable == nil || local == nil || local.HasEnchant(server.ENCHANT_BLINDED) {
		return
	}
	ApplyViewportRenderClip_437260()
	layer := int32(ClientMinimapZone_472540(drawable))
	*memmap.PtrInt32(0x5D4594, minimapLayerOffset_6E0010) = layer
	drawClientMinimap(layer)
	GetClient().R2().SetFullRenderClip_437290()
}

func Nox_xxx_drawMinimapAndLines_4738E0() { drawMinimapAndMessageLines() }

func setMinimapColor(color int32) {
	GetClient().R2().Data().SetColor2(noxcolor.RGBA5551(color))
}
func addMinimapPoint(x, y int32) {
	GetClient().R2().AddPoint(image.Pt(int(x), int(y)))
}
func drawMinimapStroke() int32 {
	render := GetClient().R2()
	return int32(bool2int(render.DrawLineFromPoints(render.Data().Color2())))
}
func drawMinimapPixel(x, y int32) {
	render := GetClient().R2()
	render.DrawPixel(image.Pt(int(x), int(y)), render.Data().Color2())
}
func fillMinimapOpaque(x, y, width, height int32) {
	render := GetClient().R2()
	render.DrawRectFilledOpaque(int(x), int(y), int(width), int(height), render.Data().Color2())
}
func fillMinimapAlpha(x, y, width, height int32) {
	GetClient().R2().DrawRectFilledAlpha(int(x), int(y), int(width), int(height))
}

func minimapZoom() uint32 {
	return uint32(legacyAddressableWords.nox_xxx_minimap_587000_149232)
}

const (
	minimapTopLeft = iota
	minimapTopRight
	minimapBottomLeft
	minimapBottomRight
	minimapCenter
)

var minimapWallSegments = [...][][2]uint8{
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

func drawMinimapWallShape(at *[2]int32, shape byte, edge int32) int32 {
	color := memmap.Int32(0x85B3FC, 956)
	if minimapZoom() > 2000 {
		setMinimapColor(color)
		drawMinimapPixel(at[0], at[1])
		return 0
	}
	result := int32(shape)
	if int(shape) >= len(minimapWallSegments) {
		return result
	}
	x, y, step := at[0], at[1], int32(edge)
	half := step / 2
	corners := [...][2]int32{{x, y}, {x + step, y}, {x, y + step}, {x + step, y + step}, {x + half, y + half}}
	for _, segment := range minimapWallSegments[shape] {
		a, b := corners[segment[0]], corners[segment[1]]
		result = drawMinimapColoredLine(a[0], a[1], b[0], b[1], color)
	}
	return result
}

func drawMinimapColoredLine(x0, y0, x1, y1, color int32) int32 {
	setMinimapColor(int32(color))
	return drawMinimapLine(int32(x0), int32(y0), int32(x1), int32(y1))
}

func drawMinimapOutline(at *[2]int32, points [][2]int32) int32 {
	x, y := at[0], at[1]
	var result int32
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		result = drawMinimapLine(x+a[0], y+a[1], x+b[0], y+b[1])
	}
	return result
}

func drawMinimapFlag(at *[2]int32) int32 {
	points := [...][2]int32{{-2, 4}, {-2, -4}, {2, -4}, {2, 0}, {-2, 0}}
	return drawMinimapOutline(at, points[:])
}

func drawMinimapCrown(at *[2]int32) int32 {
	points := [...][2]int32{{-4, 6}, {-6, -6}, {-2, 0}, {0, -6}, {2, 0}, {6, -6}, {4, 6}, {-4, 6}}
	return drawMinimapOutline(at, points[:])
}

func drawMinimapBall(at *[2]int32) {
	r := GetClient().R2()
	r.DrawCircle(int(at[0]), int(at[1]), 3, r.Data().Color2())
}

func drawMinimapBorder(x, y, width, height int32) int32 {
	left, top := int32(x), int32(y)
	right, bottom := int32(x+width-1), int32(y+height-1)
	drawMinimapLine(left, top, right, top)
	drawMinimapLine(right, top, right, bottom)
	return drawMinimapLine(right, bottom, left, bottom)
}

func minimapDotSize() int32 {
	switch zoom := minimapZoom(); {
	case zoom <= 1200:
		return 4
	case zoom < 1750:
		return 3
	default:
		return 2
	}
}

func drawMinimapDot(x, y, extra int32) {
	render := GetClient().R2()
	render.DrawPoint(image.Pt(int(x), int(y)), int(minimapDotSize()+extra), render.Data().Color2())
}

func drawMinimapAndMessageLines() int32 {
	if Get_nox_client_gui_flag_1556112() == 1 {
		return 1
	}
	if memmap.Uint8(0x5D4594, MinimapFlagsOffset_6E007C)&1 != 0 {
		drawable := GetClient().Cli().Objs.ByNetCodeDynamic(int(int32(clientPlayerNetCode)))
		DrawMinimap4Sprite4725C0(drawable)
	}
	return drawClientMessageLines()
}

type clientMinimapView struct {
	originX, originY int32
	top, worldSize   int32
	zoom, layer      int32
}

func (m clientMinimapView) project(x, y int32) [2]int32 {
	return [2]int32{100 * (x - m.originX) / m.zoom, m.top + 100*(y-m.originY)/m.zoom}
}

func (m clientMinimapView) projectDebug(x, y float32) [2]int32 {
	return [2]int32{
		int32(100*(int64(x)-int64(m.originX))) / m.zoom,
		m.top + int32(100*(int64(y)-int64(m.originY)))/m.zoom,
	}
}

func drawClientMinimapBackground(top, size int32) {
	applyCurrentRenderClip_49F6F0(0, 0, clientDisplayStorageNative.width, clientDisplayStorageNative.height)
	viewportX := int32(GetClient().Viewport().Screen.Min.X)
	if viewportX == 0 {
		fillMinimapAlpha(0, top, size, size)
	} else {
		setMinimapColor(int32(clientRenderColors.black))
		width := min(viewportX, size)
		fillMinimapOpaque(0, top, width, size)
		if viewportX < size {
			fillMinimapAlpha(width, top, size-width, size)
		}
	}
	GetClient().R2().Data().SetAlphaEnabled(true)
	setMinimapColor(int32(clientRenderColors.black))
	for i, alpha := range [...]uint8{0x5a, 0x3c, 0x28} {
		extra := int32(i + 1)
		GetClient().R2().Data().SetAlpha(alpha)
		drawMinimapBorder(-extra, int32(top)-extra, int32(size)+2*extra, int32(size)+2*extra)
	}
	GetClient().R2().Data().SetAlphaEnabled(false)
	applyCurrentRenderClip_49F6F0(0, int32(top), int32(size), int32(size))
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
	offsets := memmap.PtrT[[4][2]int32](0x587000, 149240)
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

func minimapMutedColor() int32 { return memmap.Int32(0x85B3FC, 940) }

func (m clientMinimapView) drawDoor(tile *server.Wall) {
	drawable := AsDrawableP(tile.ClientDoorDrawable)
	if drawable == nil || !minimapDoorVisible(int32(tile.GridX), int32(tile.GridY)) {
		return
	}
	at := m.project(int32(drawable.WorldPosition.X), int32(drawable.WorldPosition.Y))
	offset := client.DoorDirectionVectorsOffset_5B6E58 + 8*uintptr(drawable.AngleOrIdleState)
	dx, dy := memmap.Int32(0x587000, offset), memmap.Int32(0x587000, offset+4)
	setMinimapColor(minimapMutedColor())
	addMinimapPoint(at[0], at[1])
	GetClient().R2().AddPointRel(image.Pt(int(100*dx/m.zoom), int(100*dy/m.zoom)))
	drawMinimapStroke()
}

func (m clientMinimapView) drawWalls() {
	invisible := memmap.PtrT[[2]byte](0x5D4594, 1096300)
	if invisible[0] == 0 {
		invisible[0] = byte(GetServer().S().Walls.DefIndByName("InvisibleWallSet"))
		invisible[1] = byte(GetServer().S().Walls.DefIndByName("InvisibleBlockingWallSet"))
	}
	minX, maxX := m.originX/wall.GridStep, (m.originX+m.worldSize)/wall.GridStep
	minY, maxY := m.originY/wall.GridStep, (m.originY+m.worldSize)/wall.GridStep
	for y := minY; y <= maxY; y++ {
		for tile := GetServer().S().Walls.IndexByY(int(y)); tile != nil; tile = tile.NextInRow {
			layer := int32(byte(tile.AudioZoneWord))
			x := int32(tile.GridX)
			if tile.TileIndex == invisible[0] || tile.TileIndex == invisible[1] ||
				layer != 0 && layer != m.layer || x < minX {
				continue
			}
			if x > maxX {
				break
			}
			if tile.WallFlags.Has(wall.FlagDoor) {
				m.drawDoor(tile)
			} else if minimapWallVisible(tile) {
				p := m.project(x*wall.GridStep, y*wall.GridStep)
				drawMinimapWallShape(&p, byte(tile.Direction), 100*wall.GridStep/m.zoom)
			}
		}
	}
}

func (m clientMinimapView) drawAI() {
	points := GetServer().S().AI.Paths.WorkingPathPoints_50CB10()
	if len(points) >= 2 {
		setMinimapColor(int32(worldWordStorage.clientHighlightColor_853BAC))
		for i := 1; i < len(points); i++ {
			a, b := points[i-1], points[i]
			p, q := m.projectDebug(a.X, a.Y), m.projectDebug(b.X, b.Y)
			drawMinimapLine(p[0], p[1], q[0], q[1])
		}
	}
	for unit := minimapMonsterFirstImpl50AAE0(); unit != nil; unit = minimapMonsterNextImpl50AB10() {
		setMinimapColor(minimapMutedColor())
		at := m.projectDebug(unit.WorldPosition.X, unit.WorldPosition.Y)
		drawMinimapDot(at[0], at[1], 0)
	}
}

func minimapSetTeamColor(id int32) {
	if team := GetServer().S().Teams.ByID(server.TeamID(id)); team != nil {
		setMinimapColor(int32(noxcolor.ToRGBA5551Color(GetServer().S().Teams.GetTeamColor(team)).Color32()))
	}
}

func minimapCrownShown() bool {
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

// drawTrackedObjects walks the marker list read at GAME.EXE 00472C4A
// (PE32 file offset 0x072C4A).
func (m clientMinimapView) drawTrackedObjects(localPlayer *client.Drawable) {
	const flagWeaponEquipMask = 0x01 // GAME.EXE 00472E5E tests the carried flag bit.

	crownTypeIndex := memmap.PtrUint32(0x5D4594, minimapCrownTypeIndexOffset_6E0004)
	ballTypeIndex := memmap.PtrUint32(0x5D4594, minimapBallTypeIndexOffset_6E0008)
	if *crownTypeIndex == 0 {
		*crownTypeIndex = uint32(GetClient().Cli().Things.IndByID("Crown"))
		*ballTypeIndex = uint32(GetClient().Cli().Things.IndByID("GameBall"))
	}
	for item := GetClient().Cli().Objs.FirstMinimapDrawable_459EB0(); item != nil; item = item.NextMinimapDrawable_459EC0(item) {
		position := [2]int32{int32(item.WorldPosition.X), int32(item.WorldPosition.Y)}
		layer := int32(1)
		if polygon := findMapPolygonAt(&position, 0, false); polygon != nil {
			layer = int32(polygon.AudioZone)
		}
		if layer != m.layer {
			continue
		}
		at := m.project(position[0], position[1])
		color := minimapMutedColor()
		if DrawableImmobileMinimapMarker_459DB0(item) != 0 {
			color = int32(clientRenderColors.blue)
		}
		setMinimapColor(color)
		switch {
		case item.TypeIDVal == *crownTypeIndex:
			if minimapCrownShown() {
				setMinimapColor(int32(worldWordStorage.clientHighlightColor_853BAC))
				if member := teamObjectByNetCode418C80(item.NetCode32); member != nil {
					minimapSetTeamColor(int32(member.ID))
				}
				drawMinimapCrown(&at)
			}
		case item.TypeIDVal == *ballTypeIndex:
			member := teamObjectByNetCode418C80(item.NetCode32)
			if member.Has() {
				minimapSetTeamColor(int32(member.ID))
			} else {
				setMinimapColor(int32(clientRenderColors.white))
			}
			drawMinimapBall(&at)
		case item.ObjClass.Has(object.ClassFlag):
			if item.ObjFlags.Has(object.FlagEnabled) {
				setMinimapColor(int32(clientRenderColors.white))
				minimapSetTeamColor(flagDrawableColor(item))
				drawMinimapFlag(&at)
			}
		case !item.ObjClass.Has(object.ClassPlayer):
			drawMinimapDot(at[0], at[1], 0)
		case !noxflags.HasGame(noxflags.GameModeCTF):
			if item == localPlayer {
				drawMinimapDot(at[0], at[1], 2)
			} else {
				drawMinimapDot(at[0], at[1], 0)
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
				drawMinimapFlag(&at)
			}
		}
	}
}

func (m clientMinimapView) drawPlayers(local *client.Drawable, localTeam *server.ObjectTeam) {
	playerColor := int32(worldWordStorage.clientHighlightColor_853BAC)
	for drawable := GetClient().Cli().Objs.FirstPlayerDrawable_45A000(); drawable != nil; drawable = drawable.NextPlayerDrawable_45A010() {
		crowned := drawable.HasEnchant(server.ENCHANT_CROWN)
		member := teamObjectByNetCode418C80(drawable.NetCode32)
		player := lookupPlayerByNetCode417040(drawable.NetCode32)
		sameTeam := localTeam.SameAs(member)
		if !sameTeam && !crowned && drawable != local {
			observer := LocalClientPlayer_853BB0()
			if observer == nil || observer.StatusFlags&server.PlayerStatusObserver == 0 {
				continue
			}
		}
		position := [2]int32{int32(drawable.WorldPosition.X), int32(drawable.WorldPosition.Y)}
		polygon := findMapPolygonAt(&position, 0, false)
		if player == nil || player.StatusFlags&server.PlayerStatusObserver != 0 || polygon != nil && int32(polygon.AudioZone) != m.layer {
			continue
		}
		at := m.project(position[0], position[1])
		color := minimapMutedColor()
		if drawable == local || sameTeam {
			color = playerColor
		}
		setMinimapColor(color)
		if crowned {
			if member != nil {
				minimapSetTeamColor(int32(member.ID))
			}
			drawMinimapCrown(&at)
		} else {
			drawMinimapDot(at[0], at[1], 0)
		}
	}
}

func drawClientMinimap(layer int32) int32 {
	zoom := int32(minimapZoom())
	if zoom == 0 {
		return 0
	}
	size := int32(clientDisplayStorageNative.width / 6)
	worldSize := size * zoom / 100
	top := (int32(clientDisplayStorageNative.height) - size) / 2
	camera := GetClient().Viewport().World.Max
	view := clientMinimapView{
		originX: int32(camera.X) - worldSize/2,
		originY: int32(camera.Y) - worldSize/2,
		top:     top, worldSize: worldSize, zoom: zoom, layer: int32(layer),
	}
	GetClient().R2().Data().SetAlphaEnabled(false)
	saveRenderClip_49F7F0()
	drawClientMinimapBackground(top, size)
	view.drawWalls()
	if noxflags.HasEngine(noxflags.EngineShowAI) {
		view.drawAI()
	}
	local := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	team := teamObjectByNetCode418C80(clientPlayerNetCode)
	view.drawTrackedObjects(local)
	view.drawPlayers(local, team)
	return restoreRenderClip_49F860()
}
