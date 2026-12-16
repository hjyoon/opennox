//go:build cgo

package legacy

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlayerHandleKotrDeath54DC40RawBodyOnlyABI32(t *testing.T) {
	source, err := os.ReadFile("testdata/retired-game-sources/GAME5.c.txt")
	if err != nil {
		t.Fatal(err)
	}
	signature := "void nox_xxx_playerHandleKotrDeath_54DC40(int a1, int a2) {"
	if strings.Count(string(source), signature) != 1 {
		t.Fatal("nonunique production KotR root")
	}
	_, tail, _ := strings.Cut(string(source), signature)
	body, _, ok := strings.Cut(tail, "\n//----- (0054DF00)")
	if !ok {
		t.Fatal("missing production KotR end")
	}
	// Compile the actual raw body and declare only its native export service.
	// This is ABI32 bit-pattern forwarding, not high-pointer reconstruction.
	program := `
#include <stdint.h>
#include <string.h>
typedef struct nox_object_t nox_object_t;
static uint32_t expected[2];
static unsigned calls;
void nox_server_player_handle_kotr_death_native_54DC40(nox_object_t* victim, nox_object_t* killer) {
    if ((uintptr_t)victim != expected[0] || (uintptr_t)killer != expected[1])
        __builtin_trap();
    calls++;
}
` + signature + body + `
int main(void) {
    _Static_assert(sizeof(int) == 4, "original DWORD arguments");
    const uint32_t values[4] = {0, 0x7fffffff, 0x80000000, 0xffffffff};
    for (unsigned i = 0; i != 4; ++i) {
        int args[2];
        for (unsigned j = 0; j != 2; ++j) {
            expected[j] = values[(i+j)%4];
            memcpy(&args[j], &expected[j], sizeof(args[j]));
        }
        nox_xxx_playerHandleKotrDeath_54DC40(args[0], args[1]);
    }
    return calls == 4 ? 0 : 1;
}
`
	compiler := strings.Fields(os.Getenv("CC"))
	if len(compiler) == 0 {
		compiler = []string{"cc"}
	}
	binary := filepath.Join(t.TempDir(), "kotr-abi32")
	args := append(compiler[1:], "-std=c11", "-O2", "-Wall", "-Wextra", "-Werror", "-x", "c", "-", "-o", binary)
	args = append(args, strings.Fields(os.Getenv("NOX_KOTR_SCORE_CFLAGS"))...)
	cmd := exec.Command(compiler[0], nativeFixtureCompileArgs(t, args)...)
	cmd.Stdin = strings.NewReader(program)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile actual ABI32 KotR body: %v\n%s", err, output)
	}
	if output, err := exec.Command(binary).CombinedOutput(); err != nil {
		t.Fatalf("actual ABI32 KotR body: %v\n%s", err, output)
	}
}
