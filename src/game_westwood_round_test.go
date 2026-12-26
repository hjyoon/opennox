package opennox

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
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

func checkWestwoodListingRepliesAgainstGAMEEXE(t *testing.T, account *xwis.Client) {
	t.Helper()
	var fixture struct {
		SHA256  string `json:"game_exe_sha256"`
		Replies []struct {
			Before, Status, After uint32
			ReplyID               uint32 `json:"reply_id"`
			IDAfter               uint32 `json:"id_after"`
		}
	}
	data, err := os.ReadFile("legacy/testdata/wol_game_settings_metadata_original.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &fixture))
	require.Equal(t, "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a", fixture.SHA256)
	require.Len(t, fixture.Replies, 45)

	oldPending, oldID := legacy.WOLGameListingUpdatePending_416650(), getServerSettings().WOLGameID
	t.Cleanup(func() {
		legacy.ApplyWOLGameID_416670(oldID)
		legacy.SetWOLGameListingUpdatePending_62F188(int32(oldPending))
	})
	for _, tc := range fixture.Replies {
		legacy.ApplyWOLGameID_416670(0x2468ace1)
		legacy.SetWOLGameListingUpdatePending_62F188(int32(tc.Before))
		reply := discover.WestwoodRoundStartResult{ID: tc.ReplyID}
		if tc.Status != 0 {
			reply.Err = errors.New("test relay rejected STARTG")
		}
		result := make(chan discover.WestwoodRoundStartResult, 1)
		result <- reply
		s := &Server{srvReg: srvReg{westwood: westwoodMatch{account: account, pending: tc.Before != 0, reply: result}}}
		s.receiveWestwoodRoundStart_40C670()
		if pending, id := uint32(legacy.WOLGameListingUpdatePending_416650()), getServerSettings().WOLGameID; pending != tc.After || id != tc.IDAfter {
			t.Fatalf("reply %#x/%#x with pending %#x produced %#x and ID %#x; original %#x and %#x",
				tc.Status, tc.ReplyID, tc.Before, pending, id, tc.After, tc.IDAfter)
		}
		require.Nil(t, s.srvReg.westwood.reply)
		require.Equal(t, tc.After != 0, s.srvReg.westwood.pending)
		require.Equal(t, tc.Status == 0, s.srvReg.westwood.confirmedID)
	}
}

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
			lookupStarted, allowLookup := holdWestwoodGameresLookup(t)
			t.Cleanup(legacy.CancelWOLGameresUpload)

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
			oldPending := legacy.WOLGameListingUpdatePending_416650()
			t.Cleanup(func() {
				discover.LobbyServer, noxServer, legacyInputSlotFrames_62EFD8 = oldAddress, oldServer, oldSlots
				winWestwoodLobby, useXWIS = oldLobby, oldXWIS
				legacy.SetConnectionMode_43AF50(int(oldMode))
				legacy.ApplyWOLGameID_416670(oldID)
				legacy.SetWOLGameListingUpdatePending_62F188(int32(oldPending))
				noxflags.ResetGame()
				noxflags.SetGame(oldFlags)
			})
			discover.LobbyServer = hub.URL
			resultsAddress := fmt.Sprintf("%s:%d", testWestwoodGameresHost, gameres.Addr().(*net.TCPAddr).Port)
			services := xwis.WestwoodGameServices{Gameres: resultsAddress, QuestGameres: other.Addr().String()}
			if tc.mode == noxflags.GameModeQuest {
				services.Gameres, services.QuestGameres = services.QuestGameres, services.Gameres
			}
			session := authenticateWestwoodLogin(ctx, xwis.LobbyServer{
				Addr: chat.Addr().String(), GameServices: services,
			}, westwoodProfile{Name: "TestNox", Token: "akMcGcIk"}, 0, westwoodChatOptions{})
			require.NoError(t, session.err)
			defer session.client.Close()
			if tc.mode == noxflags.GameModeArena {
				t.Run("original listing replies", func(t *testing.T) {
					checkWestwoodListingRepliesAgainstGAMEEXE(t, session.client)
				})
			}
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
			require.Zero(t, legacy.WOLGameListingUpdatePending_416650())
			legacy.RequestWOLMapStart_41D650(0)
			require.Equal(t, 1, legacy.WOLGameListingUpdatePending_416650())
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
			require.Zero(t, legacy.WOLGameListingUpdatePending_416650())
			require.Equal(t, tc.id, getServerSettings().WOLGameID)
			require.Equal(t, tc.id, memmap.Uint32(0x5D4594, tc.headerID-0x5D4594))
			require.Equal(t, uint32(xwis.NoxProductSKU), memmap.Uint32(0x5D4594, tc.headerID+4-0x5D4594))
			if tc.mode == noxflags.GameModeQuest {
				s.finishOutgoingWOLQuestMapStats_4D28D0()
			}
			select {
			case <-lookupStarted:
			case <-ctx.Done():
				t.Fatal("Gameres upload did not start")
			}
			s.maybeStopRegister()
			allowLookup()
			var report *net.TCPConn
			for report == nil && ctx.Err() == nil {
				legacy.PumpWOLNetUtil_40DF90()
				require.NoError(t, gameres.SetDeadline(time.Now().Add(5*time.Millisecond)))
				var acceptErr error
				report, acceptErr = gameres.AcceptTCP()
				if !errors.Is(acceptErr, os.ErrDeadlineExceeded) {
					require.NoError(t, acceptErr)
				}
			}
			require.NotNil(t, report, "Gameres connection was never established")
			defer report.Close()
			legacy.PumpWOLNetUtil_40DF90()
			require.NoError(t, report.SetReadDeadline(deadline))
			packet, err := io.ReadAll(report)
			require.NoError(t, err)
			require.Greater(t, len(packet), 12)
			require.Equal(t, len(packet), int(binary.BigEndian.Uint16(packet[:2])))
			require.Equal(t, uint16(20), binary.BigEndian.Uint16(packet[8:10]))
			require.NoError(t, <-chatErr)
			require.Zero(t, getServerSettings().WOLGameID)
			require.False(t, legacy.WOLGameStatsEnabled())
		})
	}
}

const testWestwoodGameresHost = "nox-gameres.invalid."

// Hold DNS in memory so the host can leave its IRC channel while the
// Gameres socket is still opening. Nothing in this lookup leaves the test.
func holdWestwoodGameresLookup(t *testing.T) (<-chan struct{}, func()) {
	t.Helper()
	started, proceed := make(chan struct{}), make(chan struct{})
	signalStarted := sync.OnceFunc(func() { close(started) })
	allowLookup := sync.OnceFunc(func() { close(proceed) })
	oldResolver := net.DefaultResolver
	t.Cleanup(func() {
		allowLookup()
		net.DefaultResolver = oldResolver
	})
	net.DefaultResolver = &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		client, peer := net.Pipe()
		go func() {
			defer peer.Close()
			// A net.Pipe is a stream, so the resolver prefixes the query with its length.
			var prefix [2]byte
			if _, err := io.ReadFull(peer, prefix[:]); err != nil {
				return
			}
			query := make([]byte, binary.BigEndian.Uint16(prefix[:]))
			question := []byte("\x0bnox-gameres\x07invalid\x00\x00\x01\x00\x01")
			if _, err := io.ReadFull(peer, query); err != nil || len(query) < 12 || !bytes.HasPrefix(query[12:], question) {
				return
			}
			signalStarted()
			select {
			case <-proceed:
			case <-ctx.Done():
				return
			}
			// Copy the transaction ID and return one IPv4 answer for the question.
			reply := append(query[:2:2], 0x81, 0x80, 0, 1, 0, 1, 0, 0, 0, 0)
			reply = append(reply, question...)
			reply = append(reply, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 0, 0, 4, 127, 0, 0, 1)
			binary.BigEndian.PutUint16(prefix[:], uint16(len(reply)))
			_, _ = peer.Write(append(prefix[:], reply...))
		}()
		return client, nil
	}}
	return started, allowLookup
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
