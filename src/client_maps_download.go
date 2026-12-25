package opennox

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"log/slog"
	"strings"

	"github.com/opennox/libs/binenc"
	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/datapath"
	noxlog "github.com/opennox/libs/log"
	"github.com/opennox/libs/maps"
	netmapsend "github.com/opennox/libs/noxnet/mapsend"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type clientMapDownload struct {
	owner                       *Server
	log                         *slog.Logger
	downloadInProgress_5B1510   bool // GAME.EXE 004AB564 writes it and 004AB6B8 checks it.
	canLoadDownloadedMap_5B1514 bool // GAME.EXE 004AB574 writes it and 004AB6CA checks it.
	httpTransfer                *clientHTTPMapTransfer
	useUDPTransfer              bool
	udpReceiver                 *maps.NativeDownloader // Owns the file, byte count and pending blocks used at 004AB7C0.
	progressDialog_748288       *gui.Window            // GAME.EXE 004CC930 destroys the download window.
	callbacks                   struct {
		setMapFilename  func(filename string)
		sendCancelMap   func() int
		sendReceivedMap func() int
	}
}

type clientHTTPMapTransfer struct {
	request clientHTTPMapRequest
	cancel  context.CancelFunc
	done    <-chan error
}

type clientHTTPMapRequest struct {
	name string
	crc  uint32
}

func (c *clientMapDownload) currentHTTPMapRequest() clientHTTPMapRequest {
	filename := c.owner.clientMapFilenameForLoad_43DED8()
	return clientHTTPMapRequest{
		name: strings.TrimSuffix(remoteMapFilename(filename), maps.Ext),
		crc:  c.owner.publishedMapCRC_409B00(),
	}
}

func (c *Client) beginMapDownloadTransport() {
	if c.mapsend.udpReceiver.DownloadOK() {
		return
	}
	port := server.InferHTTPPort(int(selectedLobbyUDPPort()))
	address := fmt.Sprintf("%s:%d", clientGetServerHost(), port)
	request := c.mapsend.currentHTTPMapRequest()
	c.mapsend.startHTTPMapDownload(c.Log, address, datapath.Data(maps.Dir), request)
}

func (c *clientMapDownload) startHTTPMapDownload(clientLog *slog.Logger, address, mapDir string, request clientHTTPMapRequest) {
	c.cancelHTTPMapDownload()
	ctx, cancel := context.WithCancel(context.Background())
	c.log.Info("checking map download API on server", "addr", address)
	cli, err := maps.NewClient(ctx, clientLog, address)
	if err != nil {
		if errors.Is(err, maps.ErrAPIUnsupported) {
			c.log.Info("map API check", "err", err)
		} else {
			c.log.Warn("cannot check map API", "err", err)
		}
		cancel()
		c.useUDPTransfer = true
		return
	}
	c.log.Info("map API supported")
	c.useUDPTransfer = false
	done := make(chan error, 1)
	c.httpTransfer = &clientHTTPMapTransfer{request: request, cancel: cancel, done: done}
	log := c.log
	log.Info("download start", "proto", "http", "name", request.name)
	go func() {
		err := cli.DownloadMapChecked(ctx, mapDir, request.name, func(path string) error {
			return checkMapFileCRC(path, request.crc)
		})
		_ = cli.Close()
		if err != nil {
			log.Error("download failed", "err", err)
		} else {
			log.Info("download complete")
		}
		done <- err
	}()
}

// retireSupersededHTTPMapDownload lets the next frame load the latest
// announcement from cache or request its version before resuming play.
func (c *clientMapDownload) retireSupersededHTTPMapDownload() bool {
	transfer := c.httpTransfer
	if transfer == nil || !c.owner.hasPendingClientMapFlags(noxflags.GameMapChangePending) ||
		transfer.request == c.currentHTTPMapRequest() {
		return false
	}
	c.log.Info("map announcement superseded HTTP download", "name", transfer.request.name)
	c.cancelHTTPMapDownload()
	c.closeMapDownloadDialog_4CC930()
	legacy.Nox_xxx_gui_43E1A0(0)
	c.setDownloadInProgress_4AB560(false)
	c.setCanLoadDownloadedMap_4AB570(false)
	c.owner.clearClientMapPending(noxflags.GameMapDownloadPending)
	return true
}

func (c *clientMapDownload) pollHTTPMapDownload() (done bool, err error) {
	transfer := c.httpTransfer
	if transfer == nil {
		return false, nil
	}
	select {
	case err := <-transfer.done:
		transfer.cancel()
		c.httpTransfer = nil
		c.setDownloadInProgress_4AB560(false)
		c.setCanLoadDownloadedMap_4AB570(err == nil)
		if err == nil {
			c.showMapDownloadProgress_4CC900(100)
		}
		return true, err
	default:
		return false, nil
	}
}

func (c *clientMapDownload) cancelHTTPMapDownload() {
	transfer := c.httpTransfer
	if transfer == nil {
		return
	}
	c.httpTransfer = nil
	transfer.cancel()
	// Retire the writer before another transfer can use the same map path.
	<-transfer.done
}

func (c *clientMapDownload) Init(client *Client) {
	c.owner = client.srv
	c.log = noxlog.WithSystem(client.Log, "mapsend")
	c.udpReceiver = maps.NewNativeDownloader(datapath.Maps())
	c.callbacks.setMapFilename = client.srv.setCurrentMapFilename_409D70
	c.callbacks.sendCancelMap = client.SendMapDownloadCancellation_43CAB0
	c.callbacks.sendReceivedMap = client.AcknowledgeMapDownload_43CA80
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

// cancelUDPMapDownload_4ABA90 notifies the host and retires the active
// archive and receiver state. GAME.EXE PE32 file offset 0x0ABA90.
func (c *clientMapDownload) cancelUDPMapDownload_4ABA90() {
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
	archivePath := mapArchivePath_4AC3EC(remoteMapPath(filename))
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
	mapSendBlockLengthOffset_492A10    = 4
	mapSendBlockPayloadOffset_492A00   = 6
)

// receiveMapDownloadOffer_4929C4 handles MSG_MAP_SEND_START.
// GAME.EXE PE32 file offset 0x929C4.
func (c *clientMapDownload) receiveMapDownloadOffer_4929C4(packet []byte) int {
	if len(packet) < mapSendStartPacketSize_4929EE {
		return -1
	}
	compressedSize := binary.LittleEndian.Uint32(packet[mapSendCompressedSizeOffset_4929C4:])
	mapName := binenc.CString(packet[mapSendFilenameOffset_4929C7:mapSendStartPacketSize_4929EE])
	if c.httpTransfer != nil && remoteMapFilename(mapName) != remoteMapFilename(c.owner.clientMapFilenameForLoad_43DED8()) {
		return mapSendStartPacketSize_4929EE
	}
	c.log.Info("download start", "proto", "udp", "name", strings.TrimSuffix(strings.ToLower(mapName), maps.Ext), "size", int(compressedSize))
	c.cancelHTTPMapDownload()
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
	if len(block.Data) == 0 || !c.udpReceiver.DownloadOK() {
		return 1 + n
	}
	c.writeMapDownloadBlock_4AB7C0(uint(block.Block), block.Data)
	// GAME.EXE 00492A10 reads the block length again after processing the data.
	consumed := mapSendBlockPayloadOffset_492A00 + int(binary.LittleEndian.Uint16(packet[mapSendBlockLengthOffset_492A10:]))
	if consumed > len(packet) {
		return -1
	}
	return consumed
}

// writeMapDownloadBlock_4AB7C0 drains received blocks in order and reports
// completion. GAME.EXE PE32 file offset 0xAB7C0.
func (c *clientMapDownload) writeMapDownloadBlock_4AB7C0(blockNumber uint, payload []byte) {
	if err := c.udpReceiver.WritePart(blockNumber, payload); err != nil {
		c.log.Error("map archive write failed", "err", err)
		c.callbacks.sendCancelMap()
		c.setDownloadInProgress_4AB560(false)
		c.setCanLoadDownloadedMap_4AB570(false)
		return
	}
	if c.udpReceiver.Complete() {
		c.completeUDPMapDownload_4AB969()
		return
	}
	written, total := c.udpReceiver.ProgressBytes()
	c.showMapDownloadProgress_4CC900(mapDownloadProgressPercent_4AB955(written, total))
}

// mapDownloadProgressPercent_4AB955 divides the unsigned written byte count
// by the signed archive size using the GAME.EXE startup x87 rounding mode.
func mapDownloadProgressPercent_4AB955(written, total uint) int {
	ratio := legacycrt.Div53TowardZero(float64(uint32(written)), float64(int32(total)))
	percent := legacycrt.Mul53TowardZero(ratio, 100)
	return int(legacycrt.TruncateSignedQWORDLow(percent))
}

// GAME.EXE 004AB969–004AB985 (PE32 0x0AB969–0x0AB985) closes the
// archive and updates both flags and the window before acknowledging receipt.
func (c *clientMapDownload) completeUDPMapDownload_4AB969() {
	c.udpReceiver.Reset()
	c.setDownloadInProgress_4AB560(false)
	c.setCanLoadDownloadedMap_4AB570(true)
	c.showMapDownloadProgress_4CC900(100)
	c.callbacks.sendReceivedMap()
}

// showMapDownloadProgress_4CC900 writes the progress control in mapdnld.wnd.
// GAME.EXE PE32 file offset 0xCC900.
func (c *clientMapDownload) showMapDownloadProgress_4CC900(percent int) int {
	progress := c.progressDialog_748288.ChildByID(mapDownloadProgressControlID)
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
	if c.httpTransfer != nil {
		return 1 + n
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
		c.cancelUDPMapDownload_4ABA90()
		return
	}
	c.setDownloadInProgress_4AB560(false)
	c.cancelHTTPMapDownload()
}

// finishDownloadCancellation_4CC86B clears the two loop control words and
// the pending map flags. GAME.EXE PE32 offsets 0x0CC86B and 0x0CC8D6.
func (c *clientMapDownload) finishDownloadCancellation_4CC86B() {
	c.setDownloadInProgress_4AB560(false)
	c.setCanLoadDownloadedMap_4AB570(false)
	c.owner.clearClientMapPending(noxflags.GameMapDownloadPending | noxflags.GameMapChangePending)
}

// closeMapDownloadDialog_4CC930 destroys the dialog and clears its owner.
// GAME.EXE PE32 file offset 0x0CC930.
func (c *clientMapDownload) closeMapDownloadDialog_4CC930() {
	c.progressDialog_748288.Destroy()
	c.progressDialog_748288 = nil
}

// ShowMapDownloadDialog_4CC770 installs the modal progress window.
// GAME.EXE PE32 file offset 0x0CC770.
func (c *Client) ShowMapDownloadDialog_4CC770() {
	dialog := newWindowFromFile(c.GUI, mapDownloadDialogFilename_5B4DDC, c.handleMapDownloadMessage_4CC890)
	c.mapsend.progressDialog_748288 = dialog
	dialog.SetAllFuncs(c.handleMapDownloadInput_4CC830, nil, nil)
	dialog.SetPos(mapDownloadDialogPosition_4CC7C4(c.configuredGameResolution(), videoGetMaxSize()))
	dialog.ShowModal()
}

// mapDownloadDialogPosition_4CC7C4 clamps the mode to the display bounds
// and centers the 1024x768 layout using signed PE32 arithmetic.
func mapDownloadDialogPosition_4CC7C4(gameMode, displayLimit image.Point) image.Point {
	width := min(int32(gameMode.X), int32(displayLimit.X))
	height := min(int32(gameMode.Y), int32(displayLimit.Y))
	return image.Pt(int((width-1024)/2), int((height-768)/2))
}

const (
	mapDownloadDialogFilename_5B4DDC      = "mapdnld.wnd"
	mapDownloadEscapeMapPathOffset_74828C = 0x74828C - 0x5D4594 // GAME.EXE 004CC85C.
	mapDownloadButtonMapPathOffset_748290 = 0x748290 - 0x5D4594 // GAME.EXE 004CC8CC.
	mapDownloadCancelButtonID             = 1601
	mapDownloadProgressControlID          = 1603   // GAME.EXE 004CC905.
	mapDownloadProgressMessage            = 0x4020 // GAME.EXE 004CC91D.
)

// handleMapDownloadInput_4CC830 restores the fallback map before canceling
// the transfer on Escape. GAME.EXE PE32 file offset 0x0CC830.
func (c *Client) handleMapDownloadInput_4CC830(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if ev == nil || uint32(ev.EventCode()) != gui.EventKeyPress {
		return nil
	}
	keyWord, pressWord := ev.EventArgsC()
	if uint32(keyWord) != uint32(keybind.KeyEsc) {
		return nil
	}
	if uint32(pressWord) == gui.KeyPressWord {
		clientPlaySoundSpecial(sound.SoundPermanentFizzle, 100)
		c.mapsend.closeMapDownloadDialog_4CC930()
		c.mapsend.callbacks.setMapFilename(memmap.String(0x5D4594, mapDownloadEscapeMapPathOffset_74828C))
		c.mapsend.Cancel()
		c.mapsend.finishDownloadCancellation_4CC86B()
	}
	return gui.RawEventResp(1)
}

// handleMapDownloadMessage_4CC890 cancels the transfer before restoring the
// fallback map when control 1601 is activated. GAME.EXE PE32 offset 0x0CC890.
func (c *Client) handleMapDownloadMessage_4CC890(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	case *WindowControlActivated:
		id := ev.Control.ID()
		clientPlaySoundSpecial(sound.SoundButtonPress, 100)
		if id != mapDownloadCancelButtonID {
			return nil
		}
		c.mapsend.closeMapDownloadDialog_4CC930()
		c.mapsend.Cancel()
		c.mapsend.callbacks.setMapFilename(memmap.String(0x5D4594, mapDownloadButtonMapPathOffset_748290))
		c.mapsend.finishDownloadCancellation_4CC86B()
		return gui.RawEventResp(1)
	}
	return nil
}
