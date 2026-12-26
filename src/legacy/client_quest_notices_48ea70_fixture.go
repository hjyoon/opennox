package legacy

/*
#include "defs.h"
*/
import "C"

import "unsafe"

func questNoticeNamePending48EA70() int {
	return int(clientGameSettingsState(activeGameSettingsWorld()).NameNoticePending_6F9854)
}

func questNoticeGuideFixture48EA70(title string) func() {
	old := fieldGuides[1]
	fieldGuides[1] = fieldGuideEntry{thingType: 1, name: (*uint16)(unsafe.Pointer(internWStr(title)))}
	return func() { fieldGuides[1] = old }
}
