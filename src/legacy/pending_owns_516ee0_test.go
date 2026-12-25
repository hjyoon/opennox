//go:build cgo

package legacy

import (
	"math"
	"testing"

	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
	"github.com/opennox/opennox/v1/server"
)

func TestPendingOwnerCResult516F90(t *testing.T) {
	for _, name := range []string{"detached", "active world"} {
		t.Run(name, func(t *testing.T) {
			oldServer, oldQueue := GetServer, pendingMapOwnership_81B17C
			t.Cleanup(func() { GetServer, pendingMapOwnership_81B17C = oldServer, oldQueue })
			pendingMapOwnership_81B17C = new(server.PendingMapOwnershipQueue)
			GetServer = func() Server { return nil }
			queue := pendingMapOwnership_81B17C
			if name == "active world" {
				world := new(server.Server)
				GetServer = func() Server { return &objectMapLegacyServer4F4530{srv: world} }
				queue = &world.Map.PendingOwnership
			}
			const owner, owned = math.MaxInt32, math.MinInt32
			if got := cfixture.PendingOwnerCResult516F90(owner, owned); got != 0 {
				t.Fatalf("uninitialized store result = %#x, want 0", got)
			}
			if got := AllocPendingOwnership_516EE0(); got != 1 {
				t.Fatalf("queue initialization = %d", got)
			}
			if got := cfixture.PendingOwnerCResult516F90(owner, owned); got != 1 {
				t.Fatalf("queued store result = %#x, want 1", got)
			}
			var got [2]int32
			var links int
			queue.Resolve_516FC0(func(id int32) *server.Object {
				return &server.Object{ScriptIDVal: id}
			}, func(parent, child *server.Object) {
				got = [2]int32{parent.ScriptIDVal, child.ScriptIDVal}
				links++
			})
			if links != 1 || got != [2]int32{owner, owned} {
				t.Fatalf("resolved %d records with last = %v", links, got)
			}
		})
	}
}
