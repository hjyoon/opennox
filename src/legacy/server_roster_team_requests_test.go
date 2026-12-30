package legacy

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/strman"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

func TestServerRosterTeamRequests419900And419960(t *testing.T) {
	world := server.NewHigh(nil, nil, strman.New())
	world.NetList.Init()
	oldServer, oldGame := GetServer, noxflags.GetGame()
	t.Cleanup(func() {
		world.NetList.Free()
		world.Close()
		GetServer = oldServer
		noxflags.ResetGame()
		noxflags.SetGame(oldGame)
	})
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	GetServer = func() Server { return &clientStringsTestServer{game: world} }
	team := &server.Team{IDVal: 3}
	other := &server.ObjectTeam{ID: 1}
	for _, request := range []struct {
		name      string
		send      func(*server.Team, *server.ObjectTeam, uint16) int
		operation byte
	}{
		{"join", requestRosterTeamJoin_419900, 10},
		{"transfer", requestRosterTeamTransfer_419960, 11},
	} {
		t.Run(request.name, func(t *testing.T) {
			if got := request.send(team, other, 0xcdef); got != 1 {
				t.Fatalf("request returned %d", got)
			}
			want := []byte{0xc4, request.operation, 3, 0, 0, 0, 0xef, 0xcd, 0, 0}
			if got := world.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0); !bytes.Equal(got, want) {
				t.Fatalf("request queued % x, want % x", got, want)
			}
			world.NetList.ResetByInd(server.HostPlayerIndex, netlist.Kind0)
			same := &server.ObjectTeam{ID: team.ID()}
			if got := request.send(team, same, 0xcdef); got != int(team.ID()) {
				t.Errorf("current team returned %d", got)
			}
			if got := request.send(team, nil, 0xcdef); got != 0 {
				t.Errorf("missing membership returned %d", got)
			}
			if got := request.send(nil, other, 0xcdef); got != 0 {
				t.Errorf("missing team returned %d", got)
			}
			if got := world.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0); len(got) != 0 {
				t.Errorf("request queued % x for unchanged or missing membership", got)
			}
		})
	}
}
