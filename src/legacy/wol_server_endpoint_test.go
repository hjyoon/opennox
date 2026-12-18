package legacy

import "testing"

func TestWOLServerEndpointMatchesPackedPort(t *testing.T) {
	savedHead := wolServerList
	intrusiveListClear425760(&wolServerList)
	t.Cleanup(func() { wolServerList = savedHead })
	const address = "127.0.0.1"
	for _, port := range []uint16{0, 18590, 32767, 32768, 40000, 65535} {
		node := new(wolServerListNode)
		node.record.SetAddr(address)
		node.record.SetPort(port)
		intrusiveListBefore4258E0(&wolServerList, &node.link)
	}

	// GAME.EXE 004A0462 compares the supplied and stored WORDs directly.
	for port := range 65536 {
		wantNew := port != 0 && port != 18590 && port != 32767 && port != 32768 && port != 40000 && port != 65535
		if got := IsNewLobbyServerEndpoint_4A0410(address, port); got != wantNew {
			t.Fatalf("port %d: new endpoint = %v, want %v", port, got, wantNew)
		}
	}
	for _, port := range []int{-1, -32768, 0x12348000, 0x10000} {
		if IsNewLobbyServerEndpoint_4A0410(address+"\x00ignored", port) {
			t.Errorf("duplicate endpoint %s:%#x was accepted", address, port)
		}
	}
	if !IsNewLobbyServerEndpoint_4A0410("127.0.0.2", 65535) {
		t.Error("a different address with the same port was rejected")
	}
}
