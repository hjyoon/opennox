package legacy

import (
	"image"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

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

func (s *playerAttackLegacyServer538960) DamageWallsInArea_534FC0(
	_ image.Rectangle, _ types.Pointf, _ float32, _ int, _ object.DamageType, who *server.Object,
) bool {
	s.wallDamageCalls++
	s.wallDamageAttacker = who
	return false
}
