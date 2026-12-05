package opennox

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/opennox/libs/binenc"
	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	noxlog "github.com/opennox/libs/log"
	"github.com/opennox/libs/maps"
	netmapsend "github.com/opennox/libs/noxnet/mapsend"
	"github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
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

func checkMapFileCRC(mapPath string, expectedCRC uint32) error {
	mapFile, err := cryptfile.OpenFile(mapPath, cryptfile.ReadOnly, crypt.MapKey)
	if err != nil {
		return err
	}
	defer mapFile.Close()
	mapCRC, err := readMapHeaderCRC_4AC458(mapFile)
	if err != nil {
		return err
	}
	if expectedCRC != 0 && mapCRC != expectedCRC {
		return fmt.Errorf("map CRC mismatch: got %#08x, expected %#08x", mapCRC, expectedCRC)
	}
	return nil
}

func mapArchivePath(mapPath string) string {
	return strings.TrimSuffix(mapPath, filepath.Ext(mapPath)) + ".nxz"
}

func restoreMapFromNXZ(mapPath string, expectedCRC uint32) error {
	mapPath = ifs.Normalize(mapPath)
	archivePath := mapArchivePath(mapPath)
	if _, err := ifs.Stat(archivePath); err != nil {
		return err
	}
	tempMap, err := os.CreateTemp(filepath.Dir(mapPath), ".map-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tempMap.Name())
	if err := tempMap.Close(); err != nil {
		return err
	}
	if err := cnxz.DecompressFile(archivePath, tempMap.Name()); err != nil {
		return fmt.Errorf("cannot decompress map %q: %w", archivePath, err)
	}
	if err := checkMapFileCRC(tempMap.Name(), expectedCRC); err != nil {
		return fmt.Errorf("cannot use map %q: %w", archivePath, err)
	}
	return ifs.Rename(tempMap.Name(), mapPath)
}

const validLocalMapStatus_43DF00 = legacy.MapFileOpened | legacy.MapFileCRCMatches

// remoteClientMapStatus_43DEF6 checks the local map as at GAME.EXE file offset
// 0x3DEF6, with OpenNox's additional recovery from a verified cached archive.
func remoteClientMapStatus_43DEF6(mapPath string, expectedCRC uint32) int {
	status := legacy.ValidateMapCRC_4CF470(mapPath, expectedCRC)
	if expectedCRC == 0 && checkMapFileCRC(mapPath, expectedCRC) != nil {
		// A zero CRC leaves the version unspecified, so require a readable header.
		status = 0
		if mapInfo, err := ifs.Stat(mapPath); err == nil && mapInfo.Mode().Perm()&0o222 == 0 {
			status = legacy.MapFileReadOnly
		}
	}
	if status&validLocalMapStatus_43DF00 == validLocalMapStatus_43DF00 || status&legacy.MapFileReadOnly != 0 {
		return status
	}
	if err := restoreMapFromNXZ(mapPath, expectedCRC); err == nil {
		gameLog.Printf("restored cached map: %q", filepath.Base(mapPath))
		return status | validLocalMapStatus_43DF00
	} else if !errors.Is(err, os.ErrNotExist) {
		gameLog.Println("restore cached map:", err)
	}
	return status
}

// makeMapFilesWritable_43E230 grants write access to the map and its archive
// after the player confirms the overwrite. GAME.EXE PE32 file offset 0x3E230.
func makeMapFilesWritable_43E230(mapPath string) error {
	// GAME.EXE 0043E245 changes the map before 0043E262 changes the archive.
	for _, filename := range []string{mapPath, mapArchivePath(mapPath)} {
		filename = ifs.Normalize(filename)
		info, err := os.Stat(filename)
		if err != nil {
			return err
		}
		if err := os.Chmod(filename, info.Mode()|0o600); err != nil {
			return err
		}
	}
	return nil
}

type clientMapDownload struct {
	log                         *slog.Logger
	downloadInProgress_5B1510   bool // GAME.EXE 004AB564 writes it and 004AB6B8 checks it.
	canLoadDownloadedMap_5B1514 bool // GAME.EXE 004AB574 writes it and 004AB6CA checks it.
	cancelHTTP                  func()
	httpResult                  <-chan error
	useUDPTransfer              bool
	udpReceiver                 *maps.NativeDownloader // Owns the file, byte count and pending blocks used at 004AB7C0.
	dialog_748288               *gui.Window            // GAME.EXE 004CC930 destroys the download window.
	callbacks                   struct {
		setMapFilename  func(filename string)
		sendCancelMap   func() int
		sendReceivedMap func() int
	}
}

func (c *clientMapDownload) Init(client *Client) {
	c.log = noxlog.WithSystem(client.Log, "mapsend")
	c.udpReceiver = maps.NewNativeDownloader(datapath.Maps())
	c.callbacks.setMapFilename = client.srv.setCurrentMapFilename_409D70
	c.callbacks.sendCancelMap = client.Nox_xxx_cliSendCancelMap_43CAB0
	c.callbacks.sendReceivedMap = client.Nox_xxx_netMapReceived_43CA80
}

func (c *clientMapDownload) Downloading() bool {
	return c.downloadInProgress_5B1510
}

// setDownloadInProgress_4AB560 writes the loop control flag. GAME.EXE PE32 file offset 0xAB560.
func (c *clientMapDownload) setDownloadInProgress_4AB560(inProgress bool) {
	c.downloadInProgress_5B1510 = inProgress
}

// setCanLoadDownloadedMap_4AB570 writes the result of the download. GAME.EXE PE32 file offset 0xAB570.
func (c *clientMapDownload) setCanLoadDownloadedMap_4AB570(canLoad bool) {
	c.canLoadDownloadedMap_5B1514 = canLoad
}

func (c *clientMapDownload) cancelUDPMapDownload() {
	if c.udpReceiver.DownloadOK() {
		c.callbacks.sendCancelMap()
		c.udpReceiver.CancelAndCleanup()
	}
}

// startUDPMapDownload_4ABAD0 opens the compressed map for a native transfer.
// GAME.EXE PE32 file offset 0xABAD0.
func (c *clientMapDownload) startUDPMapDownload_4ABAD0(mapName string, compressedSize uint) error {
	filename := remoteMapFilename(mapName)
	if filename == "" {
		return errors.New("empty name")
	}
	if compressedSize == 0 {
		return errors.New("invalid size")
	}
	archivePath := mapArchivePath(remoteMapPath(filename))
	c.log.Info("downloading map to", "path", archivePath)
	if err := c.udpReceiver.Start(archivePath, compressedSize); err != nil {
		return err
	}
	c.callbacks.setMapFilename(filename)
	return nil
}

const (
	mapSendStartPacketSize_4929EE      = 0x58
	mapSendCompressedSizeOffset_4929C4 = 4
	mapSendFilenameOffset_4929C7       = 8
)

// receiveMapDownloadOffer_4929C4 handles MSG_MAP_SEND_START.
// GAME.EXE PE32 file offset 0x929C4.
func (c *clientMapDownload) receiveMapDownloadOffer_4929C4(packet []byte) int {
	if len(packet) < mapSendStartPacketSize_4929EE {
		return -1
	}
	compressedSize := binary.LittleEndian.Uint32(packet[mapSendCompressedSizeOffset_4929C4:])
	mapName := binenc.CString(packet[mapSendFilenameOffset_4929C7:mapSendStartPacketSize_4929EE])
	c.log.Info("download start", "proto", "udp", "name", strings.TrimSuffix(strings.ToLower(mapName), maps.Ext), "size", int(compressedSize))
	c.useUDPTransfer = true
	if err := c.startUDPMapDownload_4ABAD0(mapName, uint(compressedSize)); err != nil {
		c.log.Error("download start failed", "err", err)
		c.callbacks.sendCancelMap()
		c.setDownloadInProgress_4AB560(false)
		c.setCanLoadDownloadedMap_4AB570(false)
	}
	return mapSendStartPacketSize_4929EE
}

// receiveMapDownloadBlock_4929F6 handles MSG_MAP_SEND_PACKET.
// GAME.EXE PE32 file offset 0x929F6. The block, byte count and payload begin
// at offsets 2, 4 and 6, respectively.
func (c *clientMapDownload) receiveMapDownloadBlock_4929F6(packet []byte) int {
	var block netmapsend.MsgMapSendPacket
	n, err := block.Decode(packet[1:])
	if err != nil {
		return -1
	}
	if len(block.Data) != 0 && c.udpReceiver.DownloadOK() {
		c.writeMapDownloadBlock_4AB7C0(uint(block.Block), block.Data)
	}
	return 1 + n
}

// writeMapDownloadBlock_4AB7C0 drains received blocks in order and reports
// completion. GAME.EXE PE32 file offset 0xAB7C0.
func (c *clientMapDownload) writeMapDownloadBlock_4AB7C0(blockNumber uint, payload []byte) {
	c.udpReceiver.WritePart(blockNumber, payload)
	if c.udpReceiver.Complete() {
		c.udpReceiver.Reset() // GAME.EXE 004AB969 closes the archive before the completion notice.
		c.setDownloadInProgress_4AB560(false)
		c.setCanLoadDownloadedMap_4AB570(true)
		c.showMapDownloadProgress_4CC900(100)
		c.callbacks.sendReceivedMap()
	} else {
		c.showMapDownloadProgress_4CC900(int(c.udpReceiver.Progress() * 100.0))
	}
}

// showMapDownloadProgress_4CC900 writes the progress control in mapdnld.wnd.
// GAME.EXE PE32 file offset 0xCC900.
func (c *clientMapDownload) showMapDownloadProgress_4CC900(percent int) int {
	progress := c.dialog_748288.ChildByID(mapDownloadProgressControlID)
	return gui.EventRespInt(progress.DispatchWindowMessage(gui.AsWindowEvent(mapDownloadProgressMessage, uintptr(uint8(percent)), 0)))
}

// receiveMapDownloadAbort_492A1D handles MSG_MAP_SEND_ABORT.
// GAME.EXE PE32 file offset 0x92A1D calls the archive cleanup at 004AB720.
func (c *clientMapDownload) receiveMapDownloadAbort_492A1D(packet []byte) int {
	var abort netmapsend.MsgMapSendAbort
	n, err := abort.Decode(packet[1:])
	if err != nil {
		return -1
	}
	c.log.Info("download aborted by the server", "code", abort.Code)
	c.udpReceiver.CancelAndDelete()
	c.setDownloadInProgress_4AB560(false)
	c.setCanLoadDownloadedMap_4AB570(false)
	return 1 + n
}

func (c *clientMapDownload) Cancel() {
	c.log.Info("map download cancelled")
	if c.useUDPTransfer {
		c.cancelUDPMapDownload()
		return
	}
	c.setDownloadInProgress_4AB560(false)
	if c.cancelHTTP != nil {
		c.cancelHTTP()
		c.cancelHTTP = nil
		if err := <-c.httpResult; err != nil && err != context.Canceled {
			c.log.Error("map download failed", "err", err)
		}
		c.httpResult = nil
	}
}

func (c *clientMapDownload) closeAndCancelDownload(fallbackMapFilename string) {
	c.closeMapDownloadDialog_4CC930()
	c.Cancel()
	c.callbacks.setMapFilename(fallbackMapFilename)
	c.setDownloadInProgress_4AB560(false)
	c.setCanLoadDownloadedMap_4AB570(false)
}

func (c *clientMapDownload) closeMapDownloadDialog_4CC930() {
	if c.dialog_748288 != nil {
		c.dialog_748288.Destroy()
	}
	c.dialog_748288 = nil
}

func (c *Client) ShowMapDownloadDialog_4CC770() {
	dialog := newWindowFromFile(c.GUI, "mapdnld.wnd", c.handleMapDownloadMessage_4CC890)
	c.mapsend.dialog_748288 = dialog
	dialog.SetAllFuncs(c.handleMapDownloadInput_4CC830, nil, nil)
	mode := c.videoGetGameMode()
	x, y := mode.X, mode.Y
	max := videoGetMaxSize()
	if x > max.X {
		x = max.X
	}
	if y > max.Y {
		y = max.Y
	}
	dialog.SetPos(image.Point{X: (x - 1024) / 2, Y: (y - 768) / 2})
	dialog.ShowModal()
}

const (
	mapDownloadEscapeMapPathOffset_74828C = 0x74828C - 0x5D4594 // GAME.EXE 004CC85C.
	mapDownloadButtonMapPathOffset_748290 = 0x748290 - 0x5D4594 // GAME.EXE 004CC8CC.
	mapDownloadCancelButtonID             = 1601
	mapDownloadProgressControlID          = 1603   // GAME.EXE 004CC905.
	mapDownloadProgressMessage            = 0x4020 // GAME.EXE 004CC91D.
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
		c.mapsend.closeAndCancelDownload(memmap.String(0x5D4594, mapDownloadEscapeMapPathOffset_74828C))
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
		c.mapsend.closeAndCancelDownload(memmap.String(0x5D4594, mapDownloadButtonMapPathOffset_748290))
		noxflags.UnsetGame(noxflags.GameMapDownloadPending | noxflags.GameMapChangePending)
		return gui.RawEventResp(1)
	}
	return nil
}
