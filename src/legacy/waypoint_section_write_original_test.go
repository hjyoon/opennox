package legacy

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func TestMapWaypointSectionWriteAgainstGameEXE(t *testing.T) {
	// The original writer at 005062A5 performs two passes over its live
	// waypoint list. A section write hook captured the bytes before storage.
	data, err := os.ReadFile("testdata/waypoint_section_write_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Bytes              string
		Control                  uint16
		Widths                   []int
		FilterPoints             [][2]int32
		Heads                    [2]*uint32
		Initial                  []uint32
		AfterVersion, AfterCount *[]uint32
		Region                   *[8]int32
		Nodes                    []struct {
			Index, Flags uint32
			Words        [2]uint32
			NameHex      string
			Links        [][2]uint32
		}
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	writes, filters := 0, 0
	for _, tc := range cases {
		writes += len(tc.Widths)
		filters += len(tc.FilterPoints)
		t.Run(tc.Name, func(t *testing.T) {
			if tc.Control != 0x0e3f {
				t.Fatalf("original writer control word = %#x, want 0x0e3f", tc.Control)
			}
			want, err := hex.DecodeString(tc.Bytes)
			if err != nil {
				t.Fatal(err)
			}
			width := 0
			for _, n := range tc.Widths {
				width += n
			}
			if len(want) != width {
				t.Fatalf("native payload size = %d, want %d", len(want), width)
			}
			nodes := make(map[uint32]*server.Waypoint, len(tc.Nodes))
			for _, node := range tc.Nodes {
				name, err := hex.DecodeString(node.NameHex)
				if err != nil {
					t.Fatal(err)
				}
				waypoint := &server.Waypoint{Index: node.Index, Flags: node.Flags, LinkCount: byte(len(node.Links))}
				waypoint.WorldPosition = types.Ptf(math.Float32frombits(node.Words[0]), math.Float32frombits(node.Words[1]))
				waypoint.SetName(string(name))
				nodes[node.Index] = waypoint
			}
			for _, node := range tc.Nodes {
				for i, link := range node.Links {
					nodes[node.Index].Links[i] = server.WaypointSub{Waypoint: nodes[link[0]], LinkFlags: byte(link[1])}
				}
			}
			list := func(indices []uint32) *server.Waypoint {
				if len(indices) == 0 {
					return nil
				}
				for i, index := range indices[:len(indices)-1] {
					nodes[index].WpNext = nodes[indices[i+1]]
				}
				return nodes[indices[0]]
			}
			initial := list(tc.Initial)
			firstForCount := initial
			if tc.AfterVersion != nil {
				firstForCount = list(*tc.AfterVersion)
			}
			firstForWrite := firstForCount
			if tc.AfterCount != nil {
				firstForWrite = list(*tc.AfterCount)
			}
			heads := [2]*server.Waypoint{firstForCount, firstForWrite}
			var region *ntype.MapRegionCorners
			if c := tc.Region; c != nil {
				region = &ntype.MapRegionCorners{
					North: ntype.Point32{X: c[0], Y: c[1]},
					West:  ntype.Point32{X: c[2], Y: c[3]},
					East:  ntype.Point32{X: c[4], Y: c[5]},
					South: ntype.Point32{X: c[6], Y: c[7]},
				}
			}
			path := filepath.Join(t.TempDir(), "waypoints-section.bin")
			section, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			lookups := 0
			first := func() *server.Waypoint {
				if lookups >= len(heads) {
					t.Fatal("extra published waypoint list lookup")
				}
				if written := section.File.Written(); written != int64(2+4*lookups) {
					t.Errorf("published head lookup %d after %d written bytes, want %d", lookups, written, 2+4*lookups)
				}
				index := tc.Heads[lookups]
				head := heads[lookups]
				if index == nil && head != nil || index != nil && (head == nil || head.Index != *index) {
					t.Fatalf("waypoint list lookup %d was inconsistent with the original trace", lookups)
				}
				lookups++
				return head
			}
			writeErr := writeMapWaypoints_5062A5(section, first, region)
			closeErr := section.Close()
			if writeErr != nil || closeErr != nil {
				t.Fatalf("write waypoint section = %v, close = %v", writeErr, closeErr)
			}
			if lookups != len(heads) {
				t.Errorf("published waypoint head lookups = %d, want %d", lookups, len(heads))
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("serialized waypoint section = %x, want %x", got, want)
			}
		})
	}
	if len(cases) != 8 || writes != 186 || filters != 26 {
		t.Fatalf("capture coverage = %d sections, %d field writes, %d region checks", len(cases), writes, filters)
	}
}
