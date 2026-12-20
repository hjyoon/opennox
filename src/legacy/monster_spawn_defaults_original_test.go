package legacy

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

type originalMonsterDefaultsState529BC0 struct {
	Status, Retreat, Resume, Magic uint32
	Health                         []uint16
}

func monsterDefaultsSnapshot529BC0(unit *server.Object) originalMonsterDefaultsState529BC0 {
	ud := unit.UpdateDataMonster()
	state := originalMonsterDefaultsState529BC0{
		Status:  uint32(ud.StatusFlags),
		Retreat: math.Float32bits(ud.RetreatLevel),
		Resume:  math.Float32bits(ud.ResumeLevel),
		Magic:   ud.UseDefaultSpells,
	}
	if health := unit.HealthData; health != nil {
		state.Health = []uint16{health.Cur, health.Baseline, health.Max}
	}
	return state
}

func TestOriginalMonsterSpawnDefaults529BC0(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_MONSTER_SPAWN_DEFAULTS")
	if path == "" {
		path = "testdata/monster_spawn_defaults_529bc0_original.json"
	}
	fixture, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name                          string
		HasDefinition, AutoSpells     bool
		Options, DefaultStatus        uint32
		BaseHealth                    uint32
		DefaultRetreat, DefaultResume uint32
		RetreatOption, ResumeOption   uint32
		Before, After                 originalMonsterDefaultsState529BC0
	}
	if err := json.Unmarshal(fixture, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 96 {
		t.Fatalf("fixture contains %d cases", len(cases))
	}
	unit, ud := newMonsterActionDataTestObject(t)
	world := unit.Server()
	oldDefinitions := loadedMonsterDefinitions_81B180
	loadedMonsterDefinitions_81B180 = newMonsterDefinitionStore(nil)
	t.Cleanup(func() { loadedMonsterDefinitions_81B180 = oldDefinitions })
	for _, row := range cases {
		t.Run(row.Name, func(t *testing.T) {
			loadedMonsterDefinitions_81B180.head = nil
			if row.HasDefinition {
				loadedMonsterDefinitions_81B180.head = &server.MonsterDef{
					ThingTypeIndex:     uint32(unit.TypeInd),
					BaseHealth:         row.BaseHealth,
					DefaultStatusFlags: object.MonsterStatus(row.DefaultStatus),
					RetreatHealthRatio: math.Float32frombits(row.DefaultRetreat),
					ResumeHealthRatio:  math.Float32frombits(row.DefaultResume),
				}
			}
			*ud = server.MonsterUpdateData{
				DefinitionLoadOptions:  row.Options,
				StatusFlags:            object.MonsterStatus(row.Before.Status),
				UseDefaultRetreatLevel: row.RetreatOption,
				UseDefaultResumeLevel:  row.ResumeOption,
				UseDefaultSpells:       row.Before.Magic,
				RetreatLevel:           math.Float32frombits(row.Before.Retreat),
				ResumeLevel:            math.Float32frombits(row.Before.Resume),
			}
			unit.HealthData = nil
			if hp := row.Before.Health; hp != nil {
				unit.HealthData = &server.HealthData{Cur: hp[0], Baseline: hp[1], Max: hp[2]}
			}
			var autoCalls int
			monsterOnSpawnNative529BC0(unit, func() *server.Server {
				autoCalls++
				if got := monsterDefaultsSnapshot529BC0(unit); !reflect.DeepEqual(got, row.After) {
					t.Errorf("auto spells called before defaults were applied: got %+v, want %+v", got, row.After)
				}
				return world
			})
			if (autoCalls == 1) != row.AutoSpells || autoCalls > 1 {
				t.Errorf("auto-spells calls = %d, expected a call: %t", autoCalls, row.AutoSpells)
			}
			if got := monsterDefaultsSnapshot529BC0(unit); !reflect.DeepEqual(got, row.After) {
				t.Errorf("spawn defaults = %+v, want %+v", got, row.After)
			}
			if ud.DefinitionLoadOptions != row.Options || ud.UseDefaultRetreatLevel != row.RetreatOption || ud.UseDefaultResumeLevel != row.ResumeOption {
				t.Error("saved default switches changed")
			}
		})
	}
}
