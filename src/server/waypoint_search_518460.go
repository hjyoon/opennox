package server

import (
	"image"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

const (
	nearestWaypointLimit_51847E = 1000.0
	waypointSearchStep_583BE0   = 85.0
)

// FindNearestVisibleWaypoint_518460 expands the search in rings and skips
// buckets visited during the current search. GAME.EXE PE32 offset 0x118460.
func (s *Server) FindNearestVisibleWaypoint_518460(pos types.Pointf, linkMask byte, scanLinks bool) *Waypoint {
	s.WPs.waypointSearchGeneration_81B1A4++
	s.WPs.nearestWaypointDistance_81B184 = nearestWaypointLimit_51847E
	var found *Waypoint
	for radius := float32(0); !(radius >= nearestWaypointLimit_51847E); {
		s.WPs.nearestWaypoint_81B198 = nil
		s.scanVisibleWaypoints_518550(waypointSearchRect_518492(pos, radius), pos, linkMask, scanLinks)
		if candidate := s.WPs.nearestWaypoint_81B198; candidate != nil {
			found = candidate
			radius = s.WPs.nearestWaypointDistance_81B184
			continue
		}
		if found != nil {
			break
		}
		radius = legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(radius), waypointSearchStep_583BE0))
	}
	return found
}

// FindNearestLinkedVisibleWaypoint_518740 uses the original linked-waypoint filter.
func (s *Server) FindNearestLinkedVisibleWaypoint_518740(pos types.Pointf, linkMask byte) *Waypoint {
	return s.FindNearestVisibleWaypoint_518460(pos, linkMask, true)
}

// 0051849E, 005184B6, 005184CD and 005184E5 store the world bounds as
// binary32 toward zero before converting them to spatial bucket indices.
func waypointSearchRect_518492(pos types.Pointf, radius float32) image.Rectangle {
	r := float64(radius)
	add, spill := legacycrt.Add53TowardZero, legacycrt.Float32TowardZero
	lower := types.Ptf(spill(add(float64(pos.X), -r)), spill(add(float64(pos.Y), -r)))
	upper := types.Ptf(spill(add(r, float64(pos.X))), spill(add(r, float64(pos.Y))))
	return image.Rectangle{Min: RoundPos(lower), Max: RoundPos(upper)}
}

func (s *Server) scanVisibleWaypoints_518550(rect image.Rectangle, pos types.Pointf, linkMask byte, scanLinks bool) {
	s.Map.VisitWaypointsInSearchRect_518550(rect, linkMask, scanLinks, &s.WPs.waypointSearchGeneration_81B1A4, func(it *Waypoint) {
		// 0051868F spills the distance and 00518697 compares the retained
		// x87 value with the previously stored distance.
		distance := legacycrt.Sqrt53TowardZero(pointDistanceSquared53(pos, it.Pos()))
		if !(distance >= float64(s.WPs.nearestWaypointDistance_81B184)) &&
			s.MapTraceRayAt(pos, it.Pos(), nil, nil, MapTraceIncludeDoors) {
			s.WPs.nearestWaypoint_81B198 = it
			s.WPs.nearestWaypointDistance_81B184 = legacycrt.Float32TowardZero(distance)
		}
	})
}
