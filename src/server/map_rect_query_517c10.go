package server

import "github.com/opennox/libs/types"

// EachObjInRect visits intersecting objects once per query. Returning false
// stops the Go iterator at the current object.
func (s *serverMap) EachObjInRect(rect types.Rectf, visit func(*Object) bool) {
	s.eachObjInRect_517C10(&rect.Min, &rect.Max, visit)
}

// VisitObjectsInRect_517C10 runs the original rectangle query to completion.
// GAME.EXE 00517C10 selects the cells at entry and reads the live rectangle
// for each object's bounds test.
func (s *serverMap) VisitObjectsInRect_517C10(rect *types.Rectf, visit func(*Object)) {
	if visit == nil || s.rectQueryDepthIndex >= maxRectQueryDepth-1 {
		return
	}
	s.VisitObjectsInBounds_517C10(&rect.Min, &rect.Max, visit)
}

// VisitObjectsAndMissilesInRect_517ED0 passes the same bounds to both queries.
// The missile query selects its cells after the object callbacks complete.
func (s *serverMap) VisitObjectsAndMissilesInRect_517ED0(rect *types.Rectf, visit func(*Object)) {
	if visit == nil {
		return
	}
	s.VisitObjectsInRect_517C10(rect, visit)
	s.EachMissileInRect(*rect, func(missile *Object) bool {
		visit(missile)
		return true
	})
}

// VisitObjectsInBounds_517C10 also accepts bounds stored in separate fields,
// such as the collision bounds passed from GAME.EXE 005481D4.
func (s *serverMap) VisitObjectsInBounds_517C10(minimum, maximum *types.Pointf, visit func(*Object)) {
	if visit == nil {
		return
	}
	s.eachObjInRect_517C10(minimum, maximum, func(obj *Object) bool {
		visit(obj)
		return true
	})
}

func (s *serverMap) eachObjInRect_517C10(minimum, maximum *types.Pointf, visit func(*Object) bool) {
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
	sx := RoundCoord(minimum.X)
	sy := RoundCoord(minimum.Y)
	ex := RoundCoord(maximum.X)
	ey := RoundCoord(maximum.Y)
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
				if !(obj.CollisionBoundsMin.X >= maximum.X) && obj.CollisionBoundsMax.X > minimum.X &&
					!(obj.CollisionBoundsMin.Y >= maximum.Y) && obj.CollisionBoundsMax.Y > minimum.Y {
					if !visit(obj) {
						return
					}
				}
			}
		}
	}
}
