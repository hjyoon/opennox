package server

import "github.com/opennox/libs/types"

// EachObjInRect visits intersecting objects once per query. Returning false
// stops the Go iterator at the current object.
func (s *serverMap) EachObjInRect(rect types.Rectf, visit func(*Object) bool) {
	s.eachObjInRect_517C10(&rect, visit)
}

// VisitObjectsInRect_517C10 runs the original rectangle query to completion.
// GAME.EXE 00517C10 selects the cells at entry and reads the live rectangle
// for each object's bounds test.
func (s *serverMap) VisitObjectsInRect_517C10(rect *types.Rectf, visit func(*Object)) {
	if visit == nil {
		return
	}
	s.eachObjInRect_517C10(rect, func(obj *Object) bool {
		visit(obj)
		return true
	})
}

func (s *serverMap) eachObjInRect_517C10(rect *types.Rectf, visit func(*Object) bool) {
	if s.rectQueryDepthIndex >= maxRectQueryDepth-1 {
		return
	}
	if visit == nil {
		return
	}
	s.rectQueryDepthIndex++
	s.rectQueryGenerations[s.rectQueryDepthIndex]++
	defer func() {
		s.rectQueryDepthIndex--
	}()
	sx := RoundCoord(rect.Min.X)
	sy := RoundCoord(rect.Min.Y)
	ex := RoundCoord(rect.Max.X)
	ey := RoundCoord(rect.Max.Y)
	if sx < 0 {
		sx = 0
	}
	if ex >= s.indexSize {
		ex = s.indexSize - 1
	}
	if sy < 0 {
		sy = 0
	}
	if ey >= s.indexSize {
		ey = s.indexSize - 1
	}
	for y := sy; y <= ey; y++ {
		for x := sx; x <= ex; x++ {
			bucket := &s.bucketByPos[x][y]
			for entry := bucket.OverlapNodes; entry != nil; entry = entry.Next {
				obj := entry.Object
				objectGeneration := &obj.RectVisitGenerations[s.rectQueryDepthIndex]
				queryGeneration := s.rectQueryGenerations[s.rectQueryDepthIndex]
				if *objectGeneration == queryGeneration {
					continue
				}
				*objectGeneration = queryGeneration
				// 00517D2D and 00517D4C accept unordered lower bounds.
				// The upper bounds require an ordered, strict comparison.
				if !(obj.CollisionBoundsMin.X >= rect.Max.X) && obj.CollisionBoundsMax.X > rect.Min.X &&
					!(obj.CollisionBoundsMin.Y >= rect.Max.Y) && obj.CollisionBoundsMax.Y > rect.Min.Y {
					if !visit(obj) {
						return
					}
				}
			}
		}
	}
}
