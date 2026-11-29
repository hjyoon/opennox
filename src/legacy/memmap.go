package legacy

import (
	"slices"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	_ "github.com/opennox/opennox/v1/common/memmap/nox"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Keep the original switch order for lookups that fall through their first blob.
var legacyMemoryBlobOrder = [...]uintptr{
	0x581450, 0x587000, 0x5D4594, 0x973CE0, 0x973F18, 0x85B3FC, 0x852978, 0x973A20,
}

// Legacy code stores native addresses into and out of these buffers.
// Each buffer stays in foreign memory for the process lifetime.
var legacyMemoryBlobs [len(legacyMemoryBlobOrder)][]byte

func init() {
	for i, base := range legacyMemoryBlobOrder {
		blob := memmap.BlobByAddr(base)
		data, _ := alloc.Make([]byte(nil), blob.Size)
		legacyMemoryBlobs[i] = data
		memmap.RegisterBlobData(base, blob.Name, data)
	}
}

func legacyMemoryBlobPointer(blob *memmap.Blob, off, size uintptr) unsafe.Pointer {
	if blob == nil || len(blob.Data) == 0 {
		return nil
	}
	capacity := uintptr(len(blob.Data))
	if off > capacity || size > capacity-off {
		return nil
	}
	return unsafe.Add(unsafe.Pointer(&blob.Data[0]), off)
}

func legacyMemoryPointer(base, off, size uintptr) unsafe.Pointer {
	blob := memmap.BlobByAddr(base)
	if blob == nil || blob.Addr != base {
		return nil
	}
	if pointer := legacyMemoryBlobPointer(blob, off, size); pointer != nil {
		return pointer
	}
	next := slices.Index(legacyMemoryBlobOrder[:], base)
	if next < 0 {
		return nil
	}
	for _, address := range legacyMemoryBlobOrder[next+1:] {
		if pointer := legacyMemoryBlobPointer(memmap.BlobByAddr(address), off, size); pointer != nil {
			return pointer
		}
	}
	return nil
}
