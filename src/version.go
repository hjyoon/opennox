package opennox

import (
	"fmt"

	"github.com/opennox/opennox/v1/server"
)

const (
	NOX_CLIENT_VERS_CODE   = NoxVersion(server.GameProtocolVersion)
	noxProtoVersionLegacy  = NoxVersion(server.StandardGameProtocolVersion)
	noxProtoVersionHighRes = NoxVersion(server.HighResolutionGameProtocolVersion)
)

type NoxVersion uint32

func (v NoxVersion) Build() int {
	return int(v & 0xffff)
}

func (v NoxVersion) Major() int {
	return int((v >> 24) & 0xff)
}

func (v NoxVersion) Minor() int {
	return int((v >> 16) & 0xff)
}

func (v NoxVersion) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major(), v.Minor(), v.Build())
}
