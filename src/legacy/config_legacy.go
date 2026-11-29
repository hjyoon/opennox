package legacy

/*
#include "GAME1.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME3_2.h"

void sub_409FB0_settings(short a1, unsigned short a2);
int sub_489FF0(int a1, int a2, const void* a3);
*/
import "C"
import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

func Sub_4D0D70() int {
	return int(sub_4D0D70())
}

//export sub_4D0D70
func sub_4D0D70() C.int {
	return C.int(bool2int(memmap.Uint32(0x5D4594, mapCycleEnabledOff) != 0 || noxflags.HasEngine(noxflags.EngineNoRendering)))
}
func Sub_4D0D90(a1 int) {
	sub_4D0D90(C.int(a1))
}
func Sub_409FB0_settings(a1 uint16, a2 uint16) {
	sub_409FB0_settings(C.short(a1), C.ushort(a2))
}
func Sub_4D0DC0(a1 uint32, a2 int) {
	sub_4D0DC0(C.int(a1), C.int(a2))
}
func Sub_489FF0(a1 int, a2 int, a3 unsafe.Pointer) {
	C.sub_489FF0(C.int(a1), C.int(a2), a3)
}
func Sub_4D0DE0(a1 uint32) int {
	return int(sub_4D0DE0(C.int(a1)))
}
