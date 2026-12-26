package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func newDepartureWallTestMatch(t *testing.T) *Server {
	t.Helper()
	s := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(s.Server.Close)
	t.Cleanup(s.ownedImportantPackets.ReleaseOwned)
	s.ExtServer = s
	s.SetTickRate(30)
	s.ConnectionMode_59C56C = 2
	s.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int { return 1 }
	if !s.Objs.Init(2) {
		t.Fatal("initialize match objects")
	}
	return s
}

func addDepartureWallTestPlayer(t *testing.T, s *Server, index ntype.PlayerInd) *server.Player {
	t.Helper()
	p := s.Players.ResetInd(index)
	unit := s.Objs.NewObject(&server.ObjectType{})
	if unit == nil {
		t.Fatal("allocate player unit")
	}
	unit.ObjClass = object.ClassPlayer
	unit.NetCode = 0x1200 | uint32(index)
	unit.UpdateData = unsafe.Pointer(&server.PlayerUpdateData{Player: p})
	p.PlayerUnit = unit
	return p
}

func TestPlayerDepartureClearsItsMatchMagicWallRecipient4DE83C(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	oldServer := noxServer
	t.Cleanup(func() { noxServer = oldServer })
	active := newDepartureWallTestMatch(t)
	match := newDepartureWallTestMatch(t)
	noxServer = active
	active.GameFlags.Flags_5D53A4 = noxflags.GameClient | noxflags.GameModeArena
	match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()

	const initial = 0xabcdef12
	otherWall := &server.MagicWall{ReplicatedPlayers: initial}
	matchWall := &server.MagicWall{ReplicatedPlayers: 0xffffffff}
	active.spells.walls.activeMagicWalls_75396C = otherWall
	match.spells.walls.activeMagicWalls_75396C = matchWall
	const slot = 18
	player := addDepartureWallTestPlayer(t, match, slot)
	legacy.ReleaseDisconnectedPlayerInWorld_4DE7C0(match, match.ImportantPackets(), slot)
	if player.IsActive() {
		t.Error("the server-side slot stayed active because the application owns a client")
	}
	if got, want := matchWall.ReplicatedPlayers, uint32(0xffffffff&^(1<<slot)); got != want {
		t.Errorf("leaving match mask %#x, want %#x", got, want)
	}
	if otherWall.ReplicatedPlayers != initial {
		t.Errorf("active match mask changed to %#x", otherWall.ReplicatedPlayers)
	}
}
