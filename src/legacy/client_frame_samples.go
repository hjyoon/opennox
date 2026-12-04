package legacy

import "github.com/opennox/opennox/v1/common/memmap"

const (
	serverTimestampIntervalsOffset_69B608      = 815220 // GAME.EXE 0043C68F stores a 64-bit interval.
	lastServerTimestampTickOffset_69B810       = 815740 // GAME.EXE 0043C6C6 stores the latest arrival tick.
	serverTimestampIntervalCursorOffset_69B820 = 815756 // GAME.EXE 0043C6B5 stores the cursor modulo 60.
	meanServerTimestampIntervalOffset_59D6E8   = 91880  // GAME.EXE 0043CF18 stores the average interval.
	serverTimestampIntervalCapacity            = 60
)

func LastServerTimestampTick_69B810() uint64 {
	return memmap.Uint64(0x5D4594, lastServerTimestampTickOffset_69B810)
}

func MeanServerTimestampInterval_59D6E8() uint64 {
	return memmap.Uint64(0x587000, meanServerTimestampIntervalOffset_59D6E8)
}

func RecordServerTimestampInterval_43C650() { recordServerTimestampInterval() }

func recordServerTimestampInterval() int32 {
	// The platform C ABI returns a DWORD even when its Go clock is wider.
	now := uint64(uint32(PlatformTicks()))
	lastTick := LastServerTimestampTick_69B810()
	cursor := memmap.Uint32(0x5D4594, serverTimestampIntervalCursorOffset_69B820)
	interval := now
	if lastTick != 0 {
		interval -= lastTick
	}
	*memmap.PtrUint64(0x5D4594, serverTimestampIntervalsOffset_69B608+uintptr(cursor)*8) = interval
	cursorWord := memmap.PtrUint64(0x5D4594, serverTimestampIntervalCursorOffset_69B820)
	*cursorWord = (*cursorWord + 1) % serverTimestampIntervalCapacity
	*memmap.PtrUint64(0x5D4594, lastServerTimestampTickOffset_69B810) = now
	clientItemStorageNative.timestampIntervalSampleCount_69B818++
	return int32(clientItemStorageNative.timestampIntervalSampleCount_69B818)
}

func RecomputeServerTimestampInterval_43CEB0() {
	sampleCount := int32(clientItemStorageNative.timestampIntervalSampleCount_69B818)
	if sampleCount >= serverTimestampIntervalCapacity {
		sampleCount = serverTimestampIntervalCapacity
	}
	average := memmap.PtrUint64(0x587000, meanServerTimestampIntervalOffset_59D6E8)
	if sampleCount <= 10 {
		*average = 33
		return
	}
	var sum uint64
	for sample := int32(0); sample < sampleCount; sample++ {
		sum += memmap.Uint64(0x5D4594, serverTimestampIntervalsOffset_69B608+uintptr(sample)*8)
	}
	*average = sum / uint64(sampleCount)
}
