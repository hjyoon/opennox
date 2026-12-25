package opennox

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func objectTypeHasIcon_4E3B80(world *server.Server, typeIndex int) bool {
	return world.Types.ByInd(typeIndex).Icon != -1
}

func (s *Server) FreeObjectTypes() {
	s.Server.FreeObjectTypes()
	freeMapObjectTypeTOC_42BF80()
}

var _ = [1]struct{}{}[20-unsafe.Sizeof(server.HealthData{})]

func (s *Server) createObject(t *server.ObjectType, p types.Pointf) *server.Object {
	obj := s.Objs.NewObject(t)
	if obj == nil {
		return nil
	}
	s.CreateObjectAt(obj, nil, p)
	return obj
}
