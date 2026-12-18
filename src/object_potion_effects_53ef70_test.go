package opennox

import (
	"bytes"
	"encoding/binary"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var potionEffectCues53EF70 = map[server.EnchantID]sound.ID{
	server.ENCHANT_HASTED:                   sound.SoundHasteOn,
	server.ENCHANT_INVISIBLE:                sound.SoundInvisibilityOn,
	server.ENCHANT_SHIELD:                   sound.SoundShieldOn,
	server.ENCHANT_PROTECT_FROM_FIRE:        sound.SoundProtectionFromFireOn,
	server.ENCHANT_PROTECT_FROM_ELECTRICITY: sound.SoundProtectionFromElectricityOn,
	server.ENCHANT_PROTECT_FROM_POISON:      sound.SoundProtectionFromPoisonOn,
	server.ENCHANT_INVULNERABLE:             sound.SoundInvulnerabilityOn,
	server.ENCHANT_INFRAVISION:              sound.SoundInfravisionOn,
	server.ENCHANT_VAMPIRISM:                sound.SoundVampirismOn,
}

func newPotionEffectsTestServer53EF70(t *testing.T) *Server {
	t.Helper()
	s := newSpellBalanceTestServer(t, "ShieldDuration: [45]\nShieldHealth: [11]\n")
	s.spells.duration.Init(s)
	if !s.Spells.Dur.Init() {
		t.Fatal("initialize spell durations")
	}
	t.Cleanup(s.Spells.Dur.Free)
	if !s.Objs.Init(1) {
		t.Fatal("initialize the potion user's object pool")
	}
	s.SetFrame(200)
	s.Audio.Init(s.Server)
	t.Cleanup(s.Audio.Free)
	mapCleanup := noxflags.GetGame() & noxflags.GameMapCleanup
	noxflags.UnsetGame(mapCleanup)
	t.Cleanup(func() { noxflags.SetGame(mapCleanup) })

	defs := make([]things.Spell, 0, len(potionEffectCues53EF70))
	aud := binary.LittleEndian.AppendUint32(nil, uint32(len(potionEffectCues53EF70)))
	for enchant, cue := range potionEffectCues53EF70 {
		name := cue.String()
		defs = append(defs, things.Spell{ID: enchant.Spell().String(), OnSound: name})
		aud = append(aud, byte(len(name)))
		aud = append(aud, name...)
		aud = append(aud, 8, 0, 0, 40, 0, 0, 0, 0, 0, 1, 's', 0)
	}
	if err := things.WriteSpellsYAML(filepath.Join(datapath.Data(), "spells.yml"), defs); err != nil {
		t.Fatal(err)
	}
	data, _ := alloc.MakeHigh([]byte{}, 4)
	file := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
	defer file.Free()
	if err := s.Spells.Read(file, nil, false); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { alloc.Free(s.Spells.PhonemeTree()) })
	if !s.Audio.ReadAUD(luaCompatAudioFile{bytes.NewReader(aud)}) {
		t.Fatal("load potion-effect audio descriptors")
	}
	s.Audio.Reset()
	return s
}

func TestPotion53EF70AppliesShieldAtOriginalPointInEffectSequence(t *testing.T) {
	for _, tc := range []struct {
		name       string
		flags      object.FoodClass
		set, clear object.FoodClass
		missingUse bool
		want       []sound.ID
	}{
		{
			name: "combined effects",
			flags: object.FoodHastePotion | object.FoodInvisibilityPotion | object.FoodShieldPotion |
				object.FoodFireProtectPotion | object.FoodShockProtectPotion | object.FoodPoisonProtectPotion |
				object.FoodInvulnerabilityPotion | object.FoodInfravisionPotion | object.FoodVampirismPotion,
			want: []sound.ID{sound.SoundHasteOn, sound.SoundInvisibilityOn, sound.SoundShieldOn,
				sound.SoundProtectionFromFireOn, sound.SoundProtectionFromElectricityOn, sound.SoundProtectionFromPoisonOn,
				sound.SoundInvulnerabilityOn, sound.SoundInfravisionOn, sound.SoundVampirismOn},
		},
		{
			name: "shield enables the following effect", flags: object.FoodShieldPotion, set: object.FoodFireProtectPotion,
			want: []sound.ID{sound.SoundShieldOn, sound.SoundProtectionFromFireOn},
		},
		{
			name: "shield clears the following effect", flags: object.FoodShieldPotion | object.FoodFireProtectPotion, clear: object.FoodFireProtectPotion,
			want: []sound.ID{sound.SoundShieldOn},
		},
		{
			name: "missing shield use data", flags: object.FoodShieldPotion | object.FoodFireProtectPotion, missingUse: true,
			want: []sound.ID{sound.SoundProtectionFromFireOn},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newPotionEffectsTestServer53EF70(t)
			owner := s.Objs.NewObject(&server.ObjectType{})
			if owner == nil {
				t.Fatal("allocate the potion user")
			}
			owner.ObjClass, owner.ObjFlags = object.ClassMonster, object.FlagActive
			owner.WorldPosition = types.Ptf(123.1, 228.3)
			data := &server.PotionUseData{Value: 1}
			potion := &server.Object{
				ObjClass:    object.ClassFood,
				ObjSubClass: object.SubClass(object.FoodPotion | tc.flags),
				Use:         server.UseFuncPtr{Ptr: legacy.Get_nox_xxx_usePotion_53EF70()},
			}
			if !tc.missingUse {
				potion.UseData.Ptr = data.UseDataPtr()
			}
			var cues []sound.ID
			s.Audio.OnSound(func(cue sound.ID, _ int, source *server.Object, _ types.Pointf) {
				if source != owner || potion.Flags().Has(object.FlagDestroyed) {
					t.Error("effect sound played after deletion or on the wrong unit")
				}
				cues = append(cues, cue)
				if cue == sound.SoundShieldOn {
					potion.ObjSubClass |= object.SubClass(tc.set)
					potion.ObjSubClass &^= object.SubClass(tc.clear)
				}
			})
			if !potion.Use.Get()(owner, potion) || s.Objs.PendingDeletionList != potion || !potion.Flags().Has(object.FlagDestroyed) {
				t.Fatal("potion did not schedule its deletion after use")
			}
			if !slices.Equal(cues, tc.want) {
				t.Errorf("effect sounds = %v, GAME.EXE order = %v", cues, tc.want)
			}
			shield := s.Spells.Dur.ListHead_753954
			if tc.missingUse {
				if shield != nil {
					t.Fatal("shield was cast with missing use data")
				}
				return
			}
			if shield == nil || shield.Spell != uint32(spell.SPELL_SHIELD) || shield.Level != 1 ||
				shield.Source != owner || shield.Caster != owner || shield.Target != owner || shield.AimPos != owner.WorldPosition {
				t.Fatalf("unexpected shield cast: %+v", shield)
			}
			if shield.EffectData0 != 11 || shield.ExpirationFrame != 245 || owner.BuffsPower[server.ENCHANT_SHIELD] != 1 {
				t.Errorf("unexpected shield health, lifetime or power: %+v", shield)
			}
		})
	}
}
