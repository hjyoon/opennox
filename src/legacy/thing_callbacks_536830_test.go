package legacy

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// The original lookup tables come from game_exe_thing_callbacks.py. Read
// each entry through the archive decoder with the real game registrations.
func TestThingCallbackRegistrations536830(t *testing.T) {
	data, err := os.ReadFile("testdata/thing_callbacks_536830.json")
	if err != nil {
		t.Fatal(err)
	}
	// A false value denotes a registered name with no callable address.
	var table map[string]map[string]bool
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	world := server.New(nil, nil, strman.New())
	defer world.Close()
	world.FreeObjectTypes()
	defer world.FreeObjectTypes()
	for kind, count := range map[string]int{"CREATE": 10, "XFER": 28, "INIT": 21, "UPDATE": 58} {
		if len(table[kind]) != count {
			t.Fatalf("%s count = %d, want %d", kind, len(table[kind]), count)
		}
		for name, callable := range table[kind] {
			attr := kind + " = \r\n " + name + "\t \t1 2 3"
			record := append([]byte{byte(len(name))}, name...)
			record = append(record, byte(len(attr)))
			record = append(record, attr...)
			record = append(record, 0)
			buf, _ := alloc.Malloc(uintptr(len(record)))
			file := binfile.NewMemFile(buf, len(record))
			copy(file.Data(), record)
			err := world.Types.ReadObjectTypeRecord(file)
			file.Free()
			if err != nil {
				t.Errorf("%s: %v", attr, err)
				continue
			}
			typ := world.Types.ByID(name)
			if typ == nil {
				t.Errorf("missing type %q", name)
				continue
			}
			switch kind {
			case "CREATE":
				fn, ok := server.ObjectCreateHandler(name)
				if !ok || fn != typ.Create || (fn != nil) != callable {
					t.Errorf("%s: unexpected creation callback", name)
				}
			case "XFER":
				if typ.Xfer == nil || (typ.Xfer == server.DefaultXfer) != (name == "DefaultXfer") {
					t.Errorf("%s: unexpected transfer callback", name)
				}
			case "INIT":
				fn, size, ok := server.ObjectInitHandler(name)
				if !ok || typ.Init != fn || (fn != nil) != callable || typ.InitDataSize != size || (typ.InitData == nil) != (size == 0) {
					t.Errorf("%s: unexpected initializer or record (size %d)", name, size)
				}
			case "UPDATE":
				fn, size, ok := server.ObjectUpdateHandler(name)
				if !ok || typ.Update != fn || (fn != nil) != callable || typ.UpdateDataSize != size || (typ.UpdateData == nil) != (size == 0) {
					t.Errorf("%s: unexpected update or record (size %d)", name, size)
				}
			}
		}
	}
}

func TestThingCallbackDecimalStores536580(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want [3]int32
	}{
		{"41", [3]int32{41, 8, 9}},
		{"18446744073709551616", [3]int32{0, 8, 9}},
		{" 1 -2 2147483648", [3]int32{1, -2, -2147483648}},
		{"4294967296 0 5", [3]int32{0, 0, 5}},
		{"\t-2147483649+3\f-4!", [3]int32{2147483647, 3, -4}},
		{"1 2xxx 3", [3]int32{1, 2, 9}},
		{"x 2 3", [3]int32{7, 8, 9}},
		{"0x10 2", [3]int32{0, 8, 9}},
	} {
		input := alloc.InternCString(tc.raw)
		got := [3]int32{7, 8, 9}
		lifetime := int32(7)
		parseLoopAndDamageUpdateData_536580(input, &got)
		parseLifetimeUpdateData_536600(input, &lifetime)
		if got != tc.want || lifetime != tc.want[0] {
			t.Errorf("%q: got %v, lifetime %d, want %v, lifetime %d", tc.raw, got, lifetime, tc.want, tc.want[0])
		}
	}
}
