package legacy

import "github.com/opennox/opennox/v1/server"

func soloMonsterKillRewardRuntime4EE500() server.SoloMonsterKillRewardRuntime4EE500 {
	return server.SoloMonsterKillRewardRuntime4EE500{
		GiveXP: func(player *server.Object, experience float32) float64 {
			return unitGiveXPCall4EF270(player, experience)
		},
		SendLineMessage: sendNumberedLineMessageNative,
	}
}

func soloMonsterKillRewardCall4EE500(killed *server.Object) {
	GetServer().S().SoloMonsterKillReward4EE500(
		killed,
		soloMonsterKillRewardRuntime4EE500(),
	)
}
