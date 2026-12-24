package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/opennox/v1/internal/binfile"
)

func TestScriptBytecodeRelocationMatchesGameEXE_542380(t *testing.T) {
	// The captures execute GAME.EXE 00542380, including the helpers that
	// read and write DWORDs at 00542B70 and 00542BB0, on synthetic instructions.
	fixture, err := os.ReadFile("testdata/mapgen_script_relocation_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type relocationCase struct {
		Name          string
		Relocate      int32
		Counts        [3]uint32
		Input, Output []uint32
		Result        int32
	}
	var cases []relocationCase
	if err := json.Unmarshal(fixture, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 22 {
		t.Fatalf("got %d original cases, want 22", len(cases))
	}
	// A Linux 386 FLD/FSTP check with the game's 0x0E3F control word
	// quiets these NaNs. The Unicorn replay retains their signaling bits.
	cases = append(cases, relocationCase{
		Name: "signaling-floats-on-x87", Result: 1,
		Input: []uint32{5, 0x7f801234, 5, 0xff80008a, 0x48}, Output: []uint32{5, 0x7fc01234, 5, 0xffc0008a, 0x48},
	})
	counters := legacyScriptMergeCounts()
	oldGlobals, oldStrings, oldFunctions := *counters.globals, *counters.strings, *counters.functions
	t.Cleanup(func() {
		*counters.globals, *counters.strings, *counters.functions = oldGlobals, oldStrings, oldFunctions
	})
	encode := func(words []uint32) []byte {
		data := make([]byte, 0, len(words)*4)
		for _, word := range words {
			data = binary.LittleEndian.AppendUint32(data, word)
		}
		return data
	}
	for _, test := range cases {
		t.Run(test.Name, func(t *testing.T) {
			*counters.globals, *counters.strings, *counters.functions = legacyUint32(test.Counts[0]), legacyUint32(test.Counts[1]), legacyUint32(test.Counts[2])
			dir := t.TempDir()
			inputPath, outputPath := filepath.Join(dir, "source"), filepath.Join(dir, "destination")
			if err := os.WriteFile(inputPath, encode(test.Input), 0600); err != nil {
				t.Fatal(err)
			}
			input, err := os.Open(inputPath)
			if err != nil {
				t.Fatal(err)
			}
			defer input.Close()
			output, err := os.OpenFile(outputPath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
			if err != nil {
				t.Fatal(err)
			}
			result := relocateScriptBytecode_542380(binfile.NewFile(input), binfile.NewFile(output), test.Relocate, counters)
			if err := output.Close(); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(outputPath)
			if want := encode(test.Output); err != nil || result != test.Result || !bytes.Equal(data, want) {
				t.Errorf("result = %d, data = %x, error = %v\nwant result %d and data %x", result, data, err, test.Result, want)
			}
		})
	}
}
