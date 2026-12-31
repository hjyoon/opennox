package opennox

import (
	"fmt"
	"strings"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
)

func queueCoopAbility_4FC670(abilityID int32) int32 {
	return noxServer.SetCoopAbilityState4FC670(abilityID)
}

func executePlayerAbility_4FBB70(unit *server.Object, abilityID int) {
	noxServer.abilities.Do(unit, server.Ability(abilityID))
}

func resetUnitAbility_4FC0B0(unit *server.Object, ability int32) {
	noxServer.abilities.ResetAbility(unit, server.Ability(ability))
}

func cancelUnitAbilities_4FC180(unit *server.Object) {
	noxServer.abilities.CancelAbilities(unit)
}

func disableActiveAbility_4FC300(unit *server.Object, ability int32) {
	noxServer.abilities.DisableAbility(unit, server.Ability(ability))
}

func abilityDisplayName_425260(abilityID int) string {
	return noxServer.abilities.displayName(server.Ability(abilityID))
}

func abilityCooldownFrames_4252D0(abilityID int) int {
	return noxServer.abilities.cooldownFrames(server.Ability(abilityID))
}

func abilityDescription_4252F0(ability int) (string, bool) {
	return noxServer.abilities.description(server.Ability(ability))
}

func abilityIcon_425310(abilityID, variant int) noxrender.ImageHandle {
	return noxServer.abilities.icon(server.Ability(abilityID), variant).C()
}

func firstLoadedAbility_425330() int {
	for ability := server.AbilityInvalid + 1; ability < server.AbilityMax; ability++ {
		if noxServer.abilities.defs[ability].loaded != 0 {
			return int(ability)
		}
	}
	return 0
}

func nextLoadedAbility_425350(previousAbilityID int) int {
	for ability := server.Ability(previousAbilityID) + 1; ability < server.AbilityMax; ability++ {
		if noxServer.abilities.defs[ability].loaded != 0 {
			return int(ability)
		}
	}
	return 0
}

func abilityFlags_425450(ability int) int {
	return noxServer.abilities.defs[ability].flags
}

func reportAbilityCooldownState_4D8100(unit *server.Object, ability server.Ability, ready byte) {
	noxServer.abilities.reportCooldownState_4D8100(unit, ability, ready)
}

// AbilityDef corresponds to the 0x34-byte PE32 records at GAME.EXE 006669F0.
type AbilityDef struct {
	nameID            strman.ID        // PE32 +0x00. Localized name pointer in the original record.
	descID            strman.ID        // PE32 +0x04. Localized description pointer in the original record.
	normalIcon        *noxrender.Image // PE32 +0x08. 0045FC70 requests variant 0.
	highlightedIcon   *noxrender.Image // PE32 +0x0C. 0045FC59 requests variant 1.
	alternateIcon     *noxrender.Image // PE32 +0x10. 00425310 exposes the third icon as variant 2.
	enabled           uint32           // PE32 +0x14. Read by 004253D0 and toggled by 004253F0 and 00425410.
	loaded            uint32           // PE32 +0x18. Set by 00425216 and tested by 00425260 and the book iterators.
	cooldown          int              // PE32 +0x1C. Cooldown in frames, read by 004252D0.
	activeDuration    int              // PE32 +0x20. Duration in frames, read by 00425470.
	flags             int              // PE32 +0x24. Read by 00425430 and 00425450.
	invokeSound       sound.ID         // PE32 +0x28. ABIL Invoke sound played by 004FBDFC.
	activationSound   sound.ID         // PE32 +0x2C. ABIL On sound.
	deactivationSound sound.ID         // PE32 +0x30. ABIL Off sound played by 004FBFB3.
}

type serverAbilities struct {
	s      *Server
	byName map[string]server.Ability
	defs   [server.AbilityMax]AbilityDef

	harpoon abilityHarpoon
}

func (a *serverAbilities) Init(s *Server) {
	a.s = s
	a.byName = make(map[string]server.Ability)
	for i := server.AbilityInvalid + 1; i < server.AbilityMax; i++ {
		a.byName[server.AbilityNames[i]] = i
	}
	a.harpoon.Init(s)
}

func (a *serverAbilities) Free() {
	a.harpoon.Free()
}

func (a *serverAbilities) abilityIDByName_424D80(name string) server.Ability {
	if len(a.byName) == 0 {
		panic("not initialized yet")
	}
	name, _, _ = strings.Cut(name, "\x00")
	return a.byName[name]
}

func (a *serverAbilities) executeQueuedCoopAbility_4FC680() {
	a.s.CoopAbilityConsume4FC680(server.CoopAbilityConsumeRuntime4FC680{
		GameFlag: func(mask uint32) int32 {
			if noxflags.HasGame(noxflags.GameFlag(mask)) {
				return 1
			}
			return 0
		},
		ExecuteAbility: func(unit *server.Object, abilityID int32) {
			a.Do(unit, server.Ability(abilityID))
		},
	})
}

func (a *serverAbilities) Do(unit *server.Object, ability server.Ability) {
	a.playerExecuteAbility4FBB70(unit, ability)
}

func (a *serverAbilities) Update() {
	a.playerAbilityRuntimeTick4FBEE0()
}

func (a *serverAbilities) reportActiveAbilityState_4D8150(unit *server.Object, ability server.Ability, active bool) {
	if unit.Class().Has(object.ClassPlayer) {
		var packet [3]byte
		packet[0] = byte(netmsg.MSG_REPORT_ACTIVE_ABILITIES)
		packet[1] = byte(ability)
		packet[2] = byte(bool2int(active))
		player := unit.ControllingPlayer()
		a.s.QueueUnsequencedImportantPacket_4E5420(player.Index(), packet[:3], nil, 1)
	}
}

func (a *serverAbilities) reportCooldownState_4D8100(unit *server.Object, ability server.Ability, ready byte) {
	if unit.Class().Has(object.ClassPlayer) {
		var packet [3]byte
		packet[0] = byte(netmsg.MSG_REPORT_ABILITY_STATE)
		packet[1] = byte(ability)
		packet[2] = ready
		player := unit.ControllingPlayer()
		a.s.QueueUnsequencedImportantPacket_4E5420(player.Index(), packet[:3], nil, 1)
	}
}

func (a *serverAbilities) reportAbilityReset_4D80C0(unit *server.Object, ability server.Ability) {
	if unit.Class().Has(object.ClassPlayer) {
		player := unit.ControllingPlayer()
		var packet [2]byte
		packet[0] = byte(netmsg.MSG_RESET_ABILITIES)
		packet[1] = byte(ability)
		a.s.QueueUnsequencedImportantPacket_4E5420(player.Index(), packet[:2], nil, 1)
	}
}

// GAME.EXE 00415750 reads the ABIL count and stops at the first failed record.
func (a *serverAbilities) readAbilityDefinitions_415750(file *binfile.MemFile) error {
	definitionCount := int(file.ReadI32())
	if definitionCount <= 0 {
		return nil
	}
	for i := 0; i < definitionCount; i++ {
		if err := a.readAbilityDefinition_424F00(file); err != nil {
			return err
		}
	}
	return nil
}

// GAME.EXE 00424F00 loads the archive fields and preserves the timers at +0x1C and +0x20.
func (a *serverAbilities) readAbilityDefinition_424F00(file *binfile.MemFile) error {
	name, err := file.ReadString8()
	if err != nil {
		return fmt.Errorf("cannot read ability: %w", err)
	}
	ability := a.abilityIDByName_424D80(name)
	if !ability.Valid() {
		return fmt.Errorf("unsupported ability: %q", name)
	}
	def := &a.defs[ability]
	def.flags = int(file.ReadI8())
	for _, icon := range [...]**noxrender.Image{&def.normalIcon, &def.highlightedIcon, &def.alternateIcon} {
		imageIndex, imageType, imageName, err := client.ReadDrawImageReference_44BCAC(file)
		if err != nil {
			return fmt.Errorf("cannot read ability icon: %w", err)
		}
		*icon = nil
		if noxflags.HasGame(noxflags.GameClient) {
			*icon = noxClient.r.Bag.ImageRef(imageIndex, imageType, imageName)
		}
	}
	nameID, err := file.ReadString8()
	if err != nil {
		return fmt.Errorf("cannot read ability name: %w", err)
	}
	nameID, _, _ = strings.Cut(nameID, "\x00")
	def.nameID = strman.ID(nameID)
	descriptionID, err := file.ReadString16()
	if err != nil {
		return fmt.Errorf("cannot read ability description: %w", err)
	}
	descriptionID, _, _ = strings.Cut(descriptionID, "\x00")
	def.descID = strman.ID(descriptionID)
	for _, cue := range [...]*sound.ID{&def.invokeSound, &def.activationSound, &def.deactivationSound} {
		soundName, err := file.ReadString8()
		if err != nil {
			return fmt.Errorf("cannot read ability sound: %w", err)
		}
		*cue = sound.ByLegacyName_40AF50(soundName)
	}
	def.enabled = 1
	def.loaded = 1
	return nil
}

func (a *serverAbilities) reloadGamedata() {
	a.defs[server.AbilityBerserk].cooldown = int(a.s.Balance.Int32("BerserkerChargeDelay"))
	a.defs[server.AbilityBerserk].activeDuration = int(a.s.Balance.Int32("BerserkerChargeDuration"))
	a.defs[server.AbilityWarcry].cooldown = int(a.s.Balance.Int32("WarcryDelay"))
	a.defs[server.AbilityWarcry].activeDuration = int(a.s.Balance.Int32("WarCryDuration"))
	a.defs[server.AbilityHarpoon].cooldown = int(a.s.Balance.Int32("HarpoonDelay"))
	a.defs[server.AbilityHarpoon].activeDuration = int(a.s.Balance.Int32("HarpoonDuration"))
	a.defs[server.AbilityTreadLightly].cooldown = int(a.s.Balance.Int32("TreadLightlyDelay"))
	a.defs[server.AbilityTreadLightly].activeDuration = int(a.s.Balance.Int32("TreadLightlyDuration"))
	a.defs[server.AbilityInfravis].cooldown = int(a.s.Balance.Int32("EyeOfTheWolfDelay"))
	a.defs[server.AbilityInfravis].activeDuration = int(a.s.Balance.Int32("EyeOfTheWolfDuration"))
}

func (a *serverAbilities) readAbilitySound_425230(ability server.Ability, variant int) sound.ID {
	def := &a.defs[ability]
	switch variant {
	case 0:
		return def.invokeSound
	case 1:
		return def.activationSound
	case 2:
		return def.deactivationSound
	}
	return 0
}

func (a *serverAbilities) abilityActiveDurationFrames_425470(ability server.Ability) int {
	return a.defs[ability].activeDuration
}

func (a *serverAbilities) displayName(ability server.Ability) string {
	if !ability.Valid() || a.defs[ability].loaded == 0 {
		return ""
	}
	return a.s.Strings().GetStringInFile(a.defs[ability].nameID, "ComAblty.c")
}

// findLoadedAbilityByDisplayName_425290 compares the localized label.
// The internal name used by the definition reader has a separate index.
func (a *serverAbilities) findLoadedAbilityByDisplayName_425290(label string) server.Ability {
	label, _, _ = strings.Cut(label, "\x00")
	for id := server.AbilityInvalid + 1; id < server.AbilityMax; id++ {
		if a.defs[id].loaded == 0 {
			continue
		}
		name, _, _ := strings.Cut(a.displayName(id), "\x00")
		if label == name {
			return id
		}
	}
	return server.AbilityInvalid
}

func (a *serverAbilities) cooldownFrames(ability server.Ability) int {
	if !ability.Valid() {
		return 0
	}
	return a.defs[ability].cooldown
}

func (a *serverAbilities) description(ability server.Ability) (string, bool) {
	if !ability.Valid() || a.defs[ability].descID == "" {
		return "", false
	}
	return a.s.Strings().GetStringInFile(a.defs[ability].descID, "ComAblty.c"), true
}

func (a *serverAbilities) icon(ability server.Ability, variant int) *noxrender.Image {
	if ability < 0 || int(ability) >= len(a.defs) {
		return nil
	}
	def := &a.defs[ability]
	switch variant {
	case 0:
		return def.normalIcon
	case 1:
		return def.highlightedIcon
	case 2:
		return def.alternateIcon
	}
	return nil
}
