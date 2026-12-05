package server

import (
	"math"
	"unsafe"
)

// SentryUpdateData is GAME.EXE's fixed-width 12-byte SentryGlobeUpdate
// record. The transfer routine treats all three fields as raw dwords so their
// exact floating-point bit patterns survive every supported architecture.
type SentryUpdateData struct {
	CurrentAngleBits uint32 // PE32 +0x00. GAME.EXE 00510EDE reads this angle in radians.
	RestAngleBits    uint32 // PE32 +0x04. GAME.EXE 00510EC5 restores the disabled beam to this angle.
	AngleStepBits    uint32 // PE32 +0x08. GAME.EXE 00510F4C adds this many radians per tick.
}

var (
	_ = [1]struct{}{}[12-unsafe.Sizeof(SentryUpdateData{})]
	_ = [1]struct{}{}[0-unsafe.Offsetof(SentryUpdateData{}.CurrentAngleBits)]
	_ = [1]struct{}{}[4-unsafe.Offsetof(SentryUpdateData{}.RestAngleBits)]
	_ = [1]struct{}{}[8-unsafe.Offsetof(SentryUpdateData{}.AngleStepBits)]
)

func (obj *Object) UpdateDataSentry() *SentryUpdateData {
	// Preserve the raw entry pointer and the original nil-fault boundary.
	return (*SentryUpdateData)(obj.UpdateData)
}

// ApplyMapAngles_4D1D81 sets the initial angle and its per-tick step using the
// x87 rounding mode at GAME.EXE PE32 offsets 0xD1D81 and 0xD1DA7.
func (data *SentryUpdateData) ApplyMapAngles_4D1D81(angleDegrees, turnsPerSecond float64, tickRate uint32) {
	const (
		radiansPerDegree_583B68 = 0x1.1df4666666667p-6 // PE32 file offset 0x183B68.
		radiansPerTurn_583B60   = 0x1.921fbp+2         // PE32 file offset 0x183B60.
	)
	angle := objectForceMul53_52DF80(angleDegrees, radiansPerDegree_583B68)
	data.RestAngleBits = math.Float32bits(experienceSpill32TowardZero(angle))
	data.CurrentAngleBits = data.RestAngleBits
	angularSpeed := objectForceMul53_52DF80(turnsPerSecond, radiansPerTurn_583B60)
	angleStep := objectForceDiv53_52DF80(angularSpeed, float64(tickRate))
	data.AngleStepBits = math.Float32bits(experienceSpill32TowardZero(angleStep))
}
