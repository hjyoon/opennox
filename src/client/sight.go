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
)

func sightAngleFromRad(radians float64) sightAngle {
	return sightAngle(radians*sightHalfTurn/math.Pi + 0.5)
}

type sightAngle int32

func (angle sightAngle) ConvA() int32 {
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

func (c *Client) BuildSightPolygon_496150(vp *noxrender.Viewport) {
	c.Sight.sightReset(vp)
	c.Sight.addViewportSightBounds_498030(vp)
	c.collectDrawableOccluders_497260(vp)
	c.Sight.collectSightWalls_496150(vp, &c.Server.Walls, c.Server.WallDirectionAt_57B500, c.AppendDepthSortedWall)
	c.Sight.resolvePendingSightSpans_498110()
	c.Sight.emitSightPolygon_496150(vp, &c.Server.Walls, func() {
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

func (c *Client) collectDrawableOccluders_497260(vp *noxrender.Viewport) {
	for dr := c.Objs.FirstSightOccluder_45A030(); dr != nil; dr = dr.NextSightOccluder {
		dr.OnVisibleSightBoundary = 0
		if dr.HasEnchant(server.ENCHANT_INVISIBLE) {
			continue
		}
		pos := types.Point2f(dr.Pos())
		if !dr.Class().Has(object.ClassDoor) {
			switch dr.Shape.Kind {
			case server.ShapeKindCircle:
				if (pos.X-dr.Shape.Circle.R) < float32(vp.World.Min.X+vp.Size.X) && (pos.X+dr.Shape.Circle.R) > float32(vp.World.Min.X) {
					if (pos.Y-dr.Shape.Circle.R) < float32(vp.World.Min.Y+vp.Size.Y) && (pos.Y+dr.Shape.Circle.R) > float32(vp.World.Min.Y) {
						c.Sight.addCircleOccluder_497650(dr)
					}
				}
			case server.ShapeKindBox:
				if (pos.X+dr.Shape.Box.LeftBottom2) < float32(vp.World.Min.X+vp.Size.X) && (pos.X+dr.Shape.Box.RightTop) > float32(vp.World.Min.X) {
					if (pos.Y+dr.Shape.Box.LeftBottom) < float32(vp.World.Min.Y+vp.Size.Y) && (pos.Y+dr.Shape.Box.RightTop2) > float32(vp.World.Min.Y) {
						c.Sight.addBoxOccluder_4977C0(dr)
					}
				}
			}
		} else {
			if (pos.X-32) < float32(vp.World.Min.X+vp.Size.X) && (pos.X+32) > float32(vp.World.Min.X) {
				if (pos.Y-32) < float32(vp.World.Min.Y+vp.Size.Y) && (pos.Y+32) > float32(vp.World.Min.Y) {
					c.Sight.addDoorOccluder_4974B0(dr)
				}
			}
		}
	}
}

type sightObjKind byte

const (
	sightKindWall           = sightObjKind(0)
	sightKindViewportTop    = sightObjKind(1)
	sightKindViewportBottom = sightObjKind(2)
	sightKindViewportLeft   = sightObjKind(3)
	sightKindViewportRight  = sightObjKind(4)
	sightKindDrDoor         = sightObjKind(6)
	sightKindDrCircle       = sightObjKind(7)
	sightKindDrBox1         = sightObjKind(8)
	sightKindDrBox2         = sightObjKind(9)
	sightKindDrBox3         = sightObjKind(10)
	sightKindDrBox4         = sightObjKind(11)
	sightKindSoftEdge       = sightObjKind(12)
	sightKindDrBox5         = sightObjKind(13)
	sightKindDrBox6         = sightObjKind(14)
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

func (ss *SightObject) UID() uint32 {
	switch ss.Kind {
	default:
		return 0
	case sightKindWall:
		return uint32(ss.WallPos.X)&0xffff + ((uint32(ss.WallPos.Y) & 0xffff) << 8)
	case sightKindViewportTop, sightKindViewportBottom, sightKindViewportLeft, sightKindViewportRight:
		return 0
	case sightKindDrDoor, sightKindDrCircle,
		sightKindDrBox1, sightKindDrBox2, sightKindDrBox3, sightKindDrBox4, sightKindDrBox5, sightKindDrBox6:
		return ss.Drawable.NetCode32
	}
}

type clientSight struct {
	sightViewCenter_6FD938       image.Point
	visibleSightSpans_6FD944     []*SightObject // PE32 pointer to the span array, read at file offset 0x098237.
	visibleSightSpanCount_6FD948 int            // PE32 DWORD, incremented at file offset 0x098265.

	allocatedSightObjectCount_748130 uint32       // PE32 DWORD, incremented at file offset 0x0CAE16.
	freeSightObjects_74812C          *SightObject // PE32 free-list head, read at file offset 0x0CADD0.
	allocatedSightObjects_748134     *SightObject // PE32 allocation-list head, read at file offset 0x0CAE60.
	pendingSightObjects_748138       *SightObject // PE32 pending-list head, read at file offset 0x0CAEB0.

	sightAngleBySlope_7173EC [sightSlopeTableSize]sightAngle // PE32 signed words, loaded at file offset 0x0CA91E.

	sightPointCount_6FD94C     int                         // PE32 DWORD, read at 004992B3.
	sightPoints_6FA438         [sightPointsMax]image.Point // PE32 8 bytes per screen-space vertex, read at 004992DE.
	sightPointSourceIDs_6FC938 [sightPointsMax]uint32
	sightPointKinds_6FC538     [sightPointsMax]sightObjKind

	sightCrossings_6FC438     [sightCrossingsMax]image.Point // PE32 8 bytes per result, read at 00499294.
	sightCrossingCount_6FD940 int                            // PE32 DWORD, cleared at 00498C4C.
}

func (c *clientSight) addSightPoint(p image.Point, id uint32, kind sightObjKind) {
	ind := c.sightPointCount_6FD94C
	c.sightPoints_6FA438[ind] = p
	c.sightPointSourceIDs_6FC938[ind] = id
	c.sightPointKinds_6FC538[ind] = kind
	c.sightPointCount_6FD94C++
}

func (c *clientSight) addSightLine(p1, p2 image.Point, id uint32, kind sightObjKind) {
	c.addSightPoint(p1, id, kind)
	c.addSightPoint(p2, id, kind)
}

func (c *clientSight) GetSightPoints() []image.Point {
	return c.sightPoints_6FA438[:c.sightPointCount_6FD94C]
}

func (c *clientSight) getSightObjs() []*SightObject {
	return c.visibleSightSpans_6FD944[:c.visibleSightSpanCount_6FD948]
}

func (c *clientSight) Init(w, h int) {
	c.visibleSightSpans_6FD944, _ = alloc.Make([]*SightObject{}, uintptr(w*4/common.GridStep*(h/common.GridStep)/2))
	c.initSightAnglesBySlope_4CA860()
}

// initSightAnglesBySlope_4CA860 maps slopes in thousandths to first-quadrant
// angles. GAME.EXE PE32 file offset 0x0CA860 writes 100,000 signed words.
func (c *clientSight) initSightAnglesBySlope_4CA860() {
	const slopeStep = 1.0 / sightSlopeIndexScale
	for slopeIndex := range c.sightAngleBySlope_7173EC {
		c.sightAngleBySlope_7173EC[slopeIndex] = sightAngleFromRad(math.Atan2(float64(slopeIndex)*slopeStep, 1.0))
	}
}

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

func (c *clientSight) sightReset(vp *noxrender.Viewport) {
	c.resetSightObjectPool_4CAE60()
	c.sightPointCount_6FD94C = 0
	c.visibleSightSpanCount_6FD948 = 0
	c.sightViewCenter_6FD938.X = vp.World.Min.X + vp.Size.X/2
	c.sightViewCenter_6FD938.Y = vp.World.Min.Y + vp.Size.Y/2 + vp.CameraShakeY
}

func (c *clientSight) collectSightWalls_496150(vp *noxrender.Viewport, walls WallChecker, checkDoor func(pos image.Point, flags byte) int8, addWall func(w *server.Wall)) {
	viewX := int32(vp.World.Min.X)
	viewY := int32(vp.World.Min.Y)
	viewWidth := int32(vp.Size.X)
	firstGridX := viewX / common.GridStep
	firstGridY := viewY / common.GridStep
	visibleGridWidth := (viewWidth+viewX)/common.GridStep - viewX/common.GridStep
	visibleGridHeight := (vp.Size.Y+int(viewY))/common.GridStep - int(viewY/common.GridStep)
	if visibleGridHeight < 0 {
		return
	}
	for yi := 0; yi < visibleGridHeight+1; yi++ {
		gy := int(firstGridY) + yi
		wallY := int32(common.GridStep * gy)
		rowParity := (int32(uint8(int8(gy))) + int32(uint8(int8(firstGridX)))) & 1
		if rowParity > visibleGridWidth {
			continue
		}
		for xi := 0; xi < int(visibleGridWidth-rowParity+2)/2; xi++ {
			gx := int(rowParity + firstGridX + 2*int32(xi))
			wallX := int32(common.GridStep * gx)
			wl := walls.GetWallAtGrid(image.Pt(gx, gy))
			if wl == nil {
				continue
			}
			wallOrientation := checkDoor(image.Pt(gx, gy), server.WallDirectionIncludeWindows)
			if wallOrientation == -1 {
				continue
			}
			def := walls.DefByInd(int(wl.TileIndex))
			if def.Flags&server.WallDefBlocksSight == 0 {
				wl.WallFlags |= server.WallFlagDrawThisPass
				if int(wl.GridY)*common.GridStep <= c.sightViewCenter_6FD938.Y {
					wl.WallFlags &^= wall.FlagFront
				} else {
					wl.WallFlags |= wall.FlagFront
				}
				if def.Flags&4 != 0 {
					addWall(wl)
				}
			} else {
				if wl.WallFlags.Has(wall.FlagWindow) {
					if (int32(c.sightViewCenter_6FD938.X)-wallX-11)*(int32(c.sightViewCenter_6FD938.X)-wallX-11)+(int32(c.sightViewCenter_6FD938.Y)-wallY-11)*(int32(c.sightViewCenter_6FD938.Y)-wallY-11) < 3600 {
						wl.WallFlags |= server.WallFlagDrawThisPass
						continue
					}
				}
				if wallOrientation == 0 {
					c.addWallOccluder_497C40(gx, gy, 9)
				} else if wallOrientation == 1 {
					c.addWallOccluder_497C40(gx, gy, 6)
				} else {
					wallSegmentMask := memmap.Uint8(0x587000, uintptr(wallOrientation)+161764)
					if wallSegmentMask&2 != 0 {
						c.addWallOccluder_497C40(gx, gy, 2)
					}
					if wallSegmentMask&1 != 0 {
						c.addWallOccluder_497C40(gx, gy, 1)
					}
					if wallSegmentMask&8 != 0 {
						c.addWallOccluder_497C40(gx, gy, 8)
					}
					if wallSegmentMask&4 != 0 {
						c.addWallOccluder_497C40(gx, gy, 4)
					}
				}
			}
		}
	}
}

func (c *clientSight) sightSpanEndpoints(vp *noxrender.Viewport, ss *SightObject) (startPoint, endPoint types.Pointf) {
	var viewRay types.Rectf
	viewRay.Min.X = float32(c.sightViewCenter_6FD938.X)
	viewRay.Min.Y = float32(c.sightViewCenter_6FD938.Y)
	switch ss.Kind {
	default:
		return
	case sightKindWall:
		startAngle := ss.StartAngle.ConvA()
		endAngle := ss.EndAngle.ConvA()

		viewRay.Max.X = float32(c.sightViewCenter_6FD938.X + sightFarAtAngleX(startAngle))
		viewRay.Max.Y = float32(c.sightViewCenter_6FD938.Y + sightFarAtAngleY(startAngle))
		startPoint = intersectSightRayWithWall_4CA960(ss.WallPos, ss.WallSegmentMask, viewRay)

		viewRay.Max.X = float32(c.sightViewCenter_6FD938.X + sightFarAtAngleX(endAngle))
		viewRay.Max.Y = float32(c.sightViewCenter_6FD938.Y + sightFarAtAngleY(endAngle))
		endPoint = intersectSightRayWithWall_4CA960(ss.WallPos, ss.WallSegmentMask, viewRay)

		return startPoint, endPoint
	case sightKindViewportTop:
		startPoint.X = float32(c.sightViewCenter_6FD938.X + fixedTangent_414C50(ss.StartAngle.ConvA()-sightTrigThreeQuarterTurn)*(vp.Size.Y/2)/4096)
		startPoint.Y = float32(vp.World.Min.Y)
		endPoint.X = float32(c.sightViewCenter_6FD938.X + fixedTangent_414C50(ss.EndAngle.ConvA()-sightTrigThreeQuarterTurn)*(vp.Size.Y/2)/4096)
		endPoint.Y = float32(vp.World.Min.Y)
		return startPoint, endPoint
	case sightKindViewportBottom:
		startPoint.X = float32(c.sightViewCenter_6FD938.X - fixedTangent_414C50(ss.StartAngle.ConvA()-sightTrigQuarterTurn)*(vp.Size.Y/2)/4096)
		startPoint.Y = float32(vp.World.Min.Y + vp.Size.Y - 1)
		endPoint.X = float32(c.sightViewCenter_6FD938.X - fixedTangent_414C50(ss.EndAngle.ConvA()-sightTrigQuarterTurn)*(vp.Size.Y/2)/4096)
		endPoint.Y = float32(vp.World.Min.Y + vp.Size.Y - 1)
		return startPoint, endPoint
	case sightKindViewportLeft:
		startPoint.X = float32(vp.World.Min.X)
		startPoint.Y = float32(c.sightViewCenter_6FD938.Y - fixedTangent_414C50(ss.StartAngle.ConvA()-sightTrigHalfTurn)*(vp.Size.X/2)/4096)
		endPoint.X = float32(vp.World.Min.X)
		endPoint.Y = float32(c.sightViewCenter_6FD938.Y - fixedTangent_414C50(ss.EndAngle.ConvA()-sightTrigHalfTurn)*(vp.Size.X/2)/4096)
		return startPoint, endPoint
	case sightKindViewportRight:
		startPoint.X = float32(vp.Size.X + vp.World.Min.X - 1)
		startPoint.Y = float32(c.sightViewCenter_6FD938.Y + fixedTangent_414C50(ss.StartAngle.ConvA()-0)*(vp.Size.X/2)/4096)
		endPoint.X = float32(vp.World.Min.X + vp.Size.X - 1)
		endPoint.Y = float32(c.sightViewCenter_6FD938.Y + fixedTangent_414C50(ss.EndAngle.ConvA()-0)*(vp.Size.X/2)/4096)
		return startPoint, endPoint
	case sightKindDrDoor:
		dr := ss.Drawable
		var rect types.Rectf
		rect.Min.X = float32(float64(dr.PosVec.X))
		rect.Min.Y = float32(float64(dr.PosVec.Y))
		rect.Max.X = float32(float64(dr.PosVec.X + int(memmap.Int32(0x587000, uintptr(int32(dr.AngleOrIdleState)*8)+DoorDirectionVectorsOffset_5B6E58))))
		rect.Max.Y = float32(float64(dr.PosVec.Y + int(memmap.Int32(0x587000, uintptr(int32(dr.AngleOrIdleState)*8)+DoorDirectionVectorsOffset_5B6E58+4))))
		startAngle := ss.StartAngle.ConvA()
		viewRay.Max.X = float32(c.sightViewCenter_6FD938.X + sightFarAtAngleX(startAngle))
		viewRay.Max.Y = float32(c.sightViewCenter_6FD938.Y + sightFarAtAngleY(startAngle))
		var ok bool
		startPoint, ok = server.IntersectLines(viewRay, rect)
		if !ok {
			startPoint = rect.Min
		}
		endAngle := ss.EndAngle.ConvA()
		viewRay.Max.X = float32(c.sightViewCenter_6FD938.X + sightFarAtAngleX(endAngle))
		viewRay.Max.Y = float32(c.sightViewCenter_6FD938.Y + sightFarAtAngleY(endAngle))
		endPoint, ok = server.IntersectLines(viewRay, rect)
		if !ok {
			endPoint = rect.Max
		}
		return startPoint, endPoint
	case sightKindDrCircle:
		dr := ss.Drawable
		dx := dr.PosVec.X - c.sightViewCenter_6FD938.X
		dy := dr.PosVec.Y - c.sightViewCenter_6FD938.Y
		// Might be wrong, but looks like it works by increasing the width of the shadow depending on the distance.
		// So if we are further in X coord, shadow size on Y will grow longer by exactly that amount,
		// Shadow width will be mush longer when we need, but that might be intentional, since we will then check for intersection.
		dx, dy = dy, dx
		// We then swap some of the signs to rotate the shadow front by 90 deg.
		var rect types.Rectf
		rect.Min.X = float32(dr.PosVec.X + dx)
		rect.Min.Y = float32(dr.PosVec.Y - dy)
		rect.Max.X = float32(dr.PosVec.X - dx)
		rect.Max.Y = float32(dr.PosVec.Y + dy)
		// Intersect with the left and right view lines.
		startAngle := ss.StartAngle.ConvA()
		viewRay.Max.X = float32(c.sightViewCenter_6FD938.X + sightFarAtAngleX(startAngle))
		viewRay.Max.Y = float32(c.sightViewCenter_6FD938.Y + sightFarAtAngleY(startAngle))
		var ok bool
		startPoint, ok = server.IntersectLines(viewRay, rect)
		if !ok {
			startPoint = rect.Min
		}
		endAngle := ss.EndAngle.ConvA()
		viewRay.Max.X = float32(c.sightViewCenter_6FD938.X + sightFarAtAngleX(endAngle))
		viewRay.Max.Y = float32(c.sightViewCenter_6FD938.Y + sightFarAtAngleY(endAngle))
		endPoint, ok = server.IntersectLines(viewRay, rect)
		if !ok {
			endPoint = rect.Max
		}
		return startPoint, endPoint
	case sightKindDrBox1, sightKindDrBox2, sightKindDrBox3, sightKindDrBox4, sightKindDrBox5, sightKindDrBox6:
		dr := ss.Drawable
		var rect types.Rectf
		switch ss.Kind {
		case sightKindDrBox1:
			rect.Min.X = float32(dr.PosVec.X) + dr.Shape.Box.LeftTop
			rect.Min.Y = float32(dr.PosVec.Y) + dr.Shape.Box.LeftBottom
			rect.Max.X = float32(dr.PosVec.X) + dr.Shape.Box.LeftBottom2
			rect.Max.Y = float32(dr.PosVec.Y) + dr.Shape.Box.LeftTop2
		case sightKindDrBox2:
			rect.Min.X = float32(dr.PosVec.X) + dr.Shape.Box.LeftTop
			rect.Min.Y = float32(dr.PosVec.Y) + dr.Shape.Box.LeftBottom
			rect.Max.X = float32(dr.PosVec.X) + dr.Shape.Box.RightTop
			rect.Max.Y = float32(dr.PosVec.Y) + dr.Shape.Box.RightBottom
		case sightKindDrBox3:
			rect.Min.X = float32(dr.PosVec.X) + dr.Shape.Box.RightBottom2
			rect.Min.Y = float32(dr.PosVec.Y) + dr.Shape.Box.RightTop2
			rect.Max.X = float32(dr.PosVec.X) + dr.Shape.Box.LeftBottom2
			rect.Max.Y = float32(dr.PosVec.Y) + dr.Shape.Box.LeftTop2
		case sightKindDrBox4:
			rect.Min.X = float32(dr.PosVec.X) + dr.Shape.Box.RightBottom2
			rect.Min.Y = float32(dr.PosVec.Y) + dr.Shape.Box.RightTop2
			rect.Max.X = float32(dr.PosVec.X) + dr.Shape.Box.RightTop
			rect.Max.Y = float32(dr.PosVec.Y) + dr.Shape.Box.RightBottom
		case sightKindDrBox5:
			rect.Min.X = float32(dr.PosVec.X) + dr.Shape.Box.LeftTop
			rect.Min.Y = float32(dr.PosVec.Y) + dr.Shape.Box.LeftBottom
			rect.Max.X = float32(dr.PosVec.X) + dr.Shape.Box.RightBottom2
			rect.Max.Y = float32(dr.PosVec.Y) + dr.Shape.Box.RightTop2
		case sightKindDrBox6:
			rect.Min.X = float32(dr.PosVec.X) + dr.Shape.Box.LeftBottom2
			rect.Min.Y = float32(dr.PosVec.Y) + dr.Shape.Box.LeftTop2
			rect.Max.X = float32(dr.PosVec.X) + dr.Shape.Box.RightTop
			rect.Max.Y = float32(dr.PosVec.Y) + dr.Shape.Box.RightBottom
		}
		startAngle := ss.StartAngle.ConvA()
		viewRay.Max.X = float32(c.sightViewCenter_6FD938.X + sightFarAtAngleX(startAngle))
		viewRay.Max.Y = float32(c.sightViewCenter_6FD938.Y + sightFarAtAngleY(startAngle))
		var ok bool
		startPoint, ok = server.IntersectLines(viewRay, rect)
		if !ok {
			startPoint = rect.Min
		}
		endAngle := ss.EndAngle.ConvA()
		viewRay.Max.X = float32(c.sightViewCenter_6FD938.X + sightFarAtAngleX(endAngle))
		viewRay.Max.Y = float32(c.sightViewCenter_6FD938.Y + sightFarAtAngleY(endAngle))
		endPoint, ok = server.IntersectLines(viewRay, rect)
		if !ok {
			endPoint = rect.Max
		}
		return startPoint, endPoint
	}
}

func (c *clientSight) emitSightPolygon_496150(vp *noxrender.Viewport, walls WallChecker, debug func()) {
	if c.visibleSightSpanCount_6FD948 > 0 {
		for i := 0; i < c.visibleSightSpanCount_6FD948; i++ {
			ss := c.visibleSightSpans_6FD944[i]
			startPoint, endPoint := c.sightSpanEndpoints(vp, ss)
			switch ss.Kind {
			case sightKindWall:
				wl := walls.GetWallAtGrid(image.Pt(int(ss.WallPos.X), int(ss.WallPos.Y)))
				wl.Explored = 1
				wl.WallFlags |= server.WallFlagDrawThisPass
				if endPoint.X < startPoint.X {
					wl.WallFlags |= wall.FlagFront
				}
				wl.SightSegments |= ss.WallSegmentMask
			case sightKindDrDoor, sightKindDrCircle,
				sightKindDrBox1, sightKindDrBox2, sightKindDrBox3, sightKindDrBox4, sightKindDrBox5, sightKindDrBox6:
				ss.Drawable.OnVisibleSightBoundary = 1
			}
			screenStart := vp.ToScreenPos(startPoint.Point())
			screenEnd := vp.ToScreenPos(endPoint.Point())
			if clipLineToRect_57BA30(&screenStart, &screenEnd, vp.Screen) != 0 {
				c.addSightLine(screenStart, screenEnd, ss.UID(), ss.Kind)
			}
		}
	}
	debug()
	c.sightPointCount_6FD94C--
	previousIndex := c.sightPointCount_6FD94C - 1
	for i := 0; i < c.sightPointCount_6FD94C; previousIndex, i = i, i+1 {
		previousKind := c.sightPointKinds_6FC538[previousIndex]
		var gapX, gapY int
		if previousKind != sightKindWall {
			currentKind := c.sightPointKinds_6FC538[i]
			if currentKind == sightKindWall {
				if previousKind == sightKindDrDoor || c.sightPointKinds_6FC538[i] == sightKindDrDoor {
					previousX := c.sightPoints_6FA438[previousIndex].X
					var gapX int
					if c.sightPoints_6FA438[i].X-previousX >= 0 {
						gapX = c.sightPoints_6FA438[i].X - previousX
					} else {
						gapX = previousX - c.sightPoints_6FA438[i].X
					}
					previousY := c.sightPoints_6FA438[previousIndex].Y
					var gapY int
					if c.sightPoints_6FA438[i].Y-previousY >= 0 {
						gapY = c.sightPoints_6FA438[i].Y - previousY
					} else {
						gapY = previousY - c.sightPoints_6FA438[i].Y
					}
					if gapX <= 4 && gapY <= 4 {
						continue
					}
				}
				c.sightPointKinds_6FC538[previousIndex] = sightKindSoftEdge
				continue
			}
			if currentKind != previousKind {
				c.sightPointKinds_6FC538[previousIndex] = sightKindSoftEdge
				continue
			}
			if c.sightPointSourceIDs_6FC938[i] == c.sightPointSourceIDs_6FC938[previousIndex] {
				continue
			}
			previousX := c.sightPoints_6FA438[previousIndex].X
			deltaX := c.sightPoints_6FA438[i].X - previousX
			if deltaX < 0 {
				gapX = previousX - c.sightPoints_6FA438[i].X
			} else {
				gapX = deltaX
			}
		} else {
			if c.sightPointKinds_6FC538[i] != sightKindWall {
				if previousKind == sightKindDrDoor || c.sightPointKinds_6FC538[i] == sightKindDrDoor {
					previousX := c.sightPoints_6FA438[previousIndex].X
					var gapX int
					if c.sightPoints_6FA438[i].X-previousX >= 0 {
						gapX = c.sightPoints_6FA438[i].X - previousX
					} else {
						gapX = previousX - c.sightPoints_6FA438[i].X
					}
					previousY := c.sightPoints_6FA438[previousIndex].Y
					var gapY int
					if c.sightPoints_6FA438[i].Y-previousY >= 0 {
						gapY = c.sightPoints_6FA438[i].Y - previousY
					} else {
						gapY = previousY - c.sightPoints_6FA438[i].Y
					}
					if gapX <= 4 && gapY <= 4 {
						continue
					}
				}
				c.sightPointKinds_6FC538[previousIndex] = sightKindSoftEdge
				continue
			}
			if c.sightPointSourceIDs_6FC938[previousIndex] == c.sightPointSourceIDs_6FC938[i] {
				continue
			}
			if currentX, previousX := c.sightPoints_6FA438[i].X, c.sightPoints_6FA438[previousIndex].X; currentX-previousX < 0 {
				gapX = previousX - currentX
			} else {
				gapX = currentX - previousX
			}
		}
		if currentY, previousY := c.sightPoints_6FA438[i].Y, c.sightPoints_6FA438[previousIndex].Y; currentY-previousY < 0 {
			gapY = previousY - currentY
		} else {
			gapY = currentY - previousY
		}
		if gapX > 4 || gapY > 4 {
			c.sightPointKinds_6FC538[previousIndex] = sightKindSoftEdge
		}
	}
}

func (c *clientSight) sightPolygonIntersectsSegment(screenSegment image.Rectangle) bool {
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

func (c *clientSight) DrawableBoundsInSight_4984B0(vp *noxrender.Viewport, dr *Drawable) bool {
	if dr.DrawFuncPtr == nil {
		return false
	}
	var pos image.Point
	if !dr.Class().Has(object.ClassDoor) {
		pos = dr.PosVec
	} else {
		if (dr.SubClass() & 4) == 0 {
			return dr.OnVisibleSightBoundary != 0
		}
		ind := int32(dr.AngleOrIdleState)
		pos = dr.PosVec.Add(image.Point{
			X: int(memmap.Int32(0x587000, 8*uintptr(ind)+DoorDirectionVectorsOffset_5B6E58) / 2),
			Y: int(memmap.Int32(0x587000, 8*uintptr(ind)+DoorDirectionVectorsOffset_5B6E58+4) / 2),
		})
	}
	if dr.Flags().Has(object.FlagShadow) {
		return dr.OnVisibleSightBoundary != 0
	}
	viewportOrigin := vp.World.Min.Sub(vp.Screen.Min)
	boundsOrigin := viewportOrigin
	screenX := pos.X - viewportOrigin.X
	var firstSightRay image.Rectangle
	firstSightRay.Min.X = vp.Screen.Min.X + vp.Size.X/2
	firstSightRay.Min.Y = vp.Screen.Min.Y + vp.CameraShakeY + vp.Size.Y/2
	firstSightRay.Max.X = pos.X - viewportOrigin.X
	firstSightRay.Max.Y = pos.Y - viewportOrigin.Y
	if c.sightPointCount_6FD94C <= 0 {
		return true
	}
	if !c.sightPolygonIntersectsSegment(firstSightRay) {
		return true
	}
	// The drawable header stores the image-bounds flag, width, and height
	// in successive 16-bit halves of the first two words.
	hasImageBounds := dr.ImageAnchorAndBoundsFlag>>16 != 0
	imageWidth, imageHeight := int(uint16(dr.ImageBoundsSize)), int(dr.ImageBoundsSize>>16)
	var boundsMin, boundsMax image.Point
	if dr.Shape.Kind == 2 {
		radius := int(dr.Shape.Circle.R)
		if hasImageBounds {
			boundsMin.X = pos.X - (imageWidth >> 1) - viewportOrigin.X
			boundsMin.Y = pos.Y + radius + int(dr.Elevation) - imageHeight - viewportOrigin.Y - int(dr.ZSizeMin)
			boundsMax.X = boundsMin.X + imageWidth
			boundsMax.Y = boundsMin.Y + imageHeight
		} else {
			boundsMin.X = pos.X - radius - viewportOrigin.X
			boundsMin.Y = pos.Y - radius - viewportOrigin.Y - int(dr.ZSizeMax)
			boundsMax.X = pos.X + radius - boundsOrigin.X
			boundsMax.Y = pos.Y + radius + int(dr.Elevation) - boundsOrigin.Y - int(dr.ZSizeMin)
		}
	} else {
		if hasImageBounds {
			boundsMin.X = pos.X - (imageWidth >> 1) - viewportOrigin.X
			boundsMax.Y = int(dr.Shape.Box.RightTop2) + pos.Y + int(dr.Elevation) - viewportOrigin.Y
			boundsMin.Y = boundsMax.Y - imageHeight
			boundsMax.X = boundsMin.X + imageWidth
		} else {
			boundsMin.X = screenX + int(dr.Shape.Box.LeftBottom2)
			boxBaseY := pos.Y - viewportOrigin.Y - int(dr.ZSizeMax)
			boundsMin.Y = int(dr.Shape.Box.LeftBottom) + boxBaseY
			boundsMax.X = screenX + int(dr.Shape.Box.RightTop)
			boundsMax.Y = int(dr.Shape.Box.RightTop2) + pos.Y + int(dr.Elevation) - boundsOrigin.Y
		}
	}
	edgesOutsideView := 0
	edgesInView := 0
	originalMin := boundsMin
	originalMax := boundsMax
	if boundsMin.X < vp.Screen.Min.X || boundsMin.X > vp.Screen.Max.X {
		edgesOutsideView = 1
	} else {
		edgesInView = 1
	}
	if boundsMin.Y < vp.Screen.Min.Y || boundsMin.Y > vp.Screen.Max.Y {
		edgesOutsideView++
	} else {
		edgesInView++
	}
	if boundsMax.X < vp.Screen.Min.X || boundsMax.X > vp.Screen.Max.X {
		edgesOutsideView++
	} else {
		edgesInView++
	}
	if boundsMax.Y < vp.Screen.Min.Y || boundsMax.Y > vp.Screen.Max.Y {
		edgesOutsideView++
	} else {
		edgesInView++
	}
	if hasImageBounds {
		if boundsMax.X-boundsMin.X > 6 {
			boundsMin.X += 3
			boundsMax.X -= 3
		}
		if boundsMax.Y-boundsMin.Y >= 22 {
			boundsMin.Y += 11
			boundsMax.Y -= 11
		}
	}
	if edgesInView == 0 || edgesOutsideView == 0 {
		return false
	}
	var secondSightRay image.Rectangle
	secondSightRay.Min = firstSightRay.Min
	if originalMin.X < vp.Screen.Min.X {
		firstSightRay.Max.X = boundsMax.X
		firstSightRay.Max.Y = boundsMin.Y
		secondSightRay.Max.X = boundsMax.X
		secondSightRay.Max.Y = boundsMax.Y
	} else if originalMax.X > vp.Screen.Max.X {
		firstSightRay.Max.X = boundsMin.X
		firstSightRay.Max.Y = boundsMin.Y
		secondSightRay.Max.X = boundsMin.X
		secondSightRay.Max.Y = boundsMax.Y
	}
	if originalMin.Y < vp.Screen.Min.Y {
		firstSightRay.Max.X = boundsMin.X
		firstSightRay.Max.Y = boundsMax.Y
		secondSightRay.Max.X = boundsMax.X
		secondSightRay.Max.Y = boundsMax.Y
	} else if originalMax.Y > vp.Screen.Max.Y {
		firstSightRay.Max.X = boundsMin.X
		firstSightRay.Max.Y = boundsMin.Y
		secondSightRay.Max.X = boundsMax.X
		secondSightRay.Max.Y = boundsMin.Y
	}
	if c.sightPolygonIntersectsSegment(firstSightRay) || c.sightPolygonIntersectsSegment(secondSightRay) {
		return false
	}
	return true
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
	var querySlope float32
	var queryInterceptY int
	if !queryVertical {
		querySlope = float32(float64(queryEnd.Y-queryStart.Y) / float64(queryEnd.X-queryStart.X))
		queryStartSlopeProduct := float32(float64(queryStart.X) * float64(querySlope))
		queryInterceptY = queryStart.Y - int(queryStartSlopeProduct)
	}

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
				querySlopeProduct := float32(float64(edgeStart.X) * float64(querySlope))
				crossing.Y = queryInterceptY + int(querySlopeProduct)
			}
		} else {
			edgeSlope := float32(float64(edgeEnd.Y-edgeStart.Y) / float64(edgeEnd.X-edgeStart.X))
			edgeStartSlopeProduct := float32(float64(edgeStart.X) * float64(edgeSlope))
			edgeInterceptY := edgeStart.Y - int(edgeStartSlopeProduct)
			edgeHorizontal := edgeStart.Y == edgeEnd.Y
			if queryVertical {
				verticalCrossing := image.Point{X: queryStart.X}
				if edgeHorizontal {
					// GAME.EXE 00498E7F takes Y from the edge start's X.
					verticalCrossing.Y = edgeStart.X
				} else {
					edgeSlopeProduct := float32(float64(queryStart.X) * float64(edgeSlope))
					verticalCrossing.Y = edgeInterceptY + int(edgeSlopeProduct)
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
				crossingX := float32(float64(queryInterceptY-edgeInterceptY) / float64(edgeSlope))
				crossing = image.Point{X: int(crossingX), Y: queryStart.Y}
			} else {
				if querySlope == edgeSlope {
					continue
				}
				interceptDelta := float32(float64(queryInterceptY - edgeInterceptY))
				slopeDelta := edgeSlope - querySlope
				crossing.X = int(interceptDelta / slopeDelta)
				crossing.Y = edgeInterceptY + int(interceptDelta*edgeSlope/slopeDelta)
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
			// GAME.EXE 0049930F evaluates the integer quotient from the edge end.
			crossingX := edgeEnd.X + (screenY-edgeEnd.Y)*(edgeStart.X-edgeEnd.X)/(edgeStart.Y-edgeEnd.Y)
			if screenX < crossingX {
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
	c.pushPendingSpanWithAngleWrap(span)
}

// addDoorOccluder_4974B0 projects the hinge and tip of a door.
// GAME.EXE PE32 file offset 0x0974B0.
func (c *clientSight) addDoorOccluder_4974B0(door *Drawable) {
	if door.SubClass()&4 != 0 {
		return
	}
	span := c.allocateSightObject_4CADD0()
	span.SpanVisible = 1
	span.Kind = sightKindDrDoor
	span.Drawable = door
	doorDirectionOffset := int32(door.AngleOrIdleState) * 8
	doorCenterDeltaX := float64(int32(c.sightViewCenter_6FD938.X) - memmap.Int32(0x587000, uintptr(doorDirectionOffset)+DoorDirectionVectorsOffset_5B6E58)/2 - int32(door.PosVec.X))
	doorCenterDeltaY := int32(c.sightViewCenter_6FD938.Y) - memmap.Int32(0x587000, uintptr(doorDirectionOffset)+DoorDirectionVectorsOffset_5B6E58+4)/2 - int32(door.PosVec.Y)
	distanceSquared := float32(float64(doorCenterDeltaY)*float64(doorCenterDeltaY) + doorCenterDeltaX*doorCenterDeltaX)
	span.DistanceSquared = int32(distanceSquared)
	span.StartAngle = c.sightAngleFromOffset_4CA8B0(int32(door.PosVec.Y-c.sightViewCenter_6FD938.Y), int32(door.PosVec.X-c.sightViewCenter_6FD938.X))
	span.StartAngle = span.StartAngle.Normalize()
	span.EndAngle = c.sightAngleFromOffset_4CA8B0(int32(door.PosVec.Y+int(memmap.Int32(0x587000, uintptr(int32(door.AngleOrIdleState)*8)+DoorDirectionVectorsOffset_5B6E58+4))-c.sightViewCenter_6FD938.Y), int32(door.PosVec.X+int(memmap.Int32(0x587000, uintptr(int32(door.AngleOrIdleState)*8)+DoorDirectionVectorsOffset_5B6E58))-c.sightViewCenter_6FD938.X))
	span.EndAngle = span.EndAngle.Normalize()
	if span.EndAngle < span.StartAngle {
		span.StartAngle, span.EndAngle = span.EndAngle, span.StartAngle
	}
	c.pushPendingSpanWithAngleWrap(span)
}

// addCircleOccluder_497650 derives a circular drawable span from its center
// and radius. GAME.EXE PE32 file offset 0x097650.
func (c *clientSight) addCircleOccluder_497650(drawable *Drawable) {
	span := c.allocateSightObject_4CADD0()
	span.SpanVisible = 1
	span.Kind = sightKindDrCircle
	span.Drawable = drawable
	centerY := int32(drawable.PosVec.Y)
	deltaX := float32(float64(int32(drawable.PosVec.X - c.sightViewCenter_6FD938.X)))
	deltaYWide := float64(int32(int(centerY) - c.sightViewCenter_6FD938.Y))
	deltaY := float32(deltaYWide)
	distanceSquaredFloat := float32(deltaYWide*float64(deltaY) + float64(deltaX*deltaX))
	distanceSquared := int32(distanceSquaredFloat)
	span.DistanceSquared = distanceSquared
	distance := int32(int64(math.Sqrt(float64(distanceSquared))))
	deltaXInt := int32(deltaX)
	deltaYInt := int32(deltaY)
	centerAngle := c.sightAngleFromOffset_4CA8B0(deltaYInt, deltaXInt)
	radius := int32(drawable.Shape.Circle.R)
	radiusAngle := c.sightAngleFromOffset_4CA8B0(radius, distance)
	span.StartAngle = (radiusAngle + centerAngle).Normalize()
	span.EndAngle = (centerAngle - radiusAngle).Normalize()
	if span.EndAngle < span.StartAngle {
		span.StartAngle, span.EndAngle = span.EndAngle, span.StartAngle
	}
	c.pushPendingSpanWithAngleWrap(span)
}

func (c *clientSight) addBoxOccluder_4977C0(drawable *Drawable) {
	var (
		corners      [8]float32
		centerYFloat float32
	)
	box := drawable
	centerX := float64(drawable.PosVec.X)
	corners[0] = float32(centerX + float64(drawable.Shape.Box.LeftTop))
	centerY := float64(drawable.PosVec.Y)
	centerYFloat = float32(centerY)
	corners[1] = float32(centerY + float64(box.Shape.Box.LeftBottom))
	corners[2] = float32(centerX + float64(box.Shape.Box.LeftBottom2))
	corners[3] = centerYFloat + box.Shape.Box.LeftTop2
	corners[4] = float32(centerX + float64(box.Shape.Box.RightTop))
	corners[5] = centerYFloat + box.Shape.Box.RightBottom
	corners[6] = float32(centerX + float64(box.Shape.Box.RightBottom2))
	corners[7] = centerYFloat + box.Shape.Box.RightTop2
	cornerAXOffset := int32(corners[0]) - int32(c.sightViewCenter_6FD938.X)
	cornerAY := int32(corners[1])
	cornerAAngle := c.sightAngleFromOffset_4CA8B0(cornerAY-int32(c.sightViewCenter_6FD938.Y), cornerAXOffset)
	cornerBXOffset := int32(corners[2]) - int32(c.sightViewCenter_6FD938.X)
	cornerBY := int32(corners[3])
	cornerBAngle := c.sightAngleFromOffset_4CA8B0(cornerBY-int32(c.sightViewCenter_6FD938.Y), cornerBXOffset)
	cornerCXOffset := int32(corners[4]) - int32(c.sightViewCenter_6FD938.X)
	cornerCY := int32(corners[5])
	cornerCAngle := c.sightAngleFromOffset_4CA8B0(cornerCY-int32(c.sightViewCenter_6FD938.Y), cornerCXOffset)
	cornerDXOffset := int32(corners[6]) - int32(c.sightViewCenter_6FD938.X)
	cornerDY := int32(corners[7])
	cornerDAngle := c.sightAngleFromOffset_4CA8B0(cornerDY-int32(c.sightViewCenter_6FD938.Y), cornerDXOffset)
	result := boxSidesFacingPoint_497B80(&corners, c.sightViewCenter_6FD938) - 1
	switch result {
	case 0:
		sideCenterY := float32(float64(corners[5]+corners[1]) * 0.5)
		sideDeltaX := float64(corners[4]+corners[0])*0.5 - float64(c.sightViewCenter_6FD938.X)
		distanceSquaredFloat := float32((float64(sideCenterY)-float64(c.sightViewCenter_6FD938.Y))*(float64(sideCenterY)-float64(c.sightViewCenter_6FD938.Y)) + sideDeltaX*sideDeltaX)
		distanceSquared := int32(distanceSquaredFloat)
		c.addSightSpan_497F60(cornerAAngle, cornerCAngle, sightKindDrBox2, distanceSquared, box)
	case 1:
		sideCenterY := float32(float64(corners[7]+corners[3]) * 0.5)
		sideDeltaX := float64(corners[6]+corners[2])*0.5 - float64(c.sightViewCenter_6FD938.X)
		distanceSquaredFloat := float32((float64(sideCenterY)-float64(c.sightViewCenter_6FD938.Y))*(float64(sideCenterY)-float64(c.sightViewCenter_6FD938.Y)) + sideDeltaX*sideDeltaX)
		distanceSquared := int32(distanceSquaredFloat)
		c.addSightSpan_497F60(cornerDAngle, cornerBAngle, sightKindDrBox3, distanceSquared, box)
	case 3:
		sideCenterY := float32(float64(corners[3]+corners[1]) * 0.5)
		sideDeltaX := float64(corners[2]+corners[0])*0.5 - float64(c.sightViewCenter_6FD938.X)
		distanceSquaredFloat := float32((float64(sideCenterY)-float64(c.sightViewCenter_6FD938.Y))*(float64(sideCenterY)-float64(c.sightViewCenter_6FD938.Y)) + sideDeltaX*sideDeltaX)
		distanceSquared := int32(distanceSquaredFloat)
		c.addSightSpan_497F60(cornerAAngle, cornerBAngle, sightKindDrBox1, distanceSquared, box)
	case 4, 9:
		boxDeltaX := float64(int32(box.PosVec.X - int(c.sightViewCenter_6FD938.X)))
		distanceSquaredFloat := float32(float64(int32(box.PosVec.Y-int(c.sightViewCenter_6FD938.Y)))*float64(int32(box.PosVec.Y-c.sightViewCenter_6FD938.Y)) + boxDeltaX*boxDeltaX)
		distanceSquared := int32(distanceSquaredFloat)
		c.addSightSpan_497F60(cornerBAngle, cornerCAngle, sightKindDrBox6, distanceSquared, box)
	case 5, 8:
		boxDeltaX := float64(int32(box.PosVec.X - int(c.sightViewCenter_6FD938.X)))
		distanceSquaredFloat := float32(float64(int32(box.PosVec.Y-int(c.sightViewCenter_6FD938.Y)))*float64(int32(box.PosVec.Y-c.sightViewCenter_6FD938.Y)) + boxDeltaX*boxDeltaX)
		distanceSquared := int32(distanceSquaredFloat)
		c.addSightSpan_497F60(cornerAAngle, cornerDAngle, sightKindDrBox5, distanceSquared, box)
	case 7:
		sideCenterY := float32(float64(corners[7]+corners[5]) * 0.5)
		sideDeltaX := float64(corners[6]+corners[4])*0.5 - float64(c.sightViewCenter_6FD938.X)
		distanceSquaredFloat := float32((float64(sideCenterY)-float64(c.sightViewCenter_6FD938.Y))*(float64(sideCenterY)-float64(c.sightViewCenter_6FD938.Y)) + sideDeltaX*sideDeltaX)
		distanceSquared := int32(distanceSquaredFloat)
		c.addSightSpan_497F60(cornerDAngle, cornerCAngle, sightKindDrBox4, distanceSquared, box)
	}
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

func boxSidesFacingPoint_497B80(corners *[8]float32, point image.Point) int8 {
	viewPoint := point
	sideMask := int8(0)
	pointX := float32(float64(point.X))
	pointY := float32(float64(viewPoint.Y))
	rightSideDistance := float64(corners[5]+corners[4]-pointX-pointY) * 0.70709997
	leftSideDistance := float32(float64(corners[1]+corners[0]-pointX-pointY) * 0.70709997)
	if float64(corners[1]-corners[0]+pointX-pointY)*0.70709997 <= 0.0 {
		if float64(corners[3]-corners[2]+pointX-pointY)*0.70709997 < 0.0 {
			sideMask = 2
		}
	} else {
		sideMask = 1
	}
	if rightSideDistance < 0.0 {
		return int8(int32(sideMask) | 8)
	}
	if float64(leftSideDistance) > 0.0 {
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
func intersectSightRayWithWall_4CA960(gpos ntype.Point32, typ byte, r types.Rectf) types.Pointf {
	pos := ntype.Point32{
		X: gpos.X * common.GridStep,
		Y: gpos.Y * common.GridStep,
	}
	switch typ {
	case 1:
		return intersectNegativeSlopeWall_4CAA90(pos, r, common.GridStep/2, common.GridStep)
	case 2:
		return intersectPositiveSlopeWall_4CAC30(pos, r, 0, common.GridStep/2)
	case 4:
		return intersectPositiveSlopeWall_4CAC30(pos, r, common.GridStep/2, common.GridStep)
	case 6:
		return intersectPositiveSlopeWall_4CAC30(pos, r, 0, common.GridStep)
	case 8:
		return intersectNegativeSlopeWall_4CAA90(pos, r, 0, common.GridStep/2)
	case 9:
		return intersectNegativeSlopeWall_4CAA90(pos, r, 0, common.GridStep)
	default:
		return types.Pointf{}
	}
}
func intersectNegativeSlopeWall_4CAA90(pos ntype.Point32, rect types.Rectf, dpx, dpy int32) (out types.Pointf) {
	endXInt := dpy + pos.X
	wallEndY := pos.Y - dpy + 22
	startX := float32(pos.X + dpx)
	endXWide := float64(endXInt)
	endX := float32(endXWide)
	wallInterceptFloat := float32(endXWide + float64(wallEndY))
	wallIntercept := int32(wallInterceptFloat)
	if rect.Max.X == rect.Min.X {
		out.X = rect.Max.X
		out.Y = float32(wallIntercept) - rect.Max.X
		return out
	}
	if rect.Max.Y == rect.Min.Y {
		out.X = float32(wallIntercept) - rect.Max.Y
		out.Y = rect.Max.Y
		return out
	}
	rayEndY := float64(rect.Max.Y)
	raySlope := (rayEndY - float64(rect.Min.Y)) / float64(rect.Max.X-rect.Min.X)
	if raySlope == -1.0 {
		raySlope = -0.99000001
	}
	wallInterceptWide := float64(wallIntercept)
	intercept := float32(wallInterceptWide)
	intersectionX := float64(float32((wallInterceptWide - (float64(rect.Min.Y) - raySlope*float64(rect.Min.X))) / (raySlope + 1.0)))
	wholeX, fractionX := math.Modf(intersectionX)
	fraction := float32(fractionX)
	whole := float64(float32(wholeX))
	out.X = float32(whole)
	if float64(fraction) <= 0.5 {
		if float64(fraction) < memmap.Float64(0x581450, 9968) {
			out.X = float32(whole - 1.0)
		}
	} else {
		out.X = float32(whole + 1.0)
	}
	if float64(out.X) >= float64(startX) {
		if float64(out.X) > float64(endX) {
			out.X = endX
		}
		out.Y = intercept - out.X
	} else {
		out.X = startX
		out.Y = intercept - out.X
	}
	return out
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
		nearestOffset := c.sightCrossings_6FC438[nearestIndex].Sub(queryStart)
		nearestDistanceSquared := nearestOffset.X*nearestOffset.X + nearestOffset.Y*nearestOffset.Y
		for candidateIndex := nearestIndex + 1; candidateIndex < crossingCount; candidateIndex++ {
			candidateOffset := c.sightCrossings_6FC438[candidateIndex].Sub(queryStart)
			candidateDistanceSquared := candidateOffset.X*candidateOffset.X + candidateOffset.Y*candidateOffset.Y
			if candidateDistanceSquared < nearestDistanceSquared {
				nearestDistanceSquared = candidateDistanceSquared
				c.sightCrossings_6FC438[nearestIndex], c.sightCrossings_6FC438[candidateIndex] =
					c.sightCrossings_6FC438[candidateIndex], c.sightCrossings_6FC438[nearestIndex]
			}
		}
	}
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
	c.pushPendingSpanWithAngleWrap(span)
}

// pushPendingSpanWithAngleWrap queues a low-angle fragment first so the high
// fragment is processed first by the pending stack. GAME.EXE splits at PE32
// file offsets 0x097614, 0x097787, 0x097EF5 and 0x097FFB.
func (c *clientSight) pushPendingSpanWithAngleWrap(span *SightObject) {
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

func intersectPositiveSlopeWall_4CAC30(pos ntype.Point32, rect types.Rectf, dpx, dpy int32) (out types.Pointf) {
	wallStartY := dpx + pos.Y
	endXInt := dpy + pos.X
	startX := float32(float64(pos.X + dpx))
	endX := float32(float64(endXInt))
	wallInterceptFloat := float32(float64(wallStartY) - float64(startX))
	wallIntercept := int32(wallInterceptFloat)
	if rect.Max.X == rect.Min.X {
		out.X = rect.Max.X
		out.Y = float32(float64(wallIntercept) + float64(rect.Max.X))
		return out
	} else if rect.Max.Y == rect.Min.Y {
		out.X = float32(float64(rect.Max.Y) - float64(wallIntercept))
		out.Y = rect.Max.Y
		return out
	}
	raySlope := float64((rect.Max.Y - rect.Min.Y) / (rect.Max.X - rect.Min.X))
	if raySlope == 1.0 {
		raySlope = 0.99000001
	}
	wallInterceptWide := float64(wallIntercept)
	intercept := float32(wallInterceptWide)
	intersectionX := float64(float32((wallInterceptWide - (float64(rect.Min.Y) - raySlope*float64(rect.Min.X))) / (raySlope - 1.0)))
	wholeX, fractionX := math.Modf(intersectionX)
	fraction := float32(fractionX)
	whole := float64(float32(wholeX))
	out.X = float32(whole)
	if float64(fraction) <= 0.5 {
		if float64(fraction) < memmap.Float64(0x581450, 9968) {
			out.X = float32(whole - 1.0)
		}
	} else {
		out.X = float32(whole + 1.0)
	}
	if float64(out.X) >= float64(startX) {
		if float64(out.X) > float64(endX) {
			out.X = endX
		}
		out.Y = intercept + out.X
	} else {
		out.X = startX
		out.Y = intercept + out.X
	}
	return out
}
func fixedTangent_414C50(ang int32) int {
	x := sightFarAtAngleX(ang)
	y := sightFarAtAngleY(ang)
	if x != 0 {
		return (y << 12) / x
	} else {
		signAdjustment := 0
		if y <= 0 {
			signAdjustment = 1
		}
		return signAdjustment + math.MaxInt32
	}
}
func sightFarAtAngleX(ang int32) int {
	return sightFarAtAngleY(sightTrigQuarterTurn - ang)
}
func sightFarAtAngleY(ang int32) int {
	normalizedAngle := ang
	if ang < 0 {
		normalizedAngle = ang + ((sightTrigFullTurn-ang-1)/sightTrigFullTurn)*sightTrigFullTurn
	}
	if normalizedAngle >= sightTrigFullTurn {
		normalizedAngle %= sightTrigFullTurn
	}
	return int(memmap.Int32(0x85B3FC, uintptr(((normalizedAngle<<12)/sightTrigFullTurn)*4+12260)))
}
func clipLineToRect_57BA30(start, end *image.Point, rect image.Rectangle) int {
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
			start.X += (rect.Max.Y - start.Y) * (end.X - start.X) / (end.Y - start.Y)
			start.Y = rect.Max.Y
		} else if startCode&2 != 0 {
			start.X += (rect.Min.Y - start.Y) * (end.X - start.X) / (end.Y - start.Y)
			start.Y = rect.Min.Y
		} else if startCode&4 != 0 {
			start.Y += (rect.Max.X - start.X) * (end.Y - start.Y) / (end.X - start.X)
			start.X = rect.Max.X
		} else if startCode&8 != 0 {
			start.Y += (rect.Min.X - start.X) * (end.Y - start.Y) / (end.X - start.X)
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
			c.splitSightSpanAroundOccluder(existing, incoming)
		} else {
			incoming.SpanVisible = 0
		}
		return
	}

	if existingEndsFirst {
		if incomingCloser {
			existing.SpanVisible = 0
		} else {
			c.splitSightSpanAroundOccluder(incoming, existing)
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

// splitSightSpanAroundOccluder leaves the lower angles in place and queues
// the higher angles. Both fragments retain the original visibility unless
// their bounds cross. GAME.EXE splits at PE32 file offsets 0x0983E8 and 0x098438.
func (c *clientSight) splitSightSpanAroundOccluder(occluded, occluder *SightObject) {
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
// ordered segment endpoints. GAME.EXE PE32 file offset 0x027C80.
func sightSegmentsIntersect_427C80(firstSegment, secondSegment image.Rectangle) bool {
	firstStart, firstEnd := firstSegment.Min, firstSegment.Max
	secondStart, secondEnd := secondSegment.Min, secondSegment.Max
	firstDelta := firstEnd.Sub(firstStart)
	secondReverseDelta := secondStart.Sub(secondEnd)
	firstMinX, firstMaxX := firstStart.X, firstEnd.X
	firstMinY, firstMaxY := firstStart.Y, firstEnd.Y
	secondMinX, secondMaxX := secondStart.X, secondEnd.X
	secondMinY, secondMaxY := secondStart.Y, secondEnd.Y
	if firstDelta.X < 0 {
		firstMinX, firstMaxX = firstMaxX, firstMinX
	}
	if firstDelta.Y < 0 {
		firstMinY, firstMaxY = firstMaxY, firstMinY
	}
	if secondReverseDelta.X > 0 {
		secondMinX, secondMaxX = secondMaxX, secondMinX
	}
	if secondReverseDelta.Y > 0 {
		secondMinY, secondMaxY = secondMaxY, secondMinY
	}
	if firstMaxX < secondMinX || secondMaxX < firstMinX || firstMaxY < secondMinY || secondMaxY < firstMinY {
		return false
	}

	relativeStart := firstStart.Sub(secondStart)
	determinant := secondReverseDelta.X*firstDelta.Y - firstDelta.X*secondReverseDelta.Y
	firstCrossProduct := secondReverseDelta.Y*relativeStart.X - secondReverseDelta.X*relativeStart.Y
	secondCrossProduct := firstDelta.X*relativeStart.Y - firstDelta.Y*relativeStart.X
	lowerBound, upperBound := min(0, determinant), max(0, determinant)
	return firstCrossProduct >= lowerBound && firstCrossProduct <= upperBound &&
		secondCrossProduct >= lowerBound && secondCrossProduct <= upperBound
}

func (c *clientSight) SightMaskPolygon_496150() []image.Point {
	c.mergeCollinearSightEdges_4989A0()
	return c.GetSightPoints()
}
func (c *clientSight) mergeCollinearSightEdges_4989A0() {
	points := c.GetSightPoints()
	if len(points) < 3 {
		return
	}

	kinds := c.sightPointKinds_6FC538[:]
	sourceIDs := c.sightPointSourceIDs_6FC938[:]

	anchor := points[0]
	previousPoint := points[1]

	outputIndex := 1
	for i := 2; i < len(points); i++ {
		point := points[i]
		kind := kinds[i]
		if ((anchor.X-previousPoint.X)*(point.Y-previousPoint.Y) != (anchor.Y-previousPoint.Y)*(point.X-previousPoint.X)) || kind != kinds[outputIndex] {
			outputIndex++
			anchor = previousPoint
		}
		points[outputIndex] = point
		kinds[outputIndex] = kind
		sourceIDs[outputIndex] = sourceIDs[i]
		previousPoint = point
	}
	c.sightPointCount_6FD94C = outputIndex + 1
}
