package legacy

import (
	"time"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func (r *mapgenThemeReader) readSections(theme *mapgenThemeRecord) bool {
	for r.readToken() != 0 {
		var result legacyInt32
		switch mapgenUppercaseToken(r.text()) {
		case "ALGORITHM_DATA":
			result = legacyInt32(r.readAlgorithm(&theme.mapgenThemeAlgorithm))
		case "EXIT":
			result = legacyInt32(r.readExit(&theme.mapgenExitTheme))
		case "PREFAB":
			result = r.readPrefabs(&theme.mapgenPrefabTheme)
		case "AMBIENT_LIGHT":
			for channel := range theme.ambientColor {
				if r.readToken() == 0 {
					return false
				}
				theme.ambientColor[channel] = uint32(r.decimal())
			}
			continue
		case "SPELL_SET":
			result = legacyInt32(r.readSpellSet(theme))
		case "ARMOR_SET":
			result = r.readItemSet(theme, mapgenArmorSetSlot)
		case "WEAPON_SET":
			result = r.readItemSet(theme, mapgenWeaponSetSlot)
		case "DECOR":
			result = r.readDecor(&theme.mapgenDecorTheme)
		}
		if result == 0 {
			return false
		}
	}
	return true
}

func mapgenReadTheme(theme *mapgenThemeRecord, name *byte, world *server.Server) legacyInt32 {
	*theme = mapgenThemeRecord{}
	reader := mapgenThemeReader{world: world, legacy: world == nil}
	if reader.legacy && registerMapgenPointer(unsafe.Pointer(theme)) == 0 {
		return 0
	}
	// GAME.EXE 0051E293–0051E30B sets these defaults before opening the file.
	theme.mapgenThemeAlgorithm = mapgenThemeAlgorithm{
		midHallLength:      5,
		hallLengthVariance: 2,
		midHallWidth:       3,
		hallWidthVariance:  1,
		hallLimit:          3,
		hallBranchRate:     40,
		hallRoomRate:       20,
		midRoomSize:        10,
		roomVariance:       5,
		irregularRoomRate:  20,
		mergeRate:          100,
		adjacentPortalRate: 100,
		useDoors:           1,
		radius:             2000,
		recursionLimit:     100,
		seed:               uint32(time.Now().Unix()),
	}
	if reader.legacy {
		*mapgenThemeLine_833A74() = 0
	}
	themeName := "(null)"
	if name != nil {
		themeName = alloc.GoString(name)
	}
	file := openBinfile("mapgen/"+themeName+".thm", binfile.ReadOnly)
	if file == nil || !reader.readFile(file, theme) {
		return 0
	}
	decor := &theme.decorLists
	if mapgenCheckDecorSettings(&decor[mapgenDecorRoomSlot]) == 0 ||
		mapgenCheckDecorSettings(&decor[mapgenDecorHallSlot]) == 0 {
		return 0
	}
	if backdrop := &decor[mapgenDecorBackdropSlot]; backdrop.head != 0 && mapgenCheckDecorSettings(backdrop) == 0 {
		return 0
	}
	return 1
}

func (r *mapgenThemeReader) readFile(file *binfile.Binfile, theme *mapgenThemeRecord) bool {
	if r.legacy {
		// The native loader publishes the handle before configuring the stream.
		newNativeFileHandle(file.File)
	}
	if err := file.SetKey(1); err != nil {
		binfile.Log.Println(err)
		if !r.legacy {
			_ = file.Close()
		}
		return false
	}
	defer file.Close()
	r.file = file.File
	return r.readSections(theme)
}
