package diagnostics

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opennox/opennox/v1/internal/inputtrace"
)

func TestLogRetainsTwoSegments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "opennox.log")
	log, err := OpenLog(path)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	for i := byte('a'); i <= 'c'; i++ {
		data := bytes.Repeat([]byte{i}, logBytes)
		if n, err := log.Write(data); err != nil || n != len(data) {
			t.Fatalf("segment %c: wrote %d bytes, error %v", i, n, err)
		}
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	for filename, want := range map[string]byte{path: 'c', path + ".1": 'b'} {
		got, err := os.ReadFile(filename)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, bytes.Repeat([]byte{want}, logBytes)) {
			t.Fatalf("wrong retained data in %s", filename)
		}
	}
}

func TestSessionRetentionKeepsActiveSession(t *testing.T) {
	root := t.TempDir()
	active, err := NewSession(root)
	if err != nil {
		t.Fatal(err)
	}
	for range keptSessions + 2 {
		dir, err := NewSession(root)
		if err != nil {
			t.Fatal(err)
		}
		FinishSession(dir)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != keptSessions+1 {
		t.Fatalf("got %d sessions, want %d", len(entries), keptSessions+1)
	}
	if _, err := os.Stat(active); err != nil {
		t.Fatalf("active session was pruned: %v", err)
	}
}

func TestReportCollectsFailedChild(t *testing.T) {
	current, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	child := filepath.Join(root, filepath.Base(current))
	data, err := os.ReadFile(current)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(child, data, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OPENNOX_DIAGNOSTIC_TEST_CHILD", "1")
	var status bytes.Buffer
	code, err := Run(t.Context(), child, []string{"-test.run=^TestDiagnosticsChildProcess$"}, "test-version", "test-revision", &status)
	if err != nil || code != 7 {
		t.Fatalf("child exit = %d, error = %v, status = %q", code, err, status.String())
	}
	files := readTestReport(t, root)
	if len(files) != 6 || !strings.Contains(files["process.log"], "early startup error") ||
		!strings.Contains(files["process.log"], "standard output") ||
		!strings.Contains(files["opennox.log"], "user=[redacted]") ||
		!strings.Contains(files[inputtrace.Filename], `"stage":"trace_end"`) ||
		!strings.Contains(files[inputtrace.Filename+".1"], `"stage":"queued"`) {
		t.Fatalf("unexpected report files: %v", files)
	}
	for name, content := range files {
		if strings.Contains(content, root) || strings.Contains(content, "private-test-name") || strings.Contains(content, "private-test-config") {
			t.Errorf("private fixture leaked into %s", name)
		}
	}
	var info reportInfo
	if err := json.Unmarshal([]byte(files["report.json"]), &info); err != nil || info.ExitCode != 7 || info.Version != "test-version" {
		t.Fatalf("report info = %+v, error = %v", info, err)
	}
}

func TestDiagnosticsChildProcess(t *testing.T) {
	dir := os.Getenv(SessionDirEnv)
	if os.Getenv("OPENNOX_DIAGNOSTIC_TEST_CHILD") != "1" || dir == "" {
		return
	}
	if err := SaveSettings(dir, Settings{MouseTiming: true}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "opennox.log"), []byte("INFO [xwis] using name user=private-test-name\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "opennox.yml"), []byte("private-test-config"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, inputtrace.Filename)
	if err := os.WriteFile(path+".1", []byte("{\"stage\":\"queued\",\"id\":1}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	traceFile, err := OpenLog(path)
	if err != nil {
		t.Fatal(err)
	}
	trace := inputtrace.New(traceFile)
	trace.Record(inputtrace.Event{Stage: "applied", ID: 1})
	if err := trace.Close(); err != nil {
		t.Fatal(err)
	}
	fmt.Fprintln(os.Stdout, "standard output")
	fmt.Fprintln(os.Stderr, "early startup error in", dir)
	os.Exit(7)
}

func TestReportCollectsMissingExecutable(t *testing.T) {
	root := t.TempDir()
	code, err := Run(context.Background(), filepath.Join(root, "missing"), nil, "test", "test", io.Discard)
	if err != nil || code != 1 {
		t.Fatalf("missing executable exit = %d, error = %v", code, err)
	}
	files := readTestReport(t, root)
	var info reportInfo
	if err := json.Unmarshal([]byte(files["report.json"]), &info); err != nil || info.ExitCode != -1 || info.LaunchError == "" {
		t.Fatalf("missing executable report = %+v, error = %v", info, err)
	}
}

func readTestReport(t *testing.T, root string) map[string]string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root, "logs", "diagnostics", "run-*", "opennox-diagnostics.zip"))
	if err != nil || len(files) != 1 {
		t.Fatalf("diagnostic archives: %v, error = %v", files, err)
	}
	archive, err := zip.OpenReader(files[0])
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	out := make(map[string]string)
	for _, file := range archive.File {
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		out[file.Name] = string(data)
	}
	return out
}
