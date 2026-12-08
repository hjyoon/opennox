package diagnostics

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	SessionDirEnv = "NOX_DIAGNOSTICS_SESSION"
	sessionPrefix = "run-"
	keptSessions  = 5
	logBytes      = 4 << 20
)

func NewSession(root string) (string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	return os.MkdirTemp(root, sessionPrefix+time.Now().UTC().Format("20060102T150405Z")+"-")
}

// FinishSession retains recent completed sessions. A running or interrupted
// session remains available for inspection even if another instance exits.
func FinishSession(dir string) {
	const marker = ".complete"
	if err := os.WriteFile(filepath.Join(dir, marker), nil, 0600); err != nil {
		return
	}
	root := filepath.Dir(dir)
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	type completed struct {
		path string
		at   time.Time
	}
	var finished []completed
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), sessionPrefix) {
			continue
		}
		path := filepath.Join(root, entry.Name())
		if info, err := os.Stat(filepath.Join(path, marker)); err == nil && info.Mode().IsRegular() {
			finished = append(finished, completed{path, info.ModTime()})
		}
	}
	sort.Slice(finished, func(i, j int) bool {
		if finished[i].path == dir || finished[j].path == dir {
			return finished[i].path == dir && finished[j].path != dir
		}
		if finished[i].at.Equal(finished[j].at) {
			return finished[i].path > finished[j].path
		}
		return finished[i].at.After(finished[j].at)
	})
	for _, old := range finished[min(keptSessions, len(finished)):] {
		_ = os.RemoveAll(old.path)
	}
}

// Log keeps the most recent two segments. Callers serialize writes and Close.
type Log struct {
	path string
	file *os.File
	size int
}

func OpenLog(path string) (*Log, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	return &Log{path: path, file: f}, nil
}

func (l *Log) Write(p []byte) (int, error) {
	if l.file == nil {
		return 0, os.ErrClosed
	}
	dropped := max(len(p)-logBytes, 0)
	p = p[dropped:]
	if l.size+len(p) > logBytes {
		if err := l.rotate(); err != nil {
			return 0, err
		}
	}
	n, err := l.file.Write(p)
	l.size += n
	return n + dropped, err
}

func (l *Log) rotate() error {
	if err := l.Close(); err != nil {
		return err
	}
	if err := os.Rename(l.path, l.path+".1"); err != nil {
		return err
	}
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	l.file, l.size = f, 0
	return nil
}

func (l *Log) Close() error {
	if l.file == nil {
		return nil
	}
	f := l.file
	l.file = nil
	return f.Close()
}
