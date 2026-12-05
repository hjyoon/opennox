package legacy

import "github.com/opennox/opennox/v1/common/memmap"

const (
	serverTimestampIntervalsOffset_69B608      = 0x69B608 - 0x5D4594 // GAME.EXE 0043C68F stores a 64-bit interval.
	lastServerTimestampTickOffset_69B810       = 0x69B810 - 0x5D4594 // GAME.EXE 0043C6C6 stores the latest arrival tick.
	serverTimestampIntervalCursorOffset_69B820 = 0x69B820 - 0x5D4594 // GAME.EXE 0043C6B5 stores the cursor modulo 60.
	meanServerTimestampIntervalOffset_59D6E8   = 0x59D6E8 - 0x587000 // GAME.EXE 0043CF18 stores the mean interval.
	serverTimestampIntervalCapacity            = 60
)

func LastServerTimestampTick_69B810() uint64 {
	return memmap.Uint64(0x5D4594, lastServerTimestampTickOffset_69B810)
}

func MeanServerTimestampInterval_59D6E8() uint64 {
	return memmap.Uint64(0x587000, meanServerTimestampIntervalOffset_59D6E8)
}

// RecordServerTimestampInterval_43C650 records timing for an accepted packet.
// GAME.EXE PE32 file offset 0x3C650.
func RecordServerTimestampInterval_43C650() { recordServerTimestampInterval() }

func recordServerTimestampInterval() int32 {
	// The platform C ABI returns a DWORD even when its Go clock is wider.
	arrivalTick := uint64(uint32(PlatformTicks()))
	previousArrivalTick := LastServerTimestampTick_69B810()
	sampleIndex := memmap.Uint32(0x5D4594, serverTimestampIntervalCursorOffset_69B820)
	arrivalInterval := arrivalTick
	if previousArrivalTick != 0 {
		arrivalInterval -= previousArrivalTick
	}
	*memmap.PtrUint64(0x5D4594, serverTimestampIntervalsOffset_69B608+uintptr(sampleIndex)*8) = arrivalInterval
	nextSampleIndex := memmap.PtrUint64(0x5D4594, serverTimestampIntervalCursorOffset_69B820)
	*nextSampleIndex = (*nextSampleIndex + 1) % serverTimestampIntervalCapacity
	*memmap.PtrUint64(0x5D4594, lastServerTimestampTickOffset_69B810) = arrivalTick
	clientItemStorageNative.timestampIntervalSampleCount_69B818++
	return int32(clientItemStorageNative.timestampIntervalSampleCount_69B818)
}

// RecomputeServerTimestampInterval_43CEB0 updates the mean of the recent samples.
// GAME.EXE PE32 file offset 0x3CEB0.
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
