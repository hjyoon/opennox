package legacy

/*
#include "GAME1.h"
#include "GAME3_2.h"
#include <stdint.h>
_Static_assert(sizeof(int)==4, "settings pointer public int width");
typedef char* (*two_settings_pointer_info_fn_40a740)(void);
typedef nox_object_t* (*two_settings_pointer_first_unit_fn_40a740)(void);
typedef nox_object_t* (*two_settings_pointer_next_unit_fn_40a740)(const nox_object_t*);
_Static_assert(_Generic(&sub_4165B0,two_settings_pointer_info_fn_40a740:1,default:0), "Info native char pointer ABI");
_Static_assert(_Generic(&nox_xxx_getFirstPlayerUnit_4DA7C0,two_settings_pointer_first_unit_fn_40a740:1,default:0), "FirstUnit native pointer ABI");
_Static_assert(_Generic(&nox_xxx_getNextPlayerUnit_4DA7F0,two_settings_pointer_next_unit_fn_40a740:1,default:0), "NextUnit native pointer ABI");
*/
import "C"

//export sub_40A740
func sub_40A740() C.int { return C.int(privateChatTeamsEnabled_40A740()) }

//export sub_40A770
func sub_40A770() C.int { return C.int(countRoundParticipantsNative_40A770()) }
