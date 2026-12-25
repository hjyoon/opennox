package opennox

import (
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMapAnnouncementUsesTheReceivingWorld(t *testing.T) {
	consoleCommandTestFlags(t)
	noxflags.SetGame(noxflags.GameHost)
	previousClient, previousServer := noxClient, noxServer
	oldFrame, oldCRC := legacy.MapChangeFrame_6F9838(), currentMapCRC_409B00()
	oldConnection := legacy.ClientConnectionWord_43C700()
	t.Cleanup(func() {
		noxClient, noxServer = previousClient, previousServer
		legacy.SetMapChangeFrame_6F9838(uint32(oldFrame))
		setCurrentMapCRC_409B10(oldCRC)
		legacy.SetClientConnectionWord_43C720(oldConnection)
	})
	newClient := func() *Client {
		world := server.New(nil, nil, strman.New())
		t.Cleanup(world.Close)
		front := &Client{Client: &client.Client{Server: world}, srv: &Server{Server: world}}
		front.mapsend.owner = front.srv
		return front
	}
	active, other := newClient(), newClient()
	noxClient, noxServer = active, active.srv
	legacy.SetMapChangeFrame_6F9838(900)
	setCurrentMapCRC_409B10(0x12345678)
	active.srv.setMapAnnouncementFrame_40A360(905)
	legacy.SetClientConnectionWord_43C720(0x80000000)
	other.setClientConnected_43C720(true)
	other.srv.SetFrame(11)
	const mapName = "so_lod.map"
	const crc uint32 = 0xdec1a055
	packet := mapAnnouncementPacket_4DEE00(mapName, crc, 12)
	var timestamps clientDatagramTimestamps48EA70
	if size := other.decodeClientPacket_48EA70(0, netmsg.MSG_USE_MAP, packet[:], &timestamps); size != len(packet) {
		t.Fatalf("map announcement consumed %d bytes, want %d", size, len(packet))
	}
	if got := other.srv.selectedMapFilename_409B30(); got != mapName {
		t.Fatalf("separate client selected %q, want %q despite the active client's frame 900", got, mapName)
	}
	if got := other.srv.publishedMapCRC_409B00(); got != crc {
		t.Fatalf("separate client's announced map CRC = %#x, want %#x", got, crc)
	}
	if got := currentMapCRC_409B00(); got != 0x12345678 {
		t.Fatalf("active client's announced map CRC = %#x, want its previous value", got)
	}
	if other.mapChangeFrame_6F9838() != 11 || other.srv.mapAnnouncementFrame_40A370() != 12 {
		t.Fatalf("separate client's recorded frames = %d (local), %d (announced), want 11 and 12",
			other.mapChangeFrame_6F9838(), other.srv.mapAnnouncementFrame_40A370())
	}
	if noxflags.HasGame(noxflags.GameMapChangePending) || !other.srv.hasPendingClientMapFlags(noxflags.GameMapChangePending) {
		t.Fatal("map announcement did not mark only its own world pending")
	}
	if got := legacy.ClientConnectionWord_43C700(); got != 0x80000000 || !active.isConnected_43C700() || other.isConnected_43C700() {
		t.Fatalf("map loading misrouted the connection state: active word %#x, other connected %t", got, other.isConnected_43C700())
	}
	if active.mapChangeFrame_6F9838() != 900 || active.srv.mapAnnouncementFrame_40A370() != 905 {
		t.Fatal("handling the separate client's map changed the active client's frame gate")
	}
	if got, want := other.mapsend.currentHTTPMapRequest(), (clientHTTPMapRequest{name: "so_lod", crc: crc}); got != want {
		t.Fatalf("separate client's HTTP map request = %+v, want %+v", got, want)
	}
	stale := mapAnnouncementPacket_4DEE00("so_beach.map", 0xabcd, 11)
	if size := other.decodeClientPacket_48EA70(0, netmsg.MSG_USE_MAP, stale[:], &timestamps); size != len(stale) {
		t.Fatalf("stale announcement consumed %d bytes, want %d", size, len(stale))
	}
	if got := other.srv.selectedMapFilename_409B30(); got != mapName {
		t.Fatalf("equal-frame announcement unexpectedly replaced the map with %q", got)
	}

	const pendingMapFlags = noxflags.GameMapChangePending | noxflags.GameMapDownloadPending
	active.srv.markClientMapPending(noxflags.GameMapChangePending)
	other.srv.markClientMapPending(noxflags.GameMapDownloadPending)
	other.mapsend.finishDownloadCancellation_4CC86B()
	if other.srv.hasPendingClientMapFlags(pendingMapFlags) {
		t.Fatal("separate client still has pending map flags after cancelling its download")
	}
	if !noxflags.HasGame(noxflags.GameMapChangePending) || noxflags.HasGame(noxflags.GameMapDownloadPending) {
		t.Fatal("cancelling a separate client's download changed the active game's map flags")
	}
}
