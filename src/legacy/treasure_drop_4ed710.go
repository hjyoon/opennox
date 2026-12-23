package legacy

import (
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

var scavengerTreasureGoal_74E684 uint32

func treasureDropRuntime4ED710(s *server.Server) server.TreasureDropRuntime4ED710 {
	return server.TreasureDropRuntime4ED710{
		DefaultDrop: defaultDropCall4ED290,
		TreasureMax: ScavengerTreasureGoal_4D1600,
		Report:      s.ScavengerHuntReport4D8CD0,
	}
}

func treasureDropCall4ED710(
	owner, treasure *server.Object,
	point *types.Pointf,
) int32 {
	s := GetServer().S()
	return s.TreasureDrop4ED710(owner, treasure, point, treasureDropRuntime4ED710(s))
}

// ScavengerTreasureGoal_4D1600 reads the original target at 0074E684.
func ScavengerTreasureGoal_4D1600() uint32 {
	return scavengerTreasureGoal_74E684
}

// ResetScavengerTreasureGoal_4D1610 clears the target during map cleanup.
func ResetScavengerTreasureGoal_4D1610() { scavengerTreasureGoal_74E684 = 0 }
