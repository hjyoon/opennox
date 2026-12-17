package things

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"testing"
)

func TestImageReferenceArchiveJSON_42FAA0(t *testing.T) {
	for _, test := range []struct {
		name     string
		index    int32
		external []byte
		want     ImageRef
		json     string
	}{
		{name: "bag zero", json: "0"},
		{name: "indexed", index: 31, want: ImageRef{BagIndex: 31}, json: "31"},
		{
			name: "named", index: -1,
			external: append([]byte{3, 13}, "flag.pcx\x00note"...),
			want:     ImageRef{BagIndex: -1, ExternalType: 3, ExternalName: "flag.pcx"},
			json:     `{"ind":3,"name":"flag.pcx"}`,
		},
		{
			name: "empty external name", index: -1, external: []byte{0, 0},
			want: ImageRef{BagIndex: -1}, json: "{}",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			wire := binary.LittleEndian.AppendUint32(nil, uint32(test.index))
			wire = append(wire, test.external...)
			reader := NewReader(bytes.NewReader(append(wire, 0x56)))
			ref, err := reader.readImageRef()
			if err != nil {
				t.Fatal(err)
			}
			if *ref != test.want {
				t.Errorf("archive image reference = %+v, want %+v", *ref, test.want)
			}
			if next, err := reader.readU8(); err != nil || next != 0x56 {
				t.Errorf("next archive byte = %#x, %v", next, err)
			}
			data, err := json.Marshal(ref)
			if err != nil || string(data) != test.json {
				t.Fatalf("marshaled reference = %s, %v, want %s", data, err, test.json)
			}
			var decoded ImageRef
			if err := json.Unmarshal(data, &decoded); err != nil || decoded != test.want {
				t.Errorf("JSON round trip = %+v, %v, want %+v", decoded, err, test.want)
			}
		})
	}
}
