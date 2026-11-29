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
)

//export sub_4D0D70
func sub_4D0D70() C.int { return C.int(Sub_4D0D70()) }

func Sub_409FB0_settings(a1 uint16, a2 uint16) {
	sub_409FB0_settings(C.short(a1), C.ushort(a2))
}
func Sub_489FF0(a1 int, a2 int, a3 unsafe.Pointer) {
	C.sub_489FF0(C.int(a1), C.int(a2), a3)
}
