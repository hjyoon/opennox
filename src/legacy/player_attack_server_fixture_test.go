package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

type playerAttackLegacyServer538960 struct {
	Server
	srv                *server.Server
	wallDamageCalls    int
	wallDamageAttacker *server.Object
}

func (s *playerAttackLegacyServer538960) S() *server.Server {
	return s.srv
}

func (s *playerAttackLegacyServer538960) DamageWallsInAreaNative_534FC0(
	_ *ntype.MapRegionBounds, _ *types.Pointf, _ float32, _ int32, _ object.DamageType, who *server.Object,
) bool {
	s.wallDamageCalls++
	s.wallDamageAttacker = who
	return false
}
