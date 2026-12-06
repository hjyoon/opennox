package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestMapCountWalls51DEA0(t *testing.T) {
	minX, minY := uint32(256), uint32(256)
	includeWallInSavedMapOrigin_51DEA0(&server.Wall{GridX: 91, GridY: 37}, &minX, &minY)
	if minX != 91 || minY != 37 {
		t.Fatalf("minimum = (%d, %d), want (91, 37)", minX, minY)
	}

	includeWallInSavedMapOrigin_51DEA0(&server.Wall{GridX: 120, GridY: 12}, &minX, &minY)
	if minX != 91 || minY != 12 {
		t.Fatalf("minimum = (%d, %d), want (91, 12)", minX, minY)
	}

	includeWallInSavedMapOrigin_51DEA0(&server.Wall{GridX: 91, GridY: 12}, &minX, &minY)
	if minX != 91 || minY != 12 {
		t.Fatalf("equal coordinates changed minimum to (%d, %d)", minX, minY)
	}
}
