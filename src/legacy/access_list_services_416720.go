package legacy

/*
#include <stdlib.h>
#include <stddef.h>
#include "GAME1.h"
#include "GAME2.h"
#include "GAME3_3.h"
static void access_list_layout_416720(size_t* a) {
    a[0]=sizeof(nox_list_item_t);a[1]=sizeof(nox_access_allowed_entry_t);a[2]=sizeof(nox_access_banned_entry_t);
    a[3]=offsetof(nox_access_allowed_entry_t,name);a[4]=offsetof(nox_access_banned_entry_t,expires_at_ms);a[5]=offsetof(nox_access_banned_entry_t,serial);
}
*/
import "C"
import "unsafe"

//export sub_4E41B0
func sub_4E41B0(path *C.char) C.int {
	return C.int(bool2int(loadAccessList4E41B0(GoString(path))))
}

//export sub_4E42C0
func sub_4E42C0(file *FILE) C.int {
	return C.int(bool2int(loadAccessBanned4E42C0(fileByHandle(file))))
}

//export sub_4E4390
func sub_4E4390(file *FILE) C.int {
	loadAccessAllowed4E4390(fileByHandle(file))
	return 1
}

func accessListLoadC4E41B0(path string) int {
	p := CString(path)
	defer C.free(unsafe.Pointer(p))
	return int(C.sub_4E41B0(p))
}

func accessListLoadSectionC4E41B0(file *FILE, banned bool) int {
	if banned {
		return int(C.sub_4E42C0(file))
	}
	return int(C.sub_4E4390(file))
}

//export sub_4E43F0
func sub_4E43F0(path *C.char) C.int {
	return C.int(bool2int(saveAccessList4E43F0(GoString(path))))
}

func accessListSaveC4E43F0(path string) int {
	p := CString(path)
	defer C.free(unsafe.Pointer(p))
	return int(C.sub_4E43F0(p))
}

func accessListNativeCLayout416720() [6]uintptr {
	var a [6]C.size_t
	C.access_list_layout_416720(&a[0])
	var out [6]uintptr
	for i, v := range a {
		out[i] = uintptr(v)
	}
	return out
}
