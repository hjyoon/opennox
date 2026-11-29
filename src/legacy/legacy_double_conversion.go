package legacy

func legacyDoubleToInt(x float64) int32 {
	if !(x >= -0x1p63 && x < 0x1p63) {
		return 0
	}
	return int32(int64(x))
}
