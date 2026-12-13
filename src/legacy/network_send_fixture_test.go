package legacy

import (
	"github.com/opennox/opennox/v1/server"
)

type netClientSendTestServer struct {
	Server
	srv *server.Server
}

func (s *netClientSendTestServer) S() *server.Server {
	return s.srv
}
