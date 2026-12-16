package opennox

import (
	"math"
	"testing"
	"unsafe"
)

func TestMonsterSoundEventNativeLayout50CD40(t *testing.T) {
	var event MonsterSoundEvent
	if got := unsafe.Sizeof(event); got != monsterSoundEventNativeSize {
		t.Fatalf("MonsterSoundEvent size = %d, want %d", got, monsterSoundEventNativeSize)
	}
	wantOffsets := [5]uintptr{0, 4, 8, 16, 20}
	if unsafe.Sizeof(uintptr(0)) == 8 {
		wantOffsets = [5]uintptr{0, 8, 16, 24, 32}
	}
	offsets := [5]uintptr{
		unsafe.Offsetof(event.soundID), unsafe.Offsetof(event.source), unsafe.Offsetof(event.position),
		unsafe.Offsetof(event.eventFrame), unsafe.Offsetof(event.nextEvent),
	}
	if offsets != wantOffsets {
		t.Fatalf("MonsterSoundEvent field offsets = %v, want %v", offsets, wantOffsets)
	}
}

func TestReplaceHeardSound50CEE3(t *testing.T) {
	tests := []struct {
		name                      string
		eventFrame, previousFrame uint32
		score                     int
		previousScore             uint32
		want                      bool
	}{
		{name: "newer frame", eventFrame: 11, previousFrame: 10, previousScore: math.MaxUint32, want: true},
		{name: "same frame louder", eventFrame: 10, previousFrame: 10, score: 51, previousScore: 50, want: true},
		{name: "same frame equal", eventFrame: 10, previousFrame: 10, score: 50, previousScore: 50},
		{name: "signed stale score", eventFrame: 10, previousFrame: 10, score: 0, previousScore: math.MaxUint32, want: true},
		{name: "older but louder", eventFrame: 9, previousFrame: 10, score: 51, previousScore: 50, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := shouldReplaceHeardSound_50CEE3(tc.eventFrame, tc.previousFrame, tc.score, tc.previousScore); got != tc.want {
				t.Fatalf("emit = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestMonsterHearingPolygonCoordinateTruncation50CF10(t *testing.T) {
	tests := []struct {
		value float32
		want  int32
	}{
		{value: 10.5, want: 10},
		{value: 11.5, want: 11},
		{value: -10.5, want: -10},
		{value: -11.5, want: -11},
		{value: 121.9, want: 121},
	}
	for _, tc := range tests {
		if got := polygonFloatToIntNative4217B0(tc.value); got != tc.want {
			t.Fatalf("polygon coordinate %v = %d, want %d", tc.value, got, tc.want)
		}
	}
}
