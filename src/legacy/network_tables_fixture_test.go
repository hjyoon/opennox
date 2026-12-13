package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

type networkTableOracle256 struct {
	SHA       string `json:"original_sha256"`
	Functions []struct {
		Name  string   `json:"name"`
		Bytes int      `json:"bytes"`
		SHA   string   `json:"sha256"`
		Stock []uint32 `json:"stock"`
	} `json:"functions"`
	Rows []struct {
		Name    string      `json:"name"`
		Variant string      `json:"variant"`
		Table   []uint32    `json:"table"`
		Cases   [][2]uint32 `json:"cases"`
	} `json:"rows"`
}

func networkTableOriginal256(t *testing.T) networkTableOracle256 {
	t.Helper()
	raw, err := os.ReadFile("testdata/network_tables_r256_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var original networkTableOracle256
	if err := json.Unmarshal(raw, &original); err != nil {
		t.Fatal(err)
	}
	if original.SHA != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(original.Functions) != 3 || len(original.Rows) != 9 {
		t.Fatal("wrong original network table oracle")
	}
	wantSHA := []string{"5a3c58d018faf2c8889bd558f93fe852724eb63760b96cbb12fe53a78c06466e", "745d6c85e1ef1df9323b8cf38aad3857daeaae7ea46f4fcfde3ddf6dbf59ab90", "1406063778cfc47a3e7d22bffb3f404085cf1701727c9f42fa1e27770b2c9a90"}
	for i, function := range original.Functions {
		if function.SHA != wantSHA[i] || function.Bytes != []int{36, 40, 30}[i] || function.Name != []string{"settings", "rate", "mode"}[i] {
			t.Fatal("different original leaf function")
		}
	}
	return original
}

func installNetworkTableStock256(t *testing.T, original networkTableOracle256) {
	t.Helper()
	// The standalone legacy package does not run the application's blob-data
	// initializer. Supply only the original leaf-table bytes and restore them.
	for i, function := range original.Functions {
		offset := []uintptr{4704, 4664, 191836}[i]
		data := memmap.Slice(0x587000, offset)[:4*len(function.Stock)]
		before := bytes.Clone(data)
		t.Cleanup(func() { copy(data, before) })
		for j, value := range function.Stock {
			binary.LittleEndian.PutUint32(data[4*j:], value)
		}
	}
}
