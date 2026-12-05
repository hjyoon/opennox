package opennox

import (
	"context"
	"errors"
	"fmt"
	"image"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	noxlog "github.com/opennox/libs/log"
	"github.com/opennox/libs/maps"
	"github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/cnxz"
)

func remoteMapFilename(name string) string {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.TrimSuffix(strings.ToLower(name), maps.Ext)
	switch name {
	case "", ".", "..", "/":
		return ""
	}
	return name + maps.Ext
}

func remoteMapPath(filename string) string {
	return datapath.Maps(strings.TrimSuffix(filename, maps.Ext), filename)
}

func checkMapFileCRC(path string, expected uint32) error {
	cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, crypt.MapKey)
	if err != nil {
		return err
	}
	defer cf.Close()
	crc, err := mapReadCryptHeader(cf)
	if err != nil {
		return err
	}
	if expected != 0 && crc != expected {
		return fmt.Errorf("map CRC mismatch: got %#08x, expected %#08x", crc, expected)
	}
	return nil
}

func restoreMapFromNXZ(mapPath string, expected uint32) error {
	mapPath = ifs.Normalize(mapPath)
	nxzPath := strings.TrimSuffix(mapPath, filepath.Ext(mapPath)) + ".nxz"
	if _, err := ifs.Stat(nxzPath); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(mapPath), ".map-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := cnxz.DecompressFile(nxzPath, tmp.Name()); err != nil {
		return fmt.Errorf("cannot decompress map %q: %w", nxzPath, err)
	}
	if err := checkMapFileCRC(tmp.Name(), expected); err != nil {
		return fmt.Errorf("cannot use map %q: %w", nxzPath, err)
	}
	return ifs.Rename(tmp.Name(), mapPath)
}

type clientMapDownload struct {
	log        *slog.Logger
	inProgress bool
	downloadOK bool
	cancel     func()
	done       <-chan error
	native     bool
	ndl        *maps.NativeDownloader
	win        *gui.Window
	iface      struct {
		setMapPath      func(path string)
		sendCancelMap   func() int
		sendReceivedMap func() int
	}
}

func (c *clientMapDownload) Init(cl *Client) {
	c.log = noxlog.WithSystem(cl.Log, "mapsend")
	c.ndl = maps.NewNativeDownloader(datapath.Maps())
	c.iface.setMapPath = cl.srv.nox_xxx_gameSetMapPath_409D70
	c.iface.sendCancelMap = cl.Nox_xxx_cliSendCancelMap_43CAB0
	c.iface.sendReceivedMap = cl.Nox_xxx_netMapReceived_43CA80
}

func (c *clientMapDownload) Downloading() bool {
	return c.inProgress
}

func (c *clientMapDownload) setDownloading(v bool) {
	c.inProgress = v
}

func (c *clientMapDownload) setDownloadOK(v bool) {
	c.downloadOK = v
}

func (c *clientMapDownload) deleteFile() {
	c.log.Info("delete downloaded map")
	c.ndl.CancelAndDelete()
	c.setDownloading(false)
	c.setDownloadOK(true)
}

func (c *clientMapDownload) cancelNative() {
	if c.ndl.DownloadOK() {
		c.iface.sendCancelMap()
		c.ndl.CancelAndCleanup()
	}
}

func (c *clientMapDownload) startNative(name string, sz uint) error {
	filename := remoteMapFilename(name)
	if filename == "" {
		return errors.New("empty name")
	} else if sz <= 0 {
		return errors.New("invalid size")
	}
	fpath := strings.TrimSuffix(remoteMapPath(filename), maps.Ext) + ".nxz"
	c.log.Info("downloading map to", "path", fpath)
	if err := c.ndl.Start(fpath, sz); err != nil {
		return err
	}
	c.iface.setMapPath(filename)
	return nil
}

func (c *clientMapDownload) onMapDownloadStart(name string, sz uint) {
	name = strings.TrimSuffix(strings.ToLower(name), maps.Ext)
	c.log.Info("download start", "proto", "udp", "name", name, "size", int(sz))
	c.native = true
	if err := c.startNative(name, sz); err != nil {
		c.log.Error("download start failed", "err", err)
		c.iface.sendCancelMap()
		c.setDownloading(false)
		c.setDownloadOK(false)
	}
}

func (c *clientMapDownload) onMapDownloadPart(ind uint, data []byte) {
	if len(data) == 0 {
		return
	}
	c.ndl.WritePart(ind, data)
	if c.ndl.Complete() {
		c.ndl.Reset() // closes the map file
		c.setDownloading(false)
		c.setDownloadOK(true)
		c.setProgress(100)
		c.iface.sendReceivedMap()
	} else {
		c.setProgress(int(c.ndl.Progress() * 100.0))
	}
}

func (c *clientMapDownload) setProgress(val int) int {
	win2 := c.win.ChildByID(1603)
	return gui.EventRespInt(win2.DispatchWindowMessage(gui.AsWindowEvent(0x4020, uintptr(val), 0)))
}

func (c *clientMapDownload) onMapDownloadAbort() {
	c.log.Info("download aborted by the server")
	c.deleteFile()
	c.setDownloading(false)
	c.setDownloadOK(false)
}

func (c *clientMapDownload) Cancel() {
	c.log.Info("map download cancelled")
	if c.native {
		c.cancelNative()
		return
	}
	c.setDownloading(false)
	if c.cancel != nil {
		c.cancel()
		c.cancel = nil
		if err := <-c.done; err != nil && err != context.Canceled {
			c.log.Error("map download failed", "err", err)
		}
		c.done = nil
	}
}

func (c *clientMapDownload) abortAndClose(path string) {
	c.closeMapDownloadDialog_4CC930()
	c.Cancel()
	c.iface.setMapPath(path)
	c.setDownloading(false)
	c.setDownloadOK(false)
}

func (c *clientMapDownload) closeMapDownloadDialog_4CC930() {
	if c.win != nil {
		c.win.Destroy()
	}
	c.win = nil
}

func (c *Client) ShowMapDownloadDialog_4CC770() {
	c.mapsend.win = newWindowFromFile(c.GUI, "mapdnld.wnd", c.handleMapDownloadMessage_4CC890)
	c.mapsend.win.SetAllFuncs(c.handleMapDownloadInput_4CC830, nil, nil)
	mode := c.videoGetGameMode()
	x, y := mode.X, mode.Y
	max := videoGetMaxSize()
	if x > max.X {
		x = max.X
	}
	if y > max.Y {
		y = max.Y
	}
	c.mapsend.win.SetPos(image.Point{X: (x - 1024) / 2, Y: (y - 768) / 2})
	c.mapsend.win.ShowModal()
}

const (
	mapDownloadEscapeMapPathOffset_74828C = 1522936 // GAME.EXE 004CC85C.
	mapDownloadButtonMapPathOffset_748290 = 1522940 // GAME.EXE 004CC8CC.
	mapDownloadCancelButtonID             = 1601
)

func (c *Client) handleMapDownloadInput_4CC830(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	ekey, ok := ev.(gui.WindowKeyPress)
	if !ok {
		return nil
	}
	if ekey.Key != keybind.KeyEsc {
		return nil
	}
	if ekey.Pressed {
		clientPlaySoundSpecial(sound.SoundPermanentFizzle, 100)
		c.mapsend.abortAndClose(memmap.String(0x5D4594, mapDownloadEscapeMapPathOffset_74828C))
		noxflags.UnsetGame(noxflags.GameMapDownloadPending | noxflags.GameMapChangePending)
	}
	return gui.RawEventResp(1)
}

func (c *Client) handleMapDownloadMessage_4CC890(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	case *WindowControlActivated:
		id := ev.Control.ID()
		clientPlaySoundSpecial(sound.SoundButtonPress, 100)
		if id != mapDownloadCancelButtonID {
			return nil
		}
		c.mapsend.abortAndClose(memmap.String(0x5D4594, mapDownloadButtonMapPathOffset_748290))
		noxflags.UnsetGame(noxflags.GameMapDownloadPending | noxflags.GameMapChangePending)
		return gui.RawEventResp(1)
	}
	return nil
}
