package opennox

import (
	"os"
	"testing"
	"time"

	"gopkg.in/yaml.v2"

	"github.com/opennox/opennox/v1/server"
)

func TestE2EQuestCombatSchedule(t *testing.T) {
	var sc e2eScenario
	sc.CheckQuestMinionCombat("Necromancer", "natural combat")
	for name, timeout := range map[string]time.Duration{
		"natural combat wait for natural AI acquisition":          600,
		"natural combat wait for minion attack and client damage": 900,
		"natural combat defeat minion with real mouse input":      2400,
	} {
		found := 0
		for _, step := range sc.steps {
			if step.name == name {
				found++
				if step.ready == nil || step.waitTimeout != timeout {
					t.Fatalf("unbounded natural combat gate %q", name)
				}
			}
		}
		if found != 1 {
			t.Fatalf("gate %q occurs %d times", name, found)
		}
	}
	for _, name := range []string{"natural combat place only player beside stock minion", "natural combat observe original reward items"} {
		found := false
		for _, step := range sc.steps {
			if step.name == name && step.fnc != nil {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing natural combat observation %q", name)
		}
	}
}

func TestE2EQuestCombatSafeSourceIdentity(t *testing.T) {
	unit, weapon := new(server.Object), new(server.Object)
	unit.InvFirstItem = weapon
	if e2eQuestCombatAttributedTo(nil, unit) || e2eQuestCombatAttributedTo(unit, nil) {
		t.Fatal("nil attribution accepted")
	}
	if !e2eQuestCombatAttributedTo(unit, unit) || !e2eQuestCombatAttributedTo(weapon, unit) {
		t.Fatal("live unit/inventory identity attribution rejected")
	}
}

func TestE2EQuestCombatScenario(t *testing.T) {
	raw, err := os.ReadFile("../scripts/e2e/host-quest-minion-combat.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var scenario e2eFileYML
	if err := yaml.Unmarshal(raw, &scenario); err != nil {
		t.Fatal(err)
	}
	if scenario.MapProfile != "quest-stock" || len(scenario.Steps) == 0 || scenario.Steps[0].Action != "observe-quest-map-selection" {
		t.Fatal("combat must observe map selection from the full stock Quest pool")
	}
	exits, checkedStage, combatChecks := 0, 0, 0
	for _, step := range scenario.Steps {
		switch step.Action {
		case "enter-quest-exit":
			exits++
		case "assert-quest-selected-map":
			if step.Count != checkedStage+1 || step.Count != exits+1 || step.Map != "" {
				t.Fatalf("unexpected selected-map assertion for stage %d after %d exits", step.Count, exits)
			}
			checkedStage = step.Count
		case "assert-quest-stage":
			t.Fatal("combat must verify the map selected by the Quest map selector")
		case "check-quest-minion-combat":
			if checkedStage != 5 || exits != 4 || step.Creature != "Necromancer" {
				t.Fatalf("stage %d after %d exits: unexpected encounter %q", checkedStage, exits, step.Creature)
			}
			combatChecks++
		case "spawn-monster", "set-monster-health", "damage-monster", "call-noxscript-function", "switch-map":
			t.Fatalf("natural combat scenario injects minion behavior: %s", step.Action)
		}
	}
	if exits != 4 || checkedStage != 5 || combatChecks != 1 {
		t.Fatalf("combat scenario has %d exits, %d checked stages and %d encounters", exits, checkedStage, combatChecks)
	}
}
