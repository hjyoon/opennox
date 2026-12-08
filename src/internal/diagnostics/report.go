package diagnostics

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/opennox/opennox/v1/internal/inputtrace"
)

type Settings struct {
	VideoWidth      int    `json:"video_width"`
	VideoHeight     int    `json:"video_height"`
	DisplayMode     string `json:"display_mode_request"`
	Language        string `json:"language"`
	AudioDisabled   bool   `json:"audio_disabled"`
	MouseTiming     bool   `json:"mouse_timing"`
	SlowFrameMillis int64  `json:"slow_frame_ms"`
}

func SaveSettings(dir string, settings Settings) error {
	return writeJSON(filepath.Join(dir, "settings.json"), settings)
}

type reportInfo struct {
	Started      time.Time `json:"started"`
	Finished     time.Time `json:"finished"`
	Version      string    `json:"version"`
	Revision     string    `json:"revision"`
	GoVersion    string    `json:"go_version"`
	OS           string    `json:"os"`
	OSRelease    string    `json:"os_release,omitempty"`
	Arch         string    `json:"arch"`
	ExitCode     int       `json:"exit_code"`
	LaunchError  string    `json:"launch_error,omitempty"`
	CaptureError string    `json:"capture_error,omitempty"`
}

// A write failure still lets the game finish and the report include any
// output captured before the failure.
type processOutput struct {
	log *Log
	err error
}

func (o *processOutput) Write(p []byte) (int, error) {
	if o.err == nil {
		_, o.err = o.log.Write(p)
	}
	return len(p), nil
}

// Run supervises a separate game process so early startup errors and panics
// are available even when the game logger or the configuration is unusable.
func Run(ctx context.Context, executable string, args []string, version, revision string, status io.Writer) (int, error) {
	base := filepath.Dir(executable)
	dir, err := NewSession(filepath.Join(base, "logs", "diagnostics"))
	if err != nil {
		if cache, cacheErr := os.UserCacheDir(); cacheErr == nil {
			dir, err = NewSession(filepath.Join(cache, "OpenNox", "diagnostics"))
		}
		if err != nil {
			return 1, fmt.Errorf("create diagnostics folder: %w", err)
		}
	}
	fmt.Fprintln(status, "OpenNox diagnostics folder:", dir)
	processLog, err := OpenLog(filepath.Join(dir, "process.log"))
	if err != nil {
		return 1, fmt.Errorf("capture process output: %w", err)
	}
	output := &processOutput{log: processLog}
	info := reportInfo{
		Started: time.Now(), Version: version, Revision: revision, GoVersion: runtime.Version(),
		OS: runtime.GOOS, OSRelease: systemVersion(ctx), Arch: runtime.GOARCH, ExitCode: -1,
	}
	if build, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range build.Settings {
			if setting.Key == "vcs.revision" {
				info.Revision = setting.Value
			}
		}
	}
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Env = append(cmd.Environ(), SessionDirEnv+"="+dir, "GOTRACEBACK=all")
	cmd.Stdout, cmd.Stderr = output, output
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			info.LaunchError = err.Error()
			fmt.Fprintln(output, "OpenNox process:", err)
		}
	}
	if cmd.ProcessState != nil {
		info.ExitCode = cmd.ProcessState.ExitCode()
	}
	info.Finished = time.Now()
	if err := errors.Join(output.err, processLog.Close()); err != nil {
		info.CaptureError = err.Error()
	}
	if err := writeJSON(filepath.Join(dir, "report.json"), info); err != nil {
		return 1, fmt.Errorf("write diagnostic summary: %w", err)
	}
	report, err := archiveReport(dir, base)
	if err != nil {
		return 1, fmt.Errorf("package diagnostic report: %w", err)
	}
	FinishSession(dir)
	fmt.Fprintln(status, "Review and share this report:", report)
	if info.ExitCode < 0 || info.LaunchError != "" {
		return 1, nil
	}
	return info.ExitCode, nil
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0600)
}

var xwisUser = regexp.MustCompile(`(?m)(\busing name user=)[^\r\n]*`)

func archiveReport(dir, base string) (string, error) {
	tmp, err := os.CreateTemp(dir, ".report-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	archive := zip.NewWriter(tmp)
	home, _ := os.UserHomeDir()
	for _, name := range []string{
		"report.json", "settings.json", "process.log.1", "process.log", "opennox.log.1", "opennox.log",
		inputtrace.Filename + ".1", inputtrace.Filename,
	} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if os.IsNotExist(err) && name != "report.json" {
			continue
		}
		if err != nil {
			return "", err
		}
		for _, path := range []string{base, home} {
			if path != "" && filepath.Dir(path) != path {
				data = bytes.ReplaceAll(data, []byte(path), []byte("[local folder]"))
				// Paths in the JSON summary are quoted and escaped.
				quoted, _ := json.Marshal(path)
				data = bytes.ReplaceAll(data, quoted[1:len(quoted)-1], []byte("[local folder]"))
			}
		}
		if filepath.Ext(name) != ".json" {
			data = xwisUser.ReplaceAll(data, []byte("${1}[redacted]"))
		}
		entry, err := archive.Create(name)
		if err != nil {
			return "", err
		}
		if _, err := entry.Write(data); err != nil {
			return "", err
		}
	}
	if err := errors.Join(archive.Close(), tmp.Close()); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "opennox-diagnostics.zip")
	return path, os.Rename(tmp.Name(), path)
}
