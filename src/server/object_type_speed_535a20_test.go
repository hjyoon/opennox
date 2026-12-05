package server

import (
	"log/slog"
	"math"
	"testing"

	"github.com/opennox/libs/things"
)

func TestObjectTypeSpeedUsesOriginalStores535A20(t *testing.T) {
	var objectTypes serverObjTypes
	objectTypes.init(slog.Default())
	objectTypes.Free()
	t.Cleanup(objectTypes.Free)
	// The original rounds this half-ULP case toward zero at both stores.
	const id = "MovementSpeed"
	speed := 16777219
	if err := objectTypes.ReadObjectType(&things.Thing{Name: id, Speed: &speed}); err != nil {
		t.Fatal(err)
	}
	typ := objectTypes.ByID(id)
	const want = 0x49000001
	if initial, base := math.Float32bits(typ.InitialMovementSpeed), math.Float32bits(typ.BaseMovementSpeed); initial != want || base != want || typ.MovementSpeedBonus != 0 {
		t.Fatalf("initial/base/bonus = %08x/%08x/%g, want %08x/%08x/0", initial, base, typ.MovementSpeedBonus, want, want)
	}
}
