package legacy

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/opennox/opennox/v1/common/discover"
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
