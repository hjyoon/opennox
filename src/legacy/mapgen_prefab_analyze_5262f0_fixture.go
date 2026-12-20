package legacy

/*
#include "native_fixture_alloc.h"
#include <stdint.h>

#include "GAME4_2.h"

typedef struct nox_test_mapgen_prefab_entry_5262f0_result {
	uintptr_t theme_address;
	uintptr_t prefab_address;
	uint32_t area_index;
	int result;
	int null_theme_result;
	int null_prefab_result;
} nox_test_mapgen_prefab_entry_5262f0_result;

static nox_test_mapgen_prefab_entry_5262f0_result nox_test_mapgen_prefab_entry_5262f0(void) {
	uint32_t* theme_words = nox_native_fixture_calloc_high(18, sizeof(uint32_t));
	uint32_t* prefab_words = nox_native_fixture_calloc_high(40, sizeof(uint32_t));
	if (!theme_words || !prefab_words) abort();
	theme_words[3] = 0x7FFFFFFF;
	theme_words[4] = 0xFFFFFFFD;
	prefab_words[17] = 123;
	uint8_t* theme = (uint8_t*)theme_words;
	uint8_t* prefab = (uint8_t*)prefab_words;
	nox_test_mapgen_prefab_entry_5262f0_result out = {
		.theme_address = (uintptr_t)&theme[0],
		.prefab_address = (uintptr_t)&prefab[0],
		.result = sub_5262F0(&theme[0], &prefab[0]),
		.null_theme_result = sub_5262F0(NULL, &prefab[0]),
		.null_prefab_result = sub_5262F0(&theme[0], NULL),
	};
	out.area_index = prefab_words[17];
	nox_native_fixture_free_high(prefab);
	nox_native_fixture_free_high(theme);
	return out;
}
*/
import "C"

type mapgenPrefabEntryResult5262F0 struct {
	themeAddress     uintptr
	prefabAddress    uintptr
	areaIndex        int32
	result           bool
	nullThemeResult  bool
	nullPrefabResult bool
}

func mapgenPrefabEntryFixture5262F0() mapgenPrefabEntryResult5262F0 {
	result := C.nox_test_mapgen_prefab_entry_5262f0()
	return mapgenPrefabEntryResult5262F0{
		themeAddress:     uintptr(result.theme_address),
		prefabAddress:    uintptr(result.prefab_address),
		areaIndex:        int32(result.area_index),
		result:           result.result != 0,
		nullThemeResult:  result.null_theme_result != 0,
		nullPrefabResult: result.null_prefab_result != 0,
	}
}
