package client

import (
	"image"
	"image/color"
	"math"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// TODO: remove references to memmap

const (
	sightFullTurn    = 75000
	sightLastAngle   = sightFullTurn - 1
	sightHalfTurn    = sightFullTurn / 2
	sightQuarterTurn = sightFullTurn / 4

	sightTrigQuarterTurn      = 6434
	sightTrigHalfTurn         = 2 * sightTrigQuarterTurn
	sightTrigThreeQuarterTurn = 3 * sightTrigQuarterTurn
	sightTrigFullTurn         = 4 * sightTrigQuarterTurn

	sightPointsMax       = 1024
	sightCrossingsMax    = 32 // GAME.EXE 00499135 caps the result buffer.
	sightSlopeTableSize  = 100000
	sightSlopeIndexScale = 1000

	sightSlopeToRatio_583B38   = 0.001
	sightRadiansToAngle_583B30 = 0x1.7504f69421993p+13
	sightBoxSideScale_583A18   = 0x1.6a0902p-1
)

type sightAngle int32

// ConvA converts the sight angle to fixed trigonometry table units.
func (angle sightAngle) ConvA() int32 { return angle.trigTableAngle_4965A4() }

// trigTableAngle_4965A4 converts a sight angle to the fixed trigonometry
// table's units. GAME.EXE PE32 file offset 0x965A4.
func (angle sightAngle) trigTableAngle_4965A4() int32 {
	return int32((angle * sightTrigFullTurn) / sightFullTurn)
}

func (angle sightAngle) Rad() float64 {
	return float64(angle) * math.Pi / sightHalfTurn
}

func (angle sightAngle) Angle() float64 {
	return float64(angle) * 180 / sightHalfTurn
}

func (angle sightAngle) Normalize() sightAngle {
	for angle < 0 {
		angle += sightFullTurn
	}
	for angle >= sightFullTurn {
		angle -= sightFullTurn
	}
	return angle
}

type WallChecker interface {
	GetWallAtGrid(pos image.Point) *server.Wall
	DefByInd(i int) *server.WallDef
}

// BuildSightPolygon_496150 resolves the occluders and emits the screen
// polygon. GAME.EXE starts this pass at PE32 file offset 0x096150.
func (c *Client) BuildSightPolygon_496150(viewport *noxrender.Viewport) {
	c.Sight.resetSightFrame_496157(viewport)
	c.Sight.addViewportSightBounds_498030(viewport)
	c.collectDrawableOccluders_497260(viewport)
	c.Sight.collectSightWalls_496150(viewport, &c.Server.Walls, c.Server.WallDirectionAt_57B500, c.AppendDepthSortedWall)
	c.Sight.resolvePendingSightSpans_498110()
	c.Sight.emitSightPolygon_496150(viewport, &c.Server.Walls, func() {
		if c.Debug.ShowSight {
			c.DebugSightAdd()
		}
	})
}

func (c *Client) DrawSightEdges_498AE0() {
	r := c.Render()
	r.Data().SetAlphaEnabled(true)
	defer r.Data().SetAlphaEnabled(false)
	cl := noxcolor.RGB5551Color(0, 0, 0)
	r.Data().SetColor2(cl)
	c.Sight.forEachSightEdge_498AE0(func(p1, p2 image.Point) {
		c.drawSoftSightEdge_498B50(cl, p1, p2)
	})
}

func (c *Client) drawSoftSightEdge_498B50(edgeColor color.Color, edgeStart, edgeEnd image.Point) {
	r := c.Render()
	delta := edgeEnd.Sub(edgeStart)
	width, height := delta.X, delta.Y
	if width < 0 {
		width = -width
	}
	if height < 0 {
		height = -height
	}
	var step image.Point
	if width <= height {
		step.X = -1
		if delta.Y < 0 {
			step.X = 1
		}
	} else {
		step.Y = 1
		if delta.X < 0 {
			step.Y = -1
		}
	}
	alpha := byte(208)
	start := edgeStart
	for i := 0; i < 10; i++ {
		r.Data().SetAlpha(alpha)
		alpha -= 20
		r.DrawVector(start, delta, edgeColor)
		start = start.Add(step)
	}
}

// collectDrawableOccluders_497260 clears the boundary flag and queues visible
// occluder shapes. GAME.EXE PE32 file offset 0x097260.
func (c *Client) collectDrawableOccluders_497260(viewport *noxrender.Viewport) {
	for drawable := c.Objs.FirstSightOccluder_45A030(); drawable != nil; drawable = drawable.NextSightOccluder {
		drawable.OnVisibleSightBoundary = 0
		if drawable.HasEnchant(server.ENCHANT_INVISIBLE) {
			continue
		}
		worldPosition := types.Point2f(drawable.Pos())
		if !drawable.Class().Has(object.ClassDoor) {
			switch drawable.Shape.Kind {
			case server.ShapeKindCircle:
				radius := drawable.Shape.Circle.Radius
				if (worldPosition.X-radius) < float32(viewport.World.Min.X+viewport.Size.X) && (worldPosition.X+radius) > float32(viewport.World.Min.X) {
					if (worldPosition.Y-radius) < float32(viewport.World.Min.Y+viewport.Size.Y) && (worldPosition.Y+radius) > float32(viewport.World.Min.Y) {
						c.Sight.addCircleOccluder_497650(drawable)
					}
				}
			case server.ShapeKindBox:
				if (worldPosition.X+drawable.Shape.Box.WestX) < float32(viewport.World.Min.X+viewport.Size.X) && (worldPosition.X+drawable.Shape.Box.EastX) > float32(viewport.World.Min.X) {
					if (worldPosition.Y+drawable.Shape.Box.NorthY) < float32(viewport.World.Min.Y+viewport.Size.Y) && (worldPosition.Y+drawable.Shape.Box.SouthY) > float32(viewport.World.Min.Y) {
						c.Sight.addBoxOccluder_4977C0(drawable)
					}
				}
			}
		} else {
			if (worldPosition.X-32) < float32(viewport.World.Min.X+viewport.Size.X) && (worldPosition.X+32) > float32(viewport.World.Min.X) {
				if (worldPosition.Y-32) < float32(viewport.World.Min.Y+viewport.Size.Y) && (worldPosition.Y+32) > float32(viewport.World.Min.Y) {
					c.Sight.addDoorOccluder_4974B0(drawable)
				}
			}
		}
	}
}

// sightObjKind is the original byte at SightObject+0x38. GAME.EXE dispatches
// the projection by kind through the PE32 jump table at file offset 0x097124.
type sightObjKind byte

const (
	sightKindWall           = sightObjKind(0)
	sightKindViewportTop    = sightObjKind(1)
	sightKindViewportBottom = sightObjKind(2)
	sightKindViewportLeft   = sightObjKind(3)
	sightKindViewportRight  = sightObjKind(4)
	sightKindDoor           = sightObjKind(6)
	sightKindCircle         = sightObjKind(7)
	sightKindBoxNorthWest   = sightObjKind(8)
	sightKindBoxNorthEast   = sightObjKind(9)
	sightKindBoxSouthWest   = sightObjKind(10)
	sightKindBoxSouthEast   = sightObjKind(11)
	sightKindSoftEdge       = sightObjKind(12)
	sightKindBoxNorthSouth  = sightObjKind(13)
	sightKindBoxWestEast    = sightObjKind(14)
)

// SightObject stores a wall, drawable, or viewport edge in the sight polygon.
// GAME.EXE 004CADDC allocates 0x3C bytes per PE32 record. 004CAED0 copies the span fields.
type SightObject struct {
	Reserved00             uint32        // PE32 +0x00.
	Reserved04             uint32        // PE32 +0x04.
	NextAllocated          *SightObject  // PE32 +0x08.
	NextPending            *SightObject  // PE32 +0x0C.
	NextFree               *SightObject  // PE32 +0x10.
	Drawable               *Drawable     // PE32 +0x14.
	WallPos                ntype.Point32 // PE32 +0x18.
	DistanceSquared        int32         // PE32 +0x20.
	WallSegmentMask        byte          // PE32 +0x24.
	WallSegmentPaddingByte byte          // PE32 +0x25.
	WallSegmentPaddingWord uint16        // PE32 +0x26.
	StartAngle             sightAngle    // PE32 +0x28.
	EndAngle               sightAngle    // PE32 +0x2C.
	SpanVisible            byte          // PE32 +0x30.
	VisibilityPaddingByte  byte          // PE32 +0x31.
	VisibilityPaddingWord  uint16        // PE32 +0x32.
	Reserved34             uint32        // PE32 +0x34.
	Kind                   sightObjKind  // PE32 +0x38.
	KindPaddingByte        byte          // PE32 +0x39.
	KindPaddingWord        uint16        // PE32 +0x3A.
}

// UID returns the source code recorded with each projected vertex. GAME.EXE
// packs a wall grid position at PE32 file offset 0x096595 and reads the
// original drawable network code at 0x096EDB.
func (span *SightObject) UID() uint32 {
	switch span.Kind {
	default:
		return 0
	case sightKindWall:
		return uint32(span.WallPos.X)&0xffff + ((uint32(span.WallPos.Y) & 0xffff) << 8)
	case sightKindViewportTop, sightKindViewportBottom, sightKindViewportLeft, sightKindViewportRight:
		return 0
	case sightKindDoor, sightKindCircle,
		sightKindBoxNorthWest, sightKindBoxNorthEast, sightKindBoxSouthWest, sightKindBoxSouthEast, sightKindBoxNorthSouth, sightKindBoxWestEast:
		return span.Drawable.NetCode32
	}
}

type clientSight struct {
	sightViewCenter_6FD938       image.Point    // PE32 X/Y DWORDs set at file offsets 0x0961F2 and 0x096209.
	visibleSightSpans_6FD944     []*SightObject // PE32 pointer to the span array, read at file offset 0x098237.
	visibleSightSpanCount_6FD948 int            // PE32 DWORD, incremented at file offset 0x098265.

	allocatedSightObjectCount_748130 uint32       // PE32 DWORD, incremented at file offset 0x0CAE16.
	freeSightObjects_74812C          *SightObject // PE32 free-list head, read at file offset 0x0CADD0.
	allocatedSightObjects_748134     *SightObject // PE32 allocation-list head, read at file offset 0x0CAE60.
	pendingSightObjects_748138       *SightObject // PE32 pending-list head, read at file offset 0x0CAEB0.

	sightAngleBySlope_7173EC [sightSlopeTableSize]sightAngle // PE32 signed words, loaded at file offset 0x0CA91E.

	sightPointCount_6FD94C     int                          // PE32 DWORD, read at 004992B3.
	sightPoints_6FA438         [sightPointsMax]image.Point  // PE32 8 bytes per screen-space vertex, read at 004992DE.
	sightPointSourceIDs_6FC938 [sightPointsMax]uint32       // PE32 DWORDs written at file offset 0x096F7A.
	sightPointKinds_6FC538     [sightPointsMax]sightObjKind // PE32 outgoing edge kind bytes written at file offset 0x096F84.

	sightCrossings_6FC438     [sightCrossingsMax]image.Point // PE32 8 bytes per result, read at 00499294.
	sightCrossingCount_6FD940 int                            // PE32 DWORD, cleared at 00498C4C.
}

// appendSightVertex_496F64 writes the parallel vertex, source and outgoing-edge
// kind arrays. GAME.EXE PE32 file offsets 0x096F64, 0x096F7A and 0x096F84.
func (c *clientSight) appendSightVertex_496F64(screenVertex image.Point, sourceID uint32, kind sightObjKind) {
	vertexIndex := c.sightPointCount_6FD94C
	c.sightPoints_6FA438[vertexIndex] = screenVertex
	c.sightPointSourceIDs_6FC938[vertexIndex] = sourceID
	c.sightPointKinds_6FC538[vertexIndex] = kind
	c.sightPointCount_6FD94C++
}

// appendSightSegment_496F56 stores both endpoints and the source metadata.
// GAME.EXE PE32 file offset 0x096F56.
func (c *clientSight) appendSightSegment_496F56(screenStart, screenEnd image.Point, sourceID uint32, kind sightObjKind) {
	c.appendSightVertex_496F64(screenStart, sourceID, kind)
	c.appendSightVertex_496F64(screenEnd, sourceID, kind)
}

func (c *clientSight) GetSightPoints() []image.Point {
	return c.sightPoints_6FA438[:c.sightPointCount_6FD94C]
}

func (c *clientSight) getSightObjs() []*SightObject {
	return c.visibleSightSpans_6FD944[:c.visibleSightSpanCount_6FD948]
}

// Init allocates two visible span slots per complete viewport grid cell
// before populating the slope table. GAME.EXE PE32 file offset 0x960B0.
func (c *clientSight) Init(width, height int) {
	gridColumns := width / common.GridStep
	gridRows := height / common.GridStep
	slots := 2 * gridColumns * gridRows
	if slots > 0 {
		c.visibleSightSpans_6FD944, _ = alloc.Make([]*SightObject{}, slots)
	}
	c.initSightAnglesBySlope_4CA860()
}

// initSightAnglesBySlope_4CA860 maps slopes in thousandths to first-quadrant
// angles. GAME.EXE PE32 file offset 0x0CA860 writes 100,000 signed words.
func (c *clientSight) initSightAnglesBySlope_4CA860() {
	for slopeIndex := range c.sightAngleBySlope_7173EC {
		slope := float64(slopeIndex) * sightSlopeToRatio_583B38
		radians := math.Atan2(slope, 1)
		c.sightAngleBySlope_7173EC[slopeIndex] = sightAngle(radians*sightRadiansToAngle_583B30 + 0.5)
	}
}

// Free releases the visible span array. GAME.EXE PE32 file offset 0x96120.
func (c *clientSight) Free() {
	if c.visibleSightSpans_6FD944 != nil {
		alloc.FreeSlice(c.visibleSightSpans_6FD944)
		c.visibleSightSpans_6FD944 = nil
	}
}

// popPendingSightObject_4CAEB0 removes the head at GAME.EXE file offset 0x0CAEB0.
func (c *clientSight) popPendingSightObject_4CAEB0() *SightObject {
	span := c.pendingSightObjects_748138
	if span != nil {
		c.pendingSightObjects_748138 = span.NextPending
	}
	return span
}

// pushPendingSightObject_4CAE90 prepends a span at GAME.EXE file offset 0x0CAE90.
func (c *clientSight) pushPendingSightObject_4CAE90(span *SightObject) {
	span.NextPending = c.pendingSightObjects_748138
	c.pendingSightObjects_748138 = span
}

// resetSightObjectPool_4CAE60 rebuilds the free list in reverse traversal order
// of the allocation list. GAME.EXE PE32 file offset 0x0CAE60.
func (c *clientSight) resetSightObjectPool_4CAE60() {
	c.freeSightObjects_74812C = nil
	for span := c.allocatedSightObjects_748134; span != nil; span = span.NextAllocated {
		c.recycleSightObject_4CAE40(span)
	}
}

// recycleSightObject_4CAE40 returns a single span to the free list.
// GAME.EXE PE32 file offset 0x0CAE40.
func (c *clientSight) recycleSightObject_4CAE40(span *SightObject) {
	span.NextFree = c.freeSightObjects_74812C
	c.freeSightObjects_74812C = span
}

// resetSightFrame_496157 recycles the records and establishes the world-space
// viewpoint for this frame. GAME.EXE PE32 file offset 0x96157.
func (c *clientSight) resetSightFrame_496157(viewport *noxrender.Viewport) {
	c.resetSightObjectPool_4CAE60()
	c.sightPointCount_6FD94C = 0
	c.visibleSightSpanCount_6FD948 = 0
	c.sightViewCenter_6FD938.X = viewport.World.Min.X + viewport.Size.X/2
	c.sightViewCenter_6FD938.Y = viewport.World.Min.Y + viewport.Size.Y/2 + viewport.CameraShakeY
}

// sightWallSegmentMasksOffset_5AE7E4 locates the per-orientation byte mask.
// GAME.EXE reads the table at PE32 file offset 0x096375.
const sightWallSegmentMasksOffset_5AE7E4 = 0x5AE7E4 - 0x587000

// collectSightWalls_496150 visits one parity of wall cells on each row.
// GAME.EXE PE32 file offsets 0x096224 through 0x0963FE.
func (c *clientSight) collectSightWalls_496150(viewport *noxrender.Viewport, walls WallChecker, wallDirection func(pos image.Point, flags byte) int8, queueWall func(w *server.Wall)) {
	worldLeft := int32(viewport.World.Min.X)
	worldTop := int32(viewport.World.Min.Y)
	viewWidth := int32(viewport.Size.X)
	firstGridX := worldLeft / common.GridStep
	firstGridY := worldTop / common.GridStep
	visibleGridWidth := (viewWidth+worldLeft)/common.GridStep - worldLeft/common.GridStep
	visibleGridHeight := (viewport.Size.Y+int(worldTop))/common.GridStep - int(worldTop/common.GridStep)
	if visibleGridHeight < 0 {
		return
	}
	for rowOffset := 0; rowOffset < visibleGridHeight+1; rowOffset++ {
		gridY := int(firstGridY) + rowOffset
		wallY := int32(common.GridStep * gridY)
		rowParity := (int32(uint8(int8(gridY))) + int32(uint8(int8(firstGridX)))) & 1
		if rowParity > visibleGridWidth {
			continue
		}
		for cellIndex := 0; cellIndex < int(visibleGridWidth-rowParity+2)/2; cellIndex++ {
			gridX := int(rowParity + firstGridX + 2*int32(cellIndex))
			wallX := int32(common.GridStep * gridX)
			cell := walls.GetWallAtGrid(image.Pt(gridX, gridY))
			if cell == nil {
				continue
			}
			wallOrientation := wallDirection(image.Pt(gridX, gridY), server.WallDirectionIncludeWindows)
			if wallOrientation == -1 {
				continue
			}
			definition := walls.DefByInd(int(cell.TileIndex))
			if definition.Flags&server.WallDefBlocksSight == 0 {
				cell.WallFlags |= server.WallFlagDrawThisPass
				if int(cell.GridY)*common.GridStep <= c.sightViewCenter_6FD938.Y {
					cell.WallFlags &^= wall.FlagFront
				} else {
					cell.WallFlags |= wall.FlagFront
				}
				if definition.Flags&server.WallDefOmitFromRenderQueue != 0 {
					queueWall(cell)
				}
			} else {
				if cell.WallFlags.Has(wall.FlagWindow) {
					const windowSightRadius = 60
					deltaX := int32(c.sightViewCenter_6FD938.X) - wallX - common.GridStep/2
					deltaY := int32(c.sightViewCenter_6FD938.Y) - wallY - common.GridStep/2
					if deltaX*deltaX+deltaY*deltaY < windowSightRadius*windowSightRadius {
						cell.WallFlags |= server.WallFlagDrawThisPass
						continue
					}
				}
				if wallOrientation == 0 {
					c.addWallOccluder_497C40(gridX, gridY, 9)
				} else if wallOrientation == 1 {
					c.addWallOccluder_497C40(gridX, gridY, 6)
				} else {
					wallSegmentMask := memmap.Uint8(0x587000, sightWallSegmentMasksOffset_5AE7E4+uintptr(wallOrientation))
					if wallSegmentMask&2 != 0 {
						c.addWallOccluder_497C40(gridX, gridY, 2)
					}
					if wallSegmentMask&1 != 0 {
						c.addWallOccluder_497C40(gridX, gridY, 1)
					}
					if wallSegmentMask&8 != 0 {
						c.addWallOccluder_497C40(gridX, gridY, 8)
					}
					if wallSegmentMask&4 != 0 {
						c.addWallOccluder_497C40(gridX, gridY, 4)
					}
				}
			}
		}
	}
}

// projectSightSpan_49642C returns the world-space endpoints of a resolved span.
// GAME.EXE projects walls at PE32 file offset 0x096450, viewport edges at
// 0x0965A4 through 0x096861, and drawable shapes at 0x09693B through 0x096ED8.
func (c *clientSight) projectSightSpan_49642C(viewport *noxrender.Viewport, span *SightObject) (worldStart, worldEnd types.Pointf) {
	viewCenter := c.sightViewCenter_6FD938
	switch span.Kind {
	case sightKindWall:
		worldStart = intersectSightRayWithWall_4CA960(span.WallPos, span.WallSegmentMask, sightRayAtAngle(viewCenter, span.StartAngle))
		worldEnd = intersectSightRayWithWall_4CA960(span.WallPos, span.WallSegmentMask, sightRayAtAngle(viewCenter, span.EndAngle))
	case sightKindViewportTop:
		halfHeight := viewport.Size.Y / 2
		edgeY := float32(viewport.World.Min.Y)
		worldStart.X = float32(viewCenter.X + fixedTangent_414C50(span.StartAngle.trigTableAngle_4965A4()-sightTrigThreeQuarterTurn)*halfHeight/4096)
		worldEnd.X = float32(viewCenter.X + fixedTangent_414C50(span.EndAngle.trigTableAngle_4965A4()-sightTrigThreeQuarterTurn)*halfHeight/4096)
		worldStart.Y, worldEnd.Y = edgeY, edgeY
	case sightKindViewportBottom:
		halfHeight := viewport.Size.Y / 2
		edgeY := float32(viewport.World.Min.Y + viewport.Size.Y - 1)
		worldStart.X = float32(viewCenter.X - fixedTangent_414C50(span.StartAngle.trigTableAngle_4965A4()-sightTrigQuarterTurn)*halfHeight/4096)
		worldEnd.X = float32(viewCenter.X - fixedTangent_414C50(span.EndAngle.trigTableAngle_4965A4()-sightTrigQuarterTurn)*halfHeight/4096)
		worldStart.Y, worldEnd.Y = edgeY, edgeY
	case sightKindViewportLeft:
		halfWidth := viewport.Size.X / 2
		edgeX := float32(viewport.World.Min.X)
		worldStart.X, worldEnd.X = edgeX, edgeX
		worldStart.Y = float32(viewCenter.Y - fixedTangent_414C50(span.StartAngle.trigTableAngle_4965A4()-sightTrigHalfTurn)*halfWidth/4096)
		worldEnd.Y = float32(viewCenter.Y - fixedTangent_414C50(span.EndAngle.trigTableAngle_4965A4()-sightTrigHalfTurn)*halfWidth/4096)
	case sightKindViewportRight:
		halfWidth := viewport.Size.X / 2
		edgeX := float32(viewport.World.Min.X + viewport.Size.X - 1)
		worldStart.X, worldEnd.X = edgeX, edgeX
		worldStart.Y = float32(viewCenter.Y + fixedTangent_414C50(span.StartAngle.trigTableAngle_4965A4())*halfWidth/4096)
		worldEnd.Y = float32(viewCenter.Y + fixedTangent_414C50(span.EndAngle.trigTableAngle_4965A4())*halfWidth/4096)
	case sightKindDoor:
		door := span.Drawable
		hinge := door.WorldPosition
		directionOffset := DoorDirectionVectorsOffset_5B6E58 + 8*uintptr(door.AngleOrIdleState)
		tip := hinge.Add(image.Pt(int(memmap.Int32(0x587000, directionOffset)), int(memmap.Int32(0x587000, directionOffset+4))))
		return projectSightSpanOntoSegment(viewCenter, span, types.Rectf{Min: types.Point2f(hinge), Max: types.Point2f(tip)})
	case sightKindCircle:
		center := span.Drawable.WorldPosition
		viewOffset := center.Sub(viewCenter)
		// GAME.EXE forms a line through the center perpendicular to the view
		// offset. Its endpoint construction starts at PE32 file offset 0x096B14.
		perpendicular := image.Pt(viewOffset.Y, -viewOffset.X)
		crossSection := types.Rectf{Min: types.Point2f(center.Add(perpendicular)), Max: types.Point2f(center.Sub(perpendicular))}
		return projectSightSpanOntoSegment(viewCenter, span, crossSection)
	case sightKindBoxNorthWest, sightKindBoxNorthEast, sightKindBoxSouthWest, sightKindBoxSouthEast, sightKindBoxNorthSouth, sightKindBoxWestEast:
		return projectSightSpanOntoSegment(viewCenter, span, boxSightSegment_496C9A(span.Drawable, span.Kind))
	}
	return worldStart, worldEnd
}

// sightRayAtAngle builds the ordered view ray used by the wall and drawable
// projection paths. GAME.EXE builds the first wall ray at PE32 file offset
// 0x096450 and looks up its signed offsets through 0x013BD0.
func sightRayAtAngle(viewCenter image.Point, angle sightAngle) types.Rectf {
	trigAngle := angle.trigTableAngle_4965A4()
	return types.Rectf{
		Min: types.Point2f(viewCenter),
		Max: types.Pointf{
			X: float32(viewCenter.X + sightRayOffsetX(trigAngle)),
			Y: float32(viewCenter.Y + sightRayOffsetY_414BD0(trigAngle)),
		},
	}
}

// projectSightSpanOntoSegment uses the ordered segment endpoints when an
// intersection is unavailable. GAME.EXE uses 0x497180 for the intersection.
func projectSightSpanOntoSegment(viewCenter image.Point, span *SightObject, segment types.Rectf) (worldStart, worldEnd types.Pointf) {
	worldStart, startIntersects := server.IntersectLines(sightRayAtAngle(viewCenter, span.StartAngle), segment)
	if !startIntersects {
		worldStart = segment.Min
	}
	worldEnd, endIntersects := server.IntersectLines(sightRayAtAngle(viewCenter, span.EndAngle), segment)
	if !endIntersects {
		worldEnd = segment.Max
	}
	return worldStart, worldEnd
}

// boxSightSegment_496C9A selects an ordered side or diagonal. GAME.EXE reads the
// eight box components at drawable +0x40 through +0x5C using the jump table
// at PE32 file offset 0x097160. The dispatch starts at file offset 0x096C9A.
func boxSightSegment_496C9A(drawable *Drawable, kind sightObjKind) types.Rectf {
	box := &drawable.Shape.Box
	north := types.Pointf{X: box.NorthX, Y: box.NorthY}
	west := types.Pointf{X: box.WestX, Y: box.WestY}
	east := types.Pointf{X: box.EastX, Y: box.EastY}
	south := types.Pointf{X: box.SouthX, Y: box.SouthY}
	var start, end types.Pointf
	switch kind {
	case sightKindBoxNorthWest:
		start, end = north, west
	case sightKindBoxNorthEast:
		start, end = north, east
	case sightKindBoxSouthWest:
		start, end = south, west
	case sightKindBoxSouthEast:
		start, end = south, east
	case sightKindBoxNorthSouth:
		start, end = north, south
	case sightKindBoxWestEast:
		start, end = west, east
	default:
		return types.Rectf{}
	}
	worldX := float64(int32(drawable.WorldPosition.X))
	worldY := float64(int32(drawable.WorldPosition.Y))
	toWorld := func(offset types.Pointf) types.Pointf {
		return types.Pointf{
			X: legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(worldX, float64(offset.X))),
			Y: legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(worldY, float64(offset.Y))),
		}
	}
	return types.Rectf{Min: toWorld(start), Max: toWorld(end)}
}

// sightPointToScreen_496EE1 truncates the world point and adds the viewport
// offset in signed DWORDs. GAME.EXE PE32 file offset 0x096EE1.
func sightPointToScreen_496EE1(worldPoint types.Pointf, viewport *noxrender.Viewport) image.Point {
	offset := viewport.Screen.Min.Sub(viewport.World.Min)
	return image.Pt(int(server.X87TruncateSignedDWORD419A70(worldPoint.X)+int32(offset.X)),
		int(server.X87TruncateSignedDWORD419A70(worldPoint.Y)+int32(offset.Y)))
}

// emitSightPolygon_496150 marks the visible sources and emits their clipped
// screen segments. GAME.EXE PE32 file offsets 0x096403 through 0x096FDD.
func (c *clientSight) emitSightPolygon_496150(viewport *noxrender.Viewport, walls WallChecker, debug func()) {
	for spanIndex := 0; spanIndex < c.visibleSightSpanCount_6FD948; spanIndex++ {
		span := c.visibleSightSpans_6FD944[spanIndex]
		worldStart, worldEnd := c.projectSightSpan_49642C(viewport, span)
		switch span.Kind {
		case sightKindWall:
			gridPos := image.Pt(int(span.WallPos.X), int(span.WallPos.Y))
			visibleWall := walls.GetWallAtGrid(gridPos)
			visibleWall.Explored = 1
			visibleWall.WallFlags |= server.WallFlagDrawThisPass
			if worldEnd.X < worldStart.X {
				visibleWall.WallFlags |= wall.FlagFront
			}
			visibleWall.SightSegments |= span.WallSegmentMask
		case sightKindDoor, sightKindCircle,
			sightKindBoxNorthWest, sightKindBoxNorthEast, sightKindBoxSouthWest, sightKindBoxSouthEast, sightKindBoxNorthSouth, sightKindBoxWestEast:
			span.Drawable.OnVisibleSightBoundary = 1
		}

		screenStart := sightPointToScreen_496EE1(worldStart, viewport)
		screenEnd := sightPointToScreen_496EE1(worldEnd, viewport)
		if clipLineToRect_57BA30(&screenStart, &screenEnd, viewport.Screen) != 0 {
			c.appendSightSegment_496F56(screenStart, screenEnd, span.UID(), span.Kind)
		}
	}

	debug()
	c.sightPointCount_6FD94C--
	c.markSoftSightEdges_496FE8()
}

// markSoftSightEdges_496FE8 labels gaps before the mask compacts the vertices.
// GAME.EXE PE32 file offsets 0x096FE8 through 0x097103. Equal sources of the
// same kind keep their edge. Different kinds form a soft edge by default,
// with the same four-pixel tolerance at a wall and door boundary.
func (c *clientSight) markSoftSightEdges_496FE8() {
	const edgeGapTolerance = 4
	edgeStartIndex := c.sightPointCount_6FD94C - 1
	for edgeEndIndex := 0; edgeEndIndex < c.sightPointCount_6FD94C; edgeStartIndex, edgeEndIndex = edgeEndIndex, edgeEndIndex+1 {
		startKind := c.sightPointKinds_6FC538[edgeStartIndex]
		endKind := c.sightPointKinds_6FC538[edgeEndIndex]
		if startKind == endKind {
			if c.sightPointSourceIDs_6FC938[edgeStartIndex] == c.sightPointSourceIDs_6FC938[edgeEndIndex] {
				continue
			}
		} else if (startKind != sightKindWall || endKind != sightKindDoor) &&
			(startKind != sightKindDoor || endKind != sightKindWall) {
			c.sightPointKinds_6FC538[edgeStartIndex] = sightKindSoftEdge
			continue
		}

		gap := c.sightPoints_6FA438[edgeEndIndex].Sub(c.sightPoints_6FA438[edgeStartIndex])
		if gap.X < 0 {
			gap.X = -gap.X
		}
		if gap.Y < 0 {
			gap.Y = -gap.Y
		}
		if gap.X > edgeGapTolerance || gap.Y > edgeGapTolerance {
			c.sightPointKinds_6FC538[edgeStartIndex] = sightKindSoftEdge
		}
	}
}

// sightPolygonIntersectsSegment_4985D1 walks the closed sight polygon from
// its final vertex. GAME.EXE PE32 file offset 0x0985D1.
func (c *clientSight) sightPolygonIntersectsSegment_4985D1(screenSegment image.Rectangle) bool {
	edgeStart := c.sightPoints_6FA438[c.sightPointCount_6FD94C-1]
	for vertexIndex := 0; vertexIndex < c.sightPointCount_6FD94C; vertexIndex++ {
		edgeEnd := c.sightPoints_6FA438[vertexIndex]
		if sightSegmentsIntersect_427C80(screenSegment, image.Rectangle{Min: edgeStart, Max: edgeEnd}) {
			return true
		}
		edgeStart = edgeEnd
	}
	return false
}

// DrawableBoundsInSight_4984B0 checks the drawable's ground position first,
// then the visible side of its bounds when it straddles a viewport edge.
// GAME.EXE PE32 file offset 0x0984B0. The caller handles the local player.
func (c *clientSight) DrawableBoundsInSight_4984B0(viewport *noxrender.Viewport, drawable *Drawable) bool {
	if drawable.DrawFuncPtr == nil {
		return false
	}
	worldAnchor := drawable.WorldPosition
	if drawable.Class().Has(object.ClassDoor) {
		if drawable.SubClass()&4 == 0 {
			return drawable.OnVisibleSightBoundary != 0
		}
		directionOffset := DoorDirectionVectorsOffset_5B6E58 + 8*uintptr(drawable.AngleOrIdleState)
		worldAnchor.X += int(memmap.Int32(0x587000, directionOffset) / 2)
		worldAnchor.Y += int(memmap.Int32(0x587000, directionOffset+4) / 2)
	}
	if drawable.Flags().Has(object.FlagShadow) {
		return drawable.OnVisibleSightBoundary != 0
	}
	viewportBounds := viewport.Screen
	viewer := image.Pt(int(int32(viewportBounds.Min.X)+int32(viewport.Size.X)/2),
		int(int32(viewportBounds.Min.Y)+int32(viewport.CameraShakeY)+int32(viewport.Size.Y)/2))
	viewportOffset := viewportBounds.Min.Sub(viewport.World.Min)
	screenAnchor := ntype.Point32{
		X: int32(worldAnchor.X) + int32(viewportOffset.X),
		Y: int32(worldAnchor.Y) + int32(viewportOffset.Y),
	}
	firstRay := image.Rectangle{Min: viewer, Max: screenAnchor.Point()}
	if c.sightPointCount_6FD94C <= 0 || !c.sightPolygonIntersectsSegment_4985D1(firstRay) {
		return true
	}

	hasImageBounds := drawable.ImageAnchorAndBoundsFlag>>16 != 0
	bounds := drawableSightBounds_498645(drawable, screenAnchor, hasImageBounds)
	edgesInView := 0
	for _, edgeInView := range [...]bool{
		bounds.Min.X >= viewportBounds.Min.X && bounds.Min.X <= viewportBounds.Max.X,
		bounds.Min.Y >= viewportBounds.Min.Y && bounds.Min.Y <= viewportBounds.Max.Y,
		bounds.Max.X >= viewportBounds.Min.X && bounds.Max.X <= viewportBounds.Max.X,
		bounds.Max.Y >= viewportBounds.Min.Y && bounds.Max.Y <= viewportBounds.Max.Y,
	} {
		if edgeInView {
			edgesInView++
		}
	}
	if edgesInView == 0 || edgesInView == 4 {
		return false
	}

	// GAME.EXE checks the untrimmed bounds for viewport overlap before
	// insetting the endpoints of the two fallback rays.
	fallbackBounds := bounds
	if hasImageBounds {
		if int32(bounds.Max.X-bounds.Min.X) > 6 {
			fallbackBounds.Min.X += 3
			fallbackBounds.Max.X -= 3
		}
		if int32(bounds.Max.Y-bounds.Min.Y) >= 22 {
			fallbackBounds.Min.Y += 11
			fallbackBounds.Max.Y -= 11
		}
	}
	secondRay := image.Rectangle{Min: viewer}
	if bounds.Min.X < viewportBounds.Min.X {
		firstRay.Max = image.Pt(fallbackBounds.Max.X, fallbackBounds.Min.Y)
		secondRay.Max = fallbackBounds.Max
	} else if bounds.Max.X > viewportBounds.Max.X {
		firstRay.Max = fallbackBounds.Min
		secondRay.Max = image.Pt(fallbackBounds.Min.X, fallbackBounds.Max.Y)
	}
	if bounds.Min.Y < viewportBounds.Min.Y {
		firstRay.Max = image.Pt(fallbackBounds.Min.X, fallbackBounds.Max.Y)
		secondRay.Max = fallbackBounds.Max
	} else if bounds.Max.Y > viewportBounds.Max.Y {
		firstRay.Max = fallbackBounds.Min
		secondRay.Max = image.Pt(fallbackBounds.Max.X, fallbackBounds.Min.Y)
	}
	return !c.sightPolygonIntersectsSegment_4985D1(firstRay) && !c.sightPolygonIntersectsSegment_4985D1(secondRay)
}

// drawableSightBounds_498645 builds the screen bounds from the circle or box
// shape and the optional image dimensions. GAME.EXE PE32 file offset 0x098645.
func drawableSightBounds_498645(drawable *Drawable, screenAnchor ntype.Point32, hasImageBounds bool) image.Rectangle {
	truncate := server.X87TruncateSignedDWORD419A70
	elevation := int32(int16(drawable.Elevation)) // MOVSX reads the signed WORD at drawable +0x68.
	imageWidth := int32(uint16(drawable.ImageBoundsSize))
	imageHeight := int32(drawable.ImageBoundsSize >> 16)
	var left, top, right, bottom int32
	if drawable.Shape.Kind == server.ShapeKindCircle {
		radius := truncate(drawable.Shape.Circle.Radius)
		bottom = screenAnchor.Y + radius + elevation - truncate(drawable.ZSizeMin)
		if hasImageBounds {
			left = screenAnchor.X - imageWidth/2
			right = left + imageWidth
			top = bottom - imageHeight
		} else {
			left = screenAnchor.X - radius
			right = screenAnchor.X + radius
			top = screenAnchor.Y - radius - truncate(drawable.ZSizeMax)
		}
	} else {
		box := &drawable.Shape.Box
		bottom = screenAnchor.Y + truncate(box.SouthY) + elevation
		if hasImageBounds {
			left = screenAnchor.X - imageWidth/2
			right = left + imageWidth
			top = bottom - imageHeight
		} else {
			left = screenAnchor.X + truncate(box.WestX)
			right = screenAnchor.X + truncate(box.EastX)
			top = screenAnchor.Y + truncate(box.NorthY) - truncate(drawable.ZSizeMax)
		}
	}
	return image.Rectangle{Min: image.Pt(int(left), int(top)), Max: image.Pt(int(right), int(bottom))}
}

func (c *clientSight) forEachSightEdge_498AE0(draw func(start, end image.Point)) {
	pointIndex := 0
	pointCount := c.sightPointCount_6FD94C
	for previousIndex := c.sightPointCount_6FD94C - 1; pointIndex < pointCount; pointIndex++ {
		if c.sightPointKinds_6FC538[previousIndex] == sightKindSoftEdge {
			draw(c.sightPoints_6FA438[previousIndex], c.sightPoints_6FA438[pointIndex])
			pointCount = c.sightPointCount_6FD94C
		}
		previousIndex = pointIndex
	}
}

// FindSightCrossings_498C20 stores the crossings of a screen-space segment
// with the sight polygon, in order from the segment start. GAME.EXE PE32 file
// offset 0x098C20. An inactive request leaves the previous result buffer intact.
func (c *clientSight) FindSightCrossings_498C20(segmentStart, segmentEnd *image.Point, enabled int32) int32 {
	var sequence SightCrossingSequence
	return c.FindSightCrossingsInSequence_498C20(&sequence, segmentStart, segmentEnd, enabled)
}

// SightCrossingSequence carries the line coefficients between rays in a
// single draw pass. GAME.EXE leaves these stack slots intact for vertical
// rays at 00498CBC and reads them in the fallback path at 00498EE0.
type SightCrossingSequence struct {
	slope      float32
	interceptY int32
}

// FindSightCrossingsInSequence_498C20 is the sight query used when drawing
// consecutive rays. Use one sequence per draw pass.
func (c *clientSight) FindSightCrossingsInSequence_498C20(sequence *SightCrossingSequence, segmentStart, segmentEnd *image.Point, enabled int32) int32 {
	if segmentStart == nil || segmentEnd == nil || enabled == 0 {
		return 0
	}
	queryStart, queryEnd := *segmentStart, *segmentEnd
	c.sightCrossingCount_6FD940 = 0
	queryDirection := segmentDirectionBits_4990D0(queryStart, queryEnd)
	if queryDirection == 0 {
		return 0
	}
	queryVertical := queryDirection == sightSegmentUp || queryDirection == sightSegmentDown
	queryHorizontal := queryDirection == sightSegmentLeft || queryDirection == sightSegmentRight
	if !queryVertical {
		sequence.slope = sightSegmentSlope_498C87(queryStart, queryEnd)
		sequence.interceptY = int32(queryStart.Y) - sightSlopeOffset_498CA0(queryStart.X, sequence.slope)
	}
	querySlope, queryInterceptY := sequence.slope, sequence.interceptY

	vertexCount := c.sightPointCount_6FD94C
	for edgeIndex := 0; edgeIndex < vertexCount; edgeIndex++ {
		edgeStart := c.sightPoints_6FA438[edgeIndex]
		edgeEndIndex := edgeIndex + 1
		if edgeEndIndex == vertexCount {
			edgeEndIndex = 0
		}
		edgeEnd := c.sightPoints_6FA438[edgeEndIndex]
		if edgeStart == edgeEnd {
			continue
		}
		// GAME.EXE 00498D36 through 00498DC3 rejects edges wholly behind
		// the query start on either axis along which the query travels.
		if (queryDirection&sightSegmentLeft != 0 && min(edgeStart.X, edgeEnd.X) > queryStart.X) ||
			(queryDirection&sightSegmentRight != 0 && max(edgeStart.X, edgeEnd.X) < queryStart.X) ||
			(queryDirection&sightSegmentUp != 0 && min(edgeStart.Y, edgeEnd.Y) > queryStart.Y) ||
			(queryDirection&sightSegmentDown != 0 && max(edgeStart.Y, edgeEnd.Y) < queryStart.Y) {
			continue
		}

		var crossing image.Point
		if edgeStart.X == edgeEnd.X {
			if queryVertical {
				continue
			}
			crossing.X = edgeStart.X
			if queryHorizontal {
				// GAME.EXE 00499031 takes Y from the query start's X.
				crossing.Y = queryStart.X
			} else {
				crossing.Y = int(queryInterceptY + sightSlopeOffset_498CA0(edgeStart.X, querySlope))
			}
		} else {
			edgeSlope := sightSegmentSlope_498C87(edgeStart, edgeEnd)
			edgeInterceptY := int32(edgeStart.Y) - sightSlopeOffset_498CA0(edgeStart.X, edgeSlope)
			edgeHorizontal := edgeStart.Y == edgeEnd.Y
			if queryVertical {
				verticalCrossing := image.Point{X: queryStart.X}
				if edgeHorizontal {
					// GAME.EXE 00498E7F takes Y from the edge start's X.
					verticalCrossing.Y = edgeStart.X
				} else {
					verticalCrossing.Y = int(edgeInterceptY + sightSlopeOffset_498CA0(queryStart.X, edgeSlope))
				}
				if segmentBoundsContain_499160(verticalCrossing, edgeStart, edgeEnd) &&
					segmentBoundsContain_499160(verticalCrossing, queryStart, queryEnd) {
					c.appendSightCrossing_499130(verticalCrossing)
				}
				// GAME.EXE continues to the slope comparison at 00498ECE.
			}
			if queryHorizontal {
				if edgeHorizontal {
					continue
				}
				crossing.X = int(sightIntersectionQuotient_498F12(float64(queryInterceptY-edgeInterceptY), float64(edgeSlope)))
				crossing.Y = queryStart.Y
			} else {
				if querySlope == edgeSlope {
					continue
				}
				interceptDelta := float64(legacycrt.Float32TowardZero(float64(queryInterceptY - edgeInterceptY)))
				slopeDifference := legacycrt.Add53TowardZero(float64(edgeSlope), -float64(querySlope))
				slopeDelta := float64(legacycrt.Float32TowardZero(slopeDifference))
				crossing.X = int(sightIntersectionQuotient_498F12(interceptDelta, slopeDelta))
				yOffset := sightIntersectionQuotient_498F12(interceptDelta*float64(edgeSlope), slopeDelta)
				crossing.Y = int(edgeInterceptY + yOffset)
			}
		}
		if segmentBoundsContain_499160(crossing, edgeStart, edgeEnd) &&
			segmentBoundsContain_499160(crossing, queryStart, queryEnd) {
			c.appendSightCrossing_499130(crossing)
		}
	}

	c.sortSightCrossingsByDistance_4991E0(queryStart)
	return int32(c.sightCrossingCount_6FD940)
}

// sightSegmentSlope_498C87 computes and stores the slope for a nonvertical
// segment. GAME.EXE uses signed DWORD deltas at 0x098C87 and 0x098DDA.
func sightSegmentSlope_498C87(start, end image.Point) float32 {
	deltaX := int32(end.X) - int32(start.X)
	deltaY := int32(end.Y) - int32(start.Y)
	return legacycrt.Float32TowardZero(legacycrt.Div53TowardZero(float64(deltaY), float64(deltaX)))
}

// sightSlopeOffset_498CA0 multiplies a screen column by the stored slope
// and calls the signed DWORD conversion. GAME.EXE PE32 file offset 0x098CA0.
func sightSlopeOffset_498CA0(screenX int, slope float32) int32 {
	product := legacycrt.Mul53TowardZero(float64(int32(screenX)), float64(slope))
	return server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(product))
}

// sightIntersectionQuotient_498F12 stores the quotient before converting it
// to a signed DWORD. GAME.EXE PE32 file offset 0x098F12.
func sightIntersectionQuotient_498F12(numerator, denominator float64) int32 {
	quotient := legacycrt.Div53TowardZero(numerator, denominator)
	return server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(quotient))
}

// SightContainsPoint_4992B0 tests the parity of crossings to the right of a screen point.
// GAME.EXE PE32 file offset 0x0992B0.
func (c *clientSight) SightContainsPoint_4992B0(screenX, screenY int) int {
	vertexCount := c.sightPointCount_6FD94C
	if vertexCount <= 0 {
		return 0
	}
	edgeStart := c.sightPoints_6FA438[vertexCount-1]
	crossingParity := 0
	for vertexIndex := 0; vertexIndex < vertexCount; vertexIndex++ {
		edgeEnd := c.sightPoints_6FA438[vertexIndex]
		if (edgeStart.Y > screenY) != (edgeEnd.Y > screenY) {
			// GAME.EXE 0049930F divides the signed low DWORD of the product.
			xDelta := int32(edgeStart.X) - int32(edgeEnd.X)
			yDelta := int32(edgeStart.Y) - int32(edgeEnd.Y)
			rowOffset := int32(screenY) - int32(edgeEnd.Y)
			crossingX := int32(edgeEnd.X) + rowOffset*xDelta/yDelta
			if int32(screenX) < crossingX {
				crossingParity ^= 1
			}
		}
		edgeStart = edgeEnd
	}
	return crossingParity
}

// insertSightSpanAt_498220 shifts the visible spans to make room for the new one.
// GAME.EXE PE32 file offset 0x098220.
func (c *clientSight) insertSightSpanAt_498220(span *SightObject, index int) {
	if previous := c.visibleSightSpans_6FD944; c.visibleSightSpanCount_6FD948 == len(previous) {
		// Drawable occluders and split spans can exceed the grid-based estimate.
		c.visibleSightSpans_6FD944, _ = alloc.Make(previous, max(1, 2*len(previous)))
		if len(previous) != 0 {
			alloc.FreeSlice(previous)
		}
	}
	if index < c.visibleSightSpanCount_6FD948 {
		copy(c.visibleSightSpans_6FD944[index+1:], c.visibleSightSpans_6FD944[index:c.visibleSightSpanCount_6FD948])
	}
	c.visibleSightSpans_6FD944[index] = span
	c.visibleSightSpanCount_6FD948++
}

// findSightSpanIndex_498330 looks up the starting angle of a span already in
// the array. GAME.EXE PE32 file offset 0x098330 keeps the first midpoint hit.
func (c *clientSight) findSightSpanIndex_498330(span *SightObject) int {
	first, last := 0, c.visibleSightSpanCount_6FD948-1
	for {
		middle := (first + last) / 2
		switch angle := c.visibleSightSpans_6FD944[middle].StartAngle; {
		case angle == span.StartAngle:
			return middle
		case angle > span.StartAngle:
			last = middle
		default:
			first = middle + 1
		}
		if first > last {
			panic(-1)
		}
	}
}

// findSightOverlapScanStart_498290 starts the overlap scan at the preceding
// span when one exists. GAME.EXE PE32 file offset 0x098290.
func (c *clientSight) findSightOverlapScanStart_498290(incoming *SightObject) int {
	first, last := 0, c.visibleSightSpanCount_6FD948-1
	for first <= last {
		middle := (first + last) / 2
		if c.visibleSightSpans_6FD944[middle].EndAngle >= incoming.StartAngle {
			last = middle - 1
		} else {
			first = middle + 1
		}
	}
	return max(0, last)
}

// insertSightSpanByStartAngle_4981D0 inserts before any spans with the same
// starting angle. GAME.EXE PE32 file offset 0x0981D0.
func (c *clientSight) insertSightSpanByStartAngle_4981D0(span *SightObject) {
	first, last := 0, c.visibleSightSpanCount_6FD948-1
	for first <= last {
		middle := (first + last) / 2
		if c.visibleSightSpans_6FD944[middle].StartAngle >= span.StartAngle {
			last = middle - 1
		} else {
			first = middle + 1
		}
	}
	c.insertSightSpanAt_498220(span, first)
}

// removeSightSpan_4982E0 shifts the visible spans and returns the removed index.
// GAME.EXE PE32 file offset 0x0982E0.
func (c *clientSight) removeSightSpan_4982E0(span *SightObject) int {
	index := c.findSightSpanIndex_498330(span)
	copy(c.visibleSightSpans_6FD944[index:], c.visibleSightSpans_6FD944[index+1:c.visibleSightSpanCount_6FD948])
	c.visibleSightSpanCount_6FD948--
	return index
}

// resolvePendingSightSpans_498110 drains the pending stack, including spans
// queued by a split during the scan. GAME.EXE PE32 file offset 0x098110.
func (c *clientSight) resolvePendingSightSpans_498110() {
	for pending := c.popPendingSightObject_4CAEB0(); pending != nil; pending = c.popPendingSightObject_4CAEB0() {
		c.resolveSightSpan_498130(pending)
	}
}

// resolveSightSpan_498130 clips overlaps and inserts any surviving span.
// GAME.EXE PE32 file offset 0x098130.
func (c *clientSight) resolveSightSpan_498130(incoming *SightObject) {
	for scanIndex := c.findSightOverlapScanStart_498290(incoming); scanIndex < c.visibleSightSpanCount_6FD948; scanIndex++ {
		existing := c.visibleSightSpans_6FD944[scanIndex]
		if existing.StartAngle > incoming.EndAngle {
			break
		}
		c.clipOccludedSightSpans_498380(incoming, existing)
		if incoming.SpanVisible == 0 || incoming.EndAngle-incoming.StartAngle < 0 {
			c.recycleSightObject_4CAE40(incoming)
			return
		}
		if existing.SpanVisible == 0 || existing.EndAngle-existing.StartAngle < 0 {
			if c.removeSightSpan_4982E0(existing) <= scanIndex {
				scanIndex--
			}
			c.recycleSightObject_4CAE40(existing)
		}
	}
	c.insertSightSpanByStartAngle_4981D0(incoming)
}

// allocateSightObject_4CADD0 replenishes the pool in batches of ten PE32
// records. GAME.EXE PE32 file offset 0x0CADD0.
func (c *clientSight) allocateSightObject_4CADD0() *SightObject {
	if c.freeSightObjects_74812C == nil {
		const batchSize = 10
		for range batchSize {
			newSpan, _ := alloc.New(SightObject{})
			c.recycleSightObject_4CAE40(newSpan)
			newSpan.NextAllocated = c.allocatedSightObjects_748134
			c.allocatedSightObjects_748134 = newSpan
		}
		c.allocatedSightObjectCount_748130 += batchSize
	}
	span := c.freeSightObjects_74812C
	c.freeSightObjects_74812C = span.NextFree
	return span
}

// copySightObject_4CAED0 copies the geometry, visibility and drawable of a span.
// GAME.EXE PE32 file offset 0x0CAED0.
func (c *clientSight) copySightObject_4CAED0(source *SightObject) *SightObject {
	span := c.allocateSightObject_4CADD0()
	span.WallPos = source.WallPos
	span.DistanceSquared = source.DistanceSquared
	span.WallSegmentMask = source.WallSegmentMask
	span.StartAngle = source.StartAngle
	span.EndAngle = source.EndAngle
	span.SpanVisible = source.SpanVisible
	span.Kind = source.Kind
	span.Drawable = source.Drawable
	return span
}

// addWallOccluder_497C40 projects a wall segment onto the circle of sight
// angles, using its midpoint sample to order overlaps. GAME.EXE PE32 file
// offset 0x097C40.
func (c *clientSight) addWallOccluder_497C40(gridX, gridY int, segmentMask byte) {
	wallX := gridX * common.GridStep
	wallY := gridY * common.GridStep
	centerX := wallX + common.GridStep/2
	centerY := wallY + common.GridStep/2
	viewCenter := c.sightViewCenter_6FD938
	const quarterCell = common.GridStep / 4

	span := c.allocateSightObject_4CADD0()
	span.WallPos.X = int32(gridX)
	span.WallPos.Y = int32(gridY)
	span.WallSegmentMask = segmentMask
	span.SpanVisible = 1
	span.Kind = sightKindWall

	var sampleDeltaX, sampleDeltaY, startX, endX, endY int
	startY := centerY
	switch segmentMask {
	case 1:
		sampleDeltaX = centerX - viewCenter.X + quarterCell
		sampleDeltaY = centerY - viewCenter.Y - quarterCell
		startX = centerX
		endX = wallX + common.GridStep
		endY = wallY
	case 2:
		sampleDeltaX = centerX - viewCenter.X - quarterCell
		sampleDeltaY = centerY - viewCenter.Y - quarterCell
		startX = centerX
		endX = wallX
		endY = wallY
	case 4:
		sampleDeltaX = centerX - viewCenter.X + quarterCell
		sampleDeltaY = centerY - viewCenter.Y + quarterCell
		startX = centerX
		endX = wallX + common.GridStep
		endY = wallY + common.GridStep
	case 6:
		sampleDeltaX = centerX - viewCenter.X
		sampleDeltaY = centerY - viewCenter.Y
		startX = wallX
		startY = wallY
		endX = wallX + common.GridStep
		endY = wallY + common.GridStep
	case 8:
		sampleDeltaX = centerX - viewCenter.X - quarterCell
		sampleDeltaY = centerY - viewCenter.Y + quarterCell
		startX = centerX
		endX = wallX
		endY = wallY + common.GridStep
	case 9:
		sampleDeltaX = centerX - viewCenter.X
		sampleDeltaY = centerY - viewCenter.Y
		startX = wallX + common.GridStep
		startY = wallY
		endX = wallX
		endY = wallY + common.GridStep
	}
	span.DistanceSquared = int32(sampleDeltaX*sampleDeltaX + sampleDeltaY*sampleDeltaY)
	span.StartAngle = c.sightAngleFromOffset_4CA8B0(int32(startY)-int32(viewCenter.Y), int32(startX)-int32(viewCenter.X)).Normalize()
	span.EndAngle = c.sightAngleFromOffset_4CA8B0(int32(endY)-int32(viewCenter.Y), int32(endX)-int32(viewCenter.X)).Normalize()
	if span.EndAngle < span.StartAngle {
		span.StartAngle, span.EndAngle = span.EndAngle, span.StartAngle
	}
	c.pushPendingSpanWithAngleWrap_497FFB(span)
}

// addDoorOccluder_4974B0 projects the hinge and tip of a door.
// GAME.EXE PE32 file offset 0x0974B0.
func (c *clientSight) addDoorOccluder_4974B0(door *Drawable) {
	if door.SubClass()&4 != 0 {
		return
	}
	span := c.allocateSightObject_4CADD0()
	span.SpanVisible = 1
	span.Kind = sightKindDoor
	span.Drawable = door
	directionOffset := DoorDirectionVectorsOffset_5B6E58 + 8*uintptr(door.AngleOrIdleState)
	directionX := memmap.Int32(0x587000, directionOffset)
	directionY := memmap.Int32(0x587000, directionOffset+4)
	hingeX := int32(door.WorldPosition.X) - int32(c.sightViewCenter_6FD938.X)
	hingeY := int32(door.WorldPosition.Y) - int32(c.sightViewCenter_6FD938.Y)
	centerDeltaX := float64(-hingeX - directionX/2)
	centerDeltaY := float64(-hingeY - directionY/2)
	span.DistanceSquared = sightSquaredDistance_497947(centerDeltaX, centerDeltaY)
	span.StartAngle = c.sightAngleFromOffset_4CA8B0(hingeY, hingeX).Normalize()
	span.EndAngle = c.sightAngleFromOffset_4CA8B0(hingeY+directionY, hingeX+directionX).Normalize()
	if span.EndAngle < span.StartAngle {
		span.StartAngle, span.EndAngle = span.EndAngle, span.StartAngle
	}
	c.pushPendingSpanWithAngleWrap_497FFB(span)
}

// addCircleOccluder_497650 derives a circular drawable span from its center
// and radius. GAME.EXE PE32 file offset 0x097650.
func (c *clientSight) addCircleOccluder_497650(drawable *Drawable) {
	span := c.allocateSightObject_4CADD0()
	span.SpanVisible = 1
	span.Kind = sightKindCircle
	span.Drawable = drawable
	deltaX := legacycrt.Float32TowardZero(float64(int32(drawable.WorldPosition.X - c.sightViewCenter_6FD938.X)))
	deltaYWide := float64(int32(drawable.WorldPosition.Y - c.sightViewCenter_6FD938.Y))
	deltaY := legacycrt.Float32TowardZero(deltaYWide)
	// GAME.EXE 0049769C multiplies the retained Y value by its stored copy.
	squareX := legacycrt.Mul53TowardZero(float64(deltaX), float64(deltaX))
	squareY := legacycrt.Mul53TowardZero(deltaYWide, float64(deltaY))
	distanceSquared := server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(squareY, squareX)))
	span.DistanceSquared = distanceSquared
	distance := int32(int64(math.Sqrt(float64(distanceSquared))))
	deltaXInt := server.X87TruncateSignedDWORD419A70(deltaX)
	deltaYInt := server.X87TruncateSignedDWORD419A70(deltaY)
	centerAngle := c.sightAngleFromOffset_4CA8B0(deltaYInt, deltaXInt)
	radius := server.X87TruncateSignedDWORD419A70(drawable.Shape.Circle.Radius)
	radiusAngle := c.sightAngleFromOffset_4CA8B0(radius, distance)
	span.StartAngle = (radiusAngle + centerAngle).Normalize()
	span.EndAngle = (centerAngle - radiusAngle).Normalize()
	if span.EndAngle < span.StartAngle {
		span.StartAngle, span.EndAngle = span.EndAngle, span.StartAngle
	}
	c.pushPendingSpanWithAngleWrap_497FFB(span)
}

// addBoxOccluder_4977C0 queues a side or diagonal using the four projected
// corner angles. GAME.EXE PE32 file offset 0x0977C0.
func (c *clientSight) addBoxOccluder_4977C0(drawable *Drawable) {
	box := &drawable.Shape.Box
	worldX := float64(int32(drawable.WorldPosition.X))
	worldY := float64(int32(drawable.WorldPosition.Y))
	storedWorldY := float64(legacycrt.Float32TowardZero(worldY))
	corner := func(offsetX, offsetY float32, originY float64) types.Pointf {
		return types.Pointf{
			X: legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(worldX, float64(offsetX))),
			Y: legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(originY, float64(offsetY))),
		}
	}
	// GAME.EXE 004977DF retains the wide Y for North and reloads the
	// binary32 copy for West, East and South.
	north := corner(box.NorthX, box.NorthY, worldY)
	west := corner(box.WestX, box.WestY, storedWorldY)
	east := corner(box.EastX, box.EastY, storedWorldY)
	south := corner(box.SouthX, box.SouthY, storedWorldY)

	viewX, viewY := int32(c.sightViewCenter_6FD938.X), int32(c.sightViewCenter_6FD938.Y)
	cornerAngle := func(point types.Pointf) sightAngle {
		x := server.X87TruncateSignedDWORD419A70(point.X)
		y := server.X87TruncateSignedDWORD419A70(point.Y)
		return c.sightAngleFromOffset_4CA8B0(y-viewY, x-viewX)
	}
	northAngle, westAngle := cornerAngle(north), cornerAngle(west)
	eastAngle, southAngle := cornerAngle(east), cornerAngle(south)

	switch boxSidesFacingPoint_497B80(north, west, east, c.sightViewCenter_6FD938) {
	case 1:
		distance := sightBoxSideDistanceSquared_497915(north, east, viewX, viewY)
		c.addSightSpan_497F60(northAngle, eastAngle, sightKindBoxNorthEast, distance, drawable)
	case 2:
		distance := sightBoxSideDistanceSquared_497915(south, west, viewX, viewY)
		c.addSightSpan_497F60(southAngle, westAngle, sightKindBoxSouthWest, distance, drawable)
	case 4:
		distance := sightBoxSideDistanceSquared_497915(north, west, viewX, viewY)
		c.addSightSpan_497F60(northAngle, westAngle, sightKindBoxNorthWest, distance, drawable)
	case 5, 10:
		distance := sightSquaredDistance_497947(float64(int32(drawable.WorldPosition.X)-viewX), float64(int32(drawable.WorldPosition.Y)-viewY))
		c.addSightSpan_497F60(westAngle, eastAngle, sightKindBoxWestEast, distance, drawable)
	case 6, 9:
		distance := sightSquaredDistance_497947(float64(int32(drawable.WorldPosition.X)-viewX), float64(int32(drawable.WorldPosition.Y)-viewY))
		c.addSightSpan_497F60(northAngle, southAngle, sightKindBoxNorthSouth, distance, drawable)
	case 8:
		distance := sightBoxSideDistanceSquared_497915(south, east, viewX, viewY)
		c.addSightSpan_497F60(southAngle, eastAngle, sightKindBoxSouthEast, distance, drawable)
	}
}

// sightBoxSideDistanceSquared_497915 retains the X midpoint in x87 precision
// and stores the Y midpoint as binary32 first. GAME.EXE PE32 offset 0x97915.
func sightBoxSideDistanceSquared_497915(first, second types.Pointf, viewX, viewY int32) int32 {
	midpointX := legacycrt.Add53TowardZero(float64(first.X), float64(second.X)) * 0.5
	midpointY := legacycrt.Add53TowardZero(float64(first.Y), float64(second.Y)) * 0.5
	deltaX := legacycrt.Add53TowardZero(midpointX, -float64(viewX))
	deltaY := legacycrt.Add53TowardZero(float64(legacycrt.Float32TowardZero(midpointY)), -float64(viewY))
	return sightSquaredDistance_497947(deltaX, deltaY)
}

// sightSquaredDistance_497947 stores the squared distance as binary32 before
// converting it to the ordering key. GAME.EXE PE32 file offset 0x97947.
func sightSquaredDistance_497947(deltaX, deltaY float64) int32 {
	squareX := legacycrt.Mul53TowardZero(deltaX, deltaX)
	squareY := legacycrt.Mul53TowardZero(deltaY, deltaY)
	sum := legacycrt.Add53TowardZero(squareY, squareX)
	return server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(sum))
}

// addViewportSightBounds_498030 seeds the four viewport edges at the back
// of the distance ordering. GAME.EXE PE32 file offset 0x098030.
func (c *clientSight) addViewportSightBounds_498030(vp *noxrender.Viewport) {
	left := int32(vp.World.Min.X)
	top := int32(vp.World.Min.Y)
	right := int32(vp.Size.X + int(uint32(left)))
	bottom := int32(vp.Size.Y + int(uint32(top)))
	topLeftAngle := c.sightAngleFromOffset_4CA8B0(top-int32(c.sightViewCenter_6FD938.Y), left-int32(c.sightViewCenter_6FD938.X))
	topRightAngle := c.sightAngleFromOffset_4CA8B0(top-int32(c.sightViewCenter_6FD938.Y), right-int32(c.sightViewCenter_6FD938.X))
	bottomRightAngle := c.sightAngleFromOffset_4CA8B0(bottom-int32(c.sightViewCenter_6FD938.Y), right-int32(c.sightViewCenter_6FD938.X))
	bottomLeftAngle := c.sightAngleFromOffset_4CA8B0(bottom-int32(c.sightViewCenter_6FD938.Y), left-int32(c.sightViewCenter_6FD938.X))
	c.addSightSpan_497F60(topLeftAngle, topRightAngle, sightKindViewportTop, math.MaxInt32, nil)
	c.addSightSpan_497F60(topRightAngle, bottomRightAngle, sightKindViewportRight, math.MaxInt32, nil)
	c.addSightSpan_497F60(bottomRightAngle, bottomLeftAngle, sightKindViewportBottom, math.MaxInt32, nil)
	c.addSightSpan_497F60(bottomLeftAngle, topLeftAngle, sightKindViewportLeft, math.MaxInt32, nil)
}

// boxSidesFacingPoint_497B80 classifies the viewer against the box's
// diagonal side lines. GAME.EXE PE32 file offset 0x97B80.
func boxSidesFacingPoint_497B80(north, west, east types.Pointf, point image.Point) int8 {
	pointX := float64(legacycrt.Float32TowardZero(float64(int32(point.X))))
	pointY := float64(legacycrt.Float32TowardZero(float64(int32(point.Y))))
	sideDistance := func(y, x, viewerX float64) float64 {
		diagonal := legacycrt.Add53TowardZero(y, x)
		diagonal = legacycrt.Add53TowardZero(diagonal, viewerX)
		diagonal = legacycrt.Add53TowardZero(diagonal, -pointY)
		return legacycrt.Mul53TowardZero(diagonal, sightBoxSideScale_583A18)
	}
	rightSideDistance := sideDistance(float64(east.Y), float64(east.X), -pointX)
	leftSideDistance := legacycrt.Float32TowardZero(sideDistance(float64(north.Y), float64(north.X), -pointX))
	var sideMask int8
	if sideDistance(float64(north.Y), -float64(north.X), pointX) > 0 {
		sideMask = 1
	} else if westSide := sideDistance(float64(west.Y), -float64(west.X), pointX); !(westSide >= 0) {
		sideMask = 2
	}
	if !(rightSideDistance >= 0) {
		return sideMask | 8
	}
	if leftSideDistance > 0 {
		sideMask |= 4
	}
	return sideMask
}

// sightAngleFromOffset_4CA8B0 looks up the angle for the absolute slope and
// folds it into the quadrant of the input. GAME.EXE PE32 file offset 0x0CA8B0.
func (c *clientSight) sightAngleFromOffset_4CA8B0(deltaY, deltaX int32) sightAngle {
	if deltaX == 0 {
		if deltaY <= 0 {
			return 3 * sightQuarterTurn
		}
		return sightQuarterTurn
	}
	absX, absY := deltaX, deltaY
	if deltaX < 0 {
		absX = -deltaX
	}
	if deltaY < 0 {
		absY = -deltaY
	}
	slopeIndex := int(absY * sightSlopeIndexScale / absX)
	if slopeIndex >= len(c.sightAngleBySlope_7173EC) {
		slopeIndex = len(c.sightAngleBySlope_7173EC) - 1
	}
	firstQuadrantAngle := c.sightAngleBySlope_7173EC[slopeIndex]
	switch {
	case deltaX < 0 && deltaY >= 0:
		return sightHalfTurn - firstQuadrantAngle
	case deltaX < 0:
		return sightHalfTurn + firstQuadrantAngle
	case deltaY < 0:
		return sightFullTurn - firstQuadrantAngle
	default:
		return firstQuadrantAngle
	}
}

// intersectSightRayWithWall_4CA960 dispatches by wall-segment mask.
// GAME.EXE PE32 file offset 0x0CA960.
func intersectSightRayWithWall_4CA960(gridPos ntype.Point32, segmentMask byte, viewRay types.Rectf) types.Pointf {
	cellOrigin := ntype.Point32{
		X: gridPos.X * common.GridStep,
		Y: gridPos.Y * common.GridStep,
	}
	switch segmentMask {
	case 1:
		return intersectNegativeSlopeWall_4CAA90(cellOrigin, viewRay, common.GridStep/2, common.GridStep)
	case 2:
		return intersectPositiveSlopeWall_4CAC30(cellOrigin, viewRay, 0, common.GridStep/2)
	case 4:
		return intersectPositiveSlopeWall_4CAC30(cellOrigin, viewRay, common.GridStep/2, common.GridStep)
	case 6:
		return intersectPositiveSlopeWall_4CAC30(cellOrigin, viewRay, 0, common.GridStep)
	case 8:
		return intersectNegativeSlopeWall_4CAA90(cellOrigin, viewRay, 0, common.GridStep/2)
	case 9:
		return intersectNegativeSlopeWall_4CAA90(cellOrigin, viewRay, 0, common.GridStep)
	default:
		return types.Pointf{}
	}
}

// intersectNegativeSlopeWall_4CAA90 bounds the intersection to a wall segment
// with slope -1. GAME.EXE PE32 file offset 0x0CAA90.
func intersectNegativeSlopeWall_4CAA90(cellOrigin ntype.Point32, viewRay types.Rectf, firstXOffset, lastXOffset int32) (intersection types.Pointf) {
	endXInt := lastXOffset + cellOrigin.X
	wallEndY := cellOrigin.Y - lastXOffset + 22
	startX := float32(cellOrigin.X + firstXOffset)
	endXWide := float64(endXInt)
	endX := float32(endXWide)
	wallInterceptFloat := float32(endXWide + float64(wallEndY))
	wallIntercept := int32(wallInterceptFloat)
	if viewRay.Max.X == viewRay.Min.X {
		intersection.X = viewRay.Max.X
		intersection.Y = float32(wallIntercept) - viewRay.Max.X
		return intersection
	}
	if viewRay.Max.Y == viewRay.Min.Y {
		intersection.X = float32(wallIntercept) - viewRay.Max.Y
		intersection.Y = viewRay.Max.Y
		return intersection
	}
	rayEndY := float64(viewRay.Max.Y)
	raySlope := (rayEndY - float64(viewRay.Min.Y)) / float64(viewRay.Max.X-viewRay.Min.X)
	if raySlope == -1.0 {
		raySlope = -0.99000001
	}
	wallInterceptWide := float64(wallIntercept)
	intercept := float32(wallInterceptWide)
	intersectionX := float64(float32((wallInterceptWide - (float64(viewRay.Min.Y) - raySlope*float64(viewRay.Min.X))) / (raySlope + 1.0)))
	wholeX, fractionX := math.Modf(intersectionX)
	fraction := float32(fractionX)
	whole := float64(float32(wholeX))
	intersection.X = float32(whole)
	if float64(fraction) <= 0.5 {
		if float64(fraction) < memmap.Float64(0x581450, 9968) {
			intersection.X = float32(whole - 1.0)
		}
	} else {
		intersection.X = float32(whole + 1.0)
	}
	if float64(intersection.X) >= float64(startX) {
		if float64(intersection.X) > float64(endX) {
			intersection.X = endX
		}
		intersection.Y = intercept - intersection.X
	} else {
		intersection.X = startX
		intersection.Y = intercept - intersection.X
	}
	return intersection
}

// appendSightCrossing_499130 saves a crossing while there is room in the
// original 32-entry table. GAME.EXE PE32 file offset 0x099130.
func (c *clientSight) appendSightCrossing_499130(screenCrossing image.Point) {
	if c.sightCrossingCount_6FD940 >= len(c.sightCrossings_6FC438) {
		return
	}
	c.sightCrossings_6FC438[c.sightCrossingCount_6FD940] = screenCrossing
	c.sightCrossingCount_6FD940++
}

// SightCrossingAt_499290 returns the saved X and Y. GAME.EXE PE32 file offset
// 0x099290 returns the two signed DWORDs in EAX and EDX.
func (c *clientSight) SightCrossingAt_499290(crossingIndex int) image.Point {
	return c.sightCrossings_6FC438[crossingIndex]
}

// sortSightCrossingsByDistance_4991E0 swaps each closer crossing into the
// current slot immediately. GAME.EXE PE32 file offset 0x0991E0.
func (c *clientSight) sortSightCrossingsByDistance_4991E0(queryStart image.Point) {
	crossingCount := c.sightCrossingCount_6FD940
	for nearestIndex := 0; nearestIndex < crossingCount; nearestIndex++ {
		nearestDistanceSquared := sightCrossingDistanceSquared_499205(c.sightCrossings_6FC438[nearestIndex], queryStart)
		for candidateIndex := nearestIndex + 1; candidateIndex < crossingCount; candidateIndex++ {
			candidateDistanceSquared := sightCrossingDistanceSquared_499205(c.sightCrossings_6FC438[candidateIndex], queryStart)
			if candidateDistanceSquared < nearestDistanceSquared {
				nearestDistanceSquared = candidateDistanceSquared
				c.sightCrossings_6FC438[nearestIndex], c.sightCrossings_6FC438[candidateIndex] =
					c.sightCrossings_6FC438[candidateIndex], c.sightCrossings_6FC438[nearestIndex]
			}
		}
	}
}

// sightCrossingDistanceSquared_499205 returns the signed DWORD sorting key.
// GAME.EXE PE32 file offset 0x099205.
func sightCrossingDistanceSquared_499205(crossing, queryStart image.Point) int32 {
	deltaX := int32(crossing.X) - int32(queryStart.X)
	deltaY := int32(crossing.Y) - int32(queryStart.Y)
	return deltaX*deltaX + deltaY*deltaY
}

const (
	sightSegmentLeft int8 = 1 << iota
	sightSegmentRight
	sightSegmentUp
	sightSegmentDown
)

// segmentDirectionBits_4990D0 returns one travel bit per axis.
// GAME.EXE PE32 file offset 0x0990D0.
func segmentDirectionBits_4990D0(segmentStart, segmentEnd image.Point) int8 {
	var direction int8
	switch {
	case segmentEnd.X < segmentStart.X:
		direction = sightSegmentLeft
	case segmentEnd.X > segmentStart.X:
		direction = sightSegmentRight
	}
	switch {
	case segmentEnd.Y < segmentStart.Y:
		direction |= sightSegmentUp
	case segmentEnd.Y > segmentStart.Y:
		direction |= sightSegmentDown
	}
	return direction
}

// segmentBoundsContain_499160 checks inclusive X and Y bounds.
// GAME.EXE PE32 file offset 0x099160.
func segmentBoundsContain_499160(screenPoint, segmentStart, segmentEnd image.Point) bool {
	return screenPoint.X >= min(segmentStart.X, segmentEnd.X) && screenPoint.X <= max(segmentStart.X, segmentEnd.X) &&
		screenPoint.Y >= min(segmentStart.Y, segmentEnd.Y) && screenPoint.Y <= max(segmentStart.Y, segmentEnd.Y)
}

// addSightSpan_497F60 sorts the input angles before normalizing them.
// GAME.EXE PE32 file offset 0x097F60.
func (c *clientSight) addSightSpan_497F60(firstAngle, secondAngle sightAngle, kind sightObjKind, distanceSquared int32, drawable *Drawable) {
	span := c.allocateSightObject_4CADD0()
	span.Kind = kind
	span.DistanceSquared = distanceSquared
	span.SpanVisible = 1
	span.Drawable = drawable
	if secondAngle < firstAngle {
		firstAngle, secondAngle = secondAngle, firstAngle
	}
	span.StartAngle = firstAngle.Normalize()
	span.EndAngle = secondAngle.Normalize()
	c.pushPendingSpanWithAngleWrap_497FFB(span)
}

// pushPendingSpanWithAngleWrap_497FFB queues a low-angle fragment first so the high
// fragment is processed first by the pending stack. GAME.EXE splits at PE32
// file offsets 0x097614, 0x097787, 0x097EF5 and 0x097FFB.
func (c *clientSight) pushPendingSpanWithAngleWrap_497FFB(span *SightObject) {
	if span.EndAngle-span.StartAngle >= sightHalfTurn {
		lowAngles := c.copySightObject_4CAED0(span)
		lowAngles.StartAngle = 0
		lowAngles.EndAngle = span.StartAngle
		span.StartAngle = span.EndAngle
		span.EndAngle = sightLastAngle
		c.pushPendingSightObject_4CAE90(lowAngles)
	}
	c.pushPendingSightObject_4CAE90(span)
}

// intersectPositiveSlopeWall_4CAC30 bounds the intersection to a wall segment
// with slope +1. GAME.EXE PE32 file offset 0x0CAC30.
func intersectPositiveSlopeWall_4CAC30(cellOrigin ntype.Point32, viewRay types.Rectf, firstXOffset, lastXOffset int32) (intersection types.Pointf) {
	wallStartY := firstXOffset + cellOrigin.Y
	endXInt := lastXOffset + cellOrigin.X
	startX := float32(float64(cellOrigin.X + firstXOffset))
	endX := float32(float64(endXInt))
	wallInterceptFloat := float32(float64(wallStartY) - float64(startX))
	wallIntercept := int32(wallInterceptFloat)
	if viewRay.Max.X == viewRay.Min.X {
		intersection.X = viewRay.Max.X
		intersection.Y = float32(float64(wallIntercept) + float64(viewRay.Max.X))
		return intersection
	} else if viewRay.Max.Y == viewRay.Min.Y {
		intersection.X = float32(float64(viewRay.Max.Y) - float64(wallIntercept))
		intersection.Y = viewRay.Max.Y
		return intersection
	}
	raySlope := float64((viewRay.Max.Y - viewRay.Min.Y) / (viewRay.Max.X - viewRay.Min.X))
	if raySlope == 1.0 {
		raySlope = 0.99000001
	}
	wallInterceptWide := float64(wallIntercept)
	intercept := float32(wallInterceptWide)
	intersectionX := float64(float32((wallInterceptWide - (float64(viewRay.Min.Y) - raySlope*float64(viewRay.Min.X))) / (raySlope - 1.0)))
	wholeX, fractionX := math.Modf(intersectionX)
	fraction := float32(fractionX)
	whole := float64(float32(wholeX))
	intersection.X = float32(whole)
	if float64(fraction) <= 0.5 {
		if float64(fraction) < memmap.Float64(0x581450, 9968) {
			intersection.X = float32(whole - 1.0)
		}
	} else {
		intersection.X = float32(whole + 1.0)
	}
	if float64(intersection.X) >= float64(startX) {
		if float64(intersection.X) > float64(endX) {
			intersection.X = endX
		}
		intersection.Y = intercept + intersection.X
	} else {
		intersection.X = startX
		intersection.Y = intercept + intersection.X
	}
	return intersection
}

// fixedTangent_414C50 returns the tangent of the angle with twelve
// fractional bits. GAME.EXE PE32 file offset 0x013C50.
func fixedTangent_414C50(angle int32) int {
	cosine := sightRayOffsetX(angle)
	sine := sightRayOffsetY_414BD0(angle)
	if cosine != 0 {
		return (sine << 12) / cosine
	} else {
		zeroCosineAdjustment := 0
		if sine <= 0 {
			zeroCosineAdjustment = 1
		}
		return zeroCosineAdjustment + math.MaxInt32
	}
}
func sightRayOffsetX(angle int32) int {
	return sightRayOffsetY_414BD0(sightTrigQuarterTurn - angle)
}

// sightRayOffsetY_414BD0 looks up a signed sine offset for the view ray.
// GAME.EXE PE32 file offset 0x013BD0, table read at 0x013C3B.
func sightRayOffsetY_414BD0(angle int32) int {
	normalizedAngle := angle
	if angle < 0 {
		normalizedAngle = angle + ((sightTrigFullTurn-angle-1)/sightTrigFullTurn)*sightTrigFullTurn
	}
	if normalizedAngle >= sightTrigFullTurn {
		normalizedAngle %= sightTrigFullTurn
	}
	const sightSineTableOffset_85E3E0 = 0x85E3E0 - 0x85B3FC
	tableIndex := (normalizedAngle << 12) / sightTrigFullTurn
	return int(memmap.Int32(0x85B3FC, sightSineTableOffset_85E3E0+4*uintptr(tableIndex)))
}

// clipLineToRect_57BA30 clips an ordered screen segment to inclusive bounds.
// GAME.EXE PE32 file offset 0x17BA30.
func clipLineToRect_57BA30(start, end *image.Point, rect image.Rectangle) int {
	interpolate := func(boundary, startAxis, endAxis, startOther, endOther int) int {
		// IMUL keeps the low DWORD and IDIV treats it as signed.
		product := int32(boundary-startAxis) * int32(endOther-startOther)
		return int(int32(startOther) + product/int32(endAxis-startAxis))
	}
	swapped := false
	for {
		var startCode byte
		if start.X < rect.Min.X {
			startCode |= 8
		} else if start.X > rect.Max.X {
			startCode |= 4
		}
		if start.Y < rect.Min.Y {
			startCode |= 2
		} else if start.Y > rect.Max.Y {
			startCode |= 1
		}
		var endCode byte
		if end.X < rect.Min.X {
			endCode |= 8
		} else if end.X > rect.Max.X {
			endCode |= 4
		}
		if end.Y < rect.Min.Y {
			endCode |= 2
		} else if end.Y > rect.Max.Y {
			endCode |= 1
		}
		if endCode&startCode != 0 {
			if swapped {
				*start, *end = *end, *start
			}
			return 0
		}
		if startCode == 0 {
			if endCode == 0 {
				if swapped {
					*start, *end = *end, *start
				}
				return 1
			}
			*start, *end = *end, *start
			startCode = endCode
			swapped = !swapped
		}
		if startCode&1 != 0 {
			start.X = interpolate(rect.Max.Y, start.Y, end.Y, start.X, end.X)
			start.Y = rect.Max.Y
		} else if startCode&2 != 0 {
			start.X = interpolate(rect.Min.Y, start.Y, end.Y, start.X, end.X)
			start.Y = rect.Min.Y
		} else if startCode&4 != 0 {
			start.Y = interpolate(rect.Max.X, start.X, end.X, start.Y, end.Y)
			start.X = rect.Max.X
		} else if startCode&8 != 0 {
			start.Y = interpolate(rect.Min.X, start.X, end.X, start.Y, end.Y)
			start.X = rect.Min.X
		}
	}
}

// clipOccludedSightSpans_498380 resolves an inclusive overlap by distance.
// The existing span has priority at equal distance. GAME.EXE PE32 file
// offset 0x098380.
func (c *clientSight) clipOccludedSightSpans_498380(incoming, existing *SightObject) {
	incomingStart, incomingEnd := incoming.StartAngle, incoming.EndAngle
	existingStart, existingEnd := existing.StartAngle, existing.EndAngle
	if existingEnd < incomingStart || existingStart > incomingEnd {
		return
	}

	incomingCloser := incoming.DistanceSquared < existing.DistanceSquared
	existingEndsFirst := existingEnd <= incomingEnd
	if existingStart < incomingStart {
		if existingEndsFirst {
			if incomingCloser {
				existing.EndAngle = incomingStart - 1
			} else {
				incoming.StartAngle = existingEnd + 1
				if incoming.StartAngle > incomingEnd {
					incoming.SpanVisible = 0
				}
			}
		} else if incomingCloser {
			c.splitSightSpanAroundOccluder_4983E8(existing, incoming)
		} else {
			incoming.SpanVisible = 0
		}
		return
	}

	if existingEndsFirst {
		if incomingCloser {
			existing.SpanVisible = 0
		} else {
			c.splitSightSpanAroundOccluder_4983E8(incoming, existing)
		}
		return
	}
	if incomingCloser {
		existing.StartAngle = incomingEnd + 1
		if existing.StartAngle > existingEnd {
			existing.SpanVisible = 0
		}
	} else {
		incoming.EndAngle = existingStart - 1
		if incoming.StartAngle > incoming.EndAngle {
			incoming.SpanVisible = 0
		}
	}
}

// splitSightSpanAroundOccluder_4983E8 leaves the lower angles in place and queues
// the higher angles. Both fragments retain the original visibility unless
// their bounds cross. GAME.EXE splits at PE32 file offsets 0x0983E8 and 0x098438.
func (c *clientSight) splitSightSpanAroundOccluder_4983E8(occluded, occluder *SightObject) {
	higherAngles := c.copySightObject_4CAED0(occluded)
	higherAngles.StartAngle = occluder.EndAngle + 1
	if higherAngles.StartAngle > higherAngles.EndAngle {
		higherAngles.SpanVisible = 0
	}
	occluded.EndAngle = occluder.StartAngle - 1
	if occluded.StartAngle > occluded.EndAngle {
		occluded.SpanVisible = 0
	}
	c.pushPendingSightObject_4CAE90(higherAngles)
}

// sightSegmentsIntersect_427C80 treats each rectangle's Min and Max as
// ordered segment endpoints and evaluates its products in signed DWORDs.
// GAME.EXE PE32 file offset 0x027C80.
func sightSegmentsIntersect_427C80(firstSegment, secondSegment image.Rectangle) bool {
	signedPoint := func(point image.Point) ntype.Point32 {
		return ntype.Point32{X: int32(point.X), Y: int32(point.Y)}
	}
	firstStart, firstEnd := signedPoint(firstSegment.Min), signedPoint(firstSegment.Max)
	secondStart, secondEnd := signedPoint(secondSegment.Min), signedPoint(secondSegment.Max)
	firstDeltaX, firstDeltaY := firstEnd.X-firstStart.X, firstEnd.Y-firstStart.Y
	secondReverseDeltaX, secondReverseDeltaY := secondStart.X-secondEnd.X, secondStart.Y-secondEnd.Y
	firstMinX, firstMaxX := firstStart.X, firstEnd.X
	firstMinY, firstMaxY := firstStart.Y, firstEnd.Y
	secondMinX, secondMaxX := secondStart.X, secondEnd.X
	secondMinY, secondMaxY := secondStart.Y, secondEnd.Y
	if firstDeltaX < 0 {
		firstMinX, firstMaxX = firstMaxX, firstMinX
	}
	if firstDeltaY < 0 {
		firstMinY, firstMaxY = firstMaxY, firstMinY
	}
	if secondReverseDeltaX > 0 {
		secondMinX, secondMaxX = secondMaxX, secondMinX
	}
	if secondReverseDeltaY > 0 {
		secondMinY, secondMaxY = secondMaxY, secondMinY
	}
	if firstMaxX < secondMinX || secondMaxX < firstMinX || firstMaxY < secondMinY || secondMaxY < firstMinY {
		return false
	}

	startDeltaX, startDeltaY := firstStart.X-secondStart.X, firstStart.Y-secondStart.Y
	determinant := secondReverseDeltaX*firstDeltaY - firstDeltaX*secondReverseDeltaY
	firstCrossProduct := secondReverseDeltaY*startDeltaX - secondReverseDeltaX*startDeltaY
	secondCrossProduct := firstDeltaX*startDeltaY - firstDeltaY*startDeltaX
	lowerBound, upperBound := min(0, determinant), max(0, determinant)
	return firstCrossProduct >= lowerBound && firstCrossProduct <= upperBound &&
		secondCrossProduct >= lowerBound && secondCrossProduct <= upperBound
}

func (c *clientSight) SightMaskPolygon_496150() []image.Point {
	c.mergeCollinearSightEdges_4989A0()
	return c.GetSightPoints()
}

// mergeCollinearSightEdges_4989A0 compacts successive collinear vertices of
// the same kind. The last vertex supplies the retained source ID.
// GAME.EXE PE32 file offset 0x0989A0.
func (c *clientSight) mergeCollinearSightEdges_4989A0() {
	vertices := c.GetSightPoints()
	if len(vertices) < 3 {
		return
	}

	kinds := c.sightPointKinds_6FC538[:]
	sourceIDs := c.sightPointSourceIDs_6FC938[:]
	edgeAnchor := vertices[0]
	previousVertex := vertices[1]
	retainedIndex := 1
	for vertexIndex := 2; vertexIndex < len(vertices); vertexIndex++ {
		vertex := vertices[vertexIndex]
		kind := kinds[vertexIndex]
		// GAME.EXE 00498A2A and 00498A33 keep the low DWORD of each product.
		edgeX := int32(edgeAnchor.X) - int32(previousVertex.X)
		edgeY := int32(edgeAnchor.Y) - int32(previousVertex.Y)
		nextX := int32(vertex.X) - int32(previousVertex.X)
		nextY := int32(vertex.Y) - int32(previousVertex.Y)
		if edgeX*nextY != edgeY*nextX || kind != kinds[retainedIndex] {
			retainedIndex++
			edgeAnchor = previousVertex
		}
		vertices[retainedIndex] = vertex
		kinds[retainedIndex] = kind
		sourceIDs[retainedIndex] = sourceIDs[vertexIndex]
		previousVertex = vertex
	}
	c.sightPointCount_6FD94C = retainedIndex + 1
}
