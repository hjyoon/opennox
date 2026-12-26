package server

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
)

type playerCamper struct {
	s         *Server
	LastCheck uint32
	RadiusSq  float32
	StartTime uint32
	FadeTime  uint32
}

func (s *playerCamper) init(srv *Server) {
	s.s = srv
}

func (s *playerCamper) Reset() {
	s.LastCheck = 0
	s.RadiusSq = s.s.Balance.Float32("CamperRadiusSq")
	s.StartTime = uint32(s.s.Balance.Int32("CamperStartTime"))
	s.FadeTime = uint32(s.s.Balance.Int32("CamperFadeTime"))
}

func (s *playerCamper) Update() {
	s.UpdateWithGameFlags(noxflags.GetGame)
}

// UpdateWithGameFlags reads the match's live mode for the CTF sound check.
func (s *playerCamper) UpdateWithGameFlags(gameFlags func() noxflags.GameFlag) {
	s.update4D7CC0(playerCamperRuntime4D7CC0{
		frame:     s.s.Frame,
		firstUnit: s.s.Players.FirstUnit,
		nextUnit:  s.s.Players.NextUnit,
		isCTF:     func() bool { return gameFlags().Has(noxflags.GameModeCTF) },
		audio:     func(id uint32, unit *Object) { s.s.Audio.EventObj(sound.ID(id), unit, 0, 0) },
		markerOn:  s.s.ShowCampingMarker_4D7B60,
		markerOff: s.s.HideCampingMarker_4D7BE0,
	})
}
