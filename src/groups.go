package opennox

import (
	"strconv"
	"unsafe"

	"github.com/opennox/libs/common"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const mapGroupNativeSize = 96 + 4*(unsafe.Sizeof(uintptr(0))-4)

var _ = [1]struct{}{}[mapGroupNativeSize-unsafe.Sizeof(server.MapGroup{})]

// PublishStagedMapGroups_504720 relocates every staged record before linking
// the batch into the registered list. GAME.EXE PE32 file offset 0x104720.
func (s *Server) PublishStagedMapGroups_504720(deltaX, deltaY uint32) int32 {
	return s.publishStagedMapGroups(deltaX, deltaY, legacy.MapgenPlacementOrdinal_97CB44)
}

func (s *Server) PublishStagedMapGroupsInWorld_504720(deltaX, deltaY uint32) int32 {
	return s.publishStagedMapGroups(deltaX, deltaY, func() int { return int(s.MapgenWorkspace.Script.PlacementOrdinal) })
}

func (s *Server) publishStagedMapGroups(deltaX, deltaY uint32, readPlacementOrdinal func() int) int32 {
	s.relocateStagedMapGroups_504760(deltaX, deltaY, readPlacementOrdinal)
	for ref := s.MapGroups.StagedGroups; ref != nil; ref = ref.Next {
		s.MapGroups.RegisterMapGroup_57C3B0(ref.Group)
	}
	return 1
}

// relocateStagedMapGroups_504760 qualifies names and rebases indices and wall
// coordinates for the generated map. GAME.EXE PE32 file offset 0x104760.
func (s *Server) relocateStagedMapGroups_504760(deltaX, deltaY uint32, readPlacementOrdinal func() int) {
	indexOffset := s.MapGroups.NextMapGroupIndex()
	for ref := s.MapGroups.StagedGroups; ref != nil; ref = ref.Next {
		group := ref.Group
		ordinal := int32(readPlacementOrdinal()) // GAME.EXE 00504781 reads the current ordinal for each group.
		kind := group.GroupType()
		group.SetID(group.ID() + "%" + strconv.FormatInt(int64(ordinal), 10))
		group.GroupIndex += indexOffset

		for member := group.First(); member != nil; member = member.Next() {
			switch kind {
			case server.MapGroupObjects:
				if object := s.Objs.FindPendingObjectByScriptID_4CFFE0(member.IndexOrWallX()); object != nil {
					member.IndexOrWallXWord = object.Extent
				}
			case server.MapGroupWaypoints:
				if waypoint := s.WPs.PendingByOriginalIndex_579C60(member.IndexOrWallXWord); waypoint != nil {
					member.IndexOrWallXWord = waypoint.Index
				}
			case server.MapGroupWalls:
				member.IndexOrWallXWord = offsetMapGroupWallCell_50481B(member.IndexOrWallXWord, deltaX)
				member.WallYWord = offsetMapGroupWallCell_50481B(member.WallYWord, deltaY)
			case server.MapGroupGroups:
				member.IndexOrWallXWord += indexOffset
			}
		}
	}
}

// offsetMapGroupWallCell_50481B wraps the world coordinate in a PE32 DWORD
// before interpreting it as signed and dividing toward zero.
func offsetMapGroupWallCell_50481B(gridCell, worldOffset uint32) uint32 {
	return uint32(int32(gridCell*common.GridStep+worldOffset) / common.GridStep)
}
