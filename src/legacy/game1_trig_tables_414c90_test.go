package legacy

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

type trigOriginal260 struct {
	SHA       string `json:"original_sha256"`
	Constants string `json:"constants_hex"`
	Table     string `json:"table_hex"`
	TableSHA  string `json:"table_sha256"`
	Rows      []struct {
		Pattern  byte `json:"pattern"`
		Ready    byte `json:"initialized"`
		Returned byte `json:"return_byte"`
		Final    byte `json:"final_flag"`
	} `json:"rows"`
}

func trigOracle260(t *testing.T) trigOriginal260 {
	t.Helper()
	data, err := os.ReadFile("testdata/trig_init_r260_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != "3c1f48dc54111070ccaf6bcdd1b768941a1a7a993c3429326b86451d42b3d65a" {
		t.Fatal("changed original trig transcript")
	}
	var original trigOriginal260
	if err = json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.SHA != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(original.Rows) != 15 || original.TableSHA != "362e011c229b40ea30aca24a974a98f1ddaee6a70c9df9562712f5c174ac805a" {
		t.Fatal("different original trig input")
	}
	return original
}
func readFixedSineTable() noxrender.FixedSineTable {
	var table noxrender.FixedSineTable
	for i := range table {
		table[i] = noxrender.FixedSine_85E3E0(i)
	}
	return table
}

func assertTrigInitMatchesGAMEEXE(t *testing.T, initialize func() byte) {
	t.Helper()
	original := trigOracle260(t)
	gold, err := hex.DecodeString(original.Table)
	if err != nil {
		t.Fatal(err)
	}
	acos := memmap.Slice(0x5D4594, trigAcosTableOffset_626FBC)[:32768]
	flag := memmap.PtrUint8(0x5D4594, trigReadyOffset_62EFBC)
	oldSine, oldAcos, oldFlag := readFixedSineTable(), bytes.Clone(acos), *flag
	t.Cleanup(func() {
		noxrender.SetFixedSineTable_85E3E0(oldSine)
		copy(acos, oldAcos)
		*flag = oldFlag
	})
	wantAcos := gold[4*len(oldSine):]
	for _, row := range original.Rows {
		t.Run(fmt.Sprintf("%02x_%02x", row.Pattern, row.Ready), func(t *testing.T) {
			var previousSine noxrender.FixedSineTable
			for i := range previousSine {
				previousSine[i] = int32(uint32(row.Pattern) * 0x01010101)
			}
			noxrender.SetFixedSineTable_85E3E0(previousSine)
			previousAcos := bytes.Repeat([]byte{row.Pattern}, len(acos))
			copy(acos, previousAcos)
			*flag = row.Ready
			returned := initialize()
			if returned != row.Returned || *flag != row.Final {
				t.Fatalf("return/flag = %02x/%02x, want %02x/%02x", returned, *flag, row.Returned, row.Final)
			}
			sine := readFixedSineTable()
			if row.Ready != 0 {
				if sine != previousSine || !bytes.Equal(acos, previousAcos) {
					t.Fatal("initialized tables were modified")
				}
				return
			}
			for i, v := range sine {
				want := int32(binary.LittleEndian.Uint32(gold[4*i:]))
				if v != want {
					t.Fatalf("sine sample %d = %d, want %d", i, v, want)
				}
			}
			if !bytes.Equal(acos, wantAcos) {
				t.Fatal("acos samples differ from GAME.EXE")
			}
		})
	}
}

func TestGAME1Trig414C90GoStartupMatchesOriginalTables(t *testing.T) {
	assertTrigInitMatchesGAMEEXE(t, trigInitNative414C90)
}
