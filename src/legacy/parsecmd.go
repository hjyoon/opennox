package legacy

/*
#include <stddef.h>
#include "nox_wchar.h"

int nox_cmd_offonly1(int, int, wchar2_t**);
int nox_cmd_show_motd(int, int, wchar2_t**);
int nox_cmd_cheat_gold(int, int, wchar2_t**);
int nox_cmd_menu_options(int, int, wchar2_t**);
int nox_cmd_menu_vidopt(int, int, wchar2_t**);
*/
import "C"
import (
	"context"
	"sync/atomic"

	"github.com/opennox/libs/console"
)

var cheatEquipAll atomic.Bool

func CheatEquipAll(v bool) {
	cheatEquipAll.Store(v)
}

func WrapCommandC(cfnc func(C.int, C.int, **wchar2_t) C.int) console.CommandLegacyFunc {
	return func(_ context.Context, _ *console.Console, tokInd int, tokens []string) bool {
		ctokens, free := CWStrSlice(tokens)
		defer free()
		var ptr **wchar2_t
		if len(ctokens) > 0 {
			ptr = &ctokens[0]
		}
		return cfnc(C.int(tokInd), C.int(len(tokens)), ptr) != 0
	}
}

func Nox_cmd_offonly1(i C.int, n C.int, arr **wchar2_t) C.int {
	return nox_cmd_offonly1(i, n, arr)
}
func Nox_cmd_show_motd(i C.int, n C.int, arr **wchar2_t) C.int {
	return nox_cmd_show_motd(i, n, arr)
}
func Nox_cmd_menu_options(i C.int, n C.int, arr **wchar2_t) C.int {
	return nox_cmd_menu_options(i, n, arr)
}
func Nox_cmd_menu_vidopt(i C.int, n C.int, arr **wchar2_t) C.int {
	return nox_cmd_menu_vidopt(i, n, arr)
}
