package legacy

import (
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type originalCreatureTailState struct {
	DefinitionLoadOptions  uint32
	PolygonID              uint32
	UseDefaultResumeLevel  uint32
	UseDefaultRetreatLevel uint32
	UseDefaultSpells       uint32
	Subclass               uint32
	Flags                  uint32
	ExperienceBits         uint32
	Health                 *server.HealthData
}

// The fixtures run the GAME.EXE monster and NPC tails before inventory,
// supplying the host flag and zombie type lookup. Old NPC records may omit
// health data before version 48 introduces the current-health field.
func TestOriginalCreatureMapTail(t *testing.T) {
	fixture := os.Getenv("NOX_ORIGINAL_CREATURE_MAP_TAIL")
	if fixture == "" {
		fixture = "testdata/creature_map_tail_original.json"
	}
	b, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kind, Name, Input, Output string
		Version                   int
		Write, Host, Zombie       bool
		Initial, Expected         originalCreatureTailState
	}
	if err := json.Unmarshal(b, &cases); err != nil || len(cases) < 47 {
		t.Fatalf("read creature map tail fixture: %d cases, %v", len(cases), err)
	}
	flags := noxflags.GetGame()
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(flags)
	})
	srv := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	if !srv.Objs.InitHigh(1) {
		t.Fatal("create private object allocator")
	}
	t.Cleanup(srv.Objs.FreeObjects)
	srv.FreeObjectTypes()
	t.Cleanup(srv.FreeObjectTypes)
	for _, name := range []string{"CreatureTailFixture", "Zombie", "VileZombie"} {
		if err := srv.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range cases {
		t.Run(tc.Kind+"/"+tc.Name, func(t *testing.T) {
			noxflags.ResetGame()
			if tc.Host {
				noxflags.SetGame(noxflags.GameHost)
			}
			typ := srv.Types.ByID("CreatureTailFixture")
			if tc.Zombie {
				typ = srv.Types.ByID("Zombie")
			}
			obj := srv.Objs.NewObject(typ)
			if obj == nil {
				t.Fatal("create creature object")
			}
			defer srv.Objs.FreeObject(obj)
			initial := tc.Initial
			update := &server.MonsterUpdateData{
				DefinitionLoadOptions:  initial.DefinitionLoadOptions,
				CurrentPolygonID:       initial.PolygonID,
				UseDefaultResumeLevel:  initial.UseDefaultResumeLevel,
				UseDefaultRetreatLevel: initial.UseDefaultRetreatLevel,
				UseDefaultSpells:       initial.UseDefaultSpells,
			}
			obj.ObjClass = object.ClassMonster
			obj.ObjSubClass = object.SubClass(initial.Subclass)
			obj.ObjFlags = object.Flags(initial.Flags)
			obj.Experience = math.Float32frombits(initial.ExperienceBits)
			obj.UpdateData = unsafe.Pointer(update)
			obj.HealthData = initial.Health

			path := filepath.Join(t.TempDir(), "tail.bin")
			mode := cryptfile.WriteOnly
			input, err := hex.DecodeString(tc.Input)
			if err != nil {
				t.Fatal(err)
			}
			if !tc.Write {
				mode = cryptfile.ReadOnly
				if err := os.WriteFile(path, input, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cf, err := cryptfile.OpenFile(path, mode, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer cf.Close()
			switch tc.Kind {
			case "monster":
				err = monsterXferTail528DB0(cf, obj, tc.Version)
			case "npc":
				err = npcXferTail52ADE0(cf, obj, tc.Version)
			default:
				t.Fatalf("unknown creature fixture kind %q", tc.Kind)
			}
			if err != nil {
				t.Fatal(err)
			}
			got := originalCreatureTailState{
				DefinitionLoadOptions:  update.DefinitionLoadOptions,
				PolygonID:              update.CurrentPolygonID,
				UseDefaultResumeLevel:  update.UseDefaultResumeLevel,
				UseDefaultRetreatLevel: update.UseDefaultRetreatLevel,
				UseDefaultSpells:       update.UseDefaultSpells,
				Subclass:               uint32(obj.ObjSubClass),
				Flags:                  uint32(obj.ObjFlags),
				ExperienceBits:         math.Float32bits(obj.Experience),
				Health:                 obj.HealthData,
			}
			if !reflect.DeepEqual(got, tc.Expected) {
				t.Errorf("creature tail = %+v (health %+v), want %+v (health %+v)",
					got, got.Health, tc.Expected, tc.Expected.Health)
			}
			if !tc.Write {
				offset, err := cf.File.Seek(0, io.SeekCurrent)
				if err != nil || offset != int64(len(input)) {
					t.Fatalf("read %d bytes (%v), want %d", offset, err, len(input))
				}
				return
			}
			if err := cf.Close(); err != nil {
				t.Fatal(err)
			}
			output, err := os.ReadFile(path)
			if err != nil || hex.EncodeToString(output) != tc.Output {
				t.Fatalf("wrote %x (%v), want %s", output, err, tc.Output)
			}
		})
	}
	t.Logf("compared %d creature map tail records", len(cases))
}
