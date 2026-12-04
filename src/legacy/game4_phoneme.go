package legacy

/*
#include "GAME4.h"
*/
import "C"

//export nox_xxx_spellGetPhoneme_4FE1C0
func nox_xxx_spellGetPhoneme_4FE1C0(netCode C.uint32_t, phoneme C.int8_t) C.int32_t {
	return C.int32_t(ResolvePhonemeSound_4FE1C0(uint32(netCode), int8(phoneme)))
}
