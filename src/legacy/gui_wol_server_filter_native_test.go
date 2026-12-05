package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestWOLServerFilterUnsignedPingAndResolution(t *testing.T) {
	mode, filter := wolServerFilterMode(0), wolServerFilterRecord(0)
	savedMode, saved := *mode, *filter
	t.Cleanup(func() { *mode, *filter = savedMode, saved })
	*mode = 2
	*filter = wolServerFilter{checkLatency: 1, maxLatency: 100, excludePrivate: 1, resolutionFilterSelection: 20}
	for _, tc := range []struct {
		name       string
		ping       int32
		status     server.ServerFlags
		resolution byte
		want       int
	}{
		{"maximum ping", 100, 0, 0, 1},
		{"above maximum", 101, 0, 0, 0},
		{"unknown ping", 9999, 0, 0, 1},
		{"unsigned ping", -1, 0, 0, 0},
		{"private server", 100, server.ServerPrivate, 0, 0},
		{"closed remains eligible", 100, server.ServerClosed, 0, 1},
		{"limited display mode below minimum", 100, 0, 0x80 | 19, 0},
		{"limited display mode at minimum", 100, 0, 0x80 | 20, 1},
		{"unlimited display mode", 100, 0, 19, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := Nox_gui_server_ent_t{PingMilliseconds: tc.ping, AccessFlags: byte(tc.status), ResolutionAndFlags: tc.resolution}
			if got := EvaluateLobbyFilter_4899C0(&entry); got != tc.want {
				t.Fatalf("filter returned %d, want %d", got, tc.want)
			}
		})
	}
}

func TestWOLServerFilterDefaultAndUnknownRules(t *testing.T) {
	mode, filter := wolServerFilterMode(0), wolServerFilterRecord(0)
	savedMode, saved := *mode, *filter
	t.Cleanup(func() { *mode, *filter = savedMode, saved })
	*mode = 1
	entry := Nox_gui_server_ent_t{ProtocolVersion: legacyProtocolVersion}
	if !WOLServerPassesFilter(&entry, false) {
		t.Fatal("default filter rejected an open server on this protocol")
	}
	entry.AccessFlags = byte(server.ServerPrivate)
	if WOLServerPassesFilter(&entry, true) {
		t.Fatal("default filter accepted a password-protected server")
	}
	entry.AccessFlags = 0
	entry.ProtocolVersion ^= 1
	if WOLServerPassesFilter(&entry, true) {
		t.Fatal("default filter accepted a different protocol")
	}
	*mode = 2
	*filter = wolServerFilter{matchRules: 1}
	if WOLServerPassesFilter(&entry, false) {
		t.Fatal("a server with unavailable UDP rules cannot qualify as unmodified")
	}
	entry.SetMapName("map/sub")
	for _, mask := range [][]byte{entry.AllowedSpellMask[:], entry.AllowedWeaponMask[:], entry.AllowedArmorMask[:]} {
		for i := range mask {
			mask[i] = 0xff
		}
	}
	if WOLServerPassesFilter(&entry, true) {
		t.Fatal("a map name containing a path separator cannot qualify as unmodified")
	}
}
