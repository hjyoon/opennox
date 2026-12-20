package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

type originalCreatureMapPreludeState struct {
	Face  [2]server.Dir16
	Delay [2]uint32
	Flags [2][10]uint32
	Names [3][10]string
}

type originalCreatureMapPreludeCase struct {
	Name                          string
	NPC, Read, Editor, HasContext bool
	MovedBase                     bool
	Version                       int
	Wire                          []byte
	After                         originalCreatureMapPreludeState
}

// GAME.EXE 00528E38 and 0052AE81 transfer direction, callbacks, and the
// idle delay word. The saved callback data pointers are observable when
// transferring the base record replaces a live object field.
func TestOriginalCreatureMapCallbackPrelude528E38(t *testing.T) {
	fixture, err := os.ReadFile("testdata/creature_map_callback_prelude_528e38_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []originalCreatureMapPreludeCase
	if err := json.Unmarshal(fixture, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 38 {
		t.Fatalf("original fixture contains %d cases, want 38", len(cases))
	}
	handles.InitHigh()
	t.Cleanup(handles.Release)
	for _, row := range cases {
		t.Run(row.Name, func(t *testing.T) { checkOriginalCreatureMapPrelude(t, row) })
	}
}

func creatureMapPreludeFixtureCallbacks(update *server.MonsterUpdateData) [10]*server.ScriptCallback {
	return [10]*server.ScriptCallback{
		&update.ScriptEnemySighted, &update.ScriptDeath, &update.ScriptLookingForEnemy,
		&update.ScriptChangeFocus, &update.ScriptIsHit, &update.ScriptRetreat,
		&update.ScriptCollision, &update.ScriptHearEnemy, &update.ScriptEndOfWaypoint, &update.ScriptLostEnemy,
	}
}

func checkOriginalCreatureMapPrelude(t *testing.T, row originalCreatureMapPreludeCase) {
	t.Helper()
	const marker = 0xdeadbeef
	offsets := [10]int{0x280, 0x380, 0x300, 0x400, 0x480, 0x500, 0x580, 0x600, 0x680, 0x700}
	updates := [2]server.MonsterUpdateData{
		{IdleCallbackDelayFrames: 0x123400a1},
		{IdleCallbackDelayFrames: 0x432100b2},
	}
	for i := range updates {
		for j, callback := range creatureMapPreludeFixtureCallbacks(&updates[i]) {
			*callback = server.ScriptCallback{Flags: 0x89010000 + uint32(i*0x10000+j), Func: -1}
		}
	}
	var nameStorage [3][2572]byte
	for i, prefix := range [...]string{"entry", "base", "callback"} {
		for j, off := range offsets {
			copy(nameStorage[i][off:off+128], fmt.Sprintf("%s_%02d", prefix, j))
		}
	}
	object := &server.Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&updates[0]), FacingDirection: 42, NextFacingDirection: 137}
	if row.HasContext {
		object.ExtendedMapData = unsafe.Pointer(&nameStorage[0])
	}
	entryNames := (*creatureMapCallbackNames)(object.ExtendedMapData)
	if row.MovedBase {
		object.UpdateData, object.ExtendedMapData = unsafe.Pointer(&updates[1]), unsafe.Pointer(&nameStorage[1])
	}

	oldGame, oldFile := noxflags.GetGame(), cryptfile.Global()
	cryptfile.SetGlobal(nil)
	noxflags.ResetGame()
	if row.Editor {
		noxflags.SetGame(noxflags.GameMapEditor)
	}
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldGame)
		cryptfile.SetGlobal(oldFile)
	})
	path := filepath.Join(t.TempDir(), "creature-map-prelude.bin")
	mode := cryptfile.WriteOnly
	if row.Read {
		mode = cryptfile.ReadOnly
		if err := os.WriteFile(path, binary.LittleEndian.AppendUint32(row.Wire, marker), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cf, err := cryptfile.OpenFile(path, mode, -1)
	if err != nil {
		t.Fatal(err)
	}
	if row.Read && !row.NPC && row.Version < 3 {
		handle := NewFileHandle(cf.File.File)
		defer Nox_fs_close(handle)
	} else {
		defer cf.Close()
	}
	xferErr := transferCreatureMapPrelude528E38(cf, object, &updates[0], entryNames, row.Version, row.NPC)
	if xferErr != nil {
		t.Fatal(xferErr)
	}
	if row.Read {
		if next, err := monsterRWU32(cf, 0); err != nil || next != marker {
			t.Errorf("DWORD after callbacks = %#x, err %v", next, err)
		}
	}
	if !row.Read {
		if err := cf.Close(); err != nil {
			t.Fatal(err)
		}
		written, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(written, row.Wire) {
			t.Errorf("callback bytes = %x, want %x", written, row.Wire)
		}
	}
	got := originalCreatureMapPreludeState{
		Face:  [2]server.Dir16{object.FacingDirection, object.NextFacingDirection},
		Delay: [2]uint32{updates[0].IdleCallbackDelayFrames, updates[1].IdleCallbackDelayFrames},
	}
	for i := range updates {
		for j, callback := range creatureMapPreludeFixtureCallbacks(&updates[i]) {
			got.Flags[i][j] = callback.Flags
		}
	}
	for i := range nameStorage {
		for j, off := range offsets {
			got.Names[i][j] = cStringBytes528DB0(nameStorage[i][off : off+128])
		}
	}
	if got != row.After {
		t.Errorf("creature map prelude = %+v, want %+v", got, row.After)
	}
}
