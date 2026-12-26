package opennox

import (
	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
)

// MapInfoSetFlags417EC0 counts flag objects and assigns teamless players
// without the PE32 object and player iterators used by GAME.EXE 00417EC0 and
// 004181F0.
func (s *Server) MapInfoSetFlags417EC0() bool {
	srv := s.S()
	flagCount := 0
	for obj := srv.Objs.First(); obj != nil; obj = obj.Next() {
		if obj.ObjClass.Has(object.ClassFlag) {
			flagCount++
		}
	}
	legacy.SetFlagObjectCountInWorld_417EC0(srv, uint32(flagCount))
	if flagCount == 0 {
		return false
	}

	if !legacy.GameFlagsInWorld_40A5B0(srv).Has(noxflags.GameClanLadder) {
		legacy.TeamAutoAssignInWorld_4181F0(srv, false)
	}
	return true
}

// MapInfoSetCapflag417EA0 initializes CTF without routing native object and
// player pointers through the original PE32 setup routine.
func (s *Server) MapInfoSetCapflag417EA0() int {
	if !s.MapInfoSetFlags417EC0() {
		return 0
	}
	if s == noxServer {
		legacy.ActivateCTFHUD_455A50(2)
	}
	return 1
}

// MapInfoSetFlagball417F30 initializes FlagBall mode on top of the shared
// native-width flag setup.
func (s *Server) MapInfoSetFlagball417F30() int {
	if !s.MapInfoSetFlags417EC0() {
		return 0
	}
	if s == noxServer {
		legacy.StartFlagBallHUD_455F60()
	}
	return s.GameBallReset417F50(nil)
}
