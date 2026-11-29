package legacy

import "github.com/opennox/opennox/v1/server"

func rewardMarkerActivateCall4F0720(
	s *server.Server,
	marker *server.Object,
	stage uint32,
	runtime server.RewardMarkerActivateRuntime4F0720,
) *server.Object {
	return s.RewardMarkerActivate4F0720(marker, stage, runtime)
}

func rewardMarkerActivateRuntime4F0720(s *server.Server) server.RewardMarkerActivateRuntime4F0720 {
	return server.RewardMarkerActivateRuntime4F0720{
		SpellBook: func(marker *server.Object, stage uint32) *server.Object {
			return s.RewardSpellBook4F09F0(marker, stage)
		},
		AbilityBook: func(marker *server.Object, _ uint32) *server.Object {
			return s.RewardAbilityBook4F0C70(marker)
		},
		FieldGuide: func(marker *server.Object, stage uint32) *server.Object {
			return s.RewardFieldGuide4F0D20(marker, stage)
		},
		Weapon: func(marker *server.Object, stage uint32) *server.Object {
			return s.RewardWeapon4F14E0(marker, stage)
		},
		Armor: func(marker *server.Object, stage uint32) *server.Object {
			return s.RewardArmor4F0E80(marker, stage)
		},
		Gem: func(marker *server.Object, stage uint32) *server.Object {
			return s.RewardGem4F1D30(marker, stage)
		},
		Potion: func(marker *server.Object, stage uint32) *server.Object {
			return s.RewardPotion4F1C40(marker, stage)
		},
		Gem2: func(marker *server.Object, stage uint32) *server.Object {
			return s.RewardGem2_4F1F00(marker, stage)
		},
	}
}
