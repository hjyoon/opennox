package server

import "github.com/opennox/opennox/v1/internal/legacycrt"

// x87TruncSignedQwordLow566DCC models GAME.EXE helper 00566DCC. It truncates
// ST0 toward zero into a signed qword and exposes EAX, the low dword. An
// invalid x87 conversion stores integer-indefinite 0x8000000000000000, whose
// low dword is zero.
func x87TruncSignedQwordLow566DCC(value float64) int32 {
	return legacycrt.TruncateSignedQWORDLow(value)
}

// X87TruncateSignedQwordLow_566DCC preserves the low DWORD returned in EAX.
func X87TruncateSignedQwordLow_566DCC(value float64) int32 {
	return x87TruncSignedQwordLow566DCC(value)
}
