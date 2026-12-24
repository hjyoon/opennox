package maps

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMapDownloadRollsBackAfterCompanionInstallFails(t *testing.T) {
	const mapName = "estate"
	const oldMap, oldRules = "previous map", "previous rules"
	const newMap, newRules = "replacement map", "replacement rules"
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for name, data := range map[string]string{
		"a.rul": newRules, "art/picture.png": "picture",
		"estate.map": newMap, "z.rul": "replace read-only rules",
	} {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(entry, data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead && r.URL.Path == "/api/v0/maps" {
			w.Header().Set("Content-Type", "application/json")
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/api/v0/maps/estate/download" {
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(archive.Bytes())
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	mapRoot := t.TempDir()
	mapDir := filepath.Join(mapRoot, mapName)
	if err := os.Mkdir(mapDir, 0o700); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"a.rul": oldRules, "estate.map": oldMap, "z.rul": "read-only rules", "user.rul": "local settings"}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(mapDir, name), []byte(data), 0o640); err != nil {
			t.Fatal(err)
		}
	}
	protected := filepath.Join(mapDir, "z.rul")
	if err := os.Chmod(protected, 0o440); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(protected, 0o640) })

	ctx := context.Background()
	client, err := NewClient(ctx, slog.New(slog.NewTextHandler(io.Discard, nil)), strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	err = client.DownloadMapChecked(ctx, mapRoot, mapName, func(path string) error {
		got, err := os.ReadFile(path)
		if err == nil && string(got) != newMap {
			t.Errorf("staged map = %q, want %q", got, newMap)
		}
		original, rawErr := os.ReadFile(filepath.Join(mapDir, "estate.map"))
		if rawErr != nil || string(original) != oldMap {
			t.Errorf("map changed before validation: %q, %v", original, rawErr)
		}
		return err
	})
	if !errors.Is(err, fs.ErrPermission) || !strings.Contains(err.Error(), "z.rul") {
		t.Fatalf("download error = %v, want protected companion error", err)
	}
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(mapDir, name))
		if err != nil || string(got) != want {
			t.Errorf("stored %q = %q, want %q, error %v", name, got, want, err)
		}
	}
	entries, err := os.ReadDir(mapDir)
	if err != nil || len(entries) != len(files) {
		t.Errorf("rollback left unexpected directory entries: %v, %v", entries, err)
	}
}

func TestRawMapDownloadValidationRunsBeforeInstallation(t *testing.T) {
	const mapData, mapName = "raw map bytes", "estate"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead && r.URL.Path == "/api/v0/maps" {
			w.Header().Set("Content-Type", "application/json")
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/api/v0/maps/estate/download" {
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = io.WriteString(w, mapData)
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	ctx := context.Background()
	client, err := NewClient(ctx, slog.New(slog.NewTextHandler(io.Discard, nil)), strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	dest := t.TempDir()
	mapPath := filepath.Join(dest, mapName, mapName+Ext)
	rejected := errors.New("map was rejected")
	if err := client.DownloadMapChecked(ctx, dest, mapName, func(path string) error {
		got, err := os.ReadFile(path)
		if err != nil || string(got) != mapData {
			t.Fatalf("staged raw map = %q, want %q, error %v", got, mapData, err)
		}
		return rejected
	}); !errors.Is(err, rejected) {
		t.Fatalf("download error = %v, want %v", err, rejected)
	}
	if _, err := os.Stat(mapPath); !os.IsNotExist(err) {
		t.Fatalf("rejected raw download left a map behind: %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	defer cancel()
	if err := client.DownloadMapChecked(canceled, dest, mapName, func(string) error {
		cancel()
		return nil
	}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled download error = %v, want %v", err, context.Canceled)
	}
	if _, err := os.Stat(mapPath); !os.IsNotExist(err) {
		t.Fatalf("canceled raw download left a map behind: %v", err)
	}
	if err := client.DownloadMap(ctx, dest, mapName); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(mapPath); err != nil || string(got) != mapData {
		t.Fatalf("installed raw map = %q, want %q, error %v", got, mapData, err)
	}
}
