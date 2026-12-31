package maps

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestNativeCancellationDeletesOpenedArchive4ABA90(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	const archive = "pending.nxz"
	const previousMap = "pending.map"

	for _, cancel := range []struct {
		name   string
		finish func(*NativeDownloader)
	}{
		{"client cancellation", (*NativeDownloader).CancelAndCleanup},
		{"server abort", (*NativeDownloader).CancelAndDelete},
	} {
		t.Run(cancel.name, func(t *testing.T) {
			if err := os.WriteFile(archive, []byte("prior partial archive"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(previousMap, []byte("previous map"), 0o600); err != nil {
				t.Fatal(err)
			}
			receiver := NewNativeDownloader(dir)
			t.Cleanup(receiver.Reset)
			if err := receiver.Start(archive, 3); err != nil {
				t.Fatal(err)
			}
			if err := receiver.WritePart(1, []byte("ab")); err != nil {
				t.Fatal(err)
			}
			cancel.finish(receiver)
			if _, err := os.Stat(archive); !os.IsNotExist(err) {
				t.Fatalf("the archive opened as a relative path survived cancellation: %v", err)
			}
			if data, err := os.ReadFile(previousMap); err != nil || string(data) != "previous map" {
				t.Fatalf("cancellation changed the previous map: data=%q, err=%v", data, err)
			}
			written, total := receiver.ProgressBytes()
			if receiver.DownloadOK() || receiver.Complete() || written != 0 || total != 0 {
				t.Fatalf("cancelled transfer still has state: %+v", receiver)
			}
		})
	}
}

func TestNativeMapDirectoryFailureKeepsPriorFiles(t *testing.T) {
	root := t.TempDir()
	blocker := filepath.Join(root, "maps")
	if err := os.WriteFile(blocker, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	receiver := NewNativeDownloader(root)
	t.Cleanup(receiver.Reset)
	if err := receiver.Start(filepath.Join(blocker, "arena", "arena.nxz"), 3); err == nil {
		t.Fatal("started with an ordinary file in the directory path")
	}
	if receiver.DownloadOK() || receiver.archivePath_7141E4 != "" {
		t.Fatal("directory failure retained an archive")
	}
	receiver.CancelAndCleanup()
	if b, err := os.ReadFile(blocker); err != nil || string(b) != "existing" {
		t.Fatalf("directory failure changed existing file: %q %v", b, err)
	}
	if err := receiver.Start(filepath.Join(root, "retry", "arena.nxz"), 3); err != nil {
		t.Fatal(err)
	}
}

func TestNativeMapOpenFailureKeepsCleanupPathEmpty4ABD6E(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "not-an-archive.nxz")
	if err := os.Mkdir(archive, 0o700); err != nil {
		t.Fatal(err)
	}
	receiver := NewNativeDownloader(dir)
	if err := receiver.Start(archive, 3); err == nil {
		receiver.Reset()
		t.Fatal("opened a directory as an archive")
	}
	if receiver.DownloadOK() || receiver.archivePath_7141E4 != "" {
		t.Fatalf("failed open retained a cleanup path: %q", receiver.archivePath_7141E4)
	}
}

func TestNativeMapWriteFailureRetiresArchiveAndAllowsRetry4AB7FD(t *testing.T) {
	for _, queued := range []bool{false, true} {
		name := "direct block"
		if queued {
			name = "queued block"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			archive := filepath.Join(dir, "arena.nxz")
			receiver := NewNativeDownloader(dir)
			t.Cleanup(receiver.Reset)
			if err := receiver.Start(archive, 3); err != nil {
				t.Fatal(err)
			}
			nextPacket := uint(1)
			if queued {
				receiver.queueBlock_4AB820(1, []byte("map"))
				nextPacket = 2
			}
			if err := receiver.archiveFile_7141D4.Close(); err != nil {
				t.Fatal(err)
			}
			if err := receiver.WritePart(nextPacket, []byte("map")); !errors.Is(err, os.ErrClosed) {
				t.Fatalf("archive write error = %v, want closed file", err)
			}
			if receiver.DownloadOK() || receiver.Complete() || receiver.firstPending_7141E8 != nil {
				t.Fatal("failed write left the transfer active or kept pending blocks")
			}
			if _, err := os.Stat(archive); !os.IsNotExist(err) {
				t.Fatalf("partial archive still present after write failure: %v", err)
			}
			if err := receiver.Start(archive, 3); err != nil {
				t.Fatal(err)
			}
			if err := receiver.WritePart(1, []byte("map")); err != nil || !receiver.Complete() {
				t.Fatalf("retry completed = %v, err = %v", receiver.Complete(), err)
			}
			receiver.Reset()
			if data, err := os.ReadFile(archive); err != nil || string(data) != "map" {
				t.Fatalf("retried archive bytes = %q, err = %v", data, err)
			}
		})
	}
}
