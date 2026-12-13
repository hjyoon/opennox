package legacy

import (
	"github.com/opennox/opennox/v1/server"
)

type questLoseArmorLegacyServer54CD30 struct {
	Server
	native  *server.Server
	deleted *server.Object
	deletes int
}

func (s *questLoseArmorLegacyServer54CD30) S() *server.Server { return s.native }

func (s *questLoseArmorLegacyServer54CD30) DelayedDelete(item *server.Object) {
	s.deleted, s.deletes = item, s.deletes+1
}
