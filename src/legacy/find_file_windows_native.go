//go:build windows

package legacy

import (
	"path/filepath"
	"unsafe"

	"github.com/opennox/libs/ifs"
	"golang.org/x/sys/windows"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// The ANSI system calls write the WIN32_FIND_DATAA record used by saved
// players and audio lookup. The path and record are borrowed for one call.
var (
	findFileKernel     = windows.NewLazySystemDLL("kernel32.dll")
	findFirstFileAProc = findFileKernel.NewProc("FindFirstFileA")
	findNextFileAProc  = findFileKernel.NewProc("FindNextFileA")
	findCloseProc      = findFileKernel.NewProc("FindClose")
)

func FindFirstFileA(pattern *byte, entry *WIN32_FIND_DATAA) uintptr {
	handle, _, _ := findFirstFileAProc.Call(uintptr(unsafe.Pointer(pattern)), uintptr(unsafe.Pointer(entry)))
	return handle
}

func savedCharacterPaths(dir string) []string {
	if err := ifs.Chdir(dir); err != nil {
		return nil
	}
	var entry WIN32_FIND_DATAA
	search := FindFirstFileA(alloc.InternCString("*.plr"), &entry)
	if search == invalidFindFileHandle {
		return nil
	}
	defer FindClose(search)
	var paths []string
	for {
		if entry.FileAttributes&findFileAttributeDirectory == 0 {
			paths = append(paths, filepath.Join(dir, alloc.GoStringS(entry.cFileName[:])))
		}
		if FindNextFileA(search, &entry) == 0 {
			return paths
		}
	}
}

func FindNextFileA(handle uintptr, entry *WIN32_FIND_DATAA) int {
	status, _, _ := findNextFileAProc.Call(handle, uintptr(unsafe.Pointer(entry)))
	return int(int32(status))
}

func closeFileSearch(handle uintptr) int {
	status, _, _ := findCloseProc.Call(handle)
	return int(int32(status))
}
