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
func step401001() {}
func draw_401002_drawable() {}
var callback401003 func(int)
var reset_401004 = func() {}
var data_401005 uint32
//export sub_401006
func sub_401006() {}
func choose_401009_40100A() {}
func setFlag_401019() {}
/*
func comment_401011() {}
*/
func otherLibrary_22000000() {}`)
	write("main_test.go", "package main\nfunc notProduction_401012() {}")
	write("testdata/fixture.go", "package invalid fixture")
	const bridge = "legacy/address_bridge.go"
	const exports = `package legacy
import "C"
//export sub_401000
func sub_401000() {}
//export sub_401007
func sub_401007() {}
//export sub_40100A_2
func sub_40100A_2() {}
//export sub_40100B_go
func sub_40100B_go() {}
`
	write(bridge, exports)
	const library = "third_party/opennox-libs/maps/block.go"
	write(library, "package maps\nfunc writeBlock_401008[T any](block T) {}")
	manifest := &codeManifest{
		ImageBase: "0x00400000",
		Data:      []codeRecord{{Address: "0x00401018", Size: 8, ExecutableSection: true}},
	}
	image := &pe.File{Sections: []*pe.Section{{SectionHeader: pe.SectionHeader{
		VirtualAddress: 0x1000, Size: 32, Characteristics: pe.IMAGE_SCN_MEM_EXECUTE,
	}}}}
	starts := map[uint64]struct{}{
		0x401000: {}, 0x401001: {}, 0x401002: {}, 0x401003: {}, 0x401004: {}, 0x401006: {}, 0x401007: {}, 0x401008: {},
		0x401009: {}, 0x40100A: {}, 0x40100B: {},
	}
	result, err := verifyGoFunctionAddresses(root, manifest, image, starts)
	want := goSourceVerification{
		MainAddresses: 10, LibraryAddresses: 1, MainNamedAddresses: 7, LibraryNamedAddresses: 1,
		AddressOnlyCExports: 4, CExportOnlyAddresses: 2, AddressOnlyGoNames: 1, DataAddresses: 1,
	}
	if err != nil || result == nil || *result != want {
		t.Fatalf("source verification = %+v, %v, want %+v", result, err, want)
	}
	write(library, `package maps
func unmapped_40100C[T any](block T) {}
func missing40100d() {}
func absent_40100E_drawable() {}
var absentCallback40100F func()
var missingCallback_401010 = func() {}
func transfer_401013_401008() {}
func render_401015_write_on_flush() {}
`)
	write(bridge, exports+"//export sub_401014\nfunc sub_401014() {}\n")
	_, err = verifyGoFunctionAddresses(root, manifest, image, starts)
	if err == nil {
		t.Fatal("unregistered library functions passed verification")
	}
	for _, expected := range []string{
		":2: unmapped_40100C", ":3: missing40100d", ":4: absent_40100E_drawable",
		":5: absentCallback40100F", ":6: missingCallback_401010",
		":7: transfer_401013_401008 has unregistered executable address 0x00401013",
		":8: render_401015_write_on_flush has unregistered executable address 0x00401015",
	} {
		if !strings.Contains(err.Error(), library+expected) {
			t.Fatalf("missing %q in %v", library+expected, err)
		}
	}
	if !strings.Contains(err.Error(), bridge+":12: sub_401014 has unregistered executable address 0x00401014") {
		t.Fatalf("missing address-only export in %v", err)
	}
}
