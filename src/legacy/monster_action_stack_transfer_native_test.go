//go:build cgo && (amd64 || arm64)

package legacy

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMonsterActionStackTransferNativeOriginal52A440(t *testing.T) {
	const pattern = 1
	target, freeTarget := alloc.NewHigh(server.Object{})
	t.Cleanup(freeTarget)
	target.ScriptIDVal = 0x11223344
	waypoint, freeWaypoint := alloc.NewHigh(server.Waypoint{})
	t.Cleanup(freeWaypoint)
	waypoint.Index = 0x55667788
	previous := cryptfile.Global()
	t.Cleanup(func() { cryptfile.SetGlobal(previous) })

	for index, kinds := range originalMonsterActionArguments(t) {
		t.Run(fmt.Sprintf("action-%d", index), func(t *testing.T) {
			action := uint32(index)
			path := filepath.Join(t.TempDir(), "action.bin")
			chunks, _, _ := stackChunks238(action, kinds, pattern, true)
			wantWire := bytes.Join(chunks, nil)
			writer, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			cryptfile.SetGlobal(writer)
			item := stackWriteItem238(action, kinds, pattern, true, target, waypoint)
			result := sub_52A440(0, unsafe.Pointer(&item), 7)
			if err := writer.Close(); err != nil || result != 1 {
				t.Fatalf("write returned %d, close returned %v", result, err)
			}
			wire, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(wire, wantWire) {
				t.Fatalf("wire = %x, %v, want %x", wire, err, wantWire)
			}
			reader, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()
			cryptfile.SetGlobal(reader)
			item = server.AIStackItem{Action: action}
			wantItem, wantObjects, wantWaypoints := stackExpectedRead238(action, kinds, pattern, true, -1)
			for i, kind := range kinds {
				switch kind {
				case 1:
					wantItem.Args[2*i] = uintptr(uint32(wantObjects[i]))
				case 2:
					wantItem.Args[2*i] = uintptr(wantWaypoints[i])
				}
			}
			if result := sub_52A440(0, unsafe.Pointer(&item), 7); result != 1 || item != wantItem {
				t.Fatalf("read returned %d, item %+v, want %+v", result, item, wantItem)
			}
		})
	}
}
