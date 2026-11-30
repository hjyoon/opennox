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

func Nox_xxx_reconAttempt_41E390() { tryClientReconnect() }
func Nox_xxx_reconStart_41E400()   { startClientReconnect() }
func Sub_41E470()                  { retryClientReconnect() }

func wolGlobalRecordName() *byte {
	return (*byte)(memmap.PtrOff(0x5D4594, 534756))
}

func Sub_41FA40() string { return alloc.GoString(wolGlobalRecordName()) }

const (
	reconnectWindowSeconds = 3600
	reconnectDelaySeconds  = 120
)

func clearClientReconnect() int32 {
	legacyWords.dword_5d4594_528252 = 0
	legacyWords.dword_5d4594_528256 = 0
	legacyWords.dword_5d4594_528260 = 0
	legacyWords.dword_5d4594_528264 = 0
	return 0
}

func tryClientReconnect() int32 {
	if gameFrame()-uint32(legacyWords.dword_5d4594_528264) > reconnectWindowSeconds*gameFPS() {
		clearClientReconnect()
		Sub_41E4B0(1)
		return 1
	}
	if legacyWords.dword_5d4594_528252 == 0 {
		return 0
	}
	if legacyWords.dword_5d4594_528256 != 0 {
		return int32(legacyWords.dword_5d4594_528256)
	}
	NetworkLogPrint("RECON: Attempting to re-login")
	sub40E090Native()
	if restoreOfficialWOLRecord() != 1 {
		return retryClientReconnect()
	}
	legacyWords.dword_5d4594_528256 = 1
	return 1
}

func startClientReconnect() {
	if legacyWords.dword_5d4594_528252 == 1 || legacyWords.dword_5d4594_528256 == 1 ||
		legacyWords.dword_5d4594_528260 != 0 || legacyWords.dword_5d4594_528264 != 0 {
		return
	}
	NetworkLogPrint(fmt.Sprintf("RECON: Starting reconnection process frame (%d)", int32(gameFrame())))
	legacyWords.dword_5d4594_528252 = 1
	legacyWords.dword_5d4594_528256 = 0
	legacyWords.dword_5d4594_528264 = legacyUint32(gameFrame())
	legacyWords.dword_5d4594_528260 = legacyUint32(gameFrame() + reconnectDelaySeconds*gameFPS())
}

func retryClientReconnect() int32 {
	NetworkLogPrint(fmt.Sprintf("RECON: TryReconnectAgain called on frame (%d)", int32(gameFrame())))
	legacyWords.dword_5d4594_528256 = 0
	result := gameFrame() + reconnectDelaySeconds*gameFPS()
	legacyWords.dword_5d4594_528260 = legacyUint32(gameFrame() + reconnectDelaySeconds*gameFPS())
	return int32(result)
}

func restoreOfficialWOLRecord() int32 {
	clear(memmap.Slice(0x85B3FC, 10308)[:0x6c])
	var first, second unsafe.Pointer
	if globalRecordOutput(unsafe.Pointer(&first), unsafe.Pointer(&second)) != 1 {
		return 0
	}
	record := *memmap.PtrPtr(0x5D4594, 534812)
	if record == nil {
		return 1
	}
	wolCopyCString(unsafe.Add(record, 228), first)
	wolCopyCString(unsafe.Add(record, 238), second)
	globalRecordStore(first)

	const titleOffset = 24
	title := alloc.GoString((*byte)(unsafe.Add(record, titleOffset)))
	separator := strings.IndexByte(title, ':')
	if separator < 0 {
		separator = len(title)
	}
	const official = "Official"
	prefix := unsafe.Slice((*byte)(unsafe.Add(record, titleOffset+separator+1)), len(official))
	if bytes.Equal(prefix, []byte(official)) {
		noxflags.SetGame(noxflags.GameFlag25)
	} else {
		noxflags.UnsetGame(noxflags.GameFlag25)
	}
	return 1
}

func wolCopyCString(destination, source unsafe.Pointer) {
	src := (*byte)(source)
	size := alloc.StrLen(src) + 1
	copy(unsafe.Slice((*byte)(destination), size), unsafe.Slice(src, size))
}

func globalRecordStore(source unsafe.Pointer) {
	if source == nil {
		return
	}
	text := alloc.GoString((*byte)(source))
	destination := memmap.Slice(0x5D4594, 534756)
	copy(destination, text)
	destination[len(text)] = 0
}

func globalRecordOutput(first, second unsafe.Pointer) int32 {
	if uint32(worldWordStorage.global_record_word_60044) == ^uint32(0) {
		return 0
	}
	offset := uint32(531660) + 24*uint32(worldWordStorage.global_record_word_60044)
	// These C-owned output slots may be uninitialized. A Go pointer write
	// barrier would interpret their old bytes as Go heap references.
	*(*uintptr)(first) = uintptr(memmap.PtrOff(0x5D4594, uintptr(offset)))
	// The stock entry reloads the selected index after its first store.
	offset = uint32(531670) + 24*uint32(worldWordStorage.global_record_word_60044)
	*(*uintptr)(second) = uintptr(memmap.PtrOff(0x5D4594, uintptr(offset)))
	return 1
}
