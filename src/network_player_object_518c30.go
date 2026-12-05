package opennox

import (
	"encoding/binary"
	"math"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const (
	playerObjectPacketSize              = 12
	playerObjectDefaultAnimationFrame   = 0xFF // GAME.EXE 00518D2D.
	playerObjectRecoilOverlayFrameLimit = 4    // GAME.EXE 00518E20.
)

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
		if nox_xxx_netClearHighBit_578B30(code) == uint16(legacy.ClientPlayerNetCode()) && legacyInputSlotFrameDiffers_416120(8) {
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

func (s *Server) playerAnimationStateNative4FA2B0(unit *server.Object) byte {
	return byte(s.Server.PlayerActionState4FA2B0(unit))
}

func (s *Server) playerObjectPacketNative518C30(unit *server.Object) [playerObjectPacketSize]byte {
	update := unit.UpdateDataPlayer()
	animationIndex := s.playerAnimationStateNative4FA2B0(unit)
	frameIndex := byte(playerObjectDefaultAnimationFrame)
	switch update.State {
	case server.PlayerStateAttack, server.PlayerStateCastSpell, server.PlayerStateChannelSpell,
		server.PlayerStateRaiseShield, server.PlayerStateShieldRaised, server.PlayerStateLowerShield,
		server.PlayerStateBowRecovery, server.PlayerStateGreatSwordParry, server.PlayerStateGreatSwordBlockLeft,
		server.PlayerStateGreatSwordBlockRight, server.PlayerStateStaffBlock, server.PlayerStateChannelWeaponSpell,
		server.PlayerStateTalk, server.PlayerStateShakeFist, server.PlayerStatePointStart,
		server.PlayerStatePoint, server.PlayerStatePointEnd, server.PlayerStateLaugh,
		server.PlayerStateRecoil, server.PlayerStateHarpoonThrow:
		frameIndex = update.AnimationFrame
	}
	if update.ElectricZapFrames != 0 && s.Rand.Logic.IntClamp(0, 10) >= 8 {
		animationIndex = server.PlayerAnimElectricZap
		frameIndex = playerObjectDefaultAnimationFrame
	}
	if (update.State == server.PlayerStateDying || update.State == server.PlayerStateDead) && unit.DamageType == uint32(object.DamageZapRay) {
		animationIndex = server.PlayerAnimDust
		frameIndex = playerObjectDefaultAnimationFrame
	}
	if update.State != server.PlayerStateRecoil && update.RecoilStartFrame != 0 {
		frameCount, frameDelay := s.PlayerAnimFrames(server.PlayerAnimRecoil)
		elapsed := s.Frame() - update.RecoilStartFrame
		recoilFrame := elapsed / uint32(frameDelay+1)
		if int(recoilFrame) >= frameCount || elapsed >= playerObjectRecoilOverlayFrameLimit {
			update.RecoilStartFrame = 0
		} else {
			animationIndex = server.PlayerAnimRecoil
			frameIndex = byte(recoilFrame)
		}
	}

	var out [playerObjectPacketSize]byte
	out[0] = byte(netmsg.MSG_PLAYER_OBJ)
	binary.LittleEndian.PutUint16(out[1:], uint16(s.GetUnitNetCode(unit)))
	binary.LittleEndian.PutUint16(out[3:], unit.TypeInd)
	binary.LittleEndian.PutUint16(out[5:], uint16(int32(math.RoundToEven(float64(unit.WorldPosition.X)))))
	binary.LittleEndian.PutUint16(out[7:], uint16(int32(math.RoundToEven(float64(unit.WorldPosition.Y)))))
	out[9] = playerObjectDirection518C30(unit.FacingDirection) << packedAnimationFacingShift
	out[10] = frameIndex
	out[11] = animationIndex
	return out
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
func (s *Server) netPlayerObjectSendNative518C30(recipient, unit *server.Object, updateStream bool) bool {
	player := recipient.ControllingPlayer()
	if player == nil {
		return false
	}
	runtime := s.PlayerObjectSendRuntimeNative518C30()
	runtime.GuardedInputs = true
	var stream, health int32
	if updateStream {
		stream, health = 1, 1
	}
	return server.PlayerObjectSendNative518C30(recipient, unit, stream, health, runtime) != 0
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
	if connectionMode_59C56C == 1 {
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
