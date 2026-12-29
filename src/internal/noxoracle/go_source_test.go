package main

import (
	"debug/pe"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyGoFunctionAddressesIncludesGenericLibraryCode(t *testing.T) {
	root := t.TempDir()
	write := func(path, body string) {
		t.Helper()
		path = filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("main.go", `package main
func run_401000() {}
func setFlag_401019() {}
/*
func comment_401011() {}
*/
func otherLibrary_22000000() {}`)
	write("main_test.go", "package main\nfunc notProduction_401012() {}")
	write("testdata/fixture.go", "package invalid fixture")
	const library = "third_party/opennox-libs/maps/block.go"
	write(library, "package maps\nfunc writeBlock_401008[T any](block T) {}")
	manifest := &codeManifest{
		ImageBase: "0x00400000",
		Data:      []codeRecord{{Address: "0x00401018", Size: 8, ExecutableSection: true}},
	}
	image := &pe.File{Sections: []*pe.Section{{SectionHeader: pe.SectionHeader{
		VirtualAddress: 0x1000, Size: 32, Characteristics: pe.IMAGE_SCN_MEM_EXECUTE,
	}}}}
	starts := map[uint64]struct{}{0x401000: {}, 0x401008: {}}
	result, err := verifyGoFunctionAddresses(root, manifest, image, starts)
	want := goSourceVerification{MainAddresses: 1, LibraryAddresses: 1, DataAddresses: 1}
	if err != nil || result == nil || *result != want {
		t.Fatalf("source verification = %+v, %v, want %+v", result, err, want)
	}
	write(library, "package maps\nfunc unmapped_40100C[T any](block T) {}")
	_, err = verifyGoFunctionAddresses(root, manifest, image, starts)
	if err == nil || !strings.Contains(err.Error(), library+":2: unmapped_40100C") {
		t.Fatalf("unregistered library function = %v", err)
	}
}
