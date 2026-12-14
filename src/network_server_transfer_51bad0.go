package opennox

import (
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// beginRequestedMapTransfer_51C545 enters observer mode before rereading
// the player's unit and starting the map transfer. GAME.EXE offset 0x11C545.
func (s *Server) beginRequestedMapTransfer_51C545(player *server.Player) {
	s.PlayerGoObserver(player, true, true)
	if unit := player.PlayerUnit; unit != nil {
		legacy.RemoveObjectTeamMembership_419570(unit.TeamPtr(), player.NetCodeVal)
	}
	s.MapSend.StartSendShared(player.PlayerIndex())
}

// handlePlayerSaveRequest_51C5BB serves a character save or disconnects a
// Quest player whose save is pending. GAME.EXE PE32 file offset 0x11C5BB.
func (s *Server) handlePlayerSaveRequest_51C5BB(packet []byte, player *server.Player, packetUpdate *server.PlayerUpdateData) (int, bool) {
	const packetSize = 3 // GAME.EXE 0051C603 and 0051C667 advance by three bytes.
	if len(packet) < packetSize {
		return 0, false
	}
	// The unit gate is live at 0051C5E0. The next instruction reads pending
	// state from the update record loaded at 0051BB8F.
	if noxflags.HasGame(noxflags.GameModeQuest) && player.Index() != server.HostPlayerIndex &&
		player.IsActive() && player.PlayerUnit != nil && packetUpdate.QuestSavePending == 1 {
		s.PlayerDisconnect(player, server.PlayerDisconnectNormal)
		return packetSize, true
	}
	path := datapath.Save("_temp_.dat")
	defer ifs.Remove(path)
	if savePlayerServerData_41A140(path, player.PlayerIndex()) {
		sendPlayerSaveToClient_41CFA0(path, player.PlayerIndex())
	}
	return packetSize, true
}
