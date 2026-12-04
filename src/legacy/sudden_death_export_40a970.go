package legacy

/*
#include "GAME1.h"
#include "GAME1_1.h"
#include <stdint.h>

_Static_assert(sizeof(int)==4 && sizeof(float)==4 && sizeof(double)==8, "sudden death scalar ABI widths");
typedef double (*sudden_death_gamedata_fn_40a970)(char*);
typedef nox_playerInfo* (*sudden_death_first_fn_40a970)(void);
typedef nox_playerInfo* (*sudden_death_next_fn_40a970)(nox_playerInfo*);
typedef char (*sudden_death_unset_status_fn_40a970)(nox_playerInfo*, int);
typedef void (*sudden_death_unset_flags_fn_40a970)(unsigned int);
_Static_assert(_Generic(&nox_xxx_gamedataGetFloat_419D40,sudden_death_gamedata_fn_40a970:1,default:0), "gamedata double(char*) ABI");
_Static_assert(_Generic(&nox_common_playerInfoGetFirst_416EA0,sudden_death_first_fn_40a970:1,default:0), "first native player pointer ABI");
_Static_assert(_Generic(&nox_common_playerInfoGetNext_416EE0,sudden_death_next_fn_40a970:1,default:0), "next native player pointer ABI");
_Static_assert(_Generic(&nox_xxx_playerUnsetStatus_417530,sudden_death_unset_status_fn_40a970:1,default:0), "status char return ABI, ignored by caller");
_Static_assert(_Generic(&nox_common_gameFlags_unset_40A540,sudden_death_unset_flags_fn_40a970:1,default:0), "flags void(unsigned int) ABI");

*/
import "C"

//export sub_40A970
func sub_40A970() { resetSuddenDeathNative40A970() }
