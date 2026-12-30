//go:build !windows

package legacy

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unsafe"

	"github.com/opennox/libs/ifs"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type fileSearch struct {
	remaining []string
	release   func()
}

var findFileSearches = struct {
	sync.Mutex
	active map[uintptr]*fileSearch
}{active: make(map[uintptr]*fileSearch)}

func findFilePaths(pattern string) []string {
	pattern = strings.TrimSuffix(ifs.Normalize(pattern), ".*")
	matches, err := filepath.Glob(strings.ReplaceAll(pattern, "[!", "[^"))
	if err != nil {
		return nil
	}
	slices.Sort(matches)
	parts := strings.Split(filepath.Clean(pattern), "/")
	return slices.DeleteFunc(matches, func(path string) bool {
		for i, component := range strings.Split(path, "/") {
			if strings.HasPrefix(component, ".") && (i >= len(parts) || !strings.HasPrefix(parts[i], ".")) {
				return true
			}
		}
		return false
	})
}

func fillFindFileData(path string, entry *WIN32_FIND_DATAA) {
	clear(unsafe.Slice((*byte)(unsafe.Pointer(entry)), int(unsafe.Sizeof(*entry))))
	entry.FileAttributes = 0x80
	if info, err := os.Stat(path); err == nil {
		if info.IsDir() {
			entry.FileAttributes = findFileAttributeDirectory
		}
		size := uint64(info.Size())
		entry.nFileSizeHigh = uint32(size >> 32)
		entry.nFileSizeLow = uint32(size)
	}
	StrCopyBytes(entry.cFileName[:], path[strings.LastIndexByte(path, '/')+1:])
}

func FindFirstFileA(pattern *byte, entry *WIN32_FIND_DATAA) uintptr {
	if pattern == nil || entry == nil {
		return invalidFindFileHandle
	}
	paths := findFilePaths(alloc.GoString(pattern))
	if len(paths) == 0 {
		return invalidFindFileHandle
	}
	raw, release := alloc.Malloc(1)
	handle := uintptr(raw)
	fillFindFileData(paths[0], entry)
	findFileSearches.Lock()
	findFileSearches.active[handle] = &fileSearch{remaining: paths[1:], release: release}
	findFileSearches.Unlock()
	return handle
}

func savedCharacterPaths(dir string) []string {
	dir = ifs.Normalize(dir)
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var paths []string
	for _, file := range files {
		if file.IsDir() || !strings.EqualFold(filepath.Ext(file.Name()), ".plr") {
			continue
		}
		path := filepath.Join(dir, file.Name())
		if file.Type()&os.ModeSymlink != 0 {
			if target, err := os.Stat(path); err == nil && target.IsDir() {
				continue
			}
		}
		paths = append(paths, path)
	}
	return paths
}

func FindNextFileA(handle uintptr, entry *WIN32_FIND_DATAA) int {
	if entry == nil {
		return 0
	}
	findFileSearches.Lock()
	search := findFileSearches.active[handle]
	if search == nil || len(search.remaining) == 0 {
		findFileSearches.Unlock()
		return 0
	}
	path := search.remaining[0]
	search.remaining = search.remaining[1:]
	findFileSearches.Unlock()
	fillFindFileData(path, entry)
	return 1
}

func closeFileSearch(handle uintptr) int {
	findFileSearches.Lock()
	search := findFileSearches.active[handle]
	delete(findFileSearches.active, handle)
	findFileSearches.Unlock()
	if search == nil {
		return 0
	}
	search.release()
	return 1
}
