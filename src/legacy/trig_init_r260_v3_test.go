//go:build cgo

package legacy

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTrigInit260CompleteNativeBody(t *testing.T) {
	original := trigOracle260(t)
	program, err := os.ReadFile("testdata/trig_init_r260_v3_test.c")
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("testdata/retired-game-sources/GAME1.c.txt")
	if err != nil {
		t.Fatal(err)
	}
	start, end := "//----- (00414C90)", "//----- (00414D40)"
	if strings.Count(string(source), start) != 1 || strings.Count(string(source), end) != 1 || bytes.Count(program, []byte("// TRIG_BODY")) != 1 {
		t.Fatal("ambiguous trig body")
	}
	_, body, _ := strings.Cut(string(source), start)
	body, _, _ = strings.Cut(body, end)
	// The production entry now runs Go. Keep this standalone current-C
	// reference active only after validating/removing its one preservation
	// guard; every old helper/body byte and every oracle assertion stays exact.
	const preservedGuard = "#if 0 // Exact former C body; native Go diagnostic/table entry owns this symbol.\n"
	const preservedEnd = "\n#endif // native diagnostic/table port"
	if strings.Count(body, preservedGuard) != strings.Count(body, preservedEnd) || strings.Count(body, preservedGuard) > 1 {
		t.Fatal("ambiguous preserved trig reference guard")
	}
	body = strings.Replace(body, preservedGuard, "", 1)
	body = strings.Replace(body, preservedEnd, "", 1)
	if fmt.Sprintf("%x", sha256.Sum256([]byte(body))) != "316e42f38088c29f9a9ad58bf5cd42724618b6e94200a3b3c0d636055b458365" {
		t.Fatal("changed preserved complete trig reference bytes")
	}
	program = bytes.Replace(program, []byte("// TRIG_BODY"), []byte("//"+body), 1)
	constants, err := hex.DecodeString(original.Constants)
	if err != nil || len(constants) != 28 {
		t.Fatal("different original constants")
	}
	table, err := hex.DecodeString(original.Table)
	if err != nil || len(table) != 49152 {
		t.Fatal("different original table")
	}
	var input bytes.Buffer
	input.Write(constants)
	input.Write(table)
	if err = binary.Write(&input, binary.LittleEndian, uint32(len(original.Rows))); err != nil {
		t.Fatal(err)
	}
	for _, row := range original.Rows {
		input.Write([]byte{row.Pattern, row.Ready, row.Returned, row.Final})
	}
	compiler := strings.Fields(os.Getenv("CC"))
	if len(compiler) == 0 {
		compiler = []string{"cc"}
	}
	bin := filepath.Join(t.TempDir(), "trig-init-native")
	args := append(compiler[1:], "-std=c11", "-O2", "-fno-strict-aliasing", "-Wall", "-Wextra", "-Werror", "-Wno-pointer-to-int-cast", "-x", "c", "-", "-o", bin, "-lm")
	cmd := exec.Command(compiler[0], nativeFixtureCompileArgs(t, args)...)
	cmd.Stdin = bytes.NewReader(program)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile complete trig initializer: %v\n%s", err, out)
	}
	for i, name := range []string{"bounds", "original-values"} {
		t.Run(name, func(t *testing.T) {
			cmd := exec.Command(bin, fmt.Sprint(i))
			cmd.Stdin = bytes.NewReader(input.Bytes())
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("native trig initializer: %v\n%s", err, out)
			} else {
				t.Log(strings.TrimSpace(string(out)))
			}
		})
	}
}
