package sound

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"
)

func TestSoundLookupOriginal40AF50(t *testing.T) {
	// Hash of names and actual lookup IDs from game_exe_sound_names.py.
	digest := sha256.New()
	for i, name := range soundNames {
		digest.Write([]byte(name + "\x00"))
		for _, key := range []string{name, strings.ToUpper(name), strings.ToLower(name) + "\x00tail"} {
			got := ByLegacyName_40AF50(key)
			if got != ID(i) {
				t.Fatalf("lookup %q: got %d, want %d", key, got, i)
			}
			digest.Write(binary.LittleEndian.AppendUint32(nil, uint32(got)))
		}
	}
	if got := fmt.Sprintf("%x", digest.Sum(nil)); got != "e046c78adee8aa6876849a1b81d9b77c3f80ddbc50c9ce41ca51b9e1e6f9a4ec" {
		t.Fatalf("sound table and lookup digest: %s", got)
	}
	for _, tc := range []struct {
		key               string
		legacy, extension ID
	}{
		{"LoCK\x00tail", SoundLock, SoundNone},
		{"LocK", SoundNone, SoundLock},
	} {
		if got, ext := ByLegacyName_40AF50(tc.key), ByName(tc.key); got != tc.legacy || ext != tc.extension {
			t.Errorf("lookup %q: legacy=%v extension=%v", tc.key, got, ext)
		}
	}
}

func TestSoundIDFormatting(t *testing.T) {
	for index, name := range soundNames {
		id := ID(index)
		if got := id.String(); got != name {
			t.Errorf("String(%d) = %q, want %q", index, got, name)
		}
		goName := "sound.Sound" + name
		if id == SoundNone {
			goName = "sound.SoundNone"
		}
		if got := id.GoString(); got != goName {
			t.Errorf("GoString(%d) = %q, want %q", index, got, goName)
		}
	}

	for _, id := range []ID{math.MinInt, -1, ID(len(soundNames)), 65535, math.MaxInt} {
		want := "sound.ID(" + strconv.Itoa(int(id)) + ")"
		if got := id.String(); got != want {
			t.Errorf("String(%d) = %q, want %q", int(id), got, want)
		}
		if got := id.GoString(); got != want {
			t.Errorf("GoString(%d) = %q, want %q", int(id), got, want)
		}
	}
}
