package server

import "testing"

func TestGameListenerAddressAndPort(t *testing.T) {
	var s Server
	if s.GameListenerAddressText_554230() != "" || s.GameListenerPort_5545A0() != 18590 {
		t.Fatal("unbound listener did not use the OpenNox default")
	}
	for _, address := range []string{"127.0.0.1", "192.0.2.15", ""} {
		s.OwnIPStr = address
		if got := s.GameListenerAddressText_554230(); got != address {
			t.Fatalf("address = %q, want %q", got, address)
		}
	}
	for _, port := range []int{1, 18590, 32767, 32768, 65535} {
		s.SetServerPort(port)
		if got := s.GameListenerPort_5545A0(); got != int16(port) {
			t.Fatalf("port word = %d for %d", got, port)
		}
	}
}
