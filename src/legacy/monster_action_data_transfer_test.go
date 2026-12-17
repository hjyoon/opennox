package legacy

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	crypt "github.com/opennox/noxcrypt"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func newMonsterActionDataTestObject(t *testing.T) (*server.Object, *server.MonsterUpdateData) {
	t.Helper()
	oldData := datapath.Data()
	datapath.SetData(t.TempDir())
	t.Cleanup(func() { datapath.SetData(oldData) })
	srv := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	if !srv.Objs.InitHigh(8) {
		t.Fatal("init object allocator")
	}
	t.Cleanup(srv.Objs.FreeObjects)
	srv.FreeObjectTypes()
	t.Cleanup(srv.FreeObjectTypes)
	if err := srv.Types.ReadObjectType(&things.Thing{Name: "TestActionData"}); err != nil {
		t.Fatal(err)
	}
	obj := srv.Objs.NewObject(srv.Types.ByID("TestActionData"))
	obj.ObjClass = object.ClassMonster
	update, release := alloc.New(server.MonsterUpdateData{})
	t.Cleanup(release)
	obj.UpdateData = unsafe.Pointer(update)
	return obj, update
}

func TestMonsterActionDataLegacyVersionAlignment(t *testing.T) {
	// These records come from the stock 529CE0 execution with the
	// historical version selected by the original file service.
	cases := []struct {
		name      string
		loadFrame uint32
		wire      string
		deadlines [3]uint32
	}{
		{
			name: "v1", loadFrame: 0xdaf48c12,
			wire: "0100e99c355900000000000000005976ee154b79b44d8b5c5f22f1398c36db0000000014884c404e" +
				"d4260cefe3e600270a1977ceb84443612ea30a006519476a273f0f1fc7cd581fb2f9b7000000000d" +
				"fe8f9c56b3356894a160db00000000c2491c3e6711e610ff0000000000e6d6afe294ab3cb8c187c7" +
				"e4a58e0e54656d706c617465416374696f6e",
			deadlines: [3]uint32{0x00000001, 0x1e4eed36, 0x00000001},
		},
		{
			name: "v2", loadFrame: 0x89c12ebc,
			wire: "02000175059468000000000000000021b3e51da54b8b46acc994859f819cb2d2000000005f8aaefe" +
				"1dd47e68c4a56eabf2f0a6c778221c9e843e1d9000178bf8a68319e624bf9896e2323de200000000" +
				"3edfc72da7e90041a35b17d800000000034834a545168355ff000000000045c90536722eca30a2b9" +
				"498f5c430e54656d706c617465416374696f6e",
			deadlines: [3]uint32{0x00000001, 0x4ef50885, 0x76b03f8c},
		},
	}
	obj, update := newMonsterActionDataTestObject(t)
	for _, row := range cases {
		t.Run(row.name, func(t *testing.T) {
			stream, err := hex.DecodeString(row.wire)
			if err != nil {
				t.Fatal(err)
			}
			filename := filepath.Join(t.TempDir(), "action-data.bin")
			if err := os.WriteFile(filename, append(stream, 0x5a), 0o600); err != nil {
				t.Fatal(err)
			}
			cf, err := cryptfile.OpenFile(filename, cryptfile.ReadOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer cf.Close()
			*update = server.MonsterUpdateData{AIStackIndex: -1}
			obj.Server().SetFrame(row.loadFrame)
			var refs server.MonsterActionRefs
			if err := monsterXferActionData529CE0(cf, obj, &refs); err != nil {
				t.Fatal(err)
			}
			if got, err := cf.ReadU8(); err != nil || got != 0x5a {
				t.Fatalf("next field = %02x, %v; want 5a", got, err)
			}
			if got := [3]uint32{update.DetailedPathFrame, update.MoveProgressFrame, update.PathRetryFrame}; got != row.deadlines {
				t.Fatalf("deadlines = %08x; want %08x", got, row.deadlines)
			}
		})
	}
}

func TestMonsterActionDataHeardSoundName_40AF50(t *testing.T) {
	for _, tc := range []struct {
		name string
		id   uint32
	}{
		{"LoCK\x00suffix", 233},
		{"LocK", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "motion.bin")
			wire := append([]byte{byte(len(tc.name))}, tc.name...)
			// Version 3 stores 39 bytes of motion state after the counted sound name.
			wire = append(wire, make([]byte, 39)...)
			if err := os.WriteFile(path, append(wire, 0x5a), 0o600); err != nil {
				t.Fatal(err)
			}
			cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer cf.Close()
			update := server.MonsterUpdateData{HeardSoundID: 17}
			if err := monsterXferActionMotionState529CE0(cf, &update, 3, 0); err != nil {
				t.Fatal(err)
			}
			if update.HeardSoundID != tc.id {
				t.Fatalf("heard sound = %d, want %d", update.HeardSoundID, tc.id)
			}
			if got, err := cf.ReadU8(); err != nil || got != 0x5a {
				t.Fatalf("next field = %02x, %v; want 5a", got, err)
			}
		})
	}
}

func TestMonsterActionDataV4WriteBoundaries(t *testing.T) {
	obj, update := newMonsterActionDataTestObject(t)
	obj.Server().SetFrame(321)
	oldFlags := noxflags.GetGame()
	noxflags.SetGame(noxflags.GameHost)
	noxflags.UnsetGame(noxflags.GameMapGeneration)
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})

	for _, tc := range []struct {
		name   string
		points uint32
		sha    string
	}{
		{"empty path", 0, "d06b8ad532a93affb8c02c914648493a473dd89f5fced9acc3ddfc39a2ad51f1"},
		{"two points", 2, "d3e1ddce683f9296b97d27736e0f84d34808ae640cc6d8114b1ba8c211635d32"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "action-data.bin")
			cf, err := cryptfile.OpenFile(filename, cryptfile.WriteOnly, crypt.MapKey)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = cf.Close() })
			crcOffset, err := cf.ReserveChecksumBlock_4268E0()
			if err != nil {
				t.Fatal(err)
			}
			*update = server.MonsterUpdateData{AIStackIndex: -1, DetailedPathCount: tc.points, Stamina: 38}
			update.DetailedPathPoints[0] = types.Ptf(17.5, -4.25)
			update.DetailedPathPoints[1] = types.Ptf(64, 2)
			var refs server.MonsterActionRefs
			if err := monsterXferActionData529CE0(cf, obj, &refs); err != nil {
				t.Fatal(err)
			}
			if err := cf.WriteChecksum_4268F0(crcOffset); err != nil {
				t.Fatal(err)
			}
			if err := cf.Close(); err != nil {
				t.Fatal(err)
			}
			wire, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			digest := sha256.Sum256(wire)
			if hex.EncodeToString(digest[:]) != tc.sha {
				t.Fatalf("record and CRC SHA-256=%x, want %s", digest, tc.sha)
			}
			liveFrames := []struct {
				name      string
				got, want uint32
			}{
				{"next sight sound", update.NextEnemySightSoundFrame, 1},
				{"path retry", update.PathRetryFrame, 1},
				{"last enemy scan", update.LastEnemyScanFrame, 1},
				{"next enemy scan", update.NextEnemyScanFrame, 1},
				{"last sight trace", update.LastSightTraceFrame, 1},
				{"move attempt", update.MoveAttemptFrame, 1},
				{"next attack", update.NextAttackFrame, 1},
				{"handled damage", update.HandledDamageFrame, 1},
				{"pending hit", update.PendingHitFrame, 1},
				{"idle sound", update.IdleSoundFrameOrAction, 1},
				{"next hurt sound", update.NextHurtSoundFrame, 1},
				{"action reset", update.ActionResetFrame, 1},
				{"detailed path", update.DetailedPathFrame, 0},
				{"heard sound", update.HeardSoundFrame, 0},
				{"move progress", update.MoveProgressFrame, 0},
			}
			for _, live := range liveFrames {
				if live.got != live.want {
					t.Errorf("%s frame after saving = %d, want %d", live.name, live.got, live.want)
				}
			}
		})
	}
}
