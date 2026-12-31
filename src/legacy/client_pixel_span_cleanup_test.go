package legacy

import "testing"

func TestResetScanlineSpanStats49B3C0(t *testing.T) {
	for _, counter := range []*legacyUint32{
		&legacyWords.scanlineWithMostSpans_7122B8,
		&legacyWords.scanlineCurrentSpanCount_7122C4,
		&legacyWords.scanlineTotalSpanCount_7122C8,
		&legacyWords.scanlineMaxSpanCount_7122CC,
	} {
		old := *counter
		t.Cleanup(func() { *counter = old })
		*counter = 7
	}
	ResetScanlineSpanStats_49B3C0()
	if legacyWords.scanlineWithMostSpans_7122B8 != 0 || legacyWords.scanlineCurrentSpanCount_7122C4 != 0 ||
		legacyWords.scanlineTotalSpanCount_7122C8 != 0 || legacyWords.scanlineMaxSpanCount_7122CC != 0 {
		t.Fatal("display reset left scanline statistics behind")
	}
}
