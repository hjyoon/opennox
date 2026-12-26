package opennox

import (
	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
)

type westwoodMatch struct {
	account         *xwis.Client
	services        xwis.WestwoodGameServices
	pending         bool
	reply           <-chan discover.WestwoodRoundStartResult
	confirmedID     bool
	statsAwaitingID bool
	statsActive     bool
}

func init() {
	legacy.QueueWestwoodRoundStart = func() bool {
		return noxServer != nil && noxServer.queueWestwoodRoundStart()
	}
	legacy.ActiveWestwoodGameresServer = func() (string, uint32) {
		if noxServer == nil || !noxServer.srvReg.westwood.statsActive {
			return "", 0
		}
		return noxServer.westwoodGameresAddress(), xwis.NoxProductSKU
	}
}

func (match *westwoodMatch) connected() bool {
	if match.account == nil {
		return false
	}
	select {
	case <-match.account.Done():
		return false
	default:
		return true
	}
}

func (s *Server) queueWestwoodRoundStart() bool {
	match := &s.srvReg.westwood
	if !match.connected() || s.srvReg.srv == nil || !legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameOnline) {
		return false
	}
	if match.reply == nil {
		match.reply = s.srvReg.srv.RequestWestwoodRoundStart()
	}
	if match.reply == nil {
		return false
	}
	match.pending = true
	return true
}

func (s *Server) receiveWestwoodRoundStart_40C670() {
	match := &s.srvReg.westwood
	if match.account == nil {
		return
	}
	if !match.connected() {
		s.clearWestwoodMatch()
		return
	}
	select {
	case reply := <-match.reply:
		match.reply = nil
		if reply.Err != nil {
			gameLog.Println("Westwood game start:", reply.Err)
			return
		}
		match.pending = false
		match.confirmedID = true
		legacy.ApplyWOLGameIDInWorld_416670(s.Server, reply.ID)
		if match.statsAwaitingID {
			s.prepareWestwoodMapStats_4D2A23()
		}
	default:
	}
}

func (s *Server) clearWestwoodMatch() {
	if s.srvReg.westwood.account != nil {
		s.srvReg.westwood = westwoodMatch{}
		legacy.ApplyWOLGameIDInWorld_416670(s.Server, 0)
	}
}

func (s *Server) westwoodGameresAddress() string {
	match := &s.srvReg.westwood
	game := legacy.GameFlagsInWorld_40A5B0(s.Server)
	if !match.connected() || !game.Has(noxflags.GameOnline) {
		return ""
	}
	if game.Has(noxflags.GameModeQuest) {
		return match.services.QuestGameres
	}
	return match.services.Gameres
}

// The Go game channel can deliver the ID after a direct map change completes.
// Start reporting once the new map and its own Westwood ID are both ready.
func (s *Server) prepareWestwoodMapStats_4D2A23() {
	match := &s.srvReg.westwood
	match.statsActive = false
	match.statsAwaitingID = false
	if s != noxServer || legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameModeChat) ||
		s.westwoodGameresAddress() == "" {
		return
	}
	if !match.confirmedID || match.pending {
		match.statsAwaitingID = true
		return
	}
	match.statsActive = true
	legacy.BeginGameStats_426060()
	markLegacyInputSlotFrame_4160D0(legacy.WOLStatsReportInputSlot)
}
