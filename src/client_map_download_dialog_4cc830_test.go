package opennox

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/maps"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestMapDownloadEscapeRestoresFallbackBeforeCancel_4CC830(t *testing.T) {
	directory := t.TempDir()
	archive := filepath.Join(directory, "pending.nxz")
	receiver := maps.NewNativeDownloader(directory)
	if err := receiver.Start(archive, 128); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(receiver.Reset)
	fallback := memmap.PtrUint32(0x5D4594, mapDownloadEscapeMapPathOffset_74828C)
	previousFilename, previousFlags := *fallback, noxflags.GetGame()
	*fallback = 0x00435345 // "ESC" followed by the original C-string terminator.
	t.Cleanup(func() {
		*fallback = previousFilename
		noxflags.ResetGame()
		noxflags.SetGame(previousFlags)
	})
	noxflags.SetGame(noxflags.GameMapDownloadPending | noxflags.GameMapChangePending)
	c := &Client{}
	c.mapsend.log = slog.New(slog.NewTextHandler(io.Discard, nil))
	c.mapsend.udpReceiver, c.mapsend.useUDPTransfer = receiver, true
	c.mapsend.setDownloadInProgress_4AB560(true)
	c.mapsend.setCanLoadDownloadedMap_4AB570(true)
	currentMap, mapAtCancel := "download.map", ""
	c.mapsend.callbacks.setMapFilename = func(name string) { currentMap = name }
	c.mapsend.callbacks.sendCancelMap = func() int {
		mapAtCancel = currentMap
		return 1
	}
	response := c.handleMapDownloadInput_4CC830(nil, gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: true})
	if got := gui.EventRespInt(response); got != 1 || mapAtCancel != "ESC" || currentMap != "ESC" {
		t.Fatalf("Escape returned %d, canceled with map %q and restored %q", got, mapAtCancel, currentMap)
	}
	if receiver.DownloadOK() || c.mapsend.Downloading() || c.mapsend.canLoadDownloadedMap_5B1514 ||
		noxflags.HasGame(noxflags.GameMapDownloadPending|noxflags.GameMapChangePending) {
		t.Fatal("Escape left the map transfer pending")
	}
	if _, err := os.Stat(archive); !os.IsNotExist(err) {
		t.Fatalf("canceled archive still exists: %v", err)
	}
}
