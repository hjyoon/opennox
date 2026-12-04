package server

import "unsafe"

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
