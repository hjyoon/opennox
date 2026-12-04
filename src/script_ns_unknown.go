package opennox

import (
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func (s noxScriptNS) Unused5e(stringID string) int {
	localizedText := s.s.Strings().GetStringInFile(strman.ID(stringID), "CScrFunc.c")
	return legacy.StoreLegacyScriptString_512E80(localizedText)
}

func (noxScriptNS) Unused74(int, int) {}

func (s noxScriptNS) Unknownb8(objectID int) bool {
	return server.ScriptObjectHasSubclassBit8_516790(s.s.noxScript.ScriptToObject(objectID))
}

func (s noxScriptNS) Unknownb9(objectID int) bool {
	return server.ScriptObjectHasSubclassBit7_516850(s.s.noxScript.ScriptToObject(objectID))
}

func (s noxScriptNS) Unknownc4() {
	noxClient.Nox_video_stopAllFades44E040()
}
