package legacy

import (
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func TestWOLStatsReportWithoutResultsTransport(t *testing.T) {
	oldFlags := noxflags.GetGame()
	oldEndpoints := wolServiceList_656EAC
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeQuest)
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		wolServiceList_656EAC = oldEndpoints
	})

	endpoint := &wolServiceEntry{}
	copy(endpoint.Kind[:], "GAM")
	copy(endpoint.Title[:], "Quest gameres server")
	copy(endpoint.Args[:], "results;local.invalid;18590")
	packet := []byte{0, 4, 0, 0}
	for _, tc := range []struct {
		name     string
		endpoint *wolServiceEntry
		want     int32
	}{
		{"no service configured", nil, 1},
		{"configured service with no transport", endpoint, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wolServiceList_656EAC = tc.endpoint
			var length uint32
			if result := encodeStatsReportNative(packet, &length, 0); result != tc.want || length < 12 {
				t.Fatalf("report result = %d, size = %d, want result %d and an encoded packet", result, length, tc.want)
			}
		})
	}
}
