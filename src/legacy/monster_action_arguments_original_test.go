package legacy

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func originalMonsterActionArguments(t *testing.T) [72][]uint32 {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "common", "memmap", "nox", "blobdata", "blob_587000.dat"))
	if err != nil {
		t.Fatal(err)
	}
	const offset, size = 255600, 72 * 16
	if len(data) < offset+size {
		t.Fatal("shipped action argument table is truncated")
	}
	table := data[offset : offset+size]
	if got := fmt.Sprintf("%x", sha256.Sum256(table)); got != "ef279ed82cc7e33ded38130998e24b6a3df1e75c2066bcef3c446346a6cc17fd" {
		t.Fatal("shipped action argument table differs from GAME.EXE 005C5670", got)
	}
	var actions [72][]uint32
	for i := range actions {
		entry := table[i*16 : (i+1)*16]
		count := binary.LittleEndian.Uint32(entry[4:8])
		if count > 2 {
			t.Fatalf("original action %d has %d arguments", i, count)
		}
		for arg := uint32(0); arg < 2; arg++ {
			kind := binary.LittleEndian.Uint32(entry[8+4*arg : 12+4*arg])
			if arg < count {
				actions[i] = append(actions[i], kind)
			} else if kind != 0 {
				t.Fatalf("original action %d has nonzero unused argument kind %d", i, kind)
			}
		}
	}
	return actions
}

func TestMonsterSavedActionArgumentsOriginal(t *testing.T) {
	want := originalMonsterActionArguments(t)
	if len(monsterSavedActionArgs) != len(want) {
		t.Fatalf("action count = %d, want %d", len(monsterSavedActionArgs), len(want))
	}
	for action, kinds := range want {
		got := monsterSavedActionArgs[action]
		if len(got) != len(kinds) {
			t.Errorf("action %d has %d arguments, want %d", action, len(got), len(kinds))
			continue
		}
		for i, kind := range kinds {
			if uint32(got[i]) != kind {
				t.Errorf("action %d argument %d kind = %d, want %d", action, i, got[i], kind)
			}
		}
	}
}
