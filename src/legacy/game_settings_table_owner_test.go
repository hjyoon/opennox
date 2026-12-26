package legacy

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestGameSettingsTableBelongsToWorld416590(t *testing.T) {
	checkGameSettingsTableOwners416590(t, func(entry uint32, from, to int32) (int32, unsafe.Pointer) {
		switch entry {
		case 0x4164f0:
			clearGameSettingsDirty_4164F0()
		case 0x416580:
			return ActiveGameSettingsIndex_416580(), nil
		case 0x416590:
			return 0, gameSettingsRecordPointer_416590(from)
		case 0x4165b0:
			return 0, activeGameSettingsRecord_4165B0()
		case 0x4165d0:
			return 0, selectGameSettingsRecord_4165D0(from)
		case 0x4165f0:
			return copyGameSettingsRecord_4165F0(from, to), nil
		}
		return 0, nil
	})
}

func checkGameSettingsTableOwners416590(t *testing.T, call func(entry uint32, from, to int32) (int32, unsafe.Pointer)) {
	t.Helper()
	const recordSize = server.SettingsRecordSizePE32
	previous := GetServer
	oldIndex := ActiveGameSettingsIndex_416580()
	dirty := (*uint32)(gameSettingsActualDirtyCell4161E0())
	oldDirty := *dirty
	shadow := memmap.Slice(0x5D4594, GameSettingsRecordTableOffset_62F048)[:2*recordSize]
	saved := bytes.Clone(shadow)
	t.Cleanup(func() {
		GetServer = previous
		SetActiveGameSettingsIndex_62F17C(oldIndex)
		*dirty = oldDirty
		copy(shadow, saved)
	})

	first, second := server.New(nil, nil, nil), server.NewHigh(nil, nil, nil)
	t.Cleanup(first.Close)
	t.Cleanup(second.Close)
	selected := &netClientSendTestServer{srv: first}
	GetServer = func() Server { return selected }

	records := func() (live, draft *[recordSize]byte) {
		t.Helper()
		_, livePtr := call(0x416590, server.GameSettingsLiveRecordIndex, 0)
		_, draftPtr := call(0x416590, server.GameSettingsOptionsRecordIndex, 0)
		if livePtr == nil || draftPtr == nil {
			t.Fatal("missing settings record")
		}
		if got := uintptr(draftPtr) - uintptr(livePtr); got != recordSize {
			t.Errorf("options record follows live record by %d bytes, want %d", got, recordSize)
		}
		if got := uintptr(unsafe.Pointer(PublishedServerSettings_416640())) - uintptr(livePtr); got != 0x62F0D0-0x62F048 {
			t.Errorf("published record relative address = %#x, want 0x88", got)
		}
		if direct := unsafe.Pointer(GameSettingsRecord_416590(server.GameSettingsLiveRecordIndex)); direct != livePtr {
			t.Errorf("typed Go access returned %p, indexed access returned %p", direct, livePtr)
		}
		return (*[recordSize]byte)(livePtr), (*[recordSize]byte)(draftPtr)
	}
	aLive, aDraft := records()
	var expectedLive, expectedDraft [recordSize]byte
	for i := range expectedLive {
		expectedLive[i] = byte(i*11 + 3)
		expectedDraft[i] = byte(i*7 + 19)
	}
	*aLive, *aDraft = expectedLive, expectedDraft
	// The full DWORD is stored, and the PE32 multiplication wraps to slot 1.
	const wrappedOptionsIndex = int32(-2147483647)
	if _, ptr := call(0x4165d0, wrappedOptionsIndex, 0); ptr != unsafe.Pointer(aDraft) {
		t.Errorf("wrapped selection points to %p, want %p", ptr, aDraft)
	}
	gameSettingsMark4161E0()

	selected.srv = second
	if index, _ := call(0x416580, 0, 0); index != server.GameSettingsLiveRecordIndex {
		t.Errorf("new world's settings index = %d, want live", index)
	}
	bLive, bDraft := records()
	if aLive == bLive || aDraft == bDraft {
		t.Error("the two worlds alias the same settings table")
	}
	*bLive, *bDraft = expectedDraft, expectedLive
	guard := bytes.Clone(unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(bDraft), recordSize)), 2))
	if index, _ := call(0x4165f0, server.GameSettingsLiveRecordIndex, server.GameSettingsOptionsRecordIndex); index != server.GameSettingsOptionsRecordIndex {
		t.Errorf("copy returned %d, want options index", index)
	}
	if *bDraft != expectedDraft || !bytes.Equal(guard, unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(bDraft), recordSize)), 2)) {
		t.Error("copy did not preserve the packed record boundary")
	}
	call(0x4164f0, 0, 0)

	selected.srv = first
	if index, _ := call(0x416580, 0, 0); index != wrappedOptionsIndex {
		t.Errorf("first world's index changed to %#x", uint32(index))
	}
	if _, ptr := call(0x4165b0, 0, 0); ptr != unsafe.Pointer(aDraft) {
		t.Errorf("first world's active record = %p, want %p", ptr, aDraft)
	}
	if *aLive != expectedLive || *aDraft != expectedDraft || gameSettingsDirty4161E0() != 1 {
		t.Error("copy or clear in the second world changed the first world's rules or dirty word")
	}
}
