package opennox

import (
	"fmt"
	"unsafe"

	"github.com/opennox/libs/common"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const mapGroupNativeSize = 96 + 4*(unsafe.Sizeof(uintptr(0))-4)

var _ = [1]struct{}{}[mapGroupNativeSize-unsafe.Sizeof(server.MapGroup{})]

func (s *Server) PublishStagedMapGroups_504720(deltaX, deltaY uint32) int32 {
	s.relocateStagedMapGroups_504760(deltaX, deltaY)
	for ref := s.MapGroups.StagedGroups; ref != nil; ref = ref.Next {
		s.MapGroups.RegisterMapGroup_57C3B0(ref.Group)
	}
	return 1
}

func (s *Server) relocateStagedMapGroups_504760(deltaX, deltaY uint32) {
	indexOffset := s.MapGroups.NextMapGroupIndex()
	for ref := s.MapGroups.StagedGroups; ref != nil; ref = ref.Next {
		name := fmt.Sprintf("%s%%%d", ref.Group.ID(), legacy.MapgenPlacementOrdinal_97CB44())
		ref.Group.SetID(name)
		ref.Group.GroupIndex += indexOffset

		for item := ref.Group.Items; item != nil; item = item.NextItem {
			switch ref.Group.GroupType() {
			case server.MapGroupObjects:
				if p := s.Objs.PendingByScriptID(item.IndexOrWallX()); p != nil {
					item.IndexOrWallXWord = p.Extent
				}
			case server.MapGroupWaypoints:
				if p := s.WPs.PendingByOriginalIndex(item.IndexOrWallXWord); p != nil {
					item.IndexOrWallXWord = p.Index
				}
			case server.MapGroupWalls:
				item.IndexOrWallXWord = (deltaX + item.IndexOrWallXWord*common.GridStep) / common.GridStep
				item.WallYWord = (deltaY + item.WallYWord*common.GridStep) / common.GridStep
			case server.MapGroupGroups:
				item.IndexOrWallXWord += indexOffset
			}
		}
	}
}
