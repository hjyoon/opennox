package opennox

import (
	"image"
	"math"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// searchCreaturePath_50BA00 builds the detailed path in visit order.
// GAME.EXE PE32 file offset 0x10BA00.
func (s *Server) searchCreaturePath_50BA00(searchAwayFromTarget bool, creature *server.Object, origin *types.Pointf, targetPosition *types.Pointf, acceptCell func(creature *server.Object, x, y int) bool, maxDepth int32) {
	var (
		bestNode             *server.AIVisitNode
		traversalDestination [2]uint16
	)
	var bestDistanceSquared int32
	if searchAwayFromTarget {
		bestDistanceSquared = 0
	} else {
		bestDistanceSquared = 999999
	}
	s.AI.Paths.DetailedSearchResult_75AE74 = server.DetailedPathComplete
	s.AI.Paths.VisitGeneration_81AE84++
	s.AI.Paths.MaybeIndexObjects()
	startCell := s.aiPathGridCell50BA00(origin)
	s.adjustPathStartFromWall_50C8D0(creature, &startCell)
	startCellBlocked := !s.AI.Paths.PathCellIsPassable_50B8A0(creature, int(startCell.X), int(startCell.Y))
	startCellRejected := false
	if acceptCell != nil && !acceptCell(creature, int(startCell.X), int(startCell.Y)) {
		startCellRejected = true
	}
	targetCell := s.aiPathGridCell50BA00(targetPosition)
	targetX := targetCell.X
	targetY := targetCell.Y
	if !s.AI.Paths.Valid() {
		s.AI.Paths.ResetWorkingPath()
		s.AI.Paths.DetailedSearchResult_75AE74 = server.DetailedPathFallback
		return
	}
	s.AI.Paths.ResetVisitNodes()
	startNode := s.AI.Paths.NewVisitNode()
	startNode.CellX = uint16(int16(startCell.X))
	startNode.CellY = uint16(int16(startCell.Y))
	startX := startNode.CellX
	startY := startNode.CellY
	startNode.Parent = nil
	startNode.Next = nil
	frontier := startNode

	s.AI.Paths.MapIndex(int(startX), int(startY)).VisitedGeneration = s.AI.Paths.VisitGeneration_81AE84
	for depth := int32(0); ; {
		currentNode := frontier
		frontier = nil
		var nextFrontier *server.AIVisitNode
		var foundPassableCell, foundAcceptedCell bool
		if currentNode == nil {
			goto trimFrontier
		}
		for {
			currentX := int32(currentNode.CellX)
			currentY := int32(currentNode.CellY)
			distanceSquared := (currentX-targetX)*(currentX-targetX) + (currentY-targetY)*(currentY-targetY)
			if searchAwayFromTarget {
				if distanceSquared > bestDistanceSquared {
					bestNode = currentNode
					bestDistanceSquared = distanceSquared
				}
			} else {
				if distanceSquared < bestDistanceSquared {
					bestNode = currentNode
					bestDistanceSquared = distanceSquared
				}
				if !startCellBlocked && !startCellRejected && currentX == targetX && currentY == targetY {
					s.AI.Paths.DetailedSearchResult_75AE74 = server.DetailedPathComplete
					s.AI.Paths.ReconstructPath_50C320(creature, currentNode, targetPosition)
					return
				}
			}
			neighborRotation := s.Rand.Logic.IntClamp(0, 7)
			for i := 0; i < 8; i++ {
				directionIndex := (i + neighborRotation) % 8
				neighborOffset := pathNeighborOffsets_5C02E8[directionIndex]
				neighborX := neighborOffset.X + int32(currentNode.CellX)
				neighborY := neighborOffset.Y + int32(currentNode.CellY)
				neighborCell := s.AI.Paths.MapIndex(int(neighborX), int(neighborY))
				if neighborCell == nil || neighborCell.VisitedGeneration == s.AI.Paths.VisitGeneration_81AE84 {
					continue
				}
				neighborCell.VisitedGeneration = s.AI.Paths.VisitGeneration_81AE84
				if neighborX == targetX && neighborY == targetY {
					var currentCellCenter, exactTarget types.Pointf
					currentCellCenter.X = float32(int32(currentNode.CellX)*23 + 11)
					currentCellCenter.Y = float32(int32(currentNode.CellY)*23 + 11)
					exactTarget.X = targetPosition.X
					exactTarget.Y = targetPosition.Y
					if s.MapTraceObstacles(creature, currentCellCenter, exactTarget) {
						if creature.ObjFlags&0x4000 != 0 {
							if s.MapTraceRayAt(currentCellCenter, exactTarget, nil, nil, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows) {
								goto enqueueNeighbor
							}
						} else {
							if s.MapTraceRayAt(currentCellCenter, exactTarget, nil, nil, server.MapTraceIncludeDoors) {
								goto enqueueNeighbor
							}
						}
					}
				}
				if directionIndex >= 4 && !s.canCrossPathDiagonal_50BE56(creature, image.Pt(int(currentX), int(currentY)), neighborOffset, directionIndex) {
					continue
				}
				if s.pathWallBlocksCell_50B870(creature, int(neighborX), int(neighborY)) {
					continue
				}
				// The two original callers push targetCell equality as an extra cdecl
				// argument, but GAME.EXE 0050C830 never reads it.
				if pathCellTerrainAllowed_50C830(creature, neighborX, neighborY) == 0 {
					continue
				}
				if startCellBlocked {
					passable := s.AI.Paths.PathCellIsPassable_50B8A0(creature, int(neighborX), int(neighborY))
					if passable {
						foundPassableCell = true
					} else if !s.AI.Paths.CellHasStaticObstacle_50B950(creature, int(currentNode.CellX), int(currentNode.CellY)) && s.AI.Paths.CellHasStaticObstacle_50B950(creature, int(neighborX), int(neighborY)) { // TODO: why condition is asymmetric?
						continue
					}
				} else {
					passable := s.AI.Paths.PathCellIsPassable_50B8A0(creature, int(neighborX), int(neighborY))
					if !passable {
						continue
					}
					if acceptCell != nil {
						accepted := acceptCell(creature, int(neighborX), int(neighborY))
						if startCellRejected {
							if accepted {
								foundAcceptedCell = true
							}
						} else if !accepted {
							continue
						}
					}
				}
			enqueueNeighbor:
				neighbor := s.AI.Paths.NewVisitNode()
				if neighbor == nil {
					if noxflags.HasEngine(noxflags.EngineShowAI) {
						ai.Log.Printf("%d: %s(#%d), buildPath: Exhausted search storage\n", s.Frame(), creature, creature.NetCode)
					}
					s.AI.Paths.DetailedSearchResult_75AE74 = server.DetailedPathRetry
					s.AI.Paths.ReconstructPath_50C320(creature, bestNode, nil)
					return
				}
				neighbor.CellX = uint16(int16(neighborX))
				neighbor.CellY = uint16(int16(neighborY))
				neighbor.Parent = currentNode
				neighbor.Next = nextFrontier
				nextFrontier = neighbor
			}
			if s.AI.Paths.TraversalTargetCell_50AC20(currentNode, &traversalDestination) != 0 {
				currentNode.TraversalFlags |= 2
				linkedNode := s.AI.Paths.NewVisitNode()
				if linkedNode == nil {
					if noxflags.HasEngine(noxflags.EngineShowAI) {
						ai.Log.Printf("%d: %s(#%d), buildPath: Exhausted search storage\n", s.Frame(), creature, creature.NetCode)
					}
					s.AI.Paths.DetailedSearchResult_75AE74 = server.DetailedPathRetry
					s.AI.Paths.ReconstructPath_50C320(creature, bestNode, nil)
					return
				}
				linkedNode.CellX = traversalDestination[0]
				linkedNode.CellY = traversalDestination[1]
				linkedNode.Parent = currentNode
				linkedNode.Next = nextFrontier
				nextFrontier = linkedNode
			}
			currentNode = currentNode.Next
			if currentNode == nil {
				break
			}
		}
		frontier = nextFrontier
	trimFrontier:
		if foundPassableCell {
			frontier = filterAIPathFrontier_50BDFA(frontier, creature, s.AI.Paths.PathCellIsPassable_50B8A0)
			startCellBlocked = false
			foundPassableCell = false
		}
		if foundAcceptedCell {
			frontier = filterAIPathFrontier_50BDFA(frontier, creature, acceptCell)
			startCellRejected = false
			foundAcceptedCell = false
		}
		if frontier == nil {
			break
		}
		if maxDepth != 0 && depth >= maxDepth {
			if noxflags.HasEngine(noxflags.EngineShowAI) {
				ai.Log.Printf("%d: %s(#%d), buildPath: Reached search depth limit\n", s.Frame(), creature, creature.NetCode)
			}
			s.AI.Paths.DetailedSearchResult_75AE74 = server.DetailedPathFallback
			s.AI.Paths.ReconstructPath_50C320(creature, bestNode, nil)
			return
		}
		depth++
	}
	if noxflags.HasEngine(noxflags.EngineShowAI) {
		ai.Log.Printf("%d: %s(#%d), buildPath: Exhausted search space\n", s.Frame(), creature, creature.NetCode)
	}
	s.AI.Paths.DetailedSearchResult_75AE74 = server.DetailedPathFallback
	s.AI.Paths.ReconstructPath_50C320(creature, bestNode, nil)
}

// canCrossPathDiagonal_50BE56 checks the two adjoining walls in their
// direction-specific order, then tests occupancy along Y and X. GAME.EXE
// 0050BE56–0050C095, PE32 file offsets 0x10BE56–0x10C095.
func (s *Server) canCrossPathDiagonal_50BE56(creature *server.Object, cell image.Point, offset ntype.Point32, directionIndex int) bool {
	vertical := cell.Add(image.Pt(0, int(offset.Y)))
	horizontal := cell.Add(image.Pt(int(offset.X), 0))
	first, second := vertical, horizontal
	if directionIndex == 5 || directionIndex == 7 {
		first, second = horizontal, vertical
	}

	doorMask := aiPathDoorDirectionMask50BA00(creature)
	s.Doors.SetKeyHolder(creature)
	firstWall := uint8(s.WallDirectionAt_57B500(first, doorMask))
	if directionIndex < 6 {
		if firstWall != 1 && firstWall != 6 && firstWall != 10 && firstWall != 9 && firstWall != math.MaxUint8 {
			return false
		}
		secondWall := uint8(s.WallDirectionAt_57B500(second, doorMask))
		if secondWall != 1 && secondWall != 4 && secondWall != 7 && secondWall != 8 && secondWall != math.MaxUint8 {
			return false
		}
	} else {
		if firstWall != 0 && firstWall != 5 && firstWall != 9 && firstWall != 8 && firstWall != math.MaxUint8 {
			return false
		}
		secondWall := uint8(s.WallDirectionAt_57B500(second, doorMask))
		if secondWall != 0 && secondWall != 3 && secondWall != 10 && secondWall != 7 && secondWall != math.MaxUint8 {
			return false
		}
	}
	return !s.AI.Paths.CellHasStaticObstacle_50B950(creature, vertical.X, vertical.Y) &&
		!s.AI.Paths.CellHasStaticObstacle_50B950(creature, horizontal.X, horizontal.Y)
}

// filterAIPathFrontier_50BDFA preserves traversal order through the list.
// GAME.EXE 0050BDFA and 0050C1B6 keep the next visit before the predicate.
func filterAIPathFrontier_50BDFA(frontier *server.AIVisitNode, creature *server.Object, acceptCell func(*server.Object, int, int) bool) *server.AIVisitNode {
	var lastAccepted *server.AIVisitNode
	for candidate := frontier; candidate != nil; {
		next := candidate.Next
		if acceptCell(creature, int(candidate.CellX), int(candidate.CellY)) {
			lastAccepted = candidate
		} else if lastAccepted != nil {
			lastAccepted.Next = candidate.Next
		} else {
			frontier = candidate.Next
		}
		candidate = next
	}
	return frontier
}

// aiPathGridCell50BA00 preserves the two FLD/FMUL/FSTP/00419A70 sequences at
// GAME.EXE 0050BA51 and 0050BAD2. Both coordinates are multiplied by the
// exact binary32 reciprocal of 23, spilled to binary32, and rounded
// toward zero by the shared x87 conversion routine in gameplay mode.
func (s *Server) aiPathGridCell50BA00(pos *types.Pointf) ntype.Point32 {
	x, y := s.AI.Paths.GridCell50B810(pos)
	return ntype.Point32{X: int32(x), Y: int32(y)}
}

// aiPathDoorDirectionMask50BA00 implements GAME.EXE 0050BE5B..0050BE68.
// The original object flags lived at PE32 offset 16; on 64-bit hosts that
// offset is ObjSubClass, so this must remain a typed flags read.
func aiPathDoorDirectionMask50BA00(obj *server.Object) byte {
	return byte((^(uint32(obj.ObjFlags) >> 8) & 0xD8) | 0x98)
}

// pathNeighborOffsets_5C02E8 is the eight signed dword pairs stored at
// GAME.EXE 005C02E8. A typed table preserves the original cardinal-first
// order without treating a PE32 data address as native process memory.
var pathNeighborOffsets_5C02E8 = [...]ntype.Point32{
	{X: 1, Y: 0},
	{X: 0, Y: -1},
	{X: -1, Y: 0},
	{X: 0, Y: 1},
	{X: 1, Y: 1},
	{X: -1, Y: -1},
	{X: -1, Y: 1},
	{X: 1, Y: -1},
}

// aiPathGridCell50CB20 preserves the two FLD/FMUL/FSTP/00419A70 sequences at
// GAME.EXE 0050CB38 and 0050CB49. As in the main path search, the original
// multiplies binary32 coordinates by the exact binary32 reciprocal of 23,
// spills them back to binary32, and rounds toward zero in gameplay mode.
func (s *Server) aiPathGridCell50CB20(pos *types.Pointf) ntype.Point32 {
	x, y := s.AI.Paths.GridCell50B810(pos)
	return ntype.Point32{X: int32(x), Y: int32(y)}
}

// waypointNeighborOffsets_5C0328 is the four signed dword pairs stored at
// GAME.EXE 005C0328. Keeping them typed avoids walking a PE32 data address on
// native 64-bit hosts while preserving the original right/up/left/down order.
var waypointNeighborOffsets_5C0328 = [...]ntype.Point32{
	{X: 1, Y: 0},
	{X: 0, Y: -1},
	{X: -1, Y: 0},
	{X: 0, Y: 1},
}

func (s *Server) FindReachableWaypoint_50CB20(creature *server.Object, origin *types.Pointf) *server.Waypoint {
	s.AI.Paths.VisitGeneration_81AE84++
	startCell := s.aiPathGridCell50CB20(origin)
	s.adjustPathStartFromWall_50C8D0(creature, &startCell)
	s.AI.Paths.ResetVisitNodes()
	frontier := s.AI.Paths.NewVisitNode()
	frontier.CellX = uint16(int16(startCell.X))
	frontier.CellY = uint16(int16(startCell.Y))
	frontier.Parent = nil
	frontier.Next = nil
	s.AI.Paths.MapIndex(int(frontier.CellX), int(frontier.CellY)).VisitedGeneration = s.AI.Paths.VisitGeneration_81AE84
	for {
		var nextFrontier *server.AIVisitNode
		if frontier == nil {
			break
		}
		for currentNode := frontier; currentNode != nil; currentNode = currentNode.Next {
			currentX := int32(currentNode.CellX)
			currentY := int32(currentNode.CellY)
			if int32(s.AI.Paths.MapIndex(int(currentX), int(currentY)).Flags)&0x40 != 0 && !s.pathWallBlocksCell_50B870(creature, int(currentX), int(currentY)) {
				var cellCenter types.Pointf
				cellCenter.X = float32(float64(currentX*23 + 11))
				cellCenter.Y = float32(float64(currentY*23 + 11))
				return s.FindNearestVisibleWaypoint_518460(cellCenter, 0x80, true)
			}
			for _, off := range waypointNeighborOffsets_5C0328 {
				neighborX := int32(currentNode.CellX) + off.X
				neighborY := int32(currentNode.CellY) + off.Y
				if p := s.AI.Paths.MapIndex(int(neighborX), int(neighborY)); p != nil && p.VisitedGeneration != s.AI.Paths.VisitGeneration_81AE84 {
					p.VisitedGeneration = s.AI.Paths.VisitGeneration_81AE84
					if !s.pathWallBlocksCell_50B870(creature, int(neighborX), int(neighborY)) {
						if pathCellTerrainAllowed_50C830(creature, neighborX, neighborY) != 0 {
							neighbor := s.AI.Paths.NewVisitNode()
							if neighbor != nil {
								neighbor.CellX = uint16(int16(neighborX))
								neighbor.CellY = uint16(int16(neighborY))
								neighbor.Parent = currentNode
								neighbor.Next = nextFrontier
								nextFrontier = neighbor
							}
						}
					}
				}
			}
		}
		frontier = nextFrontier
		if nextFrontier == nil {
			break
		}
	}
	return nil
}

func (s *Server) pathWallBlocksCell_50B870(creature *server.Object, x, y int) bool {
	return s.pathBlockingWallDirection_57B630(creature, x, y) != -1
}
func (s *Server) pathBlockingWallDirection_57B630(creature *server.Object, x, y int) int8 {
	if x < 0 || x >= 256 || y < 0 || y >= 256 {
		return -1
	}
	wl := s.Walls.GetWallAtGridIncludingDoors_4105E0(image.Pt(x, y))
	if wl == nil {
		return -1
	}
	if wl.WallFlags.Has(wall.FlagDoor) {
		door := asObject(wl.ServerAttachment).SObj()
		if door != nil {
			ud := door.UpdateData
			currentDirection := *(*uint32)(unsafe.Add(ud, 12))
			if currentDirection == *(*uint32)(unsafe.Add(ud, 4)) {
				doorDeltaX := memmap.Int32(0x587000, uintptr(currentDirection)*8+client.DoorDirectionVectorsOffset_5B6E58)
				doorDeltaY := memmap.Int32(0x587000, uintptr(currentDirection)*8+client.DoorDirectionVectorsOffset_5B6E58+4)
				if doorDeltaX > 0 {
					if doorDeltaY > 0 {
						if door.ObjOwner != nil {
							if s.Rand.Logic.IntClamp(0, 100) >= 50 {
								return 1
							}
						} else {
							if int32(*(*uint8)(unsafe.Add(ud, 1))) != 0 && s.DoorCheckKey(creature, door) == nil {
								return 1
							}
						}
						return -1
					} else if doorDeltaY < 0 {
						if door.ObjOwner != nil {
							if s.Rand.Logic.IntClamp(0, 100) >= 50 {
								return 0
							}
						} else {
							if int32(*(*uint8)(unsafe.Add(ud, 1))) != 0 && s.DoorCheckKey(creature, door) == nil {
								return 0
							}
						}
						return -1
					}
				} else if doorDeltaX < 0 {
					if doorDeltaY < 0 {
						if door.ObjOwner != nil {
							if s.Rand.Logic.IntClamp(0, 100) >= 50 {
								return 1
							}
						} else {
							if int32(*(*uint8)(unsafe.Add(ud, 1))) != 0 && s.DoorCheckKey(creature, door) == nil {
								return 1
							}
						}
						return -1
					} else if doorDeltaY > 0 {
						if door.ObjOwner != nil {
							if s.Rand.Logic.IntClamp(0, 100) >= 50 {
								return 0
							}
						} else {
							if int32(*(*uint8)(unsafe.Add(ud, 1))) != 0 && s.DoorCheckKey(creature, door) == nil {
								return 0
							}
						}
						return -1
					}
				}
			}
		}
	} else if (creature.ObjFlags&0x4000) == 0 || !wl.WallFlags.Has(wall.FlagWindow) {
		if !wl.WallFlags.Has(wall.FlagSecret) {
			return int8(wl.Direction)
		}
		secret := wl.Secret()
		if secret != nil && secret.Flags&server.SecretWallFlagOpensOnTouch == 0 && secret.SlideProgress <= server.SecretWallBlockingProgress {
			return int8(wl.Direction)
		}
	}
	return -1
}
func (s *Server) adjustPathStartFromWall_50C8D0(obj *server.Object, gpos *ntype.Point32) {
	if s.pathWallBlocksCell_50B870(obj, int(gpos.X), int(gpos.Y)) {
		aiPathPreCheckWallStep50C8D0(obj, gpos)
	}
}

// aiPathPreCheckWallStep50C8D0 preserves the asymmetric x87 spill sequence in
// GAME.EXE 0050C8F5..0050C986. The X cell center and delta remain in the x87
// stack, while the Y center and delta are each stored through binary32 before
// the dominant-axis comparison. FCOMPP selects X for both a strict
// abs(Y)<abs(X) result and an unordered comparison. The following FCOMPS
// increments only for a strictly positive selected delta, so zero and NaN
// both decrement.
func aiPathPreCheckWallStep50C8D0(obj *server.Object, gpos *ntype.Point32) {
	centerX := float64(gpos.X)*23.0 + 11.5
	centerY := float32(float64(gpos.Y)*23.0 + 11.5)
	dx := float64(obj.WorldPosition.X) - centerX
	dy := float32(float64(obj.WorldPosition.Y) - float64(centerY))

	useX := math.IsNaN(dx) || math.IsNaN(float64(dy)) || math.Abs(float64(dy)) < math.Abs(dx)
	if useX {
		if dx > 0.0 {
			gpos.X++
		} else {
			gpos.X--
		}
		return
	}
	if dy > 0.0 {
		gpos.Y++
	} else {
		gpos.Y--
	}
}

func pathCellTerrainAllowed_50C830(creature *server.Object, x, y int32) int32 {
	if creature.ObjFlags&0x4000 != 0 || server.MonsterFlying534020(creature) {
		return 1
	}
	return aiPathTileProbe50C830(x, y, legacy.Nox_xxx_tileNFromPoint_411160)
}

var pathTerrainProbeOffsets_5C02C8 = [...]types.Pointf{
	{X: 11.5, Y: 0},
	{X: 23, Y: 11.5},
	{X: 0, Y: 11.5},
	{X: 11.5, Y: 23},
}

// aiPathTileProbe50C830 preserves the four edge-midpoint probes at
// GAME.EXE 005C02C8..005C02E7. The original loop advanced a PE32 address;
// using the fixed table length keeps native addresses above 4 GiB intact.
func aiPathTileProbe50C830(x, y int32, tileAt func(types.Pointf) int) int32 {
	sx := float32(x * 23)
	sy := float32(y * 23)
	for _, off := range pathTerrainProbeOffsets_5C02C8 {
		p := types.Pointf{X: sx + off.X, Y: sy + off.Y}
		if tileAt(p) == 6 {
			return 0
		}
	}
	return 1
}

func (s *Server) buildPathToPoint_50B9A0(path []types.Pointf, creature *server.Object, destination *types.Pointf) int {
	creature.UpdateDataMonster().PathTraversalCount = 0
	s.searchCreaturePath_50BA00(false, creature, &creature.WorldPosition, destination, nil, 0)
	return s.AI.Paths.CopyDetailedSearchPath(path)
}

func (s *Server) BuildRetreatPath_50CA00(path []types.Pointf, creature *server.Object, avoidPoint *types.Pointf) int {
	creature.UpdateDataMonster().PathTraversalCount = 0
	s.searchCreaturePath_50BA00(true, creature, &creature.WorldPosition, avoidPoint, s.AI.Paths.HasNoEnemiesAround, 6)
	return s.AI.Paths.CopyDetailedSearchPath(path)
}

// SetDetailedCreaturePath_50D220 resets the cursor and defers another build
// until ten frames have elapsed since the last detailed search.
func (s *Server) SetDetailedCreaturePath_50D220(creature *server.Object, destination *types.Pointf) {
	update := creature.UpdateDataMonster()
	update.DetailedPathIndex = 0
	if s.Frame()-update.DetailedPathFrame >= 10 {
		update.DetailedPathTarget = *destination
		update.DetailedPathCount = uint32(s.buildPathToPoint_50B9A0(update.DetailedPathPoints[:], creature, destination))
		update.SetDetailedPathResult(uint8(s.AI.Paths.ReadDetailedSearchResult_50CAF0()))
		update.DetailedPathFrame = s.Frame()
	} else {
		update.DetailedPathCount = 0
		update.SetDetailedPathResult(server.DetailedPathRetry)
	}
}

func (s *Server) PathPositionWalkable_50B810(obj *server.Object, pos *types.Pointf) bool {
	x, y := s.AI.Paths.GridCell50B810(pos)
	if s.pathWallBlocksCell_50B870(obj, x, y) {
		return false
	}
	return s.AI.Paths.PathCellIsPassable_50B8A0(obj, x, y)
}
