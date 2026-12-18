package legacy

import (
	"bytes"
	"fmt"
	"strings"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	wolReconnectExpiredOffset_655520     = 528268 // GAME.EXE 0x41E4B4 stores the reconnect expiration word.
	wolLoginNameOffset_656E78            = 534756 // GAME.EXE 0x41FA40 returns the current WOL login name.
	wolSessionRecordPointerOffset_656EB0 = 534812 // GAME.EXE 0x4207E0 returns the WOL session record pointer.
	wolSavedLoginNameOffset_656260       = 531660 // GAME.EXE 0x41FBF1 computes the selected login name address.
	wolSavedLoginKeyOffset_65626A        = 531670 // GAME.EXE 0x41FC06 computes the selected login key address.
	wolSavedLoginRecordSizePE32          = 24     // GAME.EXE 0x41FBEE and 0x41FBF1 scale the slot index by 24.
	wolSessionLoginNameOffsetPE32        = 228    // GAME.EXE 0x41FE29 addresses the name within the session record.
	wolSessionLoginKeyOffsetPE32         = 238    // GAME.EXE 0x41FE3D addresses the key within the session record.
	wolReconnectScratchOffset_85DC40     = 10308  // GAME.EXE 0x41FDEC selects the scratch block cleared before re-login.
)

func AttemptWOLReconnect_41E390()       { attemptWOLReconnect_41E390() }
func StartWOLReconnect_41E400()         { startWOLReconnect_41E400() }
func ScheduleWOLReconnectRetry_41E470() { scheduleWOLReconnectRetry_41E470() }

func wolLoginNameBuffer_656E78() *byte {
	return (*byte)(memmap.PtrOff(0x5D4594, wolLoginNameOffset_656E78))
}

func WOLLoginName_41FA40() string { return alloc.GoString(wolLoginNameBuffer_656E78()) }

const (
	reconnectWindowSeconds = 3600
	reconnectDelaySeconds  = 120
)

func clearWOLReconnect_41E370() int32 {
	legacyWords.wolReconnectScheduled_655510 = 0
	legacyWords.wolReconnectLoginInProgress_655514 = 0
	legacyWords.wolReconnectAttemptFrame_655518 = 0
	legacyWords.wolReconnectStartedFrame_65551C = 0
	return 0
}

func attemptWOLReconnect_41E390() int32 {
	if gameFrame()-uint32(legacyWords.wolReconnectStartedFrame_65551C) > reconnectWindowSeconds*gameFPS() {
		clearWOLReconnect_41E370()
		SetWOLReconnectExpired_41E4B0(1)
		return 1
	}
	if legacyWords.wolReconnectScheduled_655510 == 0 {
		return 0
	}
	if legacyWords.wolReconnectLoginInProgress_655514 != 0 {
		return int32(legacyWords.wolReconnectLoginInProgress_655514)
	}
	NetworkLogPrint("RECON: Attempting to re-login")
	enableWOLServiceCalls_40E090()
	if restoreWOLSessionRecord_41FDE0() != 1 {
		return scheduleWOLReconnectRetry_41E470()
	}
	legacyWords.wolReconnectLoginInProgress_655514 = 1
	return 1
}

func startWOLReconnect_41E400() {
	if legacyWords.wolReconnectScheduled_655510 == 1 || legacyWords.wolReconnectLoginInProgress_655514 == 1 ||
		legacyWords.wolReconnectAttemptFrame_655518 != 0 || legacyWords.wolReconnectStartedFrame_65551C != 0 {
		return
	}
	NetworkLogPrint(fmt.Sprintf("RECON: Starting reconnection process frame (%d)", int32(gameFrame())))
	delay := reconnectDelaySeconds * gameFPS()
	legacyWords.wolReconnectScheduled_655510 = 1
	legacyWords.wolReconnectLoginInProgress_655514 = 0
	frame := gameFrame()
	legacyWords.wolReconnectStartedFrame_65551C = legacyUint32(frame)
	legacyWords.wolReconnectAttemptFrame_655518 = legacyUint32(frame + delay)
}

func scheduleWOLReconnectRetry_41E470() int32 {
	NetworkLogPrint(fmt.Sprintf("RECON: TryReconnectAgain called on frame (%d)", int32(gameFrame())))
	delay := reconnectDelaySeconds * gameFPS()
	frame := gameFrame()
	legacyWords.wolReconnectLoginInProgress_655514 = 0
	attemptAt := frame + delay
	legacyWords.wolReconnectAttemptFrame_655518 = legacyUint32(attemptAt)
	return int32(attemptAt)
}

func restoreWOLSessionRecord_41FDE0() int32 {
	clear(memmap.Slice(0x85B3FC, wolReconnectScratchOffset_85DC40)[:0x6c])
	var loginName, loginKey unsafe.Pointer
	if readWOLLoginRecordFields_41FBE0(unsafe.Pointer(&loginName), unsafe.Pointer(&loginKey)) != 1 {
		return 0
	}
	record := *memmap.PtrPtr(0x5D4594, wolSessionRecordPointerOffset_656EB0)
	if record == nil {
		return 1
	}
	wolCopyCString(unsafe.Add(record, wolSessionLoginNameOffsetPE32), loginName)
	wolCopyCString(unsafe.Add(record, wolSessionLoginKeyOffsetPE32), loginKey)
	storeWOLLoginName_41FA50(loginName)

	const titleOffset = 24
	title := alloc.GoString((*byte)(unsafe.Add(record, titleOffset)))
	separator := strings.IndexByte(title, ':')
	if separator < 0 {
		separator = len(title)
	}
	const official = "Official"
	prefix := unsafe.Slice((*byte)(unsafe.Add(record, titleOffset+separator+1)), len(official))
	if bytes.Equal(prefix, []byte(official)) {
		noxflags.SetGame(noxflags.GameWOLOfficialSession)
	} else {
		noxflags.UnsetGame(noxflags.GameWOLOfficialSession)
	}
	return 1
}

func wolCopyCString(destination, source unsafe.Pointer) {
	src := (*byte)(source)
	size := alloc.StrLen(src) + 1
	copy(unsafe.Slice((*byte)(destination), size), unsafe.Slice(src, size))
}

func storeWOLLoginName_41FA50(source unsafe.Pointer) {
	if source == nil {
		return
	}
	text := alloc.GoString((*byte)(source))
	destination := memmap.Slice(0x5D4594, wolLoginNameOffset_656E78)
	copy(destination, text)
	destination[len(text)] = 0
}

func readWOLLoginRecordFields_41FBE0(nameOut, keyOut unsafe.Pointer) int32 {
	if uint32(worldWordStorage.wolSelectedLoginRecordIndex_595A8C) == ^uint32(0) {
		return 0
	}
	offset := uint32(wolSavedLoginNameOffset_656260) + wolSavedLoginRecordSizePE32*uint32(worldWordStorage.wolSelectedLoginRecordIndex_595A8C)
	// These C-owned output slots may be uninitialized. A Go pointer write
	// barrier would interpret their old bytes as Go heap references.
	*(*uintptr)(nameOut) = uintptr(memmap.PtrOff(0x5D4594, uintptr(offset)))
	// The stock entry reloads the selected index after its first store.
	offset = uint32(wolSavedLoginKeyOffset_65626A) + wolSavedLoginRecordSizePE32*uint32(worldWordStorage.wolSelectedLoginRecordIndex_595A8C)
	*(*uintptr)(keyOut) = uintptr(memmap.PtrOff(0x5D4594, uintptr(offset)))
	return 1
}
