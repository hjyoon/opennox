package opennox

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/opennox/libs/maps"
	netmapsend "github.com/opennox/libs/noxnet/mapsend"
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
)

// These exercise the production packet switch and downloader without a socket,
// renderer, OS window, stock assets, or personal configuration.
func callMapPacketR298(t *testing.T, c *Client, packet []byte) (n int) {
	t.Helper()
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("map packet len=%d cap=%d panicked: %v", len(packet), cap(packet), p)
		}
	}()
	timestamps := clientDatagramTimestamps48EA70{0xaabbccdd, 0xeeff, true}
	previousTimestamps := timestamps
	n = c.decodeClientPacket_48EA70(0, netmsg.MSG_MAP_SEND_PACKET, packet, &timestamps)
	if timestamps != previousTimestamps {
		t.Fatal("map packet changed frame state")
	}
	return n
}

func mapPacketR298(t *testing.T, block uint16, payload, trailing []byte) []byte {
	t.Helper()
	p := netmapsend.MsgMapSendPacket{Unk: 0x93, Block: block, Data: payload}
	packet := make([]byte, 1+p.EncodeSize()+len(trailing))
	packet[0] = byte(p.NetOp())
	n, err := p.Encode(packet[1:])
	if err != nil || n != p.EncodeSize() {
		t.Fatalf("production map packet encoder: n=%d err=%v", n, err)
	}
	copy(packet[1+n:], trailing)
	return packet
}

func mapDownloadClientR298(t *testing.T, total uint) (*Client, string, *int) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "fixture", "fixture.nxz")
	download := maps.NewNativeDownloader(dir)
	if err := download.Start(path, total); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(download.Reset)
	c := &Client{Client: &client.Client{}}
	c.mapsend.udpReceiver = download
	c.mapsend.downloadInProgress_5B1510 = true
	acks := new(int)
	c.mapsend.callbacks.sendReceivedMap = func() int { *acks++; return 1 }
	return c, path, acks
}

func TestMapSendPacketBoundaryR298(t *testing.T) {
	for _, tc := range []struct {
		name     string
		size     int
		declared uint16
		spare    int
	}{
		{name: "truncated_payload", size: 6, declared: 1},
		{name: "truncated_stock_chunk", size: 517, declared: 512},
		{name: "spare_capacity_is_not_datagram_data", size: 6, declared: 8, spare: 32},
		{name: "wrapped_end", size: 6, declared: 65535},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backing := bytes.Repeat([]byte{0xac}, tc.size+tc.spare)
			packet := backing[:tc.size]
			packet[0] = byte(netmsg.MSG_MAP_SEND_PACKET)
			binary.LittleEndian.PutUint16(packet[2:4], 0xffff)
			binary.LittleEndian.PutUint16(packet[4:6], tc.declared)
			before := append([]byte(nil), backing...)
			c := &Client{Client: &client.Client{}}
			c.mapsend.downloadInProgress_5B1510, c.mapsend.canLoadDownloadedMap_5B1514 = true, true
			state := c.mapsend
			if got := callMapPacketR298(t, c, packet); got != -1 {
				t.Fatalf("truncated packet consumed %d bytes, want -1", got)
			}
			if !reflect.DeepEqual(c.mapsend, state) || !bytes.Equal(backing, before) {
				t.Fatal("rejected packet touched downloader or input backing")
			}
		})
	}
	for size := 0; size < 6; size++ {
		t.Run(fmt.Sprintf("short_header_%d", size), func(t *testing.T) {
			packet := make([]byte, size)
			if size != 0 {
				packet[0] = byte(netmsg.MSG_MAP_SEND_PACKET)
			}
			want := -1
			if size == 0 {
				want = 0
			} // Existing empty packet switch contract.
			c := &Client{Client: &client.Client{}}
			if got := callMapPacketR298(t, c, packet); got != want {
				t.Fatalf("short header consumed %d bytes, want %d", got, want)
			}
		})
	}
}

func TestMapSendPacketAllTruncatedLengthsR298(t *testing.T) {
	packet := []byte{byte(netmsg.MSG_MAP_SEND_PACKET), 0x93, 1, 0, 0, 0}
	c := &Client{Client: &client.Client{}}
	for declared := 1; declared <= 65535; declared++ {
		binary.LittleEndian.PutUint16(packet[4:6], uint16(declared))
		if got := callMapPacketR298(t, c, packet); got != -1 {
			t.Fatalf("declared=%d returned %d, want -1", declared, got)
		}
	}
}

func TestMapSendPacketValidPayloadsR298(t *testing.T) {
	for _, size := range []int{0, 1, 511, 512, 513, 65529, 65530, 65535} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			payload := make([]byte, size)
			for i := range payload {
				payload[i] = byte(i*31 + 17)
			}
			packet := mapPacketR298(t, 1, payload, []byte{0xfa, 0xfb, 0xfc})
			before := append([]byte(nil), packet...)
			total := size
			if total == 0 {
				total = 1
			}
			c, path, acks := mapDownloadClientR298(t, uint(total))
			if got := callMapPacketR298(t, c, packet); got != 6+size {
				t.Fatalf("consumed=%d, want %d without trailing bytes", got, 6+size)
			}
			got, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(got, payload) || !bytes.Equal(packet, before) {
				t.Fatalf("actual download bytes/input changed: got=%d want=%d err=%v", len(got), size, err)
			}
			if size == 0 {
				if *acks != 0 || !c.mapsend.downloadInProgress_5B1510 || c.mapsend.canLoadDownloadedMap_5B1514 {
					t.Fatal("zero payload changed transfer state")
				}
			} else if *acks != 1 || c.mapsend.downloadInProgress_5B1510 || !c.mapsend.canLoadDownloadedMap_5B1514 {
				t.Fatal("complete map did not reach exactly one existing received-map callback")
			}
		})
	}
}

func TestMapSendPacketReorderedTransferR298(t *testing.T) {
	c, path, acks := mapDownloadClientR298(t, 6)
	for _, part := range []struct {
		block uint16
		data  string
	}{{2, "def"}, {1, "abc"}} {
		packet := mapPacketR298(t, part.block, []byte(part.data), []byte{0xff})
		if got := callMapPacketR298(t, c, packet); got != 9 {
			t.Fatalf("block=%d consumed=%d", part.block, got)
		}
		if part.block == 2 && (*acks != 0 || !c.mapsend.downloadInProgress_5B1510) {
			t.Fatal("out-of-order block finished early")
		}
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "abcdef" || *acks != 1 || c.mapsend.downloadInProgress_5B1510 || !c.mapsend.canLoadDownloadedMap_5B1514 {
		t.Fatalf("reordered transfer got=%q acks=%d err=%v", got, *acks, err)
	}
}

func TestMapSendPacketDrainsEveryContiguousBlock4AB88E(t *testing.T) {
	// GAME.EXE scans the pending list once. In order 3,2,1 it leaves
	// block 3 waiting forever unless another packet arrives.
	const contents = "abcdefghij"
	ends := [...]int{0, 1, 3, 6, 10}
	check := func(t *testing.T, order []int) {
		total := ends[len(order)]
		c, path, acks := mapDownloadClientR298(t, uint(total))
		var seen [5]bool
		prefix := 0
		for _, block := range order {
			data := []byte(contents[ends[block-1]:ends[block]])
			packet := mapPacketR298(t, uint16(block), data, nil)
			if n := callMapPacketR298(t, c, packet); n != len(packet) {
				t.Fatalf("block %d consumed %d of %d bytes", block, n, len(packet))
			}
			seen[block] = true
			for prefix < len(order) && seen[prefix+1] {
				prefix++
			}
			if prefix < len(order) {
				written, size := c.mapsend.udpReceiver.ProgressBytes()
				if written != uint(ends[prefix]) || size != uint(total) || *acks != 0 || !c.mapsend.Downloading() {
					t.Fatalf("after block %d: progress %d/%d, expected %d/%d, acks %d", block, written, size, ends[prefix], total, *acks)
				}
			}
		}
		got, err := os.ReadFile(path)
		if err != nil || string(got) != contents[:total] || *acks != 1 || c.mapsend.Downloading() || !c.mapsend.canLoadDownloadedMap_5B1514 {
			t.Fatalf("final archive %q, acks %d, error %v", got, *acks, err)
		}
	}
	var permute func([]int, int)
	permute = func(order []int, start int) {
		if start == len(order) {
			t.Run(fmt.Sprint(order), func(t *testing.T) { check(t, order) })
			return
		}
		for i := start; i < len(order); i++ {
			order[start], order[i] = order[i], order[start]
			permute(order, start+1)
			order[start], order[i] = order[i], order[start]
		}
	}
	permute([]int{1, 2, 3}, 0)
	permute([]int{1, 2, 3, 4}, 0)
}

func TestMapSendPacketAfterCompletion4929F6(t *testing.T) {
	c, path, acknowledgments := mapDownloadClientR298(t, 3)
	if got := callMapPacketR298(t, c, mapPacketR298(t, 1, []byte("map"), nil)); got != 9 || *acknowledgments != 1 {
		t.Fatalf("completed transfer consumed %d bytes with %d acknowledgments", got, *acknowledgments)
	}
	if got := callMapPacketR298(t, c, mapPacketR298(t, 1, []byte("late"), nil)); got != 10 {
		t.Fatalf("late block consumed %d bytes, want 10", got)
	}
	if progress := c.mapsend.udpReceiver.Progress(); !math.IsNaN(progress) {
		t.Fatalf("late block changed the closed receiver's byte counters, progress=%v", progress)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "map" || *acknowledgments != 1 || c.mapsend.Downloading() {
		t.Fatalf("late block changed transfer state: file=%q acks=%d err=%v", data, *acknowledgments, err)
	}
}

func TestMapSendPacketRereadsLengthAfterReceivedNotice492A10(t *testing.T) {
	for _, tc := range []struct {
		name        string
		replacement uint16
		want        int
	}{
		{"shorter length", 2, 8},
		{"longer length within datagram", 5, 11},
		{"length outside datagram", 9, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, path, acknowledgments := mapDownloadClientR298(t, 3)
			packet := mapPacketR298(t, 1, []byte("map"), []byte{0xea, 0xfb, 0xfc})
			c.mapsend.callbacks.sendReceivedMap = func() int {
				*acknowledgments++
				binary.LittleEndian.PutUint16(packet[4:6], tc.replacement)
				return 1
			}
			if got := callMapPacketR298(t, c, packet); got != tc.want {
				t.Errorf("consumed %d bytes, want %d", got, tc.want)
			}
			contents, err := os.ReadFile(path)
			if err != nil || string(contents) != "map" || *acknowledgments != 1 || c.mapsend.Downloading() || !c.mapsend.canLoadDownloadedMap_5B1514 {
				t.Fatalf("file=%q acknowledgments=%d downloading=%v err=%v", contents, *acknowledgments, c.mapsend.Downloading(), err)
			}
		})
	}
}

func TestMapDownloadProgressDisplaysOriginalPercentages4AB955(t *testing.T) {
	c, _, acknowledgments := mapDownloadClientR298(t, 100)
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	dialog := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 40, nil)
	var percentages []int
	progress := g.NewWindowRaw(dialog, gui.StatusEnabled, 0, 0, 100, 10, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if uint32(event.EventCode()) == mapDownloadProgressMessage {
			percent, _ := event.EventArgsC()
			percentages = append(percentages, int(percent))
		}
		return nil
	})
	progress.SetID(mapDownloadProgressControlID)
	c.mapsend.progressDialog_748288 = dialog
	for i, size := range []int{53, 22, 25} {
		packet := mapPacketR298(t, uint16(i+1), bytes.Repeat([]byte{'A'}, size), nil)
		if got := callMapPacketR298(t, c, packet); got != len(packet) {
			t.Fatalf("packet %d consumed %d of %d bytes", i+1, got, len(packet))
		}
	}
	if !slices.Equal(percentages, []int{52, 75, 100}) || *acknowledgments != 1 {
		t.Fatalf("progress %v with %d acknowledgments, want [52 75 100] with one acknowledgment", percentages, *acknowledgments)
	}
}

func TestUseMapFixedWidthAnnouncement491A0C(t *testing.T) {
	const acceptedFrame = 0x90000000
	c := &Client{Client: &client.Client{}}
	c.setMapChangeFrame_6F9838(acceptedFrame)
	packet := [42]byte{byte(netmsg.MSG_USE_MAP)}
	copy(packet[1:33], bytes.Repeat([]byte{'A'}, 32))
	binary.LittleEndian.PutUint32(packet[33:37], 0x12cd12cd)
	binary.LittleEndian.PutUint32(packet[37:41], acceptedFrame)
	packet[41] = byte(netmsg.MSG_KEEP_ALIVE)
	encoded := mapAnnouncementPacket_4DEE00(string(packet[1:33]), 0x12cd12cd, acceptedFrame)
	if !bytes.Equal(encoded[:], packet[:41]) {
		t.Fatalf("full-width announcement differs from the original wire fields: %x", encoded)
	}
	timestamps := clientDatagramTimestamps48EA70{}
	for size := 1; size < 41; size++ {
		if got := c.decodeClientPacket_48EA70(0, netmsg.MSG_USE_MAP, packet[:size], &timestamps); got != -1 {
			t.Fatalf("truncated announcement of %d bytes consumed %d bytes", size, got)
		}
	}
	if got := c.decodeClientPacket_48EA70(0, netmsg.MSG_USE_MAP, packet[:], &timestamps); got != 41 {
		t.Fatalf("equal-frame announcement consumed %d bytes, want 41", got)
	}
	if got := c.mapChangeFrame_6F9838(); got != acceptedFrame {
		t.Fatalf("ignored announcement changed map frame to %#08x", got)
	}
}
