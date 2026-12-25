package opennox

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
)

func TestHTTPMapDownloadFailureCancelAndRetry(t *testing.T) {
	const mapName = "estate"
	const previousMap = "previous map bytes"
	const previousRules, downloadedRules = "previous rules", "new rules"
	const expectedCRC = 0x2711b423
	mapFixture := filepath.Join(t.TempDir(), mapName+".map")
	downloadedMap := writeMapCRCFixture(t, mapFixture, expectedCRC)
	mismatchedMap := writeMapCRCFixture(t, mapFixture, expectedCRC+1)
	archive := func(mapData []byte, rules string) []byte {
		var buffer bytes.Buffer
		writer := zip.NewWriter(&buffer)
		for filename, data := range map[string][]byte{mapName + ".map": mapData, mapName + ".rul": []byte(rules)} {
			entry, err := writer.Create(filename)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := entry.Write(data); err != nil {
				t.Fatal(err)
			}
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		return buffer.Bytes()
	}
	goodZIP := archive(downloadedMap, downloadedRules)
	wrongZIP := archive(mismatchedMap, "wrong rules")

	var requests atomic.Int32
	requestCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead && r.URL.Path == "/api/v0/maps" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.Method != http.MethodGet || r.URL.Path != "/api/v0/maps/estate/download" {
			http.NotFound(w, r)
			return
		}
		switch requests.Add(1) {
		case 1:
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(goodZIP[:4])
		case 2:
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(goodZIP[:4])
			w.(http.Flusher).Flush()
			<-r.Context().Done()
			close(requestCanceled)
		case 3:
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(wrongZIP)
		case 4:
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(goodZIP)
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	mapDir, tempDir := t.TempDir(), t.TempDir()
	t.Setenv("TMPDIR", tempDir)
	t.Setenv("TMP", tempDir)
	mapPath := filepath.Join(mapDir, mapName, mapName+".map")
	if err := os.Mkdir(filepath.Dir(mapPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mapPath, []byte(previousMap), 0o644); err != nil {
		t.Fatal(err)
	}
	rulePath := filepath.Join(filepath.Dir(mapPath), mapName+".rul")
	if err := os.WriteFile(rulePath, []byte(previousRules), 0o644); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	download := &clientMapDownload{log: log}
	request := clientHTTPMapRequest{name: mapName, crc: expectedCRC}
	t.Cleanup(download.cancelHTTPMapDownload)
	address := strings.TrimPrefix(server.URL, "http://")
	checkFiles := func(wantMap, wantRules string) {
		t.Helper()
		for file, want := range map[string]string{mapPath: wantMap, rulePath: wantRules} {
			got, err := os.ReadFile(file)
			if err != nil || string(got) != want {
				t.Fatalf("%s bytes = %q, err = %v, want %q", file, got, err, want)
			}
		}
	}
	archives := func() []string {
		t.Helper()
		files, err := filepath.Glob(filepath.Join(tempDir, "nox_map_*.zip"))
		if err != nil {
			t.Fatal(err)
		}
		return files
	}
	checkArchivesGone := func() {
		t.Helper()
		if files := archives(); len(files) != 0 {
			t.Fatalf("finished transfer left temporary ZIPs %v", files)
		}
		if matches, err := filepath.Glob(filepath.Join(filepath.Dir(mapPath), ".map-download-*")); err != nil || len(matches) != 0 {
			t.Fatalf("finished transfer left a staged install: %v, %v", matches, err)
		}
	}

	download.startHTTPMapDownload(log, address, mapDir, request)
	download.setDownloadInProgress_4AB560(true)
	download.setCanLoadDownloadedMap_4AB570(true)
	if err := waitForHTTPMapDownload(t, download); !errors.Is(err, zip.ErrFormat) {
		t.Fatalf("first transfer error = %v, want invalid ZIP", err)
	}
	if download.Downloading() || download.canLoadDownloadedMap_5B1514 {
		t.Fatal("failed HTTP transfer did not clear the download and load flags")
	}
	checkFiles(previousMap, previousRules)
	checkArchivesGone()

	download.startHTTPMapDownload(log, address, mapDir, request)
	download.setDownloadInProgress_4AB560(true)
	deadline := time.Now().Add(5 * time.Second)
	for len(archives()) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("HTTP response did not open a temporary ZIP")
		}
		time.Sleep(time.Millisecond)
	}
	download.Cancel()
	select {
	case <-requestCanceled:
	case <-time.After(5 * time.Second):
		t.Fatal("cancel did not reach the HTTP server")
	}
	if download.Downloading() || download.httpTransfer != nil {
		t.Fatal("canceled HTTP transfer still owned by the map download")
	}
	checkFiles(previousMap, previousRules)
	checkArchivesGone()

	download.startHTTPMapDownload(log, address, mapDir, request)
	download.setDownloadInProgress_4AB560(true)
	if err := waitForHTTPMapDownload(t, download); err == nil || !strings.Contains(err.Error(), "map CRC mismatch") {
		t.Fatalf("wrong map error = %v, want CRC mismatch", err)
	}
	if download.Downloading() || download.canLoadDownloadedMap_5B1514 {
		t.Fatal("wrong map did not clear the download and load flags")
	}
	checkFiles(previousMap, previousRules)
	checkArchivesGone()

	download.startHTTPMapDownload(log, address, mapDir, request)
	download.setDownloadInProgress_4AB560(true)
	if err := waitForHTTPMapDownload(t, download); err != nil {
		t.Fatalf("retry failed: %v", err)
	}
	if download.Downloading() || !download.canLoadDownloadedMap_5B1514 {
		t.Fatal("successful HTTP transfer did not enable the map handoff")
	}
	checkFiles(string(downloadedMap), downloadedRules)
	checkArchivesGone()
	if done, err := download.pollHTTPMapDownload(); done || err != nil {
		t.Fatalf("completed transfer reported again: done = %t, err = %v", done, err)
	}
}

func TestHTTPMapDownloadRetiresSupersededRequest(t *testing.T) {
	const pending = noxflags.GameMapChangePending | noxflags.GameMapDownloadPending
	const initialCRC = 0x27de9016
	state := legacy.SoloMapRestoreInWorld(nil)
	oldFlags, oldSolo := noxflags.GetGame(), state.UseSavedMap_751F48
	oldFilename, oldCRC := legacy.CurrentMapFilename_409B30(), currentMapCRC_409B00()
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		state.UseSavedMap_751F48 = oldSolo
		legacy.SetCurrentMapFilename_409D70(oldFilename)
		setCurrentMapCRC_409B10(oldCRC)
	})
	state.UseSavedMap_751F48 = 0
	for _, test := range []struct {
		name, filename string
		crc            uint32
		retire         bool
	}{
		{name: "same map version", filename: `maps\Estate\Estate.MAP`, crc: initialCRC},
		{name: "different map", filename: "inferno.map", crc: initialCRC, retire: true},
		{name: "different CRC for the same map", filename: "estate.map", crc: initialCRC + 1, retire: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			noxflags.ResetGame()
			noxflags.SetGame(noxflags.GameModeArena | pending)
			legacy.SetCurrentMapFilename_409D70(test.filename)
			setCurrentMapCRC_409B10(test.crc)
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			dialog := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan error, 1)
			done <- errors.New("result from the earlier request")
			transfer := &clientHTTPMapTransfer{request: clientHTTPMapRequest{name: "estate", crc: initialCRC}, cancel: cancel, done: done}
			download := clientMapDownload{
				log: slog.New(slog.NewTextHandler(io.Discard, nil)), httpTransfer: transfer,
				progressDialog_748288: dialog, downloadInProgress_5B1510: true, canLoadDownloadedMap_5B1514: true,
			}
			t.Cleanup(download.cancelHTTPMapDownload)
			if got := download.retireSupersededHTTPMapDownload(); got != test.retire {
				t.Fatalf("retired earlier request = %t, want %t", got, test.retire)
			}
			if !test.retire {
				if ctx.Err() != nil || download.httpTransfer != transfer || !download.Downloading() ||
					noxflags.GetGame() != noxflags.GameModeArena|pending {
					t.Fatal("an identical map announcement changed the active transfer")
				}
				return
			}
			g.FreeDestroyed()
			if ctx.Err() != context.Canceled || download.Downloading() || download.canLoadDownloadedMap_5B1514 ||
				download.httpTransfer != nil || download.progressDialog_748288 != nil || g.OwnsWindow(dialog) {
				t.Fatal("earlier request still owns the transfer or progress dialog")
			}
			if got := noxflags.GetGame(); got != noxflags.GameModeArena|noxflags.GameMapChangePending {
				t.Fatalf("replacement announcement flags = %#x", got)
			}
		})
	}
}

func TestHTTPMapDownloadSwitchesForTheCurrentNativeOffer(t *testing.T) {
	state := legacy.SoloMapRestoreInWorld(nil)
	oldDir, oldMap, oldSolo := datapath.Data(), legacy.CurrentMapFilename_409B30(), state.UseSavedMap_751F48
	t.Cleanup(func() {
		datapath.SetData(oldDir)
		legacy.SetCurrentMapFilename_409D70(oldMap)
		state.UseSavedMap_751F48 = oldSolo
	})
	datapath.SetData(t.TempDir())
	legacy.SetCurrentMapFilename_409D70("inferno.map")
	state.UseSavedMap_751F48 = 0
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	done <- context.Canceled
	download := &clientMapDownload{
		log: slog.New(slog.NewTextHandler(io.Discard, nil)), udpReceiver: maps.NewNativeDownloader(datapath.Maps()),
		httpTransfer:              &clientHTTPMapTransfer{request: clientHTTPMapRequest{name: "inferno"}, cancel: cancel, done: done},
		downloadInProgress_5B1510: true, canLoadDownloadedMap_5B1514: true,
	}
	download.callbacks.setMapFilename = legacy.SetCurrentMapFilename_409D70
	download.callbacks.sendCancelMap = func() int {
		t.Fatal("valid offer failed")
		return 0
	}
	t.Cleanup(download.cancelHTTPMapDownload)
	t.Cleanup(download.udpReceiver.CancelAndCleanup)
	abort := []byte{byte(netmsg.MSG_MAP_SEND_ABORT), 1}
	if got := download.receiveMapDownloadAbort_492A1D(abort); got != len(abort) {
		t.Fatalf("old UDP abort consumed %d bytes", got)
	}
	offer := func(filename string) {
		t.Helper()
		packet := make([]byte, mapSendStartPacketSize_4929EE)
		packet[0] = byte(netmsg.MSG_MAP_SEND_START)
		binary.LittleEndian.PutUint32(packet[mapSendCompressedSizeOffset_4929C4:], 512)
		copy(packet[mapSendFilenameOffset_4929C7:], filename)
		if got := download.receiveMapDownloadOffer_4929C4(packet); got != len(packet) {
			t.Fatalf("offer for %q consumed %d bytes", filename, got)
		}
	}
	offer("estate.map")
	if download.useUDPTransfer || download.udpReceiver.DownloadOK() || ctx.Err() != nil || !download.Downloading() ||
		legacy.CurrentMapFilename_409B30() != "inferno.map" {
		t.Fatal("obsolete UDP traffic interrupted Inferno's HTTP request")
	}
	offer("inferno.map")
	if !download.useUDPTransfer || !download.udpReceiver.DownloadOK() || ctx.Err() != context.Canceled || download.httpTransfer != nil {
		t.Fatal("current UDP offer did not retire the HTTP request and open the native archive")
	}
}

func waitForHTTPMapDownload(t *testing.T, download *clientMapDownload) error {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if done, err := download.pollHTTPMapDownload(); done {
			return err
		}
		if time.Now().After(deadline) {
			t.Fatal("HTTP map transfer did not finish")
		}
		time.Sleep(time.Millisecond)
	}
}
