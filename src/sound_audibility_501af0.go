package opennox

import (
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/legacycrt"
)

// soundAudibilityFromDistance_501AF0 is shared by audio delivery and monster
// hearing. GAME.EXE 00501AF0 keeps the signed-DWORD attenuation arithmetic.
func soundAudibilityFromDistance_501AF0(maxDistance, cutoffPercent int, sourcePosition, listenerPosition types.Pointf) int {
	maxDistance32 := int32(maxDistance)
	if maxDistance32 <= 0 {
		return 0
	}
	// The startup x87 mode rounds both FSUB operations and their binary32
	// stores toward zero. The C0 test also lets unordered deltas through.
	horizontal := legacycrt.Add53TowardZero(float64(sourcePosition.X), -float64(listenerPosition.X))
	vertical := legacycrt.Add53TowardZero(float64(sourcePosition.Y), -float64(listenerPosition.Y))
	deltaX := float64(legacycrt.Float32TowardZero(horizontal))
	deltaY := float64(legacycrt.Float32TowardZero(vertical))
	if deltaX >= float64(maxDistance32) || deltaY >= float64(maxDistance32) {
		return 0
	}

	// The binary32 deltas have exact binary64 squares. 00501B5D adds the
	// binary32 constant, and 00501B65 stores FSQRT as binary64 for 00419B10.
	squared := legacycrt.Add53TowardZero(deltaY*deltaY, deltaX*deltaX)
	squared = legacycrt.Add53TowardZero(squared, float64(float32(0.1)))
	distance := legacycrt.TruncateSignedQWORDLow(legacycrt.Sqrt53TowardZero(squared))
	if distance >= maxDistance32 {
		return 0
	}
	percentage := int32(100) * (maxDistance32 - distance) / maxDistance32
	percentage = max(int32(0), min(int32(100), percentage))
	if percentage <= int32(cutoffPercent) {
		return 0
	}
	return int(percentage)
}

func applySoundOcclusion_50D079(percentage int) int {
	// 0050D084 spills the exact half to binary32 before the signed-DWORD FISTP.
	scaled := legacycrt.Float32TowardZero(float64(int32(percentage)) * 0.5)
	return int(legacycrt.TruncateSignedDWORD(scaled))
}

// meetsSoundHearingThreshold_50D0C0 preserves the inclusive hearing limit.
// GAME.EXE 0050D0C0 gives the high flag priority.
func meetsSoundHearingThreshold_50D0C0(hearingFlags, percentage int) bool {
	const (
		highAudibilityThreshold_5C0494    = 89
		defaultAudibilityThreshold_5C0498 = 50
		lowAudibilityThreshold_5C049C     = 20
	)
	threshold := defaultAudibilityThreshold_5C0498
	if hearingFlags&sound.HearingRequireHighAudibility != 0 {
		threshold = highAudibilityThreshold_5C0494
	} else if hearingFlags&sound.HearingAllowLowAudibility != 0 {
		threshold = lowAudibilityThreshold_5C049C
	}
	return percentage >= threshold
}
