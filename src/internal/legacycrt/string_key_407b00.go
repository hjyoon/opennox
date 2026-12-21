package legacycrt

import "github.com/opennox/libs/legacycrt"

// ASCIINameKey_407B00 normalizes a NUL-terminated name for the ASCII C-locale
// comparison at GAME.EXE 00407B00 (PE32 file offset 0x07B00).
func ASCIINameKey_407B00(name string) string {
	return legacycrt.ASCIINameKey_407B00(name)
}
