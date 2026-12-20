package legacy

/*
#include "native_fixture_alloc.h"
#include <stdint.h>
#include <stdlib.h>

#include "GAME1_1.h"

typedef struct nox_test_map_section_426EA0_result {
	int result;
	uint32_t error;
	uintptr_t context;
} nox_test_map_section_426EA0_result;

static nox_test_map_section_426EA0_result nox_test_map_section_426EA0(const char* name) {
	nox_test_map_section_426EA0_result out = {0};
	int32_t* context = nox_native_fixture_calloc_high(8, sizeof(*context));
	if (!context) abort();
	context[0] = 0x5a;
	context[1] = -11;
	context[2] = -22;
	context[3] = 33;
	context[4] = 44;
	context[5] = -55;
	context[6] = 66;
	context[7] = -77;
	out.error = 0xffffffffu;
	out.context = (uintptr_t)context;
	out.result = nox_xxx_mapReadSection_426EA0(context, (char*)name, &out.error);
	nox_native_fixture_free_high(context);
	return out;
}
*/
import "C"

import "unsafe"

type mapSectionViaCResult426EA0 struct {
	result  int
	error   uint32
	context uintptr
}

func mapSectionViaC426EA0(name string) mapSectionViaCResult426EA0 {
	cname := CString(name)
	defer C.free(unsafe.Pointer(cname))
	v := C.nox_test_map_section_426EA0(cname)
	return mapSectionViaCResult426EA0{
		result:  int(v.result),
		error:   uint32(v.error),
		context: uintptr(v.context),
	}
}
