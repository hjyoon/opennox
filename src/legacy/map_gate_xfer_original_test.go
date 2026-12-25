package legacy

import (
	"math"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestOriginalMapGateTransfers(t *testing.T) {
	// The old trigger callback reader obtains a native handle for the stream.
	handles.Init()
	files.Lock()
	oldHandles := files.byHandle
	files.byHandle = nil
	files.Unlock()
	t.Cleanup(func() {
		files.Lock()
		files.byHandle = oldHandles
		files.Unlock()
		handles.Release()
	})
	testOriginalMapObjectTransfers(t, "NOX_ORIGINAL_MAP_GATE_XFER", "testdata/map_gate_xfer_original.json", 50)
}

func runOriginalMapGateXferCase(t *testing.T, cf *cryptfile.CryptFile, obj *server.Object, tc originalMapObjectXferCase, transferInventory func(uint16, *server.Object, int32) int32) (int32, []uint32) {
	t.Helper()
	noxflags.SetGame(tc.Flags)
	initial := tc.Initial
	switch tc.Kind {
	case "door":
		data := &server.DoorUpdateData{
			CurrentDirection: int32(initial[0]), TargetDirection: int32(initial[1]), SyncedDirection: int32(initial[2]),
			LockCode: uint8(initial[3]), FractionalDir: int16(initial[4]), TileX: int32(initial[5]), TileY: int32(initial[6]),
		}
		obj.UpdateData = unsafe.Pointer(data)
		deps := doorXferRuntimeDeps4F4CB0()
		deps.transferInventory = transferInventory
		var tiles []uint32
		deps.attachWall = func(owner *server.Object, x, y int32) {
			if owner != obj {
				t.Fatal("attached a different door")
			}
			tiles = append(tiles, uint32(x), uint32(y))
		}
		result := doorXferNative4F4CB0(cf, obj, deps)
		fields := []uint32{
			uint32(data.CurrentDirection), uint32(data.TargetDirection), uint32(data.SyncedDirection),
			uint32(data.LockCode), uint32(uint16(data.FractionalDir)), uint32(data.TileX), uint32(data.TileY),
		}
		return result, append(fields, tiles...)
	case "trigger":
		obj.Shape.Box.Width, obj.Shape.Box.Height = math.Float32frombits(initial[0]), math.Float32frombits(initial[1])
		data := &server.TriggerUpdateData{
			Flags: initial[2], ClassInclude: initial[3], ClassExclude: initial[4],
			TeamInclude: uint8(initial[5]), TeamExclude: uint8(initial[6]),
			State: uint8(initial[13]), SavedStateByte: uint8(initial[14]),
			ScriptActivate:   server.ScriptCallback{Flags: initial[16], Func: int32(initial[17])},
			ScriptDeactivate: server.ScriptCallback{Flags: initial[18], Func: int32(initial[19])},
			ScriptCollide:    server.ScriptCallback{Flags: initial[20], Func: int32(initial[21])},
		}
		for i := range data.Colors {
			data.Colors[i] = uint8(initial[7+i])
		}
		obj.SyncAnimFrame = initial[15]
		obj.UpdateData = unsafe.Pointer(data)
		deps := triggerXferRuntimeDeps4F4E50(cf, obj.Server())
		deps.transferInventory = transferInventory
		result := triggerXferNative4F4E50(cf, obj, deps)
		fields := []uint32{
			math.Float32bits(obj.Shape.Box.Width), math.Float32bits(obj.Shape.Box.Height),
			data.Flags, data.ClassInclude, data.ClassExclude, uint32(data.TeamInclude), uint32(data.TeamExclude),
		}
		for _, color := range data.Colors {
			fields = append(fields, uint32(color))
		}
		return result, append(fields, uint32(data.State), uint32(data.SavedStateByte), obj.SyncAnimFrame,
			data.ScriptActivate.Flags, uint32(data.ScriptActivate.Func), data.ScriptDeactivate.Flags,
			uint32(data.ScriptDeactivate.Func), data.ScriptCollide.Flags, uint32(data.ScriptCollide.Func))
	case "sentry":
		data := &server.SentryUpdateData{CurrentAngleBits: initial[0], RestAngleBits: initial[1], AngleStepBits: initial[2]}
		obj.UpdateData = unsafe.Pointer(data)
		deps := sentryXferRuntimeDeps4F5E50()
		deps.transferInventory = transferInventory
		result := sentryXferNative4F5E50(cf, obj, deps)
		return result, []uint32{data.CurrentAngleBits, data.RestAngleBits, data.AngleStepBits}
	default:
		t.Fatalf("unexpected gate object %q", tc.Kind)
		return 0, nil
	}
}
