package legacy

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestPublishedSettingsResolveToTheirWorld416640(t *testing.T) {
	checkPublishedSettingsOwners416640(t, func(entry uint32) unsafe.Pointer {
		switch entry {
		case 0x416630:
			return serverAccessFlagsAddress_416630()
		case 0x416640:
			return serverSettingsAddress_416640()
		case 0x4169f0:
			return clearServerClosed_4169F0()
		default:
			t.Fatalf("unexpected settings entry %#x", entry)
			return nil
		}
	})
}

func checkPublishedSettingsOwners416640(t *testing.T, call func(uint32) unsafe.Pointer) {
	t.Helper()
	previous := GetServer
	fallback := memmap.Slice(0x5D4594, publishedServerSettingsOffset_62F0D0)[:server.PublishedServerRecordSizePE32]
	saved := bytes.Clone(fallback)
	t.Cleanup(func() {
		GetServer = previous
		copy(fallback, saved)
	})

	first := server.New(nil, nil, nil)
	second := server.NewHigh(nil, nil, nil)
	t.Cleanup(first.Close)
	t.Cleanup(second.Close)
	selected := &netClientSendTestServer{srv: first}
	GetServer = func() Server { return selected }

	a := (*server.Settings)(call(0x416640))
	if got := call(0x416630); got != unsafe.Pointer(&a.AccessFlags) {
		t.Fatalf("first world's access flags point to %p, settings has %p", got, &a.AccessFlags)
	}
	a.AccessFlags = server.ServerClosed | server.ServerPrivate
	gameSettingsPutByte4161E0(publishedServerPlayerCountOffset_62F137, 3)
	a.PublishedMapRules_62F13F()[server.SettingsNewGameOffset] = 0x13

	selected.srv = second
	b := (*server.Settings)(call(0x416640))
	if got := call(0x416630); got != unsafe.Pointer(&b.AccessFlags) {
		t.Fatalf("second world's access flags point to %p, settings has %p", got, &b.AccessFlags)
	}
	b.AccessFlags = server.ServerClosed
	gameSettingsPutByte4161E0(publishedServerPlayerCountOffset_62F137, 8)
	b.PublishedMapRules_62F13F()[server.SettingsNewGameOffset] = 0x25
	if got := call(0x4169f0); got != unsafe.Pointer(b) || b.AccessFlags != 0 {
		t.Errorf("opening the second world returned %p and left its flags at %#x", got, b.AccessFlags)
	}

	selected.srv = first
	if got := call(0x416640); got != unsafe.Pointer(a) || a == b {
		t.Errorf("settings records do not belong to separate worlds: first=%p second=%p returned=%p", a, b, got)
	}
	if a.AccessFlags != server.ServerClosed|server.ServerPrivate ||
		a.CurrentPlayerCount != 3 || a.PublishedMapRules_62F13F()[server.SettingsNewGameOffset] != 0x13 {
		t.Errorf("the first world's settings changed: flags=%#x count=%d NewGame=%#x",
			a.AccessFlags, a.CurrentPlayerCount, a.PublishedMapRules_62F13F()[server.SettingsNewGameOffset])
	}
	if b.CurrentPlayerCount != 8 || b.PublishedMapRules_62F13F()[server.SettingsNewGameOffset] != 0x25 {
		t.Error("the second world's published settings were not retained")
	}
}
