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
	const downloadedMap = "new map bytes"
	var archive bytes.Buffer
	zipWriter := zip.NewWriter(&archive)
	w, err := zipWriter.Create(mapName + ".map")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, downloadedMap); err != nil {
		t.Fatal(err)
	}
	if err := zipWriter.Close(); err != nil {
		t.Fatal(err)
	}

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
			_, _ = w.Write(archive.Bytes()[:4])
		case 2:
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(archive.Bytes()[:4])
			w.(http.Flusher).Flush()
			<-r.Context().Done()
			close(requestCanceled)
		case 3:
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(archive.Bytes())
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
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	download := &clientMapDownload{log: log}
	t.Cleanup(download.cancelHTTPMapDownload)
	address := strings.TrimPrefix(server.URL, "http://")
	checkMap := func(want string) {
		t.Helper()
		got, err := os.ReadFile(mapPath)
		if err != nil || string(got) != want {
			t.Fatalf("map bytes = %q, err = %v, want %q", got, err, want)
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
	}

	download.startHTTPMapDownload(log, address, mapDir, mapName)
	download.setDownloadInProgress_4AB560(true)
	download.setCanLoadDownloadedMap_4AB570(true)
	if err := waitForHTTPMapDownload(t, download); !errors.Is(err, zip.ErrFormat) {
		t.Fatalf("first transfer error = %v, want invalid ZIP", err)
	}
	if download.Downloading() || download.canLoadDownloadedMap_5B1514 {
		t.Fatal("failed HTTP transfer did not clear the download and load flags")
	}
	checkMap(previousMap)
	checkArchivesGone()

	download.startHTTPMapDownload(log, address, mapDir, mapName)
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
	checkMap(previousMap)
	checkArchivesGone()

	download.startHTTPMapDownload(log, address, mapDir, mapName)
	download.setDownloadInProgress_4AB560(true)
	if err := waitForHTTPMapDownload(t, download); err != nil {
		t.Fatalf("retry failed: %v", err)
	}
	if download.Downloading() || !download.canLoadDownloadedMap_5B1514 {
		t.Fatal("successful HTTP transfer did not enable the map handoff")
	}
	checkMap(downloadedMap)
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
