package cfixture

/*
#include <stdint.h>
#include <stdlib.h>

struct nox_protection_fixture {
	uint32_t token;
	uint32_t value;
	struct nox_protection_fixture *next, *prev;
};

int sub_56F2F0(uint32_t *words);
uint32_t *sub_56F590(int token);
int sub_56F4F0(int *token);

static struct nox_protection_fixture *install_protection_record(uint32_t token, uint32_t value) {
	struct nox_protection_fixture *record = calloc(1, sizeof(*record));
	if (record == NULL) {
		return NULL;
	}
	record->token = token;
	record->value = value;
	if (sub_56F2F0(&record->token) != 1) {
		free(record);
		return NULL;
	}
	return record;
}
*/
import "C"

import "unsafe"

func InstallProtectionRecordC(token, value uint32) unsafe.Pointer {
	return unsafe.Pointer(C.install_protection_record(C.uint32_t(token), C.uint32_t(value)))
}

func ProtectionRecordC(token uint32) unsafe.Pointer {
	return unsafe.Pointer(C.sub_56F590(C.int(token)))
}

func RemoveProtectionRecordC(token uint32) (result int32, retainedToken uint32) {
	value := C.int(token)
	result = int32(C.sub_56F4F0(&value))
	return result, uint32(value)
}
