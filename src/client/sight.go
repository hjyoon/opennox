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
	sightAngSz       = 75000
	sightAngMax      = sightAngSz - 1
	sightAngHalfSize = sightAngSz / 2

	sightTrigQuarterTurn      = 6434
	sightTrigHalfTurn         = 2 * sightTrigQuarterTurn
	sightTrigThreeQuarterTurn = 3 * sightTrigQuarterTurn
	sightTrigFullTurn         = 4 * sightTrigQuarterTurn

	sightPointsMax   = 1024
	sightAngTableMax = 100000
)

func sightAngleFromRad(rad float64) sightAngle {
	return sightAngle(rad*sightAngHalfSize/math.Pi + 0.5)
}

type sightAngle int32

func (v sightAngle) ConvA() int32 {
	return int32((v * sightTrigFullTurn) / sightAngSz)
}

func (v sightAngle) Rad() float64 {
	return float64(v) * math.Pi / sightAngHalfSize
}

func (v sightAngle) Angle() float64 {
	return float64(v) * 180 / sightAngHalfSize
}

func (v sightAngle) Normalize() sightAngle {
	for v < 0 {
		v += sightAngSz
	}
	for v >= sightAngSz {
		v -= sightAngSz
	}
	return v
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
	visibleSightSpans_6FD944     []*SightObject
	visibleSightSpanCount_6FD948 int

	allocatedSightObjectCount_748130 uint32
	freeSightObjects_74812C          *SightObject
	allocatedSightObjects_748134     *SightObject
	pendingSightObjects_748138       *SightObject

	angleTable [sightAngTableMax]sightAngle

	sightPointCount_6FD94C     int
	sightPoints_6FA438         [sightPointsMax]image.Point
	sightPointSourceIDs_6FC938 [sightPointsMax]uint32
	sightPointKinds_6FC538     [sightPointsMax]sightObjKind

	sightCrossings_6FC438     [32]image.Point
	sightCrossingCount_6FD940 int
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
	c.initAngles()
}
func (c *clientSight) initAngles() {
	const dy = 1.0 / 1000
	for i := range c.angleTable {
		c.angleTable[i] = sightAngleFromRad(math.Atan2(float64(i)*dy, 1.0))
	}
}
func (c *clientSight) Free() {
	if c.visibleSightSpans_6FD944 != nil {
		alloc.FreeSlice(c.visibleSightSpans_6FD944)
		c.visibleSightSpans_6FD944 = nil
	}
}

func (c *clientSight) popPendingSightObject_4CAEB0() *SightObject {
	span := c.pendingSightObjects_748138
	if c.pendingSightObjects_748138 != nil {
		c.pendingSightObjects_748138 = c.pendingSightObjects_748138.NextPending
	}
	return span
}
func (c *clientSight) pushPendingSightObject_4CAE90(span *SightObject) {
	span.NextPending = c.pendingSightObjects_748138
	c.pendingSightObjects_748138 = span
}

func (c *clientSight) resetSightObjectPool_4CAE60() {
	var previousFree *SightObject
	c.freeSightObjects_74812C = nil
	for span := c.allocatedSightObjects_748134; span != nil; span = span.NextAllocated {
		span.NextFree = previousFree
		previousFree = span
		c.freeSightObjects_74812C = span
	}
}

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

func (c *clientSight) sightPolygonIntersectsSegment(r image.Rectangle) bool {
	prev := c.sightPoints_6FA438[c.sightPointCount_6FD94C-1]
	for i := 0; i < c.sightPointCount_6FD94C; i++ {
		p := c.sightPoints_6FA438[i]
		var r2 image.Rectangle
		r2.Min = prev
		r2.Max = p
		if sightSegmentsIntersect_427C80(r, r2) {
			return true
		}
		prev = p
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

func (c *clientSight) FindSightCrossings_498C20(startPoint *image.Point, endPoint *image.Point, enabled int32) int32 {
	if startPoint == nil || endPoint == nil {
		return 0
	}
	if enabled == 0 {
		return 0
	}
	var (
		startSlopeProduct float32
		segmentSlope      float32
		segmentIntercept  int
		intersection      image.Point
	)
	start := *startPoint
	segmentStart := start
	end := *endPoint
	segmentEnd := end
	c.sightCrossingCount_6FD940 = 0
	initialDirection := segmentDirectionBits_4990D0(start, end)
	segmentDirection := initialDirection
	savedDirection := initialDirection
	if initialDirection == 0 {
		return 0
	}
	if initialDirection != 4 && initialDirection != 8 {
		segmentSlope = float32(float64(end.Y-segmentStart.Y) / float64(end.X-segmentStart.X))
		startSlopeProduct = float32(float64(segmentStart.X) * float64(segmentSlope))
		segmentIntercept = segmentStart.Y - int(startSlopeProduct)
	}
	pointCount := c.sightPointCount_6FD94C
	if c.sightPointCount_6FD94C > 0 {
		for edgeIndex := 0; ; {
			edgeStart := c.sightPoints_6FA438[edgeIndex]
			var edgeEnd image.Point
			if edgeIndex == pointCount-1 {
				edgeEnd = c.sightPoints_6FA438[0]
			} else {
				edgeEnd = c.sightPoints_6FA438[edgeIndex+1]
			}
			edgeDirection := segmentDirectionBits_4990D0(edgeStart, edgeEnd)
			if edgeDirection != 0 && (segmentDirection&1 == 0 || edgeStart.X <= segmentStart.X || edgeStart.X <= segmentEnd.X || edgeEnd.X <= segmentStart.X || edgeEnd.X <= segmentEnd.X) && (savedDirection&2 == 0 || edgeStart.X >= segmentStart.X || edgeStart.X >= segmentEnd.X || edgeEnd.X >= segmentStart.X) {
				if savedDirection&4 == 0 || edgeStart.Y <= segmentStart.Y || edgeStart.Y <= end.Y || edgeEnd.Y <= segmentStart.Y || edgeEnd.Y <= end.Y {
					if savedDirection&8 == 0 || edgeStart.Y >= segmentStart.Y || edgeStart.Y >= end.Y || edgeEnd.Y >= segmentStart.Y || edgeEnd.Y >= end.Y {
						if edgeStart.X == edgeEnd.X {
							if savedDirection == 4 || savedDirection == 8 {
								goto nextEdge
							}
							if savedDirection != 1 && savedDirection != 2 {
								intersection.X = edgeStart.X
								segmentIntersectionYTerm := float32(float64(edgeStart.X) * float64(segmentSlope))
								intersection.Y = segmentIntercept + int(segmentIntersectionYTerm)
								if segmentBoundsContain_499160(intersection, edgeStart, edgeEnd) && segmentBoundsContain_499160(intersection, segmentStart, end) {
									c.appendSightCrossing_499130(intersection)
								}
								goto nextEdge
							}
							intersection.Y = segmentStart.X
							intersection.X = edgeStart.X
							if segmentBoundsContain_499160(intersection, edgeStart, edgeEnd) && segmentBoundsContain_499160(intersection, segmentStart, end) {
								c.appendSightCrossing_499130(intersection)
								goto nextEdge
							}
						} else {
							edgeSlope := float32(float64(edgeEnd.Y-edgeStart.Y) / float64(edgeEnd.X-edgeStart.X))
							edgeStartSlopeProduct := float32(float64(edgeStart.X) * float64(edgeSlope))
							edgeStartYOffset := int(edgeStartSlopeProduct)
							edgeIntercept := edgeStart.Y - edgeStartYOffset
							if savedDirection == 4 || savedDirection == 8 {
								if edgeDirection == 1 || edgeDirection == 2 {
									intersection.X = segmentStart.X
									intersection.Y = edgeStart.X
									if segmentBoundsContain_499160(intersection, edgeStart, edgeEnd) && segmentBoundsContain_499160(intersection, segmentStart, end) {
										c.appendSightCrossing_499130(intersection)
									}
								} else {
									intersection.X = segmentStart.X
									edgeIntersectionYTerm := float32(float64(intersection.X) * float64(edgeSlope))
									intersection.Y = edgeIntercept + int(edgeIntersectionYTerm)
									if segmentBoundsContain_499160(intersection, edgeStart, edgeEnd) && segmentBoundsContain_499160(intersection, segmentStart, end) {
										c.appendSightCrossing_499130(intersection)
									}
								}
							}
							if savedDirection == 1 || savedDirection == 2 {
								if edgeDirection == 1 || edgeDirection == 2 {
									goto nextEdge
								}
								intersectionXFloat := float32(float64(segmentIntercept-edgeIntercept) / float64(edgeSlope))
								intersectionX := int(intersectionXFloat)
								intersectionY := segmentStart.Y
								intersection.X = intersectionX
								intersection.Y = intersectionY
								if segmentBoundsContain_499160(intersection, edgeStart, edgeEnd) && segmentBoundsContain_499160(intersection, segmentStart, end) {
									c.appendSightCrossing_499130(intersection)
								}
								goto nextEdge
							}
							if segmentSlope != edgeSlope {
								interceptDelta := float32(float64(segmentIntercept - edgeIntercept))
								slopeDelta := edgeSlope - segmentSlope
								crossingX := interceptDelta / slopeDelta
								intersection.X = int(crossingX)
								crossingYTerm := interceptDelta * edgeSlope / slopeDelta
								intersection.Y = edgeIntercept + int(crossingYTerm)
								if segmentBoundsContain_499160(intersection, edgeStart, edgeEnd) && segmentBoundsContain_499160(intersection, segmentStart, end) {
									c.appendSightCrossing_499130(intersection)
									goto nextEdge
								}
							}
						}
					}
				}
			}
		nextEdge:
			pointCount = c.sightPointCount_6FD94C
			edgeIndex++
			if edgeIndex >= c.sightPointCount_6FD94C {
				break
			}
			segmentDirection = savedDirection
			segmentEnd = end
		}
	}
	c.sortSightCrossingsByDistance_4991E0(segmentStart)
	return int32(c.sightCrossingCount_6FD940)
}

func (c *clientSight) SightContainsPoint_4992B0(pointX int, pointY int) int {
	result := 0
	crossingParity := 0
	pointIndex := 0
	if c.sightPointCount_6FD94C <= 0 {
		return 0
	}
	previousPointOffset := (c.sightPointCount_6FD94C - 1) * 8
	for pointIndex < c.sightPointCount_6FD94C {
		previousX := c.sightPoints_6FA438[previousPointOffset/8].X
		previousY := c.sightPoints_6FA438[previousPointOffset/8].Y
		edgeEndY := c.sightPoints_6FA438[pointIndex].Y
		if edgeEndY > pointY {
			if previousY > pointY {
				previousPointOffset = func() int {
					p := &pointIndex
					x := *p
					*p++
					return x
				}() * 8
				continue
			}
		} else if pointY < previousY {
			goto checkCrossing
		}
		if pointY >= edgeEndY {
			previousPointOffset = func() int {
				p := &pointIndex
				x := *p
				*p++
				return x
			}() * 8
			continue
		}
	checkCrossing:
		if pointX >= c.sightPoints_6FA438[pointIndex].X+(pointY-edgeEndY)*(previousX-c.sightPoints_6FA438[pointIndex].X)/(previousY-edgeEndY) {
			result = crossingParity
		} else {
			if crossingParity == 0 {
				crossingParity = 1
			} else {
				crossingParity = 0
			}
			result = crossingParity
		}
		previousPointOffset = func() int {
			p := &pointIndex
			x := *p
			*p++
			return x
		}() * 8
	}
	return result
}

func (c *clientSight) insertSightSpanAt_498220(ss *SightObject, i int) {
	if i < c.visibleSightSpanCount_6FD948 {
		copy(c.visibleSightSpans_6FD944[i+1:], c.visibleSightSpans_6FD944[i:c.visibleSightSpanCount_6FD948])
	}
	c.visibleSightSpans_6FD944[i] = ss
	c.visibleSightSpanCount_6FD948++
}
func (c *clientSight) removeSightSpanAt_4982E0(i int) {
	copy(c.visibleSightSpans_6FD944[i:], c.visibleSightSpans_6FD944[i+1:c.visibleSightSpanCount_6FD948])
	c.visibleSightSpanCount_6FD948--
}
func (c *clientSight) findSightSpanIndex_498330(ss *SightObject) int {
	i := 0
	j := c.visibleSightSpanCount_6FD948 - 1
	for {
		ind := (j + i) / 2
		ss2 := c.visibleSightSpans_6FD944[ind]
		if ss2.StartAngle == ss.StartAngle {
			return ind
		}
		if ss2.StartAngle >= ss.StartAngle {
			j = (j + i) / 2
		} else {
			i = ind + 1
		}
		if i > j {
			panic(-1)
		}
	}
}
func (c *clientSight) findSightSpanSearchStart_498290(ss *SightObject) int {
	i := 0
	j := c.visibleSightSpanCount_6FD948 - 1
	if c.visibleSightSpanCount_6FD948-1 < 0 {
		return 0
	}
	for {
		ind := (j + i) / 2
		ss2 := c.visibleSightSpans_6FD944[ind]
		if ss2.EndAngle >= ss.StartAngle {
			j = ind - 1
		} else {
			i = ind + 1
		}
		if i > j {
			if j >= 0 {
				return j
			} else {
				return 0
			}
		}
	}
}
func (c *clientSight) findSightSpanInsertIndex_4981D0(ss *SightObject) int {
	i := 0
	j := c.visibleSightSpanCount_6FD948 - 1
	for i <= j {
		ind := (j + i) / 2
		ss2 := c.visibleSightSpans_6FD944[ind]
		if ss2.StartAngle >= ss.StartAngle {
			j = ind - 1
		} else {
			i = ind + 1
		}
	}
	return i
}
func (c *clientSight) sightArrInsert(ss *SightObject) {
	i := c.findSightSpanInsertIndex_4981D0(ss)
	c.insertSightSpanAt_498220(ss, i)
}
func (c *clientSight) removeSightSpan_4982E0(ss *SightObject) int {
	i := c.findSightSpanIndex_498330(ss)
	c.removeSightSpanAt_4982E0(i)
	return i
}

func (c *clientSight) resolvePendingSightSpans_498110() {
	for it := c.popPendingSightObject_4CAEB0(); it != nil; it = c.popPendingSightObject_4CAEB0() {
		c.resolveSightSpan_498130(it)
	}
}
func (c *clientSight) resolveSightSpan_498130(ss *SightObject) {
	for i := c.findSightSpanSearchStart_498290(ss); i < c.visibleSightSpanCount_6FD948; i++ {
		ss2 := c.visibleSightSpans_6FD944[i]
		if ss2.StartAngle > ss.EndAngle {
			break
		}
		c.clipOccludedSightSpans_498380(ss, c.visibleSightSpans_6FD944[i])
		if ss.SpanVisible == 0 || ss.EndAngle-ss.StartAngle < 0 {
			c.recycleSightObject_4CAE40(ss)
			return
		}
		if ss2.SpanVisible == 0 || ss2.EndAngle-ss2.StartAngle < 0 {
			if c.removeSightSpan_4982E0(ss2) <= i {
				i--
			}
			c.recycleSightObject_4CAE40(ss2)
		}
	}
	c.sightArrInsert(ss)
}

func (c *clientSight) allocateSightObject_4CADD0() *SightObject {
	span := c.freeSightObjects_74812C
	if c.freeSightObjects_74812C == nil {
		const batch = 10
		for i := 0; i < batch; i++ {
			newSpan, _ := alloc.New(SightObject{})
			newSpan.NextFree = c.freeSightObjects_74812C
			c.freeSightObjects_74812C = newSpan
			newSpan.NextAllocated = c.allocatedSightObjects_748134
			c.allocatedSightObjects_748134 = newSpan
		}
		c.allocatedSightObjectCount_748130 += batch
		span = c.freeSightObjects_74812C
	}
	c.freeSightObjects_74812C = span.NextFree
	return span
}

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

func (c *clientSight) addWallOccluder_497C40(gx, gy int, typ byte) {
	x := gx * common.GridStep
	y := gy * common.GridStep
	cx := x + 11
	cy := y + 11
	ss := c.allocateSightObject_4CADD0()
	ss.WallPos.X = int32(gx)
	ss.WallPos.Y = int32(gy)
	ss.WallSegmentMask = typ
	ss.SpanVisible = 1
	ss.Kind = sightKindWall
	var dx, dy, startX, endY, endX int
	switch typ {
	case 1:
		dx = cx - c.sightViewCenter_6FD938.X + 5
		dy = cy - c.sightViewCenter_6FD938.Y - 5
		startX = cx
		endY = gy * common.GridStep
		endX = x + common.GridStep
	case 2:
		dx = cx - c.sightViewCenter_6FD938.X - 5
		dy = cy - c.sightViewCenter_6FD938.Y - 5
		startX = cx
		endY = gy * common.GridStep
		endX = gx * common.GridStep
	case 4:
		dx = cx - c.sightViewCenter_6FD938.X + 5
		startX = cx
		dy = cy - c.sightViewCenter_6FD938.Y + 5
		endX = x + common.GridStep
		endY = y + common.GridStep
	case 6:
		startX = gx * common.GridStep
		dy = cy - c.sightViewCenter_6FD938.Y
		cy = gy * common.GridStep
		dx = cx - c.sightViewCenter_6FD938.X
		endX = x + common.GridStep
		endY = y + common.GridStep
	case 8:
		dx = cx - c.sightViewCenter_6FD938.X - 5
		endX = gx * common.GridStep
		dy = cy - c.sightViewCenter_6FD938.Y + 5
		startX = cx
		endY = y + common.GridStep
	case 9:
		dx = cx - c.sightViewCenter_6FD938.X
		dy = cy - c.sightViewCenter_6FD938.Y
		cy = gy * common.GridStep
		startX = x + common.GridStep
		endX = gx * common.GridStep
		endY = y + common.GridStep
	}
	ss.DistanceSquared = int32(dx*dx + dy*dy)
	ss.StartAngle = c.sightAngleFromOffset_4CA8B0(int32(cy)-int32(c.sightViewCenter_6FD938.Y), int32(startX)-int32(c.sightViewCenter_6FD938.X))
	ss.StartAngle = ss.StartAngle.Normalize()
	ss.EndAngle = c.sightAngleFromOffset_4CA8B0(int32(endY)-int32(c.sightViewCenter_6FD938.Y), int32(endX)-int32(c.sightViewCenter_6FD938.X))
	ss.EndAngle = ss.EndAngle.Normalize()
	endAngle := ss.EndAngle
	startAngle := ss.StartAngle
	if endAngle < startAngle {
		ss.StartAngle = endAngle
		ss.EndAngle = startAngle
	}
	if ss.EndAngle-ss.StartAngle < sightAngHalfSize {
		c.pushPendingSightObject_4CAE90(ss)
		return
	}
	ss2 := c.copySightObject_4CAED0(ss)
	ss2.StartAngle = 0
	ss2.EndAngle = ss.StartAngle
	ss.StartAngle = ss.EndAngle
	ss.EndAngle = sightAngMax
	c.pushPendingSightObject_4CAE90(ss2)
	c.pushPendingSightObject_4CAE90(ss)
}
func (c *clientSight) addDoorOccluder_4974B0(dr *Drawable) {
	if dr.SubClass()&4 != 0 {
		return
	}
	ss := c.allocateSightObject_4CADD0()
	ss.SpanVisible = 1
	ss.Kind = sightKindDrDoor
	ss.Drawable = dr
	doorDirectionOffset := int32(dr.AngleOrIdleState) * 8
	doorCenterDeltaX := float64(int32(c.sightViewCenter_6FD938.X) - memmap.Int32(0x587000, uintptr(doorDirectionOffset)+DoorDirectionVectorsOffset_5B6E58)/2 - int32(dr.PosVec.X))
	doorCenterDeltaY := int32(c.sightViewCenter_6FD938.Y) - memmap.Int32(0x587000, uintptr(doorDirectionOffset)+DoorDirectionVectorsOffset_5B6E58+4)/2 - int32(dr.PosVec.Y)
	distanceSquared := float32(float64(doorCenterDeltaY)*float64(doorCenterDeltaY) + doorCenterDeltaX*doorCenterDeltaX)
	ss.DistanceSquared = int32(distanceSquared)
	ss.StartAngle = c.sightAngleFromOffset_4CA8B0(int32(dr.PosVec.Y-c.sightViewCenter_6FD938.Y), int32(dr.PosVec.X-c.sightViewCenter_6FD938.X))
	ss.StartAngle = ss.StartAngle.Normalize()
	ss.EndAngle = c.sightAngleFromOffset_4CA8B0(int32(dr.PosVec.Y+int(memmap.Int32(0x587000, uintptr(int32(dr.AngleOrIdleState)*8)+DoorDirectionVectorsOffset_5B6E58+4))-c.sightViewCenter_6FD938.Y), int32(dr.PosVec.X+int(memmap.Int32(0x587000, uintptr(int32(dr.AngleOrIdleState)*8)+DoorDirectionVectorsOffset_5B6E58))-c.sightViewCenter_6FD938.X))
	ss.EndAngle = ss.EndAngle.Normalize()
	endAngle := ss.EndAngle
	startAngle := ss.StartAngle
	if endAngle < startAngle {
		ss.StartAngle = endAngle
		ss.EndAngle = startAngle
	}
	if ss.EndAngle-ss.StartAngle >= sightAngHalfSize {
		ss2 := c.copySightObject_4CAED0(ss)
		ss2.StartAngle = 0
		ss2.EndAngle = ss.StartAngle
		ss.StartAngle = ss.EndAngle
		ss.EndAngle = sightAngMax
		c.pushPendingSightObject_4CAE90(ss2)
	}
	c.pushPendingSightObject_4CAE90(ss)
}
func (c *clientSight) addCircleOccluder_497650(dr *Drawable) {
	ss := c.allocateSightObject_4CADD0()
	circle := dr
	ss.SpanVisible = 1
	ss.Kind = sightKindDrCircle
	ss.Drawable = dr
	centerY := int32(dr.PosVec.Y)
	deltaX := float32(float64(int32(dr.PosVec.X - c.sightViewCenter_6FD938.X)))
	deltaYWide := float64(int32(int(centerY) - c.sightViewCenter_6FD938.Y))
	deltaY := float32(deltaYWide)
	distanceSquaredFloat := float32(deltaYWide*float64(deltaY) + float64(deltaX*deltaX))
	distanceSquared := int32(distanceSquaredFloat)
	ss.DistanceSquared = distanceSquared
	distance := int32(int64(math.Sqrt(float64(distanceSquared))))
	deltaXInt := int32(deltaX)
	deltaYInt := int32(deltaY)
	centerAngle := c.sightAngleFromOffset_4CA8B0(deltaYInt, deltaXInt)
	radius := int32(circle.Shape.Circle.R)
	angleSpan := c.sightAngleFromOffset_4CA8B0(radius, distance)
	ss.StartAngle = (angleSpan + centerAngle).Normalize()
	ss.EndAngle = (centerAngle - angleSpan).Normalize()
	endAngle := ss.EndAngle
	startAngle := ss.StartAngle
	if endAngle < startAngle {
		ss.StartAngle = endAngle
		ss.EndAngle = startAngle
	}
	if ss.EndAngle-ss.StartAngle < sightAngHalfSize {
		c.pushPendingSightObject_4CAE90(ss)
		return
	}
	ss2 := c.copySightObject_4CAED0(ss)
	ss2.StartAngle = 0
	ss2.EndAngle = ss.StartAngle
	ss.StartAngle = ss.EndAngle
	ss.EndAngle = sightAngMax
	c.pushPendingSightObject_4CAE90(ss2)
	c.pushPendingSightObject_4CAE90(ss)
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

func (c *clientSight) sightAngleFromOffset_4CA8B0(dy int32, dx int32) sightAngle {
	absDX := dx
	if dx == 0 {
		if dy <= 0 {
			return 56250
		}
		return 18750
	}
	absDY := dy
	var quadrant int
	if dx >= 0 {
		if dy >= 0 {
			quadrant = 1
		} else {
			quadrant = 4
			absDY = -absDY
		}
	} else {
		if dy >= 0 {
			quadrant = 2
		} else {
			absDY = -dy
			quadrant = 3
		}
		absDX = -dx
	}
	slopeIndex := int(absDY * 1000 / absDX)
	if slopeIndex >= len(c.angleTable) {
		slopeIndex = len(c.angleTable) - 1
	}
	firstQuadrantAngle := c.angleTable[slopeIndex]
	switch quadrant {
	case 2:
		return sightAngHalfSize - firstQuadrantAngle
	case 3:
		return firstQuadrantAngle + sightAngHalfSize
	case 4:
		return sightAngSz - firstQuadrantAngle
	}
	return firstQuadrantAngle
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
func (c *clientSight) appendSightCrossing_499130(point image.Point) {
	if c.sightCrossingCount_6FD940 >= len(c.sightCrossings_6FC438) {
		return
	}
	c.sightCrossings_6FC438[c.sightCrossingCount_6FD940] = point
	c.sightCrossingCount_6FD940++
}
func (c *clientSight) SightCrossingAt_499290(index int) image.Point {
	return c.sightCrossings_6FC438[index]
}
func (c *clientSight) sortSightCrossingsByDistance_4991E0(start image.Point) {
	crossingCount := c.sightCrossingCount_6FD940
	if c.sightCrossingCount_6FD940 <= 0 {
		return
	}
	origin := start
	firstCandidate := 1
	savedFirstCandidate := 1
	for {
		nearest := &c.sightCrossings_6FC438[firstCandidate-1]
		nearestDY := nearest.Y - origin.Y
		nearestDistanceSq := (nearest.X-origin.X)*(nearest.X-origin.X) + nearestDY*nearestDY
		if firstCandidate < crossingCount {
			for i := 0; i < crossingCount-firstCandidate; i++ {
				candidate := &c.sightCrossings_6FC438[firstCandidate+i]
				candidateDY := candidate.Y - origin.Y
				candidateDistanceSq := (candidate.X-origin.X)*(candidate.X-origin.X) + candidateDY*candidateDY
				if candidateDistanceSq < nearestDistanceSq {
					savedY := nearest.Y
					nearestDistanceSq = candidateDistanceSq
					savedX := nearest.X
					nearest.X = candidate.X
					nearest.Y = candidate.Y
					candidate.X = savedX
					candidate.Y = savedY
				}
			}
			crossingCount = c.sightCrossingCount_6FD940
			firstCandidate = savedFirstCandidate
		}
		firstCandidate++
		savedFirstCandidate = firstCandidate
		if firstCandidate-1 >= crossingCount {
			break
		}
	}
}
func segmentDirectionBits_4990D0(start, end image.Point) int8 {
	if start.X <= end.X {
		if start.X >= end.X {
			startY := start.Y
			endY := end.Y
			if startY <= endY {
				if startY >= endY {
					return 0
				} else {
					return 8
				}
			} else {
				return 4
			}
		} else {
			startY := start.Y
			endY := end.Y
			if startY <= endY {
				if startY < endY {
					return 10
				}
			} else {
				return 6
			}
			return 2
		}
	} else {
		startY := start.Y
		endY := end.Y
		if startY <= endY {
			if startY < endY {
				return 9
			}
		} else {
			return 5
		}
		return 1
	}
}
func segmentBoundsContain_499160(point, start, end image.Point) bool {
	var (
		maxX   int
		minY   int
		maxY   int
		minX   int
		pointY int
	)
	maxX = end.X
	if end.X > start.X {
		minY = end.Y
		if minY > start.Y {
			maxX = end.X
			minX = start.X
			minY = start.Y
			maxY = end.Y
		} else {
			minX = start.X
			maxY = start.Y
		}
	} else {
		minY = start.Y
		if end.Y > minY {
			minX = end.X
			maxX = start.X
			maxY = end.Y
		} else {
			maxY = start.Y
			minX = end.X
			minY = end.Y
			maxX = start.X
		}
	}
	if !(point.X >= minX && point.X <= maxX) {
		return false
	}
	pointY = point.Y
	if pointY >= minY && pointY <= maxY {
		return true
	}
	return false
}
func (c *clientSight) addSightSpan_497F60(firstAngle, secondAngle sightAngle, kind sightObjKind, distanceSquared int32, dr *Drawable) {
	ss := c.allocateSightObject_4CADD0()
	ss.Kind = kind
	ss.DistanceSquared = distanceSquared
	ss.SpanVisible = 1
	ss.Drawable = dr
	if secondAngle >= firstAngle {
		ss.StartAngle = firstAngle
		ss.EndAngle = secondAngle
	} else {
		ss.StartAngle = secondAngle
		ss.EndAngle = firstAngle
	}
	ss.StartAngle = ss.StartAngle.Normalize()
	ss.EndAngle = ss.EndAngle.Normalize()
	if ss.EndAngle-ss.StartAngle < sightAngHalfSize {
		c.pushPendingSightObject_4CAE90(ss)
		return
	}
	ss2 := c.copySightObject_4CAED0(ss)
	ss2.StartAngle = 0
	ss2.EndAngle = ss.StartAngle
	ss.StartAngle = ss.EndAngle
	ss.EndAngle = sightAngMax
	c.pushPendingSightObject_4CAE90(ss2)
	c.pushPendingSightObject_4CAE90(ss)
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
func (c *clientSight) clipOccludedSightSpans_498380(incoming *SightObject, existing *SightObject) {
	incomingStart := incoming.StartAngle
	existingEnd := existing.EndAngle
	if existingEnd < incomingStart {
		return
	}
	existingStart := existing.StartAngle
	incomingEnd := incoming.EndAngle
	if existingStart > incomingEnd {
		return
	}
	if existingStart < incomingStart {
		if existingEnd <= incomingEnd {
			if incoming.DistanceSquared >= existing.DistanceSquared {
				endAngle := incoming.EndAngle
				incoming.StartAngle = existingEnd + 1
				if existingEnd+1 > endAngle {
					incoming.SpanVisible = 0
				}
			} else {
				existing.EndAngle = incomingStart - 1
			}
			return
		}
		if incoming.DistanceSquared < existing.DistanceSquared {
			existingRemainder := c.copySightObject_4CAED0(existing)
			remainderEnd := existingRemainder.EndAngle
			remainderStart := incoming.EndAngle + 1
			existingRemainder.StartAngle = remainderStart
			if remainderStart > remainderEnd {
				existingRemainder.SpanVisible = 0
			}
			remainingEnd := incoming.StartAngle - 1
			remainingStart := existing.StartAngle
			existing.EndAngle = remainingEnd
			if remainingStart > remainingEnd {
				existing.SpanVisible = 0
			}
			c.pushPendingSightObject_4CAE90(existingRemainder)
			return
		}
		incoming.SpanVisible = 0
		return
	}
	existingEndsFirst := existingEnd <= incomingEnd
	incomingDistance := incoming.DistanceSquared
	if existingEndsFirst {
		if incomingDistance >= existing.DistanceSquared {
			incomingRemainder := c.copySightObject_4CAED0(incoming)
			remainderEnd := incomingRemainder.EndAngle
			remainderStart := existing.EndAngle + 1
			incomingRemainder.StartAngle = remainderStart
			if remainderStart > remainderEnd {
				incomingRemainder.SpanVisible = 0
			}
			remainingEnd := existing.StartAngle - 1
			remainingStart := incoming.StartAngle
			incoming.EndAngle = remainingEnd
			if remainingStart > remainingEnd {
				incoming.SpanVisible = 0
			}
			c.pushPendingSightObject_4CAE90(incomingRemainder)
		} else {
			existing.SpanVisible = 0
		}
	} else {
		if incomingDistance >= existing.DistanceSquared {
			remainingEnd := existingStart - 1
			remainingStart := incoming.StartAngle
			incoming.EndAngle = remainingEnd
			if remainingStart <= remainingEnd {
				return
			}
			incoming.SpanVisible = 0
			return
		}
		remainingEnd := existing.EndAngle
		remainingStart := incomingEnd + 1
		existing.StartAngle = remainingStart
		if remainingStart > remainingEnd {
			existing.SpanVisible = 0
		}
	}
}
func sightSegmentsIntersect_427C80(first, second image.Rectangle) bool {
	firstStartX := first.Min.X
	firstStartY := first.Min.Y
	firstMaxX := first.Max.X
	firstEndY := first.Max.Y
	secondStartX := second.Min.X
	secondStartY := second.Min.Y
	secondEndY := second.Max.Y
	secondEndX := second.Max.X
	firstDeltaX := firstMaxX - firstStartX
	secondReverseDX := second.Min.X - secondEndX
	secondOriginX := second.Min.X
	var firstMinX int
	if firstMaxX-firstStartX >= 0 {
		secondEndX = second.Max.X
		firstMinX = firstStartX
	} else {
		firstMinX = firstMaxX
		firstMaxX = firstStartX
	}
	if secondReverseDX <= 0 {
		if firstMaxX < secondStartX || secondEndX < firstMinX {
			return false
		}
	} else if firstMaxX < secondEndX || secondStartX < firstMinX {
		return false
	}
	firstMaxY := firstEndY
	secondReverseDY := secondStartY - secondEndY
	firstDeltaY := firstEndY - firstStartY
	var firstMinY int
	if firstEndY-firstStartY >= 0 {
		firstMinY = firstStartY
	} else {
		firstMinY = firstEndY
		firstMaxY = firstStartY
	}
	if secondReverseDY <= 0 {
		if firstMaxY < secondStartY || secondEndY < firstMinY {
			return false
		}
	} else {
		if firstMaxY < secondEndY {
			return false
		}
		if secondStartY < firstMinY {
			return false
		}
	}
	relativeStartX := firstStartX - secondOriginX
	relativeStartY := firstStartY - secondStartY
	firstCrossProduct := secondReverseDY*(firstStartX-secondOriginX) - secondReverseDX*(firstStartY-secondStartY)
	determinant := secondReverseDX*firstDeltaY - firstDeltaX*secondReverseDY
	if determinant <= 0 {
		if firstCrossProduct > 0 || firstCrossProduct < determinant {
			return false
		}
	} else {
		if firstCrossProduct < 0 {
			return false
		}
		if firstCrossProduct > determinant {
			return false
		}
	}
	secondCrossProduct := firstDeltaX*relativeStartY - firstDeltaY*relativeStartX
	if determinant <= 0 {
		if secondCrossProduct <= 0 && secondCrossProduct >= determinant {
			return true
		}
		return false
	}
	if secondCrossProduct < 0 {
		return false
	}
	if secondCrossProduct > determinant {
		return false
	}
	return true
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
