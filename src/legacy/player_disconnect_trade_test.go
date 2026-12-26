package legacy

import (
	"bytes"
	"runtime"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/server"
)

type departureTradeTestHost struct {
	disconnectMatchTestHost
	operations []string
	reports    [][]byte
}

func (h *departureTradeTestHost) ShopCancelSessionNative510DC0(session *server.TradeSession) bool {
	if !h.world.IsTradeSessionNative(session) {
		return false
	}
	if session.ShopMode != 0 {
		h.operations = append(h.operations, "shop")
		return h.world.CloseShopNative50F4C0(session, nil)
	}
	h.operations = append(h.operations, "p2p")
	return h.world.CancelP2PTradeNative50F3A0(session, server.TradeP2PRuntime50F3A0{
		SendClose: func(_ *server.Player, packet []byte) {
			h.reports = append(h.reports, bytes.Clone(packet))
		},
	})
}

func (h *departureTradeTestHost) ClearQuestShopSessionNative510E20(index int) bool {
	h.operations = append(h.operations, "cache")
	return h.world.ClearQuestShopSessionNative510E20(index)
}

func TestPlayerDepartureReleasesTradeInItsMatch4DE808(t *testing.T) {
	InitBlobData()
	oldServer, oldCleanup := GetServer, ClearMagicWallRecipientBits_4FF990
	t.Cleanup(func() { GetServer, ClearMagicWallRecipientBits_4FF990 = oldServer, oldCleanup })
	ClearMagicWallRecipientBits_4FF990 = func(uint32) {}
	newHost := func() *departureTradeTestHost {
		world := server.New(nil, nil, strman.New())
		t.Cleanup(world.Close)
		return &departureTradeTestHost{disconnectMatchTestHost: disconnectMatchTestHost{world: world}}
	}
	active, match := newHost(), newHost()
	GetServer = func() Server { return active }
	const slot = 7
	player := disconnectMatchTestPlayer(match.world, slot, 0)
	peer := disconnectMatchTestPlayer(match.world, slot+1, 0)
	playerUnit, peerUnit := player.PlayerUnit, peer.PlayerUnit
	session := match.world.NewTradeSessionNative50E870()
	session.Active, session.FirstTrader, session.SecondTrader = 1, playerUnit, peerUnit
	playerUnit.UpdateDataPlayer().TradeSession = session
	peerUnit.UpdateDataPlayer().TradeSession = session

	cacheSession := func(host *departureTradeTestHost, slot int) *server.TradeSession {
		session := host.world.NewTradeSessionNative50E870()
		if !host.world.CacheQuestShopSessionNative50F4C0(slot, session) {
			t.Fatalf("cache slot %d", slot)
		}
		return session
	}
	activeSession := cacheSession(active, slot)
	matchSession := cacheSession(match, slot)
	adjacentSession := cacheSession(match, slot+1)

	releaseDepartureResources_4DE7D0(match, player, slot)
	if !slices.Equal(match.operations, []string{"p2p", "cache"}) ||
		match.world.IsTradeSessionNative(session) || match.world.IsTradeSessionNative(matchSession) ||
		playerUnit.UpdateDataPlayer().TradeSession != nil || peerUnit.UpdateDataPlayer().TradeSession != nil {
		t.Errorf("departing match retained trade state, cleanup operations: %v", match.operations)
	}
	if len(active.operations) != 0 || !active.world.IsTradeSessionNative(activeSession) || !match.world.IsTradeSessionNative(adjacentSession) {
		t.Errorf("departure touched another cache slot, active operations: %v", active.operations)
	}
	if len(match.reports) != 2 || !bytes.Equal(match.reports[0], []byte{0xc9, 1}) ||
		!bytes.Equal(match.reports[1], []byte{0xc9, 1}) {
		t.Errorf("peer trade close reports = %x", match.reports)
	}
	runtime.KeepAlive(playerUnit)
	runtime.KeepAlive(peerUnit)
}
