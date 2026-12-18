package opennox

import (
	"bytes"
	"encoding/binary"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const foodUseTestPlayerInd53EE10 = 3

func newFoodUseTestServer53EE10(t *testing.T) *Server {
	t.Helper()
	s := newSpellBalanceTestServer(t, "{}\n")
	if !s.Objs.Init(1) {
		t.Fatal("initialize the food user's object pool")
	}
	s.Audio.Init(s.Server)
	t.Cleanup(s.Audio.Free)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	oldFlags := noxflags.GetGame()
	noxflags.UnsetGame(oldFlags)
	t.Cleanup(func() {
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.SetGame(oldFlags)
	})
	cues := []sound.ID{
		sound.SoundHumanMaleEatFood, sound.SoundHumanMaleEatApple, sound.SoundHumanMaleDrinkJug,
		sound.SoundHumanFemaleEatFood, sound.SoundHumanFemaleEatApple, sound.SoundHumanFemaleDrinkJug, sound.SoundMonsterEatFood,
	}
	data := binary.LittleEndian.AppendUint32(nil, uint32(len(cues)))
	for _, cue := range cues {
		name := cue.String()
		data = append(data, byte(len(name)))
		data = append(data, name...)
		data = append(data, 8, 0, 0, 40, 0, 0, 0, 0, 0, 1, 's', 0)
	}
	if !s.Audio.ReadAUD(luaCompatAudioFile{bytes.NewReader(data)}) {
		t.Fatal("load food audio descriptors")
	}
	s.Audio.Reset()
	return s
}

func foodUseTestUnit53EE10(t *testing.T, s *Server, gender, hp int) *server.Object {
	t.Helper()
	unit := s.Objs.NewObject(&server.ObjectType{})
	if unit == nil {
		t.Fatal("allocate food user")
	}
	unit.ObjClass, unit.ObjFlags = object.ClassMonster, object.FlagActive
	if gender >= 0 {
		unit.ObjClass = object.ClassPlayer
		player := s.Players.ResetInd(foodUseTestPlayerInd53EE10)
		player.Active, player.PlayerUnit = 1, unit
		player.Info().SetIsFemale(byte(gender))
		unit.UpdateData = unsafe.Pointer(&server.PlayerUpdateData{Player: player})
	}
	if hp >= 0 {
		unit.HealthData = &server.HealthData{Cur: uint16(hp), Max: 100}
	}
	return unit
}

func TestFoodAndCider53EE10HealthAudioAndConsumption(t *testing.T) {
	for _, tc := range []struct {
		name             string
		gender           int
		food             object.FoodClass
		hp, wantHP       uint16
		cider, noUseData bool
		consumed         bool
		cue              sound.ID
	}{
		{"food has priority over apple and jug", 2, object.FoodSimple | object.FoodApple | object.FoodJug, 40, 50, false, false, true, sound.SoundHumanFemaleEatFood},
		{"apple has priority over jug", 0, object.FoodApple | object.FoodJug, 40, 50, false, false, true, sound.SoundHumanMaleEatApple},
		{"unclassified monster food", -1, 0, 40, 50, false, false, true, sound.SoundMonsterEatFood},
		{"food kept at full health", 0, object.FoodSimple, 100, 100, false, false, false, 0},
		{"cider consumed at full health", 1, object.FoodJug, 100, 100, true, false, true, 0},
		{"food without use data is kept", 0, object.FoodApple, 40, 40, false, true, false, 0},
		{"cider without use data is consumed", 0, object.FoodJug, 40, 40, true, true, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newFoodUseTestServer53EE10(t)
			unit := foodUseTestUnit53EE10(t, s, tc.gender, int(tc.hp))
			food := &server.Object{ObjClass: object.ClassFood, ObjSubClass: object.SubClass(tc.food)}
			if !tc.noUseData {
				use := &server.ConsumeUseData{Value: 10}
				food.UseData.Ptr = use.UseDataPtr()
			}
			played := 0
			s.Audio.OnSound(func(cue sound.ID, _ int, source *server.Object, _ types.Pointf) {
				played++
				if source != unit || cue != tc.cue || unit.HealthData.Cur != tc.wantHP || food.Flags().Has(object.FlagDestroyed) {
					t.Errorf("food cue %v played with HP %d, source %p, food flags %v", cue, unit.HealthData.Cur, source, food.Flags())
				}
			})
			use := legacy.Nox_xxx_useConsume_53EE10
			if tc.cider {
				use = legacy.Nox_xxx_useCiderConfuse_53EF00
			}
			if !use(unit, food) || (s.Objs.PendingDeletionList == food) != tc.consumed || food.NextPendingDeletion != nil {
				t.Fatal("food use result or deletion queue differs")
			}
			if unit.HealthData.Cur != tc.wantHP || (played == 1) != (tc.cue != 0) || played > 1 {
				t.Errorf("HP %d and %d cues, want HP %d and cue %v", unit.HealthData.Cur, played, tc.wantHP, tc.cue)
			}
			if unit.HasEnchant(server.ENCHANT_CONFUSED) != tc.cider || tc.cider &&
				(unit.BuffsDur[server.ENCHANT_CONFUSED] != 150 || unit.BuffsPower[server.ENCHANT_CONFUSED] != 4) {
				t.Error("unexpected confusion state, duration, or power")
			}
			packet := s.NetList.CopyPacketsA(foodUseTestPlayerInd53EE10, netlist.Kind1)
			if bytes.Contains(packet, []byte("Use.c:CiderConfuse\x00")) != tc.cider {
				t.Errorf("unexpected cider priority message: %x", packet)
			}
		})
	}
}
