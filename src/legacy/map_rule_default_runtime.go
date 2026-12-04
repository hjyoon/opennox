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
	MapRulesFromMap      = 1 // 0057A352 tests this bit for the map-specific fallback.
	MapRulesFromUser     = 2 // 0057A29A tests this bit before trying user rules.
	MapRulesFromInternet = 4 // 0057A3A3 tests this bit when the Internet flag is set.
)

func LoadMapRuleDefaults_57A1E0(settings *server.Settings2, userRuleFilename string, notes unsafe.Pointer, sources int, gameFlags noxflags.GameFlag) {
	loadMapRuleDefaults_57A1E0(settings, alloc.InternCString(userRuleFilename), (*intrusiveListNode425760)(notes), uint8(sources), uint16(gameFlags))
}

func loadMapRuleDefaults_57A1E0(settings *server.Settings2, userRuleFilename *byte, notes *intrusiveListNode425760, sources uint8, gameFlags uint16) int8 {
	return loadMapRuleDefaultsWith(ifs.Open, settings, userRuleFilename, notes, sources, gameFlags)
}

func loadMapRuleDefaultsWith(open func(string) (*os.File, error), settings *server.Settings2, userRuleFilename *byte, notes *intrusiveListNode425760, sources uint8, gameFlags uint16) int8 {
	clearMapRuleNotes_57ADF0(notes)
	for i := range settings.AllowedSpellMask.Words {
		settings.AllowedSpellMask.Words[i] = 0xffffffff
	}
	settings.AllowedWeaponMask = [4]byte{0xff, 0xff, 0xff, 0xff}
	settings.AllowedArmorMask = 0xffffffff

	selectedMode := noxflags.GameFlag(gameFlags) & noxflags.GameModeMask
	if sources&(MapRulesFromMap|MapRulesFromUser) != 0 {
		mapName := settings.MapName()
		mapDirectory := "maps\\" + mapName + "\\"
		userLoaded := false
		if sources&MapRulesFromUser != 0 {
			name := "user.rul"
			if userRuleFilename != nil {
				name = alloc.GoString(userRuleFilename)
			}
			userLoaded = loadMapRuleFileWith(open, mapDirectory+name, settings, notes, selectedMode)
		}
		if sources&MapRulesFromMap != 0 && !userLoaded {
			loadMapRuleFileWith(open, mapDirectory+mapName+".rul", settings, notes, selectedMode)
		}
	}
	if sources&MapRulesFromInternet != 0 && internetGameFlag_85B7B0 != 0 {
		loadMapRuleFileWith(open, "internet.rul", settings, notes, selectedMode)
	}
	if noxflags.GameFlag(gameFlags)&noxflags.GameModeFlagBall != 0 {
		return int8(setMapRuleSpellAllowed_453FA0(unsafe.Pointer(&settings.AllowedSpellMask), int32(spell.SPELL_WALL), false))
	}
	return int8(gameFlags)
}
