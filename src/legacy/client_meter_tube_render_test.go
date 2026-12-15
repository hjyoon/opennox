package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestClientTubeSignedFillHeight(t *testing.T) {
	for _, tc := range []struct {
		current, maximum int32
		bar, tube        int32
	}{
		{75, 100, 36, 93},
		{-10, 100, -4, -12},
		{10, -100, -4, -12},
		{-1 << 31, -1, 0, 0},
	} {
		meter := clientTubeRecord{current: uint32(tc.current), maximum: uint32(tc.maximum)}
		if bar, tube := meter.fillHeight(48), meter.fillHeight(125); bar != tc.bar || tube != tc.tube {
			t.Errorf("current=%d maximum=%d: bar, tube = %d, %d, want %d, %d",
				tc.current, tc.maximum, bar, tube, tc.bar, tc.tube)
		}
	}
}

func TestFloatingMeterKeepsEmptyFillOnDivisionOverflow(t *testing.T) {
	meter := clientTubeRecord{current: 1 << 27, maximum: ^uint32(0)}
	if got := meter.fillHeight(48); got != 0 {
		t.Errorf("floating meter fill = %d, want an empty meter after overflow", got)
	}
}

func TestClientMeterInitClearsOriginalBubbleActiveWords(t *testing.T) {
	const base = 0x6DF3D0 - 0x5D4594
	records := memmap.PtrT[[2][64][6]uint32](0x5D4594, base)
	poisonColor, poisonShadow := memmap.PtrUint32(0x5D4594, 1091964), memmap.PtrUint32(0x5D4594, 1092992)
	oldRecords, oldState, oldMeters := *records, *clientTubeState, *clientTubeMeters
	oldPoisonColor, oldPoisonShadow := *poisonColor, *poisonShadow
	t.Cleanup(func() {
		*records, *clientTubeState, *clientTubeMeters = oldRecords, oldState, oldMeters
		*poisonColor, *poisonShadow = oldPoisonColor, oldPoisonShadow
	})
	const inactiveWord = 4
	var want [2][64][6]uint32
	for tube := range records {
		for row := range records[tube] {
			for word := range records[tube][row] {
				value := uint32(1 + tube*384 + row*6 + word)
				records[tube][row][word] = value
				if word != inactiveWord {
					want[tube][row][word] = value
				}
			}
		}
	}
	initClientMeterColors()
	if *records != want {
		t.Fatal("meter initialization changed words outside the two PE32 active columns or left active bubbles")
	}
}
