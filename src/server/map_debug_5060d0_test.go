package server

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

func TestMapDebugRemoveFirstExactMatch_57C5A0(t *testing.T) {
	var d serverMapDebug
	d.Add("name", "old")
	d.Add("name", "new")
	d.Add("Name", "other")
	for _, tc := range []struct {
		key  string
		want []string
	}{
		{"NAME", []string{"other", "new", "old"}},
		{"name\x00tail", []string{"other", "old"}},
		{"Name", []string{"old"}},
		{"name", nil},
	} {
		d.remove_57C5A0(tc.key)
		var got []string
		d.Each(nil, func(_, value string) { got = append(got, value) })
		if !slices.Equal(got, tc.want) {
			t.Fatalf("after %q got %v, want %v", tc.key, got, tc.want)
		}
	}
}

func TestMapDebugRecordsUseOriginalLookupAndWriteOrder(t *testing.T) {
	previousGameFlags := noxflags.GetGame()
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(previousGameFlags)
	})

	// Read strings from both the original wire format and an older Go save.
	var payload []byte
	payload = binary.LittleEndian.AppendUint16(payload, 1)
	payload = binary.LittleEndian.AppendUint32(payload, 3)
	for _, field := range []string{"SentryGlobe\x00", "42 15 .25\x00", "spring", "91 92", "SentryGlobe", "42 75 .5"} {
		payload = binary.LittleEndian.AppendUint32(payload, uint32(len(field)))
		payload = append(payload, field...)
	}
	dir := t.TempDir()
	input := filepath.Join(dir, "debug-section.bin")
	if err := os.WriteFile(input, payload, 0600); err != nil {
		t.Fatal(err)
	}
	reader, err := cryptfile.OpenFile(input, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reader.Close() })
	var debug serverMapDebug
	if err := debug.ReadWriteDebugData(reader); err != nil {
		t.Fatal(err)
	}
	if got := debug.Get("SentryGlobe"); !slices.Equal(got, []string{"42 75 .5", "42 15 .25"}) {
		t.Fatalf("SentryGlobe values in lookup order = %q", got)
	}

	output := filepath.Join(dir, "round-trip-debug-section.bin")
	writer, err := cryptfile.OpenFile(output, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { writer.Close() })
	if err := debug.ReadWriteDebugData(writer); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	written, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}

	const original = "\x01\x00\x03\x00\x00\x00" +
		"\x0c\x00\x00\x00SentryGlobe\x00\x09\x00\x00\x0042 75 .5\x00" +
		"\x07\x00\x00\x00spring\x00\x06\x00\x00\x0091 92\x00" +
		"\x0c\x00\x00\x00SentryGlobe\x00\x0a\x00\x00\x0042 15 .25\x00"
	if !bytes.Equal(written, []byte(original)) {
		t.Fatalf("DebugData bytes = %x, want %x", written, original)
	}
}

func TestSentryInitialMapAngleUsesOriginalRounding(t *testing.T) {
	var update SentryUpdateData
	update.ApplyMapAngles_4D1D81(30, 0.125, 30)
	// GAME.EXE stores these DWORDs at 004D1D87, 004D1D90 and 004D1DBA.
	want := SentryUpdateData{
		CurrentAngleBits: 0x3f060a90,
		RestAngleBits:    0x3f060a90,
		AngleStepBits:    0x3cd6774c,
	}
	if update != want {
		t.Fatalf("SentryGlobe map angles = %#x, want %#x", update, want)
	}
}
