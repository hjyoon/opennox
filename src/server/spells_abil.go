package server

import "strconv"

// ExecAbilityClass is a node of the ability execution list at GAME.EXE 00753904.
type ExecAbilityClass struct {
	Ability  Ability           // PE32 +0x00. Ability ID compared at 004FC046.
	Unit     *Object           // PE32 +0x04. Owner compared at 004FC041.
	EndFrame uint32            // PE32 +0x08. 004FC030 subtracts the current server frame.
	Active   uint32            // PE32 +0x0C. Effect flag read at 004FC42C and cleared at 004FC48A.
	Next     *ExecAbilityClass // PE32 +0x10.
	Prev     *ExecAbilityClass // PE32 +0x14.
}

type serverAbilities struct {
	s         *Server
	cooldowns [abilityRuntimePlayerSlots4FB990][AbilityMax]int32
	execList  *ExecAbilityClass
}

func (a *serverAbilities) init(s *Server) {
	a.s = s
}

func (a *serverAbilities) PlayerAbilityCooldownAt(playerIndex uint8, ability Ability) int32 {
	return a.cooldowns[playerIndex][ability]
}

func (a *serverAbilities) SetPlayerAbilityCooldownAt(playerIndex uint8, ability Ability, remainingFrames int32) {
	a.PlayerAbilityCooldownIndexedSet4FC4A0(int32(playerIndex), ability, remainingFrames)
}

func (a *serverAbilities) ExecHead() *ExecAbilityClass {
	return a.execList
}

func (a *serverAbilities) SetExecHead(head *ExecAbilityClass) {
	a.execList = head
}

func (a *serverAbilities) GetCooldownForUnit(unit *Object, ability Ability) int {
	return int(a.PlayerAbilityCooldownGet4FBE60(unit, ability))
}

func (a *serverAbilities) SetCooldownForUnit(unit *Object, ability Ability, remainingFrames int) {
	a.PlayerAbilityCooldownSet4FBEA0(unit, ability, int32(remainingFrames))
}

func (a *serverAbilities) removeAbilityExecutions(unit *Object, ability Ability) {
	if unit == nil {
		return
	}
	if !ability.Valid() {
		return
	}
	var next *ExecAbilityClass
	for record := a.execList; record != nil; record = next {
		next = record.Next
		if record.Unit == unit && record.Ability == ability {
			if next != nil {
				next.Prev = record.Prev
			}
			if previous := record.Prev; previous != nil {
				previous.Next = record.Next
			} else {
				a.execList = record.Next
			}
			*record = ExecAbilityClass{}
		}
	}
}

type Ability int32

func (a Ability) String() string {
	if a >= 0 && int(a) < len(AbilityNames) {
		return AbilityNames[a]
	}
	return "Ability(" + strconv.Itoa(int(a)) + ")"
}

func (a Ability) Valid() bool {
	return a > AbilityInvalid && a < AbilityMax
}

const (
	AbilityInvalid = Ability(iota)
	AbilityBerserk
	AbilityWarcry
	AbilityHarpoon
	AbilityTreadLightly
	AbilityInfravis
	AbilityMax
)

var AbilityNames = []string{
	"ABILITY_INVALID", "ABILITY_BERSERKER_CHARGE", "ABILITY_WARCRY",
	"ABILITY_HARPOON", "ABILITY_TREAD_LIGHTLY", "ABILITY_EYE_OF_THE_WOLF",
}
