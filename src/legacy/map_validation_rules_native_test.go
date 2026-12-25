package legacy

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opennox/libs/maps"
	"github.com/opennox/noxcrypt"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

func TestMapValidationNative4CF470ChecksAlignedCRC(t *testing.T) {
	t.Chdir(t.TempDir())
	const expected = 0x81dead12
	separator := memmap.Slice(0x587000, mapDirectorySeparatorOffset_5B5CB8)[:2]
	old := bytes.Clone(separator)
	t.Cleanup(func() { copy(separator, old) })
	separator[0], separator[1] = '\\', 0
	if err := os.MkdirAll(filepath.Join("maps", "arena"), 0o700); err != nil {
		t.Fatal(err)
	}
	cipher, err := crypt.NewCipher(crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	write := func(name string, marker, crc uint32) {
		t.Helper()
		var cleartext, encoded [16]byte
		binary.LittleEndian.PutUint32(cleartext[:4], marker)
		binary.LittleEndian.PutUint32(cleartext[8:12], crc)
		for i := 0; i < len(cleartext); i += crypt.Block {
			cipher.Encrypt(encoded[i:i+crypt.Block], cleartext[i:i+crypt.Block])
		}
		if err := os.WriteFile(name, encoded[:], 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join("maps", "arena", "arena.map"), maps.Magic, expected)
	write("old.map", maps.MagicOld, expected)
	write("protected.map", maps.Magic, expected)
	if err := os.Chmod("protected.map", 0o400); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod("protected.map", 0o600) })
	if err := os.WriteFile("caller.bin", []byte{0x42}, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		name     string
		expected uint32
		status   int
	}{
		{"arena.map", expected, 6},
		{"maps/arena/arena.map", expected, 6},
		{"maps\\arena\\arena.map", expected, 6},
		{"arena.map\x00ignored", expected, 6},
		{"arena.map", expected + 1, 2},
		{"./old.map", expected, 2},
		{"./protected.map", expected, 7},
		{"./protected.map", expected + 1, 3},
		{"./protected.map", 0, 6},
		{"absent.map", 0, 6},
		{"absent.map", expected, 0},
	} {
		caller := cryptFileGlobal236(t, "caller.bin", cryptfile.ReadOnly, -1)
		if got := ValidateMapCRC_4CF470(row.name, row.expected); got != row.status {
			t.Errorf("map %q CRC %#08x returned %d, want %d", row.name, row.expected, got, row.status)
		}
		if cryptfile.Global() != caller || caller.File == nil {
			t.Fatal("map validation displaced the caller's file")
		}
		if got, err := caller.ReadU8(); got != 0x42 || err != nil {
			t.Fatalf("caller's byte = %#x, %v", got, err)
		}
		if err := caller.Close(); err != nil {
			t.Fatal(err)
		}
	}
	caller := cryptFileGlobal236(t, "caller.bin", cryptfile.ReadOnly, -1)
	if got := validateMapCRC_4CF470("arena.map", expected, true); got != 6 || caller.File != nil || cryptfile.Global() != nil {
		t.Fatalf("legacy validation returned %d with an incorrect active file", got)
	}
}

func TestMapRuleFileNative4D0670KeepsModesAndNarrowBytes(t *testing.T) {
	oldCmd, oldFlags := ExecConsoleCmd, noxflags.GetGame()
	t.Cleanup(func() {
		ExecConsoleCmd = oldCmd
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeQuest)
	var got []string
	ExecConsoleCmd = func(ctx context.Context, cmd string) bool {
		got = append(got, cmd)
		return true
	}
	path := filepath.Join(t.TempDir(), "quest.rul")
	prefix := strings.Repeat("x", 254)
	content := "first\r\n[DEATHMATCH]\nignore\n[QUEST]\nname \xe9\n[COMMON]\n" +
		prefix + strings.Repeat("y", 8192) + "\r\n" + prefix + "\r\nlast"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if !applyMapRuleConsoleFile_4D0670(path) || !slices.Equal(got, []string{"first", "name é", prefix, prefix, "last"}) {
		t.Fatalf("map rule commands = %q", got)
	}
	if applyMapRuleConsoleFile_4D0670(path + ".missing") {
		t.Fatal("missing map rules reported success")
	}
}
