package legacy

/*
#include <ctype.h>
#include <wctype.h>
*/
import "C"

func foldLegacyStringByte(value byte) byte {
	return byte(C.tolower(C.int(value)))
}

func foldLegacyStringWide(value uint16) uint32 {
	return uint32(C.towlower(C.wint_t(value)))
}
