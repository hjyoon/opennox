package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func (s *Server) wandShot53F480(
	owner *server.Object,
	projectileType uint32,
	position types.Pointf,
	direction server.Dir16,
) *server.Object {
	projectile := s.NewObjectByTypeInd(int(projectileType))
	if projectile == nil {
		return nil
	}
	s.CreateObjectAt(projectile, owner, position)
	projectile.SetDir(direction)
	projectile.HorizontalVelocity = projectileWandVelocity_53F4BB(owner.HorizontalVelocity, direction.Vec(), projectile.MovementSpeed)
	return projectile
}

// GAME.EXE 0053F4BB stores the projectile speed components before adding the owner's velocity.
func projectileWandVelocity_53F4BB(ownerVelocity, facing types.Pointf, speed float32) types.Pointf {
	shotX := legacycrt.Float32TowardZero(float64(facing.X) * float64(speed))
	shotY := legacycrt.Float32TowardZero(float64(facing.Y) * float64(speed))
	return types.Ptf(
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(ownerVelocity.X), float64(shotX))),
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(ownerVelocity.Y), float64(shotY))),
	)
}

// GAME.EXE 0053F34E stores X before adding velocity. Y stays in the x87 register until 0053F36E.
func projectileWandLaunchPosition_53F322(origin, velocity, facing types.Pointf, radius float32) types.Pointf {
	distance := legacycrt.Add53TowardZero(float64(radius), 4)
	x := legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(
		legacycrt.Mul53TowardZero(distance, float64(facing.X)), float64(origin.X)))
	y := legacycrt.Add53TowardZero(legacycrt.Mul53TowardZero(distance, float64(facing.Y)), float64(origin.Y))
	return types.Ptf(
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(x), float64(velocity.X))),
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(y, float64(velocity.Y))),
	)
}

func wandUseConsumeCharge53F290(owner, wand *server.Object, data *server.WandUseData) {
	if data.MaxCharge == 0 {
		return
	}
	data.Charge--
	data.Progress = uint32(data.Charge) * 100 / uint32(data.MaxCharge)
	if owner.Class().Has(object.ClassPlayer) {
		player := owner.UpdateDataPlayer().Player
		legacy.Nox_xxx_netReportCharges_4D82B0(player.PlayerInd, wand, data.Charge, data.MaxCharge)
	}
}

// useProjectileWand_53F290 restores WandUse without converting
// the owner, wand, UseData, or newly-created projectile pointers to ABI32.
// GAME.EXE VA 0x53F290, PE32 file offset 0x13F290.
func useProjectileWand_53F290(owner, wand *server.Object) bool {
	data := wand.UseData.AsWand()
	if data == nil {
		return true
	}
	s := noxServer
	if data.ProjectileType == 0 {
		data.ProjectileType = uint32(s.Types.IndByID(data.Projectile()))
	}
	if data.MaxCharge != 0 && data.Charge == 0 {
		s.Audio.EventObj(sound.SoundDepletedWand, owner, 0, 0)
		return false
	}
	readiness := legacy.Nox_xxx_itemCheckReadinessEffect_4E0960(wand)
	if s.Frame()-data.LastUsed < data.Cooldown-uint32(readiness) {
		return false
	}

	origin := owner.WorldPosition
	position := projectileWandLaunchPosition_53F322(origin, owner.HorizontalVelocity, owner.FacingDirection.Vec(), owner.Shape.Circle.Radius)
	if !s.MapTraceRayAt(origin, position, nil, nil, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows) {
		position = origin
	}
	s.wandShot53F480(owner, data.ProjectileType, position, owner.FacingDirection)
	if data.Flags&1 != 0 {
		s.wandShot53F480(owner, data.ProjectileType, position, server.RoundDir(int(owner.FacingDirection)+8))
		s.wandShot53F480(owner, data.ProjectileType, position, server.RoundDir(int(owner.FacingDirection)-8))
	}
	s.Audio.EventObj(sound.ID(data.Sound), owner, 0, 0)
	wandUseConsumeCharge53F290(owner, wand, data)
	data.LastUsed = s.Frame()
	return true
}

// castSpellFromWand_53F4F0 restores WandCastUse with a native
// SpellAcceptArg. In particular, CursorTarget remains a full-width Object pointer.
// GAME.EXE VA 0x53F4F0, PE32 file offset 0x13F4F0.
func castSpellFromWand_53F4F0(owner, wand *server.Object) bool {
	data := wand.UseData.AsWand()
	s := noxServer
	if data.MaxCharge != 0 && data.Charge == 0 {
		s.Audio.EventObj(sound.SoundDepletedWand, owner, 0, 0)
		return false
	}
	readiness := legacy.Nox_xxx_itemCheckReadinessEffect_4E0960(wand)
	if s.Frame()-data.LastUsed < data.Cooldown-uint32(2*readiness) {
		return false
	}

	arg := server.SpellAcceptArg{Obj: owner, Pos: owner.WorldPosition}
	if owner.Class().Has(object.ClassPlayer) {
		update := owner.UpdateDataPlayer()
		arg.Pos = server.CursorPositionTowardZero(update.Player.CursorVec)
		if update.CursorTarget != nil {
			arg.Obj = update.CursorTarget
		}
	}
	data.Flags |= 4
	if s.Nox_xxx_spellAccept4FD400(spell.ID(data.Spell), owner, owner, owner, &arg, 4) {
		data.LastUsed = s.Frame()
		if !wand.Class().Has(object.ClassWand) || uint32(wand.SubClass())&0x04040000 == 0 {
			wandUseConsumeCharge53F290(owner, wand, data)
		}
	}
	return true
}

// useFireWand_53F670 restores FireWandUse. Its particle bridge only
// carries primitive values; neither object pointer enters the legacy body.
// GAME.EXE VA 0x53F670, PE32 file offset 0x13F670.
func useFireWand_53F670(owner, wand *server.Object) bool {
	s := noxServer
	facing := owner.FacingDirection.Vec()
	radius := float64(owner.Shape.Circle.Radius)
	offsetX := legacycrt.Float32TowardZero(float64(facing.X) * radius * 1.5)
	offsetY := legacycrt.Float32TowardZero(float64(facing.Y) * radius * 1.5)

	// 0053F6CD stores the speed. The two jitter draws stay in x87 registers
	// until each velocity sum is stored at 0053F70F and 0053F734.
	speed := legacycrt.Float32TowardZero(s.RandomFloat416030(12, 25))
	jitterX := s.RandomFloat416030(-2, 2)
	velocityX := legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(jitterX, float64(speed)*float64(owner.FacingDirection.Vec().X)))
	jitterY := s.RandomFloat416030(-2, 2)
	velocityY := legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(jitterY, float64(speed)*float64(owner.FacingDirection.Vec().Y)))
	position := types.Ptf(
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(offsetX), float64(owner.WorldPosition.X))),
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(offsetY), float64(owner.WorldPosition.Y))),
	)
	legacy.Nox_xxx_createSpark_54FD80(position.X, position.Y, 1, 20, velocityX, velocityY, 0, nil)
	if s.Frame()-wand.StateFrame > s.TickRate() {
		s.Audio.EventObj(sound.SoundCleansingFlameCast, owner, 0, 0)
		wand.StateFrame = s.Frame()
	}
	return false
}
