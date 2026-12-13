package legacy

import (
	"github.com/opennox/opennox/v1/server"
)

type itemDurabilityLegacyServer4E1560 struct {
	Server
	srv *server.Server
}

func (s *itemDurabilityLegacyServer4E1560) S() *server.Server {
	return s.srv
}
