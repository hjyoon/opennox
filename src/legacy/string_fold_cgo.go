package legacy

/*
#include <ctype.h>
*/
import "C"

func foldLegacyStringByte(value byte) byte {
	return byte(C.tolower(C.int(value)))
}
