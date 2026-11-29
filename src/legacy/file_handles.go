package legacy

import (
	"sync"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

var files struct {
	sync.RWMutex
	byHandle map[unsafe.Pointer]*binfile.File
}

func nativeFileByHandle(h unsafe.Pointer) *binfile.File {
	handles.AssertValidPtr(h)
	files.RLock()
	fp := files.byHandle[h]
	files.RUnlock()
	return fp
}

func closeNativeFileHandle(h unsafe.Pointer) {
	if h == nil {
		return
	}
	handles.AssertValidPtr(h)
	files.Lock()
	defer files.Unlock()
	fp := files.byHandle[h]
	if fp != nil {
		_ = fp.Close()
		delete(files.byHandle, h)
	}
}

func newNativeFileHandle(f *binfile.File) unsafe.Pointer {
	if f.Handle != nil {
		return f.Handle
	}
	f.Handle = handles.NewPtr()
	files.Lock()
	defer files.Unlock()
	if files.byHandle == nil {
		files.byHandle = make(map[unsafe.Pointer]*binfile.File)
	}
	files.byHandle[f.Handle] = f
	return f.Handle
}

func fileByHandle(f *FILE) *binfile.File {
	return nativeFileByHandle(unsafe.Pointer(f))
}

func Nox_fs_close(f *FILE) { closeNativeFileHandle(unsafe.Pointer(f)) }

func NewFileHandle(f *binfile.File) *FILE { return (*FILE)(newNativeFileHandle(f)) }
