package legacy

import (
	"net/netip"
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func TestSelectedLobbyServerMode43B340(t *testing.T) {
	open := &legacyWords.lobbyServerInfoOpen_69B564
	previous, selection := *open, GetSelectedLobbyServer_69B3B4()
	t.Cleanup(func() {
		*open = previous
		SetSelectedLobbyServer_69B3B4(selection)
	})
	var record Nox_gui_server_ent_t
	for _, mode := range []noxflags.GameFlag{0, 1, 0x8000, 0xffff, 0x10001} {
		record.SetFlags(mode)
		SetSelectedLobbyServer_69B3B4(&record)
		*open = 0
		if got := SelectedLobbyServerMode_43B340(); got != 0 {
			t.Fatalf("hidden server mode = %#x", got)
		}
		*open = 1
		if got := SelectedLobbyServerMode_43B340(); got != mode&0xffff {
			t.Fatalf("server mode = %#x for %#x", got, mode)
		}
	}
	SetSelectedLobbyServer_69B3B4(nil)
	if got := SelectedLobbyServerMode_43B340(); got != 0 {
		t.Fatalf("missing selection returned mode %#x", got)
	}
}

func TestLegacyServerIPv4Address(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  string
	}{
		{"127.1", "127.0.0.1"},
		{"10.2.65535", "10.2.255.255"},
		{"3232235521", "192.168.0.1"},
		{"010.0x10.010.2", "8.16.8.2"},
		{"0xc0a80001", "192.168.0.1"},
		{"1.2.3.4 ", "1.2.3.4"},
		{"1.2.3.4\tignored", "1.2.3.4"},
		{"1.2.3.4\x00ignored", "1.2.3.4"},
		{"1.2.3.4", "1.2.3.4"},
		{"1.2.3.256", "255.255.255.255"},
		{"4294967296", "255.255.255.255"},
		{"256.1", "255.255.255.255"},
		{"1.2..4", "255.255.255.255"},
		{"1.2.3.0400", "255.255.255.255"},
		{"1.2.3.4.5", "255.255.255.255"},
		{"1.2.3.4_2", "255.255.255.255"},
		{"+1", "255.255.255.255"},
		{" 1.2.3.4", "255.255.255.255"},
		{"", "255.255.255.255"},
		{" ", "0.0.0.0"},
		{"  ", "255.255.255.255"},
		{"::1", "255.255.255.255"},
	} {
		if got := parseLegacyIPv4(tc.input); got != netip.MustParseAddr(tc.want) {
			t.Errorf("address %q: got %v, want %s", tc.input, got, tc.want)
		}
	}
}
