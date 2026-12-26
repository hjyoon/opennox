package opennox

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// MapInfoSetKotr4180D0 initializes KOTR with native-width Object and Team
// pointers instead of the PE32 integer walks in GAME.EXE 004180D0.
func (s *Server) MapInfoSetKotr4180D0() int {
	srv := s.S()
	ok := srv.MapInfoSetKotr4180D0(
		uint16(srv.Types.IndByID("Crown")),
		legacy.GameplayFlagsInWorld_417D90(srv).Has(noxflags.GameplayUseTeams),
		server.KOTRMapSetupRuntime4180D0{
			DelayedDelete: s.DelayedDelete,
			RespawnRemove: legacy.RemoveItemRespawnRecord_4EC6A0,
			MarkMinimapForAll: func(obj *server.Object) {
				for player := srv.Players.First(); player != nil; player = srv.Players.Next(player) {
					srv.Players.MarkMinimapObject_417190(player.PlayerIndex(), obj, 1)
				}
			},
		},
	)
	if !ok {
		return 0
	}
	return 1
}
