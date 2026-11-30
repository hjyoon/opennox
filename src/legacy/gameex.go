package legacy

/*
#include "defs.h"
#include "common__system__team.h"
#include "client__gui__window.h"
int sub_4BDFD0(void);
int sub_4BE610(void);
int  modifyWndInputHandler(int a1, int a2, int a3, int a4);
int  nox_xxx_clientUpdateButtonRow_45E110(int a1);
nox_object_team_t* nox_xxx_objGetTeamByNetCode_418C80(int a1);
void  nox_xxx_printCentered_445490(wchar2_t* a1);
*/
import "C"

func Sub_4BDFD0() {
	C.sub_4BDFD0()
}
func Sub_4BE610() {
	C.sub_4BE610()
}
