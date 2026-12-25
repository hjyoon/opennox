package legacy

const serverTimestampIntervalCapacity = 60

// ServerTimestampHistory records the arrival intervals for one client.
type ServerTimestampHistory struct {
	intervals_69B608       [serverTimestampIntervalCapacity]uint64 // GAME.EXE 0043C68F writes a 64-bit interval.
	lastArrivalTick_69B810 uint64                                  // GAME.EXE 0043C6C6 writes the latest arrival tick.
	sampleCount_69B818     uint32                                  // GAME.EXE 0043C6D3 writes the sample count.
	nextSample_69B820      uint64                                  // GAME.EXE 0043C6B5 writes the cursor modulo 60.
	meanInterval_59D6E8    uint64                                  // GAME.EXE 0043CF18 writes the mean interval.
}

func NewServerTimestampHistory() ServerTimestampHistory {
	return ServerTimestampHistory{meanInterval_59D6E8: 1}
}

var serverTimestampSamples = NewServerTimestampHistory()

func activeServerTimestampHistory() *ServerTimestampHistory {
	if GetClient != nil {
		if owner, ok := GetClient().(interface {
			ServerTimestampHistory_69B608() *ServerTimestampHistory
		}); ok {
			return owner.ServerTimestampHistory_69B608()
		}
	}
	return &serverTimestampSamples
}

func LastServerTimestampTick_69B810() uint64 {
	return activeServerTimestampHistory().LastArrivalTick_69B810()
}

func MeanServerTimestampInterval_59D6E8() uint64 {
	return activeServerTimestampHistory().MeanInterval_59D6E8()
}

func (samples *ServerTimestampHistory) LastArrivalTick_69B810() uint64 {
	return samples.lastArrivalTick_69B810
}

func (samples *ServerTimestampHistory) MeanInterval_59D6E8() uint64 {
	return samples.meanInterval_59D6E8
}

// RecordServerTimestampInterval_43C650 records timing for an accepted packet.
// GAME.EXE PE32 file offset 0x3C650.
func RecordServerTimestampInterval_43C650() { recordServerTimestampInterval() }

func recordServerTimestampInterval() int32 {
	return activeServerTimestampHistory().Record_43C650()
}

func (samples *ServerTimestampHistory) Record_43C650() int32 {
	arrivalTick := PlatformTicks()
	// The original indexes with the low DWORD and advances the full 64-bit cursor.
	sampleIndex := uint32(samples.nextSample_69B820)
	samples.intervals_69B608[sampleIndex] = arrivalTick - samples.lastArrivalTick_69B810
	samples.nextSample_69B820 = (samples.nextSample_69B820 + 1) % serverTimestampIntervalCapacity
	samples.lastArrivalTick_69B810 = arrivalTick
	samples.sampleCount_69B818++
	return int32(samples.sampleCount_69B818)
}

// RecomputeServerTimestampInterval_43CEB0 updates the mean of the recent samples.
// GAME.EXE PE32 file offset 0x3CEB0.
func RecomputeServerTimestampInterval_43CEB0() {
	activeServerTimestampHistory().Recompute_43CEB0()
}

func (samples *ServerTimestampHistory) Recompute_43CEB0() {
	sampleCount := min(int32(samples.sampleCount_69B818), serverTimestampIntervalCapacity)
	if sampleCount <= 10 {
		samples.meanInterval_59D6E8 = 33
		return
	}
	var sum uint64
	for _, interval := range samples.intervals_69B608[:sampleCount] {
		sum += interval
	}
	samples.meanInterval_59D6E8 = sum / uint64(sampleCount)
}
