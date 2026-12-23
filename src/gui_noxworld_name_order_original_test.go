package opennox

import (
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/opennox/lobby"

	"github.com/opennox/opennox/v1/common/discover"
)

func TestNoxWorldUnnamedRoomOrderMatchesOriginal4A0030(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Rooms         map[string]struct {
			Name, IP string
			Port     int
		}
		Cases []struct {
			Sort            int
			Arrivals, Order []string
		}
	}
	raw, err := os.ReadFile("testdata/nox_world_unnamed_order_original_4a0030.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Nox World name-order cases")
	}
	for i, tc := range fixture.Cases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			rooms := make([]discover.Server, 0, len(tc.Arrivals))
			labels := make(map[string]string, len(tc.Arrivals))
			for _, label := range tc.Arrivals {
				room := fixture.Rooms[label]
				labels[room.IP] = label
				rooms = append(rooms, discover.Server{Game: lobby.Game{Name: room.Name, Address: room.IP, Port: room.Port}})
			}
			rows := noxWorldServerRows(rooms, noxWorldTestLocalize)
			noxWorldSortRows(rows, tc.Sort)
			order := make([]string, 0, len(rows))
			for _, row := range rows {
				order = append(order, labels[row.server.Address])
			}
			if !slices.Equal(order, tc.Order) {
				t.Errorf("sort %d after %v gives %v, want %v", tc.Sort, tc.Arrivals, order, tc.Order)
			}
		})
	}
}
