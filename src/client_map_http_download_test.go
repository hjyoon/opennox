package opennox

import (
	"archive/zip"
	"bytes"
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

	download.startHTTPMapDownload(log, address, mapDir, mapName, expectedCRC)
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

	download.startHTTPMapDownload(log, address, mapDir, mapName, expectedCRC)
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

	download.startHTTPMapDownload(log, address, mapDir, mapName, expectedCRC)
	download.setDownloadInProgress_4AB560(true)
	if err := waitForHTTPMapDownload(t, download); err == nil || !strings.Contains(err.Error(), "map CRC mismatch") {
		t.Fatalf("wrong map error = %v, want CRC mismatch", err)
	}
	if download.Downloading() || download.canLoadDownloadedMap_5B1514 {
		t.Fatal("wrong map did not clear the download and load flags")
	}
	checkFiles(previousMap, previousRules)
	checkArchivesGone()

	download.startHTTPMapDownload(log, address, mapDir, mapName, expectedCRC)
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
