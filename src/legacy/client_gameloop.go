//go:build !server

package legacy

/*
#include "GAME1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_3.h"
#include "GAME5.h"
#include "GAME5_2.h"

*/
import "C"

func Sub_43CEB0() {
	C.sub_43CEB0()
}
func Sub_40A710(a1 int) uint32 {
	return uint32(C.sub_40A710(C.int(a1)))
}
