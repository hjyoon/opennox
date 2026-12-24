package maps

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/opennox/libs/ifs"
)

var mapInstallMu sync.Mutex

type mapDownloadInstall struct {
	root        *os.Root
	incoming    string
	previous    string
	directories []string
	files       []mapInstallChange
}

type mapInstallChange struct {
	target string
	backup string
}

// installMapDownload places the verified map last. If installation fails,
// restore any replaced files and remove files and directories it added.
func installMapDownload(ctx context.Context, root *os.Root, stage, mapFile string) (preserveStage bool, err error) {
	mapInstallMu.Lock()
	defer mapInstallMu.Unlock()

	install := mapDownloadInstall{
		root:     root,
		incoming: filepath.Join(stage, "incoming"),
		previous: filepath.Join(stage, "previous"),
	}
	defer func() {
		if err == nil {
			return
		}
		err = fmt.Errorf("install map download: %w", err)
		if undoErr := install.rollback(); undoErr != nil {
			preserveStage = true
			backup := filepath.Join(root.Name(), install.previous)
			err = errors.Join(err, fmt.Errorf("could not restore all prior map files from %q: %w", backup, undoErr))
		}
	}()

	var installMapFile bool
	err = fs.WalkDir(root.FS(), filepath.ToSlash(install.incoming), func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		relative, err := filepath.Rel(install.incoming, filepath.FromSlash(path))
		if err != nil || relative == "." {
			return err
		}
		if entry.IsDir() {
			return install.makeDirectory(relative)
		}
		if relative == mapFile {
			installMapFile = true
			return nil
		}
		return install.replaceFile(relative)
	})
	if err != nil {
		return false, err
	}
	if installMapFile {
		if err := install.replaceFile(mapFile); err != nil {
			return false, err
		}
	}
	return false, ctx.Err()
}

func (install *mapDownloadInstall) targetPath(relative string) (string, error) {
	base := install.root.Name()
	return filepath.Rel(base, ifs.Normalize(filepath.Join(base, relative)))
}

func (install *mapDownloadInstall) makeDirectory(relative string) error {
	target, err := install.targetPath(relative)
	if err != nil {
		return err
	}
	if err := install.root.Mkdir(target, 0o777); err == nil {
		install.directories = append(install.directories, target)
		return nil
	} else if !os.IsExist(err) {
		return err
	}
	stat, err := install.root.Stat(target)
	if err != nil {
		return err
	}
	if !stat.IsDir() {
		return fmt.Errorf("map directory %q already exists as a file", target)
	}
	return nil
}

func (install *mapDownloadInstall) replaceFile(relative string) error {
	target, err := install.targetPath(relative)
	if err != nil {
		return err
	}
	source := filepath.Join(install.incoming, relative)
	fi, err := install.root.Lstat(target)
	switch {
	case os.IsNotExist(err):
		if err := install.root.Rename(source, target); err != nil {
			return err
		}
		install.files = append(install.files, mapInstallChange{target: target})
		return nil
	case err != nil:
		return err
	case !fi.Mode().IsRegular():
		return fmt.Errorf("map file %q must be a regular file", target)
	case fi.Mode().Perm()&0o222 == 0:
		return fmt.Errorf("map file %q is read-only: %w", target, fs.ErrPermission)
	}

	file, err := install.root.OpenFile(target, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := install.root.Chmod(source, fi.Mode().Perm()); err != nil {
		return err
	}

	backup := filepath.Join(install.previous, relative)
	if err := install.root.MkdirAll(filepath.Dir(backup), 0o700); err != nil {
		return err
	}
	if err := install.root.Rename(target, backup); err != nil {
		return err
	}
	install.files = append(install.files, mapInstallChange{target: target, backup: backup})
	return install.root.Rename(source, target)
}

func (install *mapDownloadInstall) rollback() error {
	var errs []error
	for _, change := range slices.Backward(install.files) {
		if change.backup == "" {
			errs = append(errs, install.root.Remove(change.target))
		} else {
			errs = append(errs, install.root.Rename(change.backup, change.target))
		}
	}
	for _, dir := range slices.Backward(install.directories) {
		errs = append(errs, install.root.Remove(dir))
	}
	return errors.Join(errs...)
}
