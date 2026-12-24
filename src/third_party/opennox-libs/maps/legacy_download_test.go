package maps

import (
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
			receiver.WritePart(1, []byte("ab"))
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
