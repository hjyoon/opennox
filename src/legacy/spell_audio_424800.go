package legacy

import "github.com/opennox/libs/spell"

func spellAudio424800(id, kind int32) int32 {
	return int32(GetServer().S().Spells.DefByInd(spell.ID(id)).GetAudio(int(kind)))
}
