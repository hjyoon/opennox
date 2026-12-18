package legacy

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type wolLadderTestServer struct {
	Server
	world *server.Server
}

func (s wolLadderTestServer) S() *server.Server { return s.world }

func TestWOLLadderListPublishesOriginalRanks(t *testing.T) {
	relay, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer relay.Close()
	if err := relay.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	var reply = []string{
		"TIMESTAMP 123456\nTOTAL 42\n1 ALICE 57 3 2 16 50\n",
		"TIMESTAMP 123457\nTOTAL 42\nNOTFOUND\n18 LAST 1 2 3 4 5\n",
		"TIMESTAMP 123458\nTOTAL 42\n99 ALICE 0 0 0 0 0\n",
	}
	requests := make(chan []string, 1)
	relayError := make(chan error, 1)
	go func() {
		var queries []string
		for _, response := range reply {
			conn, err := relay.Accept()
			if err != nil {
				relayError <- err
				return
			}
			request, err := exchangeTestWOLLadderQuery(conn, response)
			conn.Close()
			if err != nil {
				relayError <- err
				return
			}
			queries = append(queries, request)
		}
		requests <- queries
	}()

	world := server.NewHigh(nil, nil, strman.New())
	defer world.Close()
	oldServer, oldHead, oldState := GetServer, wolServiceList_656EAC, WOLStateWord_655408()
	sku := memmap.PtrUint32(0x587000, wolProductSKUOffset_595AA8)
	oldSKU := *sku
	defer func() {
		CancelWOLLadderRequests()
		GetServer, wolServiceList_656EAC = oldServer, oldHead
		*sku = oldSKU
		SetWOLStateWord_655408(oldState)
	}()
	GetServer = func() Server { return wolLadderTestServer{world: world} }
	*sku = 9472
	SetWOLStateWord_655408(8)
	wolServiceList_656EAC = &wolServiceEntry{}
	copy(wolServiceList_656EAC.Kind[:], "LAD")
	copy(wolServiceList_656EAC.Args[:], fmt.Sprintf("ladder;127.0.0.1;%d", relay.Addr().(*net.TCPAddr).Port))

	slots := world.Players.ListSlots()
	var firstBatch []string
	for i := 0; i < 28; i++ {
		player := slots[i]
		player.Active, player.PlayerInd = 1, byte(i)
		name := fmt.Sprintf("user%02d", i)
		switch i {
		case 0, 2:
			name = "alice"
		case 27:
			name = "last"
		}
		player.SetWOLLoginName(name)
		if i < 25 {
			firstBatch = append(firstBatch, name)
		}
	}
	slots[2].SetWOLLoginName("AlIce")
	slots[25].WOLLadderRankWord = 320

	RequestWOLPlayerLadders_41D6C0()
	if wolLadderRequests.active != nil || len(wolLadderRequests.pending) != 2 {
		t.Fatal("the first ladder request started before NetUtil ran")
	}
	PumpWOLLadder_40DF90()
	if len(wolLadderRequests.pending) != 1 {
		t.Fatal("NetUtil did not start the first queued ladder request")
	}
	deadline := time.Now().Add(5 * time.Second)
	for wolLadderRequests.active != nil && time.Now().Before(deadline) {
		PumpWOLLadder_40DF90()
		time.Sleep(time.Millisecond)
	}
	if wolLadderRequests.active != nil || len(wolLadderRequests.pending) != 1 || slots[0].WOLLadderRankWord != 1 {
		t.Fatal("finishing the first ladder request did not leave the second for the next pump")
	}
	waitForWOLLadderTestRequests(t)
	if slots[0].WOLLadderRankWord != 1 || slots[2].WOLLadderRankWord != 1 || slots[27].WOLLadderRankWord != 18 || slots[25].WOLLadderRankWord != 320 {
		t.Fatal("ladder results did not update the matching active accounts in both batches")
	}
	SetWOLStateWord_655408(7)
	if !RequestWOLPlayerLadder_41D670("AlICE") {
		t.Fatal("single lookup was unavailable")
	}
	waitForWOLLadderTestRequests(t)
	if slots[0].WOLLadderRankWord != 1 {
		t.Fatal("a ladder response affected the roster outside WOL state 8")
	}

	wire := []string{
		"LISTSEARCH 9472 -1 0 0 0 :" + strings.Join(firstBatch, ":") + ":\n\n",
		"LISTSEARCH 9472 -1 0 0 0 :user26:last:\n\n",
		"LISTSEARCH 9472 -1 0 0 0 :alice:\n\n",
	}
	select {
	case got := <-requests:
		if !slices.Equal(got, wire) {
			t.Fatalf("ladder wire requests were %q, want %q", got, wire)
		}
	case err := <-relayError:
		t.Fatal(err)
	case <-time.After(time.Second):
		t.Fatal("the loopback ladder service received no requests")
	}
}

func exchangeTestWOLLadderQuery(conn net.Conn, reply string) (string, error) {
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return "", err
	}
	reader := bufio.NewReader(conn)
	header, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	end, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	_, err = io.WriteString(conn, reply)
	return header + end, err
}

func waitForWOLLadderTestRequests(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for wolLadderRequests.active != nil || len(wolLadderRequests.pending) != 0 {
		if time.Now().After(deadline) {
			t.Fatal("ladder requests did not complete")
		}
		PumpWOLLadder_40DF90()
		time.Sleep(time.Millisecond)
	}
}

func TestWOLLadderPumpWaitsForEOFAndPreservesShortWrites(t *testing.T) {
	now := time.Now()
	const request = "LISTSEARCH 9472 -1 0 0 0 :alice:\n\n"
	socket := &testLadderSocket{incoming: []byte("TIMESTAMP 12\nTOTAL 1\n7 Al")}
	req := &wolLadderRequest{
		wolNetUtilConnection: wolNetUtilConnection{socket: socket},
		deadline:             now.Add(wolLadderTimeout),
		outgoing:             []byte(request),
	}
	req.connect()
	if req.advance(now) || socket.connects != 2 || len(socket.sent) != 0 {
		t.Fatal("NetUtil did not wait for the socket to connect")
	}
	now = now.Add(wolNetUtilConnectInterval)
	socket.connectsImmediately, socket.budget = true, 5
	if req.advance(now) || string(socket.sent) != request[:5] {
		t.Fatal("NetUtil did not send the accepted prefix in the connecting update")
	}
	if req.advance(now) || string(socket.sent) != request[:5] {
		t.Fatal("NetUtil did not retain the request while writes were blocked")
	}
	if len(socket.incoming) == 0 {
		t.Fatal("NetUtil began to read before sending the whole request")
	}
	socket.budget = len(request)
	if req.advance(now) || string(socket.sent) != request || len(socket.incoming) != 0 || len(req.ranks) != 0 {
		t.Fatal("NetUtil did not finish the request and read the available reply in the same update")
	}
	socket.incoming = []byte("ice 1 2 3 4 5\n")
	if req.advance(now) || len(req.ranks) != 0 {
		t.Fatal("NetUtil published ranks before EOF")
	}
	socket.ended = true
	if !req.advance(now) || !slices.Equal(req.ranks, []wolLadderRank{{login: "Alice", rank: 7}}) {
		t.Fatalf("NetUtil delivered %v after a complete reply", req.ranks)
	}
}

func TestWOLLadderReplyLineBounds(t *testing.T) {
	const headers = "TIMESTAMP 12\nTOTAL 1\n"
	const record = "7 Al\x00ice 1 2 3 4 5\n"
	wantAlice := []wolLadderRank{{login: "Alice", rank: 7}}
	for _, tc := range []struct {
		name    string
		wire    string
		ranks   []wolLadderRank
		success bool
	}{
		{"254-byte header", strings.Repeat("h", 254) + "\nTOTAL 1\n" + record, wantAlice, true},
		{"255-byte header", strings.Repeat("h", 255) + "\nTOTAL 1\n" + record, nil, false},
		{"oversized record", headers + record + strings.Repeat("x", 255) + "\n8 Bob 1 2 3 4 5\n", wantAlice, true},
		{"unterminated reply", headers + record + "\x00", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var reply wolLadderReply
			// Exercise the line limit and NUL handling across reads.
			for offset := 0; offset < len(tc.wire); offset += 7 {
				reply.add([]byte(tc.wire[offset:min(offset+7, len(tc.wire))]))
			}
			ranks, success := reply.finish()
			if success != tc.success || !slices.Equal(ranks, tc.ranks) {
				t.Fatalf("ranks %v, success %t; want %v, %t", ranks, success, tc.ranks, tc.success)
			}
		})
	}
}

type testLadderSocket struct {
	testGameresSocket
	incoming []byte
	ended    bool
}

func (s *testLadderSocket) read(buffer []byte) (int, error) {
	if len(s.incoming) == 0 && s.ended {
		return 0, io.EOF
	}
	n := copy(buffer, s.incoming)
	s.incoming = s.incoming[n:]
	return n, nil
}
