package legacy

import (
	"os"
	"unsafe"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/spell"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	ruleSourceMap      = 1
	ruleSourceUser     = 2
	ruleSourceInternet = 4
)

func Sub_57A1E0(settings *server.Settings2, filename string, notes unsafe.Pointer, sources int, mode noxflags.GameFlag) {
	readMapRuleDefaults(settings, alloc.InternCString(filename), (*intrusiveListNode425760)(notes), uint8(sources), uint16(mode))
}

func readMapRuleDefaults(settings *server.Settings2, filename *byte, list *intrusiveListNode425760, sources uint8, mode uint16) int8 {
	return readMapRuleDefaultsWith(ifs.Open, settings, filename, list, sources, mode)
}

func readMapRuleDefaultsWith(open func(string) (*os.File, error), settings *server.Settings2, filename *byte, list *intrusiveListNode425760, sources uint8, mode uint16) int8 {
	clearMapRuleNotes(list)
	for i := range settings.Field24.Vals {
		settings.Field24.Vals[i] = 0xffffffff
	}
	settings.Field44 = [4]byte{0xff, 0xff, 0xff, 0xff}
	settings.Field48 = 0xffffffff

	selection := noxflags.GameFlag(mode) & noxflags.GameModeMask
	if sources&(ruleSourceMap|ruleSourceUser) != 0 {
		mapName := alloc.GoStringS(settings.Field0[:8])
		prefix := "maps\\" + mapName + "\\"
		userLoaded := false
		if sources&ruleSourceUser != 0 {
			name := "user.rul"
			if filename != nil {
				name = alloc.GoString(filename)
			}
			userLoaded = readMapRuleFileWith(open, prefix+name, settings, list, selection)
		}
		if sources&ruleSourceMap != 0 && !userLoaded {
			readMapRuleFileWith(open, prefix+mapName+".rul", settings, list, selection)
		}
	}
	if sources&ruleSourceInternet != 0 && serverNetworkMode != 0 {
		readMapRuleFileWith(open, "internet.rul", settings, list, selection)
	}
	if noxflags.GameFlag(mode)&noxflags.GameModeFlagBall != 0 {
		return int8(setMapRuleSpellBit(unsafe.Pointer(&settings.Field24), int32(spell.SPELL_WALL), false))
	}
	return int8(mode)
}
