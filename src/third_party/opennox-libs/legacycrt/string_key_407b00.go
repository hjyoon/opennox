package legacycrt

import "strings"

// ASCIINameKey_407B00 normalizes a NUL-terminated name for the ASCII C-locale
// comparison at GAME.EXE 00407B00 (PE32 file offset 0x07B00).
func ASCIINameKey_407B00(name string) string {
	name, _, _ = strings.Cut(name, "\x00")
	const uppercase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	first := strings.IndexAny(name, uppercase)
	if first < 0 {
		return name
	}
	key := []byte(name)
	for i := first; i < len(key); i++ {
		if key[i]-'A' < 26 {
			key[i] += 'a' - 'A'
		}
	}
	return string(key)
}
