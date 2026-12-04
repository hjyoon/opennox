package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

type phonemeSoundRuntime_4FE1C0 struct {
	isHost       bool
	classByCode  func(netCode uint32, isHost bool) object.Class
	playerByCode func(netCode uint32) *server.Player
}

var phonemeSoundServices_4FE1C0 = func() phonemeSoundRuntime_4FE1C0 {
	return phonemeSoundRuntime_4FE1C0{
		isHost: noxflags.HasGame(noxflags.GameHost),
		classByCode: func(netCode uint32, isHost bool) object.Class {
			if isHost {
				if unit := GetServer().S().ObjectFromNetCode4ECCB0(netCode); unit != nil {
					return unit.ObjClass
				}
			} else if drawable := GetClient().Cli().Objs.ByNetCodeDynamic(int(netCode)); drawable != nil {
				return drawable.ObjClass
			}
			return 0
		},
		playerByCode: lookupPlayerByNetCode417040,
	}
}

// ResolvePhonemeSound_4FE1C0 selects the gesture voice using the original caster lookups.
func ResolvePhonemeSound_4FE1C0(netCode uint32, phoneme int8) int32 {
	runtime := phonemeSoundServices_4FE1C0()
	femaleVoice := false
	if runtime.classByCode(netCode, runtime.isHost).Has(object.ClassPlayer) {
		caster := runtime.playerByCode(netCode)
		if caster == nil {
			return 0
		}
		femaleVoice = caster.Info().IsFemale()
	}
	var soundID sound.ID
	switch spell.Phoneme(phoneme) {
	case spell.PhonKA:
		soundID = sound.SoundSpellPhonemeUpLeft
	case spell.PhonUN:
		soundID = sound.SoundSpellPhonemeUp
	case spell.PhonIN:
		soundID = sound.SoundSpellPhonemeUpRight
	case spell.PhonET:
		soundID = sound.SoundSpellPhonemeLeft
	case spell.PhonCHA:
		soundID = sound.SoundSpellPhonemeRight
	case spell.PhonRO:
		soundID = sound.SoundSpellPhonemeDownLeft
	case spell.PhonZO:
		soundID = sound.SoundSpellPhonemeDown
	case spell.PhonDO:
		soundID = sound.SoundSpellPhonemeDownRight
	default:
		return 0
	}
	if femaleVoice {
		soundID += sound.SoundFemaleSpellPhonemeUp - sound.SoundSpellPhonemeUp
	}
	return int32(soundID)
}
