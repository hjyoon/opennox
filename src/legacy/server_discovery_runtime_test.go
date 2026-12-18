package legacy

import (
	"bytes"
	"encoding/hex"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerDiscoveryReplyMatchesOriginal554040(t *testing.T) {
	settings := &server.Settings{
		AccessFlags: 0x32, ExperienceLimits: 0xa6, DisplayModeAndFlags: 0x80,
		RestrictedPingMin: [2]byte{0x34, 0x12}, RestrictedPingMax: [2]byte{0x67, 0x45},
		PackedMapPosition: 0x99887766, ProtocolVersion: 0x000f039a,
	}
	game := &server.GameSettingsRecord{
		AllowedWeaponMask: [4]byte{0x71, 0x72, 0x73, 0x74},
		AllowedArmorMask:  0xaabbccdd,
		AllowedSpellMask:  server.Settings3{Words: [5]uint32{0x10203040, 0x50607080, 0x90a0b0c0, 0xd0e0f000, 0xffffffff}},
	}
	// Original 00554040 (PE32 0x154040) with zero-initialized scratch.
	// 00554159–00554185 copies the map name and its terminator after
	// writing the flags and weapon mask.
	for _, tc := range []struct{ mapName, packet string }{
		{"WIZ01A", "00000d0208060a71727357495a30314100000083321000009a030f000012cdabddccbbaa341267456677889998badcfe4030201080706050c0b0a09000f0e0d0ffffffff56340000417564697400"},
		{"NINECHARS", "00000d0208060a7172734e494e45434841525300321000009a030f000012cdabddccbbaa341267456677889998badcfe4030201080706050c0b0a09000f0e0d0ffffffff56340000417564697400"},
	} {
		t.Run(tc.mapName, func(t *testing.T) {
			want, err := hex.DecodeString(tc.packet)
			if err != nil {
				t.Fatal(err)
			}
			info := newServerDiscoveryInfo554040(settings, game, 2, 8, "Audit", tc.mapName, 0xabcd1200, 0x3456, 3, 0xfedcba98)
			packet := make([]byte, len(want))
			size := discover.EncodeServerInfo_554040(packet, info)
			if size != len(want) || !bytes.Equal(packet, want) {
				t.Fatalf("reply size=%d\n got %x\nwant %x", size, packet, want)
			}
		})
	}
}

func TestServerDiscoveryLongMapNameFitsAdvertisedField554040(t *testing.T) {
	settings := &server.Settings{DisplayModeAndFlags: 0x80, AccessFlags: 0x32}
	info := newServerDiscoveryInfo554040(settings, &server.GameSettingsRecord{}, 1, 8, "Audit", "CUSTOMMAPEXT", 0, 0, 3, 0)
	packet := make([]byte, discover.ServerInfoHeaderSize+info.EncodeSize())
	size := discover.EncodeServerInfo_554040(packet, info)

	// Keep the Go bound for longer custom names. Both status bytes still
	// follow the nine map-name bytes.
	if size != len(packet) || string(packet[10:19]) != "CUSTOMMAP" || packet[19] != 0x83 || packet[20] != 0x32 {
		t.Fatalf("custom map reply size=%d name/status=%x", size, packet[10:21])
	}
}

type advertisedPlayerCountsTestServer struct {
	*netClientSendTestServer
}

func (advertisedPlayerCountsTestServer) ServerPort() int { return 18590 }

func TestAdvertisedCountsReflectActiveHostSlot554040(t *testing.T) {
	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	oldServer, oldVideo, oldSolo, oldClientHost := GetServer, Sub_43BE50_get_video_mode_id, SoloQuestSelectionWord_4D6F30, ClientSetServerHost
	oldEngine := noxflags.GetEngine()
	oldSelection, oldReady := clientUIWords.lobbyHostSelectionActive_69B55C, clientUIWords.wolServerRecordReady_69B560
	oldReconnect := legacyWords.wolReconnectLoginInProgress_655514
	quest := legacyQuestStateWord(QuestModeSelectionOffset_750454)
	playerLimit := memmap.PtrUint32(0x5D4594, serverPlayerLimitOffset_5D531C)
	options := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(server.GameSettingsOptionsRecordIndex))
	oldQuest, oldLimit, oldOptionsFlags := *quest, *playerLimit, options.GameFlags
	t.Cleanup(func() {
		GetServer, Sub_43BE50_get_video_mode_id, SoloQuestSelectionWord_4D6F30, ClientSetServerHost = oldServer, oldVideo, oldSolo, oldClientHost
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngine)
		clientUIWords.lobbyHostSelectionActive_69B55C, clientUIWords.wolServerRecordReady_69B560 = oldSelection, oldReady
		legacyWords.wolReconnectLoginInProgress_655514 = oldReconnect
		*quest, *playerLimit, options.GameFlags = oldQuest, oldLimit, oldOptionsFlags
	})
	GetServer = func() Server { return advertisedPlayerCountsTestServer{&netClientSendTestServer{srv: world}} }
	Sub_43BE50_get_video_mode_id = func() int { return 0 }
	SoloQuestSelectionWord_4D6F30 = func() int { return 0 }
	ClientSetServerHost = func(string) {}
	clientUIWords.wolServerRecordReady_69B560 = 1
	legacyWords.wolReconnectLoginInProgress_655514 = 0
	*quest, *playerLimit = 0, 32
	var state [320]byte
	var dirty uint32
	name := alloc.InternCString("")
	t.Cleanup(pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{
		Region: unsafe.Pointer(&state[0]),
		Dirty:  unsafe.Pointer(&dirty),
		Word: func(service int, _ int32) (uint32, bool) {
			switch service {
			case gameSettingsPlayerCount4161E0, gameSettingsPlayerLimit4161E0, gameSettingsHeadless4161E0, gameSettingsHostSlotActive4161E0:
				return 0, false
			default:
				return 0, true
			}
		},
		Fill:   func(int, []byte) bool { return true },
		String: func(int) (unsafe.Pointer, bool) { return unsafe.Pointer(name), true },
	}))
	host, peer := world.Players.ByIndRaw(server.HostPlayerIndex), world.Players.ByIndRaw(6)
	for _, test := range []struct {
		name                   string
		headless               bool
		hostActive, peerActive byte
		wantPlayers, wantLimit byte
	}{
		{"listen host with a remote player", false, 1, 1, 2, 32},
		{"headless with a reserved host in use", true, 1, 1, 1, 31},
		{"dedicated with a remote player", true, 0, 1, 1, 31},
		{"empty dedicated", true, 0, 0, 0, 31},
	} {
		t.Run(test.name, func(t *testing.T) {
			noxflags.ResetEngine()
			if test.headless {
				noxflags.SetEngine(noxflags.EngineNoRendering)
			}
			host.Active, peer.Active = test.hostActive, test.peerActive
			check := func(label string, players, limit byte) {
				t.Helper()
				if players != test.wantPlayers || limit != test.wantLimit {
					t.Errorf("%s advertised %d/%d, want %d/%d", label, players, limit, test.wantPlayers, test.wantLimit)
				}
			}
			var request [serverDiscoveryRequestSize]byte
			var reply [256]byte
			if n := MakeServerDiscoveryResponse_554040(request[:], reply[:]); n == 0 {
				t.Fatal("missing discovery reply")
			}
			check("UDP discovery", reply[3], reply[4])
			settings := PublishedServerSettings_416640()
			prepareWOLServerPosting_43AA70()
			check("initial Westwood listing", settings.CurrentPlayerCount, settings.MaxPlayerCount)
			refreshGameSettings_4161E0()
			check("refreshed Westwood listing", settings.CurrentPlayerCount, settings.MaxPlayerCount)
		})
	}
}
