package opennox

import (
	"bufio"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/opennox/libs/env"
	"github.com/opennox/libs/log"
	"github.com/opennox/opennox/v1/internal/diagnostics"
)

var (
	logFile    io.WriteCloser
	logFileMu  sync.Mutex
	logBuf     bufio.Writer
	logFileHnd = log.NewTextHandler(nil)
)

func init() {
	logFileHnd.SetLevel(slog.LevelDebug)
	log.AddHandler(logFileHnd)
}

func closeLog() {
	setLogFile(nil)
}

func setLogFile(w io.WriteCloser) {
	logFileMu.Lock()
	defer logFileMu.Unlock()
	if f := logFile; f != nil {
		_ = logBuf.Flush()
		_ = f.Close()
	}
	logFile = w
	if w == nil {
		logFileHnd.SetWriter(nil)
	} else {
		logBuf.Reset(w)
		logFileHnd.SetWriter(fileLogWriter{})
	}
}

type fileLogWriter struct{}

func (fileLogWriter) Write(p []byte) (int, error) {
	logFileMu.Lock()
	defer logFileMu.Unlock()
	if logFile == nil {
		return len(p), nil
	}
	return logBuf.Write(p)
}

func defaultLogDir() string {
	logDir := filepath.Dir(os.Args[0])
	if sdir := env.AppUserDir(); sdir != "" {
		logDir = sdir
	}
	return filepath.Join(logDir, "logs")
}

func openRuntimeLog(dir, reportDir string) (path string, finish func(), err error) {
	var session string
	switch {
	case reportDir != "":
		dir = reportDir
	case dir == "":
		session, err = diagnostics.NewSession(filepath.Join(defaultLogDir(), "sessions"))
		if err != nil {
			return "", nil, err
		}
		dir = session
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", nil, err
	}
	name := "opennox.log"
	if isDedicatedServer {
		name = "opennox-server.log"
	}
	path = filepath.Join(dir, name)
	var f io.WriteCloser
	if session != "" || reportDir != "" {
		f, err = diagnostics.OpenLog(path)
	} else {
		f, err = os.Create(path)
	}
	if err != nil {
		if session != "" {
			_ = os.Remove(session)
		}
		return path, nil, err
	}
	setLogFile(f)
	stopFlush := make(chan struct{})
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stopFlush:
				return
			case <-ticker.C:
				logFileMu.Lock()
				if logFile != nil {
					_ = logBuf.Flush()
				}
				logFileMu.Unlock()
			}
		}
	}()
	return path, func() {
		close(stopFlush)
		closeLog()
		if session != "" {
			diagnostics.FinishSession(session)
		}
	}, nil
}
