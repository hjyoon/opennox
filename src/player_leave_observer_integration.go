package opennox

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func (s *Server) playerLeaveObserver_4E6AA0(player *server.Player) {
	playerLeaveObserver_4E6AA0(player, playerLeaveObserverHooks_4E6AA0{
		isMonsterBot: func(unit *server.Object) bool {
			return unit.Update == legacy.Get_nox_xxx_updatePlayerMonsterBot_4FAB20()
		},
		unsetStatus: func(player *server.Player, status uint32) {
			legacy.UnsetPlayerStatusInWorld_417530(s.Server, player, int(status))
		},
		disableEnchant: func(unit *server.Object, enchant server.EnchantID) {
			legacy.RemoveUnitBuffInWorld_4FF5B0(s.Server, unit, enchant)
		},
		setPlayerUpdate: func(unit *server.Object) {
			_ = updatePlayer_4F8100
			unit.SetUpdate(legacy.Get_nox_xxx_updatePlayer_4F8100())
		},
		markUpdate: func(unit *server.Object) {
			unit.RefreshObjectFriendList_4E8020()
		},
		gameFlag: func(mask noxflags.GameFlag) bool {
			return legacy.GameFlagsInWorld_40A5B0(s.Server).Has(mask)
		},
		gameplayFlag: func(mask noxflags.GameplayFlag) bool {
			return legacy.GameplayFlagsInWorld_417D90(s.Server).Has(mask)
		},
		teamCrown: func(unit *server.Object) *server.Object {
			// A team can disappear while its member observes. Skip only
			// the crown lookup that would fault at 004E6B2B (Q218).
			team := s.Teams.ByID(unit.TeamVal.ID)
			if team == nil {
				return nil
			}
			return s.Teams.TeamFlag(team)
		},
		pickupTeamCrown: func(unit, crown *server.Object) {
			legacy.PickupCrown_4F3400(s.S(), unit, crown, 1, 1)
		},
		questListed: func(player *server.Player) int {
			return legacy.HasQuestPlayerLoginInWorld_509D80(s.Server, player)
		},
		rememberQuest: func(player *server.Player) {
			legacy.RememberQuestPlayerIdentityInWorld_509C30(s.Server, player)
		},
		firstPlayerUnit: s.Players.FirstUnit,
		nextPlayerUnit:  s.Players.NextUnit,
		reportEnchant:   s.netReportEnchant_4D8F90,
	})
}

func (s *Server) netReportEnchant_4D8F90(ind ntype.PlayerInd, unit *server.Object) {
	var buf [7]byte
	buf[0] = byte(netmsg.MSG_REPORT_ENCHANTMENT)
	binary.LittleEndian.PutUint16(buf[1:], uint16(s.GetUnitNetCode(unit)))
	binary.LittleEndian.PutUint32(buf[3:], unit.Buffs)
	s.QueueSequencedImportantPacket_4E5390(int(ind), buf[:], nil, 1)
}
