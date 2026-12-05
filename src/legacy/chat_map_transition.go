package legacy

import (
	"image"
	"strings"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func Nox_client_xxx_switchChatMap_43B510() {
	SetMenuShellActive_69B5B0(0)
	noxflags.SetGame(noxflags.GameHost | noxflags.GameLobbySession)
	width, height := clientDisplayStorageNative.width, clientDisplayStorageNative.height
	GetClient().SetMouseBounds(image.Rect(0, 0, int(width-1), int(height-1)))
	name, _, _ := strings.Cut(Nox_client_getChatMap_49FF40(), "\x00")
	if strings.Contains(name, ".") {
		return
	}
	copyPendingMapStem_409B50(unsafe.Pointer(alloc.InternCString(name)))
	extension := memmap.PtrT[[4]byte](0x587000, 90856)
	if !noxflags.HasEngine(noxflags.EngineReplayRead) {
		path, _, _ := strings.Cut(name+string(extension[:]), "\x00")
		Nox_xxx_gameSetMapPath_409D70(path)
	}
	noxflags.UnsetGame(55280)
	noxflags.SetGame(noxflags.GameModeChat)
	if data := selectGameSettingsRecord_4165D0(0); data != nil {
		flags := (*uint16)(unsafe.Add(data, 52))
		*flags = (*flags & 0x280F) | 0x80
	}
}
