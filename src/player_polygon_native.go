package opennox

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const playerPolygonUninitialized421C70 = uint32(0xDEADFACE)

func polygonFloatToIntNative4217B0(value float32) int32 {
	return legacycrt.TruncateSignedDWORD(value)
}

func playerPolygonPositionUnchanged421C70(current, previous types.Pointf) bool {
	// Both FCOMP instructions test C3, which is set for equal and unordered.
	return !(current.X < previous.X || current.X > previous.X ||
		current.Y < previous.Y || current.Y > previous.Y)
}

func (s *Server) polygonByIDNative4214A0(id uint32) *legacy.Nox_player_polygon_check_data {
	return legacy.MapPolygonByIDInWorld_4214A0(s.Server, id)
}

func (s *Server) polygonAtPointNative4217B0(pos types.Pointf, previous uint32) *legacy.Nox_player_polygon_check_data {
	point := [2]int32{
		polygonFloatToIntNative4217B0(pos.X),
		polygonFloatToIntNative4217B0(pos.Y),
	}
	return legacy.FindMapPolygonAtInWorld_4217B0(s.Server, point, previous)
}

func polygonAtIntPointNative4217B0(point [2]int32, previous uint32) *legacy.Nox_player_polygon_check_data {
	return legacy.FindMapPolygonAtInWorld_4217B0(nil, point, previous)
}

func polygonIDNative421C70(polygon *legacy.Nox_player_polygon_check_data) uint32 {
	if polygon == nil {
		return 0
	}
	return polygon.Words[legacy.MapPolygonIndexWord]
}

func polygonAudioZoneNative501C00(polygon *legacy.Nox_player_polygon_check_data) byte {
	if polygon == nil {
		return 0
	}
	return byte(polygon.Words[legacy.MapPolygonVertexCountAndZoneWord] >> legacy.MapPolygonAudioZoneShift)
}

func (s *Server) unitAudioZonePolygon_533660(unit *server.Object) *legacy.Nox_player_polygon_check_data {
	switch {
	case unit.Class().Has(object.ClassPlayer):
		return s.polygonByIDNative4214A0(unit.UpdateDataPlayer().Player.CurrentPolygonID())
	case unit.Class().Has(object.ClassMonster):
		return s.polygonAtPointNative4217B0(unit.Pos(), 0)
	default:
		return nil
	}
}

func (s *Server) unitsShareAudioZone_533610(first, second *server.Object) bool {
	a := s.unitAudioZonePolygon_533660(first)
	b := s.unitAudioZonePolygon_533660(second)
	return a == nil || b == nil || polygonAudioZoneNative501C00(a) == polygonAudioZoneNative501C00(b)
}

func (s *Server) polygonScriptCallbackNative421C70(polygon *legacy.Nox_player_polygon_check_data, handlerWord int, unit *server.Object, event server.ScriptEventType) {
	callback := (*server.ScriptCallback)(unsafe.Pointer(&polygon.Words[handlerWord]))
	if callback.Func != -1 {
		s.noxScript.ScriptCallback(callback, unit, nil, event)
	}
}

func (s *Server) MonsterPolygonEnterNative421FF0(unit *server.Object) {
	legacy.MonsterPolygonTransition421FF0(unit, legacy.MonsterPolygonRuntime421FF0{
		Find: func(point [2]int32, previous uint32) *legacy.Nox_player_polygon_check_data {
			if previous == playerPolygonUninitialized421C70 {
				return legacy.FindMapPolygonAtInWorld_4217B0(s.Server, point, 0)
			}
			return legacy.FindScriptedPolygonAtInWorld_421F10(s.Server, point, previous)
		},
		ByID:     s.polygonByIDNative4214A0,
		Callback: s.polygonScriptCallbackNative421C70,
	})
}

// questCheckSecretAreaNative421C70 preserves GAME.EXE 0x421C70's polygon
// transition order while keeping Object, PlayerUpdateData, and Player pointers
// native-width. Polygon records remain fixed 140-byte oracle data.
func (s *Server) questCheckSecretAreaNative421C70(unit *server.Object) {
	if unit == nil || !unit.Class().Has(object.ClassPlayer) {
		return
	}
	update := unit.UpdateDataPlayer()
	player := update.Player
	if player == nil {
		return
	}

	current := player.CurrentPolygonID()
	var polygon *legacy.Nox_player_polygon_check_data
	if player.Index() == server.HostPlayerIndex {
		id := player.LocalPolygonID()
		if id == 0 {
			player.SetCurrentPolygonID(0)
			return
		}
		if id != playerPolygonUninitialized421C70 {
			polygon = s.polygonByIDNative4214A0(id)
		}
	} else {
		if current != playerPolygonUninitialized421C70 && playerPolygonPositionUnchanged421C70(unit.WorldPosition, unit.PreviousPosition) {
			return
		}
		polygon = s.polygonAtPointNative4217B0(unit.WorldPosition, current)
		if polygon == nil && current != 0 && current != playerPolygonUninitialized421C70 {
			polygon = s.polygonByIDNative4214A0(current)
		}
	}

	if polygon == nil {
		if current != 0 && current != playerPolygonUninitialized421C70 {
			old := s.polygonByIDNative4214A0(current)
			if old != nil {
				s.polygonScriptCallbackNative421C70(old, legacy.MapPolygonExitHandlerWord, unit, server.NoxEventPolygonPlayerExit)
			}
			player.SetCurrentPolygonID(0)
			player.SetAudioZone(1)
		}
		return
	}

	if current == polygonIDNative421C70(polygon) {
		return
	}
	if current != playerPolygonUninitialized421C70 {
		if current != 0 {
			old := s.polygonByIDNative4214A0(current)
			if old != nil {
				s.polygonScriptCallbackNative421C70(old, legacy.MapPolygonExitHandlerWord, unit, server.NoxEventPolygonPlayerLeaveForAnother)
			}
		}

		playerBit := uint32(1) << uint(player.PlayerInd)
		if polygon.Words[legacy.MapPolygonVisitedPlayersWord]&playerBit == 0 && byte(polygon.Words[legacy.MapPolygonFlagsWord])&legacy.MapPolygonSecretFlag != 0 && noxflags.HasGame(noxflags.GameModeQuest) {
			server.QuestRecordSecretFound4D61F0(unit)
			s.NetPriMsgToPlayer(unit, "GeneralPrint:SecretFound", 0)
			s.Audio.EventObj(sound.SoundSecretFound, unit, 0, 0)
			for _, other := range s.Players.ListUnits() {
				if other != unit {
					s.NetInformTextMsg(other.ControllingPlayer().PlayerIndex(), 20, int(unit.NetCode))
				}
			}
			polygon.Words[legacy.MapPolygonFlagsWord] &^= legacy.MapPolygonSecretFlag
		}
		polygon.Words[legacy.MapPolygonVisitedPlayersWord] |= playerBit
		s.polygonScriptCallbackNative421C70(polygon, legacy.MapPolygonEnterHandlerWord, unit, server.NoxEventPolygonPlayerEnter)
	}
	// 00421E65 rereads the selected polygon after its enter handler returns.
	player.SetCurrentPolygonID(polygonIDNative421C70(polygon))
	player.SetAudioZone(polygonAudioZoneNative501C00(polygon))
}

// audioEventZonePtrNative501C00 is the native-pointer counterpart of
// GAME.EXE sub_501C00. It preserves the position pointer until the original
// control flow reaches the polygon fallback.
func (s *Server) audioEventZonePtrNative501C00(pos *types.Pointf, obj *server.Object) byte {
	return s.Server.AudioEventZone501C00(pos, obj, legacy.AudioEventZoneRuntimeInWorld_501C00(s.Server))
}

func (s *Server) audioEventZoneNative501C00(pos types.Pointf, obj *server.Object) byte {
	return s.audioEventZonePtrNative501C00(&pos, obj)
}
