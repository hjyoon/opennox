package opennox

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptRestoreHealthReportsFromOwningServer(t *testing.T) {
	world := newClassicMapTargetTestServer(t)
	other := &Server{Server: new(server.Server)}
	previousGetServer := legacy.GetServer
	legacy.GetServer = func() legacy.Server { return other }
	t.Cleanup(func() { legacy.GetServer = previousGetServer })
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)

	const ownerIndex = 7
	owner := &server.Object{
		ObjClass:   object.ClassPlayer,
		UpdateData: unsafe.Pointer(&server.PlayerUpdateData{Player: &server.Player{PlayerInd: ownerIndex}}),
	}
	health := &server.HealthData{Cur: 12, Max: 40}
	pet := &server.Object{ScriptIDVal: 21, ObjClass: object.ClassMonster, ObjOwner: owner, HealthData: health, NetCode: 0x1234}
	world.Objs.List = pet
	packetCount := 0
	world.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, mode int) int {
		packetCount++
		if recipient != ownerIndex || !bytes.Equal(packet, []byte{0x41, 0x34, 0x12, 9}) ||
			related != nil || remove != 1 || mode != server.ImportantPacketSequenced {
			t.Errorf("invalid health report: recipient %d packet %x object %p remove %d mode %d",
				recipient, packet, related, remove, mode)
		}
		return 1
	}
	other.NetSendPacketXxx = func(_ int, packet []byte, _ *server.Object, _, _ int) int {
		t.Errorf("other server queued health report %x", packet)
		return 1
	}
	runClassicMapTargetBuiltin(t, world, "Restore", "", asm.BuiltinRestoreHealth, 0, 21, 7)
	if health.Cur != 19 || packetCount != 1 {
		t.Fatalf("pet health = %d, reports = %d, want health 19 and one report", health.Cur, packetCount)
	}
}
