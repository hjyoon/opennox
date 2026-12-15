package opennox

import (
	"encoding/binary"
	"math"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const playerObjectPacketSize = server.PlayerObjectPacketSize

// playerObjectVisualState518C30 is the visual state in bytes 5 through 11 of
// MSG_PLAYER_OBJ, sent by GAME.EXE 00518C30 and read by its 0048EA70 decoder.
type playerObjectVisualState518C30 struct {
	X, Y           uint16
	FacingIndex    byte
	FrameIndex     byte
	AnimationIndex byte
}

func decodePlayerObjectVisualState518C30(data []byte) (playerObjectVisualState518C30, bool) {
	if len(data) < playerObjectPacketSize {
		return playerObjectVisualState518C30{}, false
	}
	return playerObjectVisualState518C30{
		X:              binary.LittleEndian.Uint16(data[5:]),
		Y:              binary.LittleEndian.Uint16(data[7:]),
		FacingIndex:    decodeDrawableFacing_494B91(data[9]),
		FrameIndex:     data[10],
		AnimationIndex: data[11],
	}, true
}

// applyReportedDrawableAnimation_48EEF5 follows the fixed player and complex
// object reports. The frame setter sees the previous animation state at
// GAME.EXE 0048EF07 and 0048F030.
func applyReportedDrawableAnimation_48EEF5(drawable *client.Drawable, gameFrame uint32, facingIndex, frameIndex, animationIndex byte) {
	drawable.LastNetworkUpdateFrame = gameFrame
	drawable.SetAnimationFrame_45AB80(int(frameIndex))
	drawable.AnimationDirection = facingIndex
	if drawable.AnimationState != uint32(animationIndex) {
		drawable.AnimationState = uint32(animationIndex)
		drawable.AnimationStartFrame = gameFrame
	}
}

func applyPlayerObjectVisualState518C30(drawable *client.Drawable, state playerObjectVisualState518C30, gameFrame uint32) {
	applyReportedDrawableAnimation_48EEF5(drawable, gameFrame, state.FacingIndex, state.FrameIndex, state.AnimationIndex)
}

func (c *Client) handlePlayerObjectPacketNative518C30(data []byte) int {
	state, ok := decodePlayerObjectVisualState518C30(data)
	if !ok {
		return -1
	}
	code := binary.LittleEndian.Uint16(data[1:])
	typeID := binary.LittleEndian.Uint16(data[3:])
	if code != 0 || typeID != 0 {
		dr := c.CreateNetworkDrawable_48E970(int(typeID), code, int(state.X), int(state.Y))
		if dr != nil {
			applyPlayerObjectVisualState518C30(dr, state, c.srv.Frame())
		}
		if netCodeWithoutHighBit_578B30(code) == uint16(legacy.ClientPlayerNetCode()) && legacyInputSlotFrameDiffers_416120(8) {
			updateCameraCenter_435600(int(state.X), int(state.Y))
		}
		return playerObjectPacketSize
	}
	updateCameraCenter_435600(int(state.X), int(state.Y))
	markLegacyInputSlotFrame_4160D0(8)
	return playerObjectPacketSize
}

func playerObjectDirection518C30(direction server.Dir16) byte {
	vec := direction.Vec()
	x := int(math.RoundToEven(float64(vec.X) * 16))
	y := int(math.RoundToEven(float64(vec.Y) * 16))
	axisCell := func(v int) int {
		if v > 6 {
			return 1
		}
		if v < -6 {
			return -1
		}
		return 0
	}
	facingIndex := axisCell(x) + 3*axisCell(y) + drawableFacingCenterIndex
	if facingIndex >= drawableFacingCenterIndex {
		facingIndex--
	}
	return byte(facingIndex)
}

// playerReportVitalsNative4D9900 restores the immediate health and mana
// change-reporting tail of GAME.EXE 004D9900. The reported caches are loaded
// again after each callback because the original does the same after sending.
func playerReportVitalsNative4D9900(
	unit *server.Object,
	reportHealth func(byte, *server.Object),
	reportMana func(byte, *server.Object),
) {
	if unit == nil || !unit.ObjClass.Has(object.ClassPlayer) || unit.UpdateData == nil {
		return
	}
	update := (*server.PlayerUpdateData)(unit.UpdateData)
	if update.Player == nil {
		return
	}
	if health := unit.HealthData; health != nil && health.Cur != update.ReportedHealth {
		reportHealth(update.Player.PlayerInd, unit)
		update.ReportedHealth = health.Cur
	}
	if update.ManaCur != update.ManaPrev {
		if update.Player == nil {
			return
		}
		reportMana(update.Player.PlayerInd, unit)
		update.ManaPrev = update.ManaCur
	}
}

// playerHealthReportNative4D86E0 reports exact current health to the owning
// client and preserves the original Quest party-health percentage report.
func (s *Server) playerHealthReportNative4D86E0(playerInd byte, unit *server.Object) {
	if unit == nil || unit.HealthData == nil {
		return
	}
	health := unit.HealthData
	s.Server.NetSendPlayerHealth4D86E0(int(playerInd), health.Cur)
	if noxflags.HasGame(noxflags.GameModeQuest) && health.Max != 0 {
		s.Server.NetSendTeamHealth4D8670(int(playerInd)|0x80, unit)
	}
}

// netPlayerObjectSendNative518C30 restores the packet-producing part of
// GAME.EXE 00518C30 without interpreting Object, PlayerUpdateData, or Player
// through their Win32 byte offsets.
func (s *Server) netPlayerObjectSendNative518C30(recipientUnit, reportedUnit *server.Object, updateStream bool) bool {
	if recipientUnit.ControllingPlayer() == nil {
		return false
	}
	runtime := s.PlayerObjectSendRuntimeNative518C30()
	runtime.GuardedInputs = true
	var useUpdateStream, reportHealthDelta int32
	if updateStream {
		useUpdateStream, reportHealthDelta = 1, 1
	}
	return server.PlayerObjectSendNative518C30(recipientUnit, reportedUnit, useUpdateStream, reportHealthDelta, runtime) != 0
}

// Keep the armor/item-enchantment/Quest slices' update pointer cached before callbacks,
// as in 004D9900. The existing gold/statistics/vitals helpers retain their own bindings.
func (s *Server) playerReportSelfNative4D9900(unit *server.Object) {
	if unit == nil || uint8(unit.ObjClass)&0x04 == 0 {
		return
	}
	update := (*server.PlayerUpdateData)(unit.UpdateData)
	s.Server.PlayerArmorReport4D992A(update)
	s.Server.PlayerGoldReportSync4D9900(unit)
	s.Server.PlayerItemEnchantmentReport4D99A7(unit, update)
	quest := noxflags.HasGame(noxflags.GameModeQuest)
	s.Server.PlayerQuestLivesReport4D99E1(unit, update)
	if quest {
		s.Server.PlayerQuestKeysReport4D9A3F(unit, update)
	}
	playerReportStatsNative4D9900(unit, playerStatsReportHooks4D9900{
		totalHealth: func(playerInd byte, unit *server.Object) {
			legacy.NetReportTotalHealthNative4D85C0(s.Server, playerInd, unit)
		},
		totalMana: func(playerInd byte, unit *server.Object) {
			legacy.NetReportTotalManaNative4D88C0(s.Server, playerInd, unit)
		},
		stats: func(playerInd byte, unit *server.Object) {
			s.playerStatsReportNative4D8990(playerInd, unit)
		},
	})
	// GAME.EXE 0043AF70 reads the primary connection mode.
	if legacy.ConnectionMode_43AF70() == 1 {
		legacy.ReportPlayerVitalsThrottled528030(s.Server, unit)
		return
	}
	playerReportVitalsNative4D9900(unit, s.playerHealthReportNative4D86E0, func(playerInd byte, unit *server.Object) {
		legacy.NetReportManaNative4D8930(s.Server, playerInd, unit)
	})
}

func playerReportSelf518CAF[O comparable](recipient, unit O, report func(O)) {
	if recipient == unit {
		report(recipient)
	}
}
