package legacy

import (
	"encoding/binary"
	"fmt"
	"unsafe"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func Sub_57AAA0(filename string, settings *server.Settings2, list unsafe.Pointer) {
	saveMapRules(alloc.GoString(alloc.InternCString(filename)), settings, (*intrusiveListNode425760)(list))
}

func saveMapRules(filename string, settings *server.Settings2, rules *intrusiveListNode425760) (result int8) {
	mode := settings.GameFlags
	if status := int8(mode); status < 0 {
		return status
	}
	mapName := settings.MapName()
	file, err := ifs.Create("maps\\" + mapName + "\\" + filename)
	if err != nil {
		return 0
	}
	out := binfile.NewTextFile(file)
	defer func() {
		if err := out.Close(); err != nil {
			result = -1
		}
	}()

	var online, mapDefaults server.Settings2
	compareDefaults := internetGameFlag_85B7B0 != 0
	if compareDefaults {
		online.MapAndServerName, mapDefaults.MapAndServerName = settings.MapAndServerName, settings.MapAndServerName
		readMapRuleDefaults(&online, nil, nil, ruleSourceInternet, mode)
		readMapRuleDefaults(&mapDefaults, nil, nil, ruleSourceMap|ruleSourceUser, mode)
	}

	if rules != nil {
		for link := intrusiveListFirstSafe425890(rules); link != nil; link = intrusiveListNextSafe4258A0(link) {
			item := (*mapRuleNote)(unsafe.Pointer(link))
			// The legacy rule parser widens file bytes. Its formatter writes
			// the low byte of each code unit back into the file.
			var line [len(item.text) + 1]byte
			n := 0
			for _, code := range item.text[:] {
				if code == 0 {
					break
				}
				line[n] = byte(code)
				n++
			}
			line[n] = '\n'
			_, _ = out.WriteString(alloc.GoStringS(line[:n+1]))
		}
	}

	_, _ = out.WriteString(mapRuleModeName57A1B0(noxflags.GameFlag(mode)))
	_, _ = out.WriteString("\n")
	world := GetServer().S()
	const classes = things.SpellClassAny | things.SpellClassWizard | things.SpellClassConjurer
	for id := spell.ID(1); id < server.SpellsMax; id++ {
		if !world.Spells.DefByInd(id).IsValid() || mapRuleAllowsSpell57AAA0(&settings.AllowedSpellMask, id) ||
			world.Spells.Flags(id)&classes == 0 {
			continue
		}
		if compareDefaults && !mapRuleAllowsSpell57AAA0(&online.AllowedSpellMask, id) && mapRuleAllowsSpell57AAA0(&mapDefaults.AllowedSpellMask, id) {
			continue
		}
		_, _ = fmt.Fprintf(out, "set spell \"%s\" off\n", id)
	}
	for i := range 26 {
		bit := uint32(1) << i
		if settings.AllowedArmorMask&bit != 0 {
			continue
		}
		if name := world.Armor.ArmorThingIDForEquipBit_415E40(bit); name != "" {
			_, _ = fmt.Fprintf(out, "set Armor \"%s\" off\n", name)
		}
	}
	weapons := binary.LittleEndian.Uint32(settings.AllowedWeaponMask[:])
	for i := range 27 {
		bit := uint32(1) << i
		if weapons&bit != 0 {
			continue
		}
		if name := world.Weapons.WeaponThingIDForEquipBit_4159B0(bit); name != "" {
			_, _ = fmt.Fprintf(out, "set weapon \"%s\" off\n", name)
		}
	}
	return 0
}

func mapRuleAllowsSpell57AAA0(settings *server.Settings3, id spell.ID) bool {
	return settings.Words[id/32]&(uint32(1)<<uint(id%32)) != 0
}
