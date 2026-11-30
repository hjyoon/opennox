package legacy

import "github.com/opennox/opennox/v1/common/memmap"

func Sub_43C650() { sampleClientFrameTime() }

func sampleClientFrameTime() int32 {
	// The platform C ABI returns a DWORD even when its Go clock is wider.
	now := uint64(uint32(PlatformTicks()))
	previous := memmap.Uint64(0x5D4594, 815740)
	index := memmap.Uint32(0x5D4594, 815756)
	delta := now
	if previous != 0 {
		delta -= previous
	}
	*memmap.PtrUint64(0x5D4594, 815220+uintptr(index)*8) = delta
	*memmap.PtrUint64(0x5D4594, 815756) = (memmap.Uint64(0x5D4594, 815756) + 1) % 60
	*memmap.PtrUint64(0x5D4594, 815740) = now
	clientItemStorageNative.frameSampleCount++
	return int32(clientItemStorageNative.frameSampleCount)
}

func Sub_43CEB0() {
	n := int32(clientItemStorageNative.frameSampleCount)
	if n >= 60 {
		n = 60
	}
	if n <= 10 {
		*memmap.PtrUint64(0x587000, 91880) = 33
		return
	}
	var sum uint64
	for i := int32(0); i < n; i++ {
		sum += memmap.Uint64(0x5D4594, 815220+uintptr(i)*8)
	}
	*memmap.PtrUint64(0x587000, 91880) = sum / uint64(n)
}
