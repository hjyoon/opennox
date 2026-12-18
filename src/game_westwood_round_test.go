package opennox

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/opennox/libs/strman"
	"github.com/opennox/xwis"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestWestwoodRoundReportsServerIDToSelectedGameres(t *testing.T) {
	if isDedicatedServer {
		t.Skip("the dedicated server has no signed-in Westwood lobby")
	}
	for _, tc := range []struct {
		name     string
		mode     noxflags.GameFlag
		id       uint32
		headerID uintptr
	}{
		{"arena", noxflags.GameModeArena, ^uint32(0), 0x666B54},
		{"quest", noxflags.GameModeQuest, 0, 0x688DDC},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			deadline, _ := ctx.Deadline()
			chat := listenWestwoodLadderTest(t, deadline)
			gameres := listenWestwoodLadderTest(t, deadline)
			other := listenWestwoodLadderTest(t, deadline)

			startSeen, sendID := make(chan struct{}), make(chan struct{})
			chatErr := make(chan error, 1)
			go func() {
				peer, err := chat.Accept()
				if err != nil {
					chatErr <- err
					return
				}
				defer peer.Close()
				chatErr <- serveWestwoodRoundTest(ctx, peer, startSeen, sendID, tc.id)
			}()

			hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			t.Cleanup(hub.Close)
			oldAddress, oldServer, oldFlags := discover.LobbyServer, noxServer, noxflags.GetGame()
			oldMode, oldID, oldSlots := legacy.ConnectionMode_43AF70(), getServerSettings().WOLGameID, legacyInputSlotFrames_62EFD8
			oldLobby, oldXWIS := winWestwoodLobby, useXWIS
			pending := memmap.PtrUint32(0x5D4594, 0x62F188-0x5D4594)
			oldPending := *pending
			t.Cleanup(func() {
				discover.LobbyServer, noxServer, legacyInputSlotFrames_62EFD8 = oldAddress, oldServer, oldSlots
				winWestwoodLobby, useXWIS = oldLobby, oldXWIS
				legacy.SetConnectionMode_43AF50(int(oldMode))
				legacy.ApplyWOLGameID_416670(oldID)
				*pending = oldPending
				noxflags.ResetGame()
				noxflags.SetGame(oldFlags)
			})
			discover.LobbyServer = hub.URL
			services := xwis.WestwoodGameServices{Gameres: gameres.Addr().String(), QuestGameres: other.Addr().String()}
			if tc.mode == noxflags.GameModeQuest {
				services.Gameres, services.QuestGameres = services.QuestGameres, services.Gameres
			}
			session := authenticateWestwoodLogin(ctx, xwis.LobbyServer{
				Addr: chat.Addr().String(), GameServices: services,
			}, westwoodProfile{Name: "TestNox", Token: "akMcGcIk"}, 0, westwoodChatOptions{})
			require.NoError(t, session.err)
			defer session.client.Close()
			world := server.NewHigh(nil, nil, strman.New())
			defer world.Close()
			s := &Server{Server: world}
			s.Announce = true
			s.SetServerPort(18590)
			noxServer = s
			winWestwoodLobby = &westwoodLobbyScreen{client: session.client, gameServices: session.gameServices}
			useXWIS = true
			legacy.SetConnectionMode_43AF50(0)
			noxflags.ResetGame()
			noxflags.SetGame(noxflags.GameHost | noxflags.GameOnline | tc.mode)
			s.maybeRegisterGameOnline()
			defer s.maybeStopRegister()
			require.NotNil(t, s.srvReg.srv)
			legacy.ApplyWOLGameID_416670(17)
			legacy.RequestWOLMapStart_41D650(1)
			require.Zero(t, *pending)
			legacy.RequestWOLMapStart_41D650(0)
			s.updateWOLMapTransitionState_4D29CF()
			select {
			case <-startSeen:
			case err := <-chatErr:
				t.Fatalf("chat ended before STARTG: %v", err)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			s.receiveWestwoodRoundStart_40C670()
			require.True(t, s.srvReg.westwood.pending)
			require.True(t, s.srvReg.westwood.statsAwaitingID)
			require.Equal(t, uint32(17), getServerSettings().WOLGameID)
			require.False(t, legacy.WOLGameStatsEnabled())
			close(sendID)
			for s.srvReg.westwood.pending && ctx.Err() == nil {
				s.receiveWestwoodRoundStart_40C670()
				time.Sleep(time.Millisecond)
			}
			require.False(t, s.srvReg.westwood.pending, "did not receive STARTG")
			require.Zero(t, *pending)
			require.Equal(t, tc.id, getServerSettings().WOLGameID)
			require.Equal(t, tc.id, memmap.Uint32(0x5D4594, tc.headerID-0x5D4594))
			require.Equal(t, uint32(xwis.NoxProductSKU), memmap.Uint32(0x5D4594, tc.headerID+4-0x5D4594))
			if tc.mode == noxflags.GameModeQuest {
				finishOutgoingWOLQuestMapStats_4D28D0()
			}
			report, err := gameres.AcceptTCP()
			require.NoError(t, err)
			defer report.Close()
			require.NoError(t, report.SetReadDeadline(deadline))
			packet, err := io.ReadAll(report)
			require.NoError(t, err)
			require.Greater(t, len(packet), 12)
			require.Equal(t, len(packet), int(binary.BigEndian.Uint16(packet[:2])))
			require.Equal(t, uint16(20), binary.BigEndian.Uint16(packet[8:10]))
			s.maybeStopRegister()
			require.NoError(t, <-chatErr)
			require.Zero(t, getServerSettings().WOLGameID)
			require.False(t, legacy.WOLGameStatsEnabled())
		})
	}
}

func serveWestwoodRoundTest(ctx context.Context, peer net.Conn, startSeen chan<- struct{}, sendID <-chan struct{}, id uint32) error {
	deadline, _ := ctx.Deadline()
	if err := peer.SetDeadline(deadline); err != nil {
		return err
	}
	reader := bufio.NewReader(peer)
	for range 5 {
		if _, err := reader.ReadString('\n'); err != nil {
			return err
		}
	}
	for _, step := range []struct{ command, response string }{
		{"", ":wol 422 TestNox :MOTD missing\r\n"},
		{"SETOPT ", ""},
		{"JOINGAME #TestNox's_game ", ":TestNox!relay@localhost JOINGAME 1 32 37 3 1 1 13893824 :#TestNox's_game\r\n"},
		{"TOPIC #TestNox's_game :g", ""},
		{"NAMES #TestNox's_game\r\n", ":wol 353 TestNox = #TestNox's_game :@TestNox\r\n:wol 366 TestNox #TestNox's_game :End of NAMES\r\n"},
		{"TOPIC #TestNox's_game :G", ""},
		{"STARTG #TestNox's_game TestNox\r\n", ":wol STARTG #another_game :TestNox 192.0.2.10 :5\r\n"},
	} {
		if step.command != "" {
			line, err := reader.ReadString('\n')
			if err != nil {
				return err
			}
			if !strings.HasPrefix(line, step.command) {
				return fmt.Errorf("got %q, want %q", line, step.command)
			}
		}
		if _, err := io.WriteString(peer, step.response); err != nil {
			return err
		}
	}
	close(startSeen)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-sendID:
	}
	if _, err := fmt.Fprintf(peer, ":wol STARTG #TestNox's_game :TestNox 192.0.2.10 :%d\r\n", id); err != nil {
		return err
	}
	line, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	if line != "PART #TestNox's_game\r\n" {
		return fmt.Errorf("got %q when leaving the room", line)
	}
	return nil
}
