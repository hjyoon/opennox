package server

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

const (
	PlayerObjectPacketSize       = 12
	PlayerObjectNoAnimationFrame = 0xff // GAME.EXE 00518D2D and 004DF889.
)

// EncodeObserverCamera_519330 builds the camera-only player report.
// GAME.EXE PE32 file offset 0x119330 uses the low words of two x87 truncations.
func EncodeObserverCamera_519330(cameraCenter types.Pointf) [PlayerObjectPacketSize]byte {
	packet := [PlayerObjectPacketSize]byte{0: byte(netmsg.MSG_PLAYER_OBJ), 10: PlayerObjectNoAnimationFrame}
	binary.LittleEndian.PutUint16(packet[5:], uint16(x87TruncSignedQwordLow566DCC(float64(cameraCenter.X))))
	binary.LittleEndian.PutUint16(packet[7:], uint16(x87TruncSignedQwordLow566DCC(float64(cameraCenter.Y))))
	return packet
}

type PlayerObjectSendRuntime518C30 struct {
	ServerFrame       func() uint32
	ReportHealthDelta func(recipientIndex int32, wireCode uint16, healthDelta int16)
	ReportSelf        func(recipientUnit *Object)
	WireObjectCode    func(reportedUnit *Object) uint32
	ConvertCoordinate func(worldCoordinate float32) int32
	AnimationState    func(reportedUnit *Object) uint32
	RandomInt         func(min, max int32) int32
	AnimationFrames   func(animationIndex int32) (frameCount, frameDelay int32)
	IndexedDirection  func(facingDirection int32) IndexedDirectionVector509E20
	QueueUpdateStream func(recipientIndex int32, packet [PlayerObjectPacketSize]byte) int32
	QueueDirectReport func(recipientIndex, queueKind int32, packet [PlayerObjectPacketSize]byte) int32
	// The convenience sender previously accepted absent peer links and
	// out-of-range health-cache indices. Raw C requires valid player slots.
	GuardedInputs bool
}

// PlayerObjectSendNative518C30 writes the fixed player-object report from
// GAME.EXE at PE32 file offset 0x118C30. The health and update stream flags
// govern separate parts of the report.
func PlayerObjectSendNative518C30(recipientUnit, reportedUnit *Object, useUpdateStream, reportHealthDelta int32, runtime PlayerObjectSendRuntime518C30) int32 {
	recipientUpdate := (*PlayerUpdateData)(recipientUnit.UpdateData)
	initialRecipient := recipientUpdate.Player
	reportedUpdate := (*PlayerUpdateData)(reportedUnit.UpdateData)
	healthRecipientIndex := int32(initialRecipient.PlayerInd)
	if reportHealthDelta != 0 {
		reportedHealth := reportedUnit.HealthData
		if reportedHealth != nil && (!runtime.GuardedInputs || healthRecipientIndex < 32) {
			serverFrame := runtime.ServerFrame()
			if serverFrame-reportedUnit.DamageFrame > 2 {
				currentHealth := reportedHealth.Cur
				previousHealth := reportedUpdate.HealthSamples[healthRecipientIndex]
				if currentHealth != previousHealth {
					runtime.ReportHealthDelta(healthRecipientIndex, uint16(reportedUnit.NetCode), int16(currentHealth-previousHealth))
					reportedUpdate.HealthSamples[healthRecipientIndex] = reportedUnit.HealthData.Cur
				}
			}
		}
	}
	if recipientUnit == reportedUnit {
		runtime.ReportSelf(recipientUnit)
	}
	// 00518CC9 reads the reported slot before 00518CCF reloads the recipient.
	// The peer frame write then uses both selected values.
	reportedPlayer := reportedUpdate.Player
	if !runtime.GuardedInputs || reportedPlayer != nil && recipientUpdate.Player != nil && reportedPlayer.PlayerInd < 32 {
		reportedPlayerIndex := reportedPlayer.PlayerInd
		recipientPlayer := recipientUpdate.Player
		peerUpdateFrame := &recipientPlayer.PeerUpdateFrames[reportedPlayerIndex]
		*peerUpdateFrame = runtime.ServerFrame()
	}
	var packet [PlayerObjectPacketSize]byte
	packet[0] = byte(netmsg.MSG_PLAYER_OBJ)
	binary.LittleEndian.PutUint16(packet[3:], reportedUnit.TypeInd)
	binary.LittleEndian.PutUint16(packet[1:], uint16(runtime.WireObjectCode(reportedUnit)))
	binary.LittleEndian.PutUint16(packet[5:], uint16(runtime.ConvertCoordinate(reportedUnit.WorldPosition.X)))
	binary.LittleEndian.PutUint16(packet[7:], uint16(runtime.ConvertCoordinate(reportedUnit.WorldPosition.Y)))
	animationIndex := byte(runtime.AnimationState(reportedUnit))
	frameIndex := byte(PlayerObjectNoAnimationFrame)
	switch reportedUpdate.State {
	case PlayerStateAttack, PlayerStateChannelSpell, PlayerStateCastSpell,
		PlayerStateRaiseShield, PlayerStateShieldRaised, PlayerStateLowerShield,
		PlayerStateBowRecovery, PlayerStateGreatSwordParry, PlayerStateGreatSwordBlockLeft,
		PlayerStateGreatSwordBlockRight, PlayerStateStaffBlock, PlayerStateChannelWeaponSpell,
		PlayerStateTalk, PlayerStateShakeFist, PlayerStatePointStart,
		PlayerStatePoint, PlayerStatePointEnd, PlayerStateLaugh,
		PlayerStateRecoil, PlayerStateHarpoonThrow:
		frameIndex = reportedUpdate.AnimationFrame
	}
	if reportedUpdate.ElectricZapFrames != 0 && runtime.RandomInt(0, 10) >= 8 {
		animationIndex, frameIndex = PlayerAnimElectricZap, PlayerObjectNoAnimationFrame
	}
	if (reportedUpdate.State == PlayerStateDying || reportedUpdate.State == PlayerStateDead) &&
		reportedUnit.DamageType == uint32(object.DamageZapRay) {
		animationIndex, frameIndex = PlayerAnimDust, PlayerObjectNoAnimationFrame
	}
	if reportedUpdate.State != PlayerStateRecoil && reportedUpdate.RecoilStartFrame != 0 {
		frameCount, frameDelay := runtime.AnimationFrames(PlayerAnimRecoil)
		serverFrame := runtime.ServerFrame()
		elapsedRecoilFrames := serverFrame - reportedUpdate.RecoilStartFrame
		recoilFrameIndex := elapsedRecoilFrames / (uint32(frameDelay) + 1)
		if int32(recoilFrameIndex) >= frameCount || elapsedRecoilFrames >= 4 {
			reportedUpdate.RecoilStartFrame = 0
		} else {
			animationIndex, frameIndex = PlayerAnimRecoil, byte(recoilFrameIndex)
		}
	}
	facingVector := runtime.IndexedDirection(int32(int16(reportedUnit.FacingDirection)))
	facingIndex := byte(facingVector.X) + 3*byte(facingVector.Y) + 4
	if facingIndex > 3 {
		facingIndex--
	}
	packet[9] = facingIndex << 4
	packet[10] = frameIndex
	packet[11] = animationIndex
	packetRecipientIndex := int32(recipientUpdate.Player.PlayerInd)
	if useUpdateStream != 0 {
		return runtime.QueueUpdateStream(packetRecipientIndex, packet)
	}
	return runtime.QueueDirectReport(packetRecipientIndex, 1, packet)
}
