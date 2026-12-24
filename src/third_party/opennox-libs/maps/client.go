package maps

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/ifs"
)

const (
	DefaultPort      = common.GameHTTPPort
	mapFileSizeLimit = 30 * 1024 * 1024 // 30 MB
)

var (
	ErrAPIUnsupported = errors.New("map API not supported")
	ErrNotFound       = errors.New("map not found")
)

type Client struct {
	log  *slog.Logger
	cli  *http.Client
	base string
}

func NewClient(ctx context.Context, log *slog.Logger, addr string) (*Client, error) {
	if addr == "" {
		return nil, errors.New("no address")
	}
	if !strings.Contains(addr, ":") {
		addr = fmt.Sprintf("%s:%d", addr, DefaultPort)
	}
	url := fmt.Sprintf("http://%s", addr)
	cli := &Client{
		log:  log,
		cli:  http.DefaultClient,
		base: url,
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	err := cli.checkAPI(ctx)
	if err != nil {
		return nil, err
	}
	return cli, nil
}

func (c *Client) Close() error {
	return nil
}

func (c *Client) checkAPI(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "HEAD", c.base+"/api/v0/maps", nil)
	if err != nil {
		return err
	}
	resp, err := c.cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ErrAPIUnsupported
	}
	if typ := resp.Header.Get("Content-Type"); typ != "" {
		if strings.HasPrefix(typ, "text/") {
			return ErrAPIUnsupported
		}
	}
	return nil
}

// limitReader returns a Reader that reads from r but stops with an error after n bytes.
func limitReader(r io.Reader, n int64) io.Reader { return &limitedReader{r, n} }

// A limitedReader reads from R but limits the amount of data returned to just N bytes.
// Each call to Read updates N to reflect the new amount remaining.
// Read returns error when N <= 0. It returns EOF when the underlying R returns EOF.
type limitedReader struct {
	R io.Reader // underlying reader
	N int64     // max bytes remaining
}

func (l *limitedReader) Read(p []byte) (n int, err error) {
	if l.N <= 0 {
		return 0, errors.New("file download limit reached")
	}
	if int64(len(p)) > l.N {
		p = p[0:l.N]
	}
	n, err = l.R.Read(p)
	l.N -= int64(n)
	return
}

// DownloadMap with a given name to dest.
func (c *Client) DownloadMap(ctx context.Context, dest string, name string) error {
	return c.DownloadMapChecked(ctx, dest, name, nil)
}

// DownloadMapChecked checks the staged MAP before installing it and its companion files.
func (c *Client) DownloadMapChecked(ctx context.Context, dest, name string, check func(mapPath string) error) error {
	name = filepath.ToSlash(name)
	name = path.Base(name)
	name = strings.TrimSuffix(strings.ToLower(name), Ext)
	if name == "." || !filepath.IsLocal(name) {
		return fmt.Errorf("invalid map name %q", name)
	}
	url := c.base + "/api/v0/maps/" + name + "/download"
	c.log.Info("GET", "url", url)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("cannot create request: %w", err)
	}
	req.Header.Set("Accept", contentTypeZIP+", */*;q=0.8")
	resp, err := c.cli.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNotImplemented:
		return ErrAPIUnsupported
	case http.StatusNotFound:
		return ErrNotFound
	default:
		return fmt.Errorf("status: %s", resp.Status)
	case http.StatusOK:
	}
	contentType := resp.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "text/") {
		return ErrAPIUnsupported
	}
	mapDir, err := filepath.Abs(ifs.Normalize(filepath.Join(dest, name)))
	if err != nil {
		return err
	}
	installed := false
	if err := os.Mkdir(mapDir, 0o777); err == nil {
		// Failed downloads leave an existing map directory alone. An empty
		// directory created for this download can be removed after cleanup.
		defer func() {
			if !installed {
				_ = os.Remove(mapDir)
			}
		}()
	} else if !os.IsExist(err) {
		return fmt.Errorf("cannot create map directory: %w", err)
	}
	stageDir, err := os.MkdirTemp(mapDir, ".map-download-*")
	if err != nil {
		return fmt.Errorf("cannot stage map download: %w", err)
	}
	preserveStage := false
	defer func() {
		if !preserveStage {
			_ = os.RemoveAll(stageDir)
		}
	}()
	incoming := filepath.Join(stageDir, "incoming")
	if err := os.Mkdir(incoming, 0o700); err != nil {
		return err
	}
	staged, err := os.OpenRoot(incoming)
	if err != nil {
		return err
	}
	mapFile := name + Ext
	reader := limitReader(resp.Body, mapFileSizeLimit)
	if contentType == contentTypeZIP {
		err = c.unpackMapDownload(ctx, staged, reader)
	} else {
		err = writeMapDownloadFile(staged, mapFile, reader)
	}
	if err := errors.Join(err, staged.Close()); err != nil {
		return err
	}
	if check != nil {
		if err := check(filepath.Join(incoming, mapFile)); err != nil {
			return fmt.Errorf("check downloaded map: %w", err)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	root, err := os.OpenRoot(mapDir)
	if err != nil {
		return err
	}
	defer root.Close()
	preserveStage, err = installMapDownload(ctx, root, filepath.Base(stageDir), mapFile)
	installed = err == nil
	return err
}

func (c *Client) unpackMapDownload(ctx context.Context, dest *os.Root, body io.Reader) error {
	tmp, err := os.CreateTemp("", "nox_map_*.zip")
	if err != nil {
		return fmt.Errorf("cannot create temporary zip archive: %w", err)
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	size, err := io.Copy(tmp, body)
	if err != nil {
		return fmt.Errorf("cannot copy zip archive: %w", err)
	}
	c.log.Info("unpacking map zip archive", "name", tmp.Name())
	archive, err := zip.NewReader(tmp, size)
	if err != nil {
		return fmt.Errorf("zip read failed: %w", err)
	}
	for _, entry := range archive.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		name := strings.ToLower(entry.Name)
		if entry.FileInfo().IsDir() || !IsAllowedFile(name) {
			continue
		}
		if err := unpackMapDownloadFile(dest, name, entry); err != nil {
			return fmt.Errorf("cannot stage map file %q: %w", name, err)
		}
	}
	return nil
}

func unpackMapDownloadFile(dest *os.Root, name string, entry *zip.File) error {
	filename, err := filepath.Localize(path.Clean(name))
	if err != nil || filename == "." || strings.Contains(name, "\\") {
		return fmt.Errorf("invalid map file name %q", name)
	}
	if err := dest.MkdirAll(filepath.Dir(filename), 0o777); err != nil {
		return err
	}
	input, err := entry.Open()
	if err != nil {
		return err
	}
	defer input.Close()
	return writeMapDownloadFile(dest, filename, input)
}

func writeMapDownloadFile(dest *os.Root, filename string, input io.Reader) error {
	file, err := dest.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666)
	if err != nil {
		return err
	}
	_, err = io.Copy(file, input)
	return errors.Join(err, file.Close())
}
