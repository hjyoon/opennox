package opennox

import (
	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func init() {
	client.RegisterDraw("NPCDraw", legacy.Get_nox_thing_npc_draw(), client.DrawDataNone, nil)
}

// DrawNPC draws the material colors, body and equipment selected by GAME.EXE
// 004B9050 at PE32 file offset 0x0B9050.
func (c *Client) DrawNPC(vp *noxrender.Viewport, dr *client.Drawable) int {
	if noxflags.HasGame(noxflags.GameMapEditor) {
		playerType := c.Things.TypeByID("NewPlayer")
		drawData := (*client.PlayerDrawData)(playerType.DrawData)
		animation := &drawData.Anim[0]
		if animation.Base.FrameCount == 0 {
			return 1
		}
		// GAME.EXE 004B905C uses the first player animation frame in the map editor.
		frames := animation.FramesSlice(animation.Naked.Frames[dr.AnimationDirection])
		legacy.Nox_xxx_drawObject_4C4770_draw(vp, dr, frames[0])
		return 1
	}
	netCode := int(dr.NetCode32)
	drawData := (*client.PlayerDrawData)(c.ClientPlayerUnit().DrawData)
	npc := c.Server.NPCs.ByNetCode_49A340(netCode)
	if drawData == nil || npc == nil {
		return 1
	}
	// TODO: call DrawFlagOn to support bots taking the flag
	var colors [6]noxcolor.RGBA5551
	for i, color := range npc.MaterialColors {
		colors[i] = noxcolor.RGBA5551(color)
	}
	c.EnchantColorize(dr, npc.PoisonFlag == 1, colors[:])
	for i, color := range colors {
		c.r.Data().SetMaterial(i+1, color)
	}
	animationIndex := c.selectNPCAnimation_49A4B0(dr, npc.WeaponEquipMask, npc.ArmorEquipMask)
	animation := &drawData.Anim[animationIndex]
	if animation.Base.FrameCount == 0 {
		return 1
	}
	frameIndex := c.selectAnimationFrame_4BC5D0(dr, &animation.Base)
	if frameIndex < 0 {
		return 0
	}
	frames := animation.FramesSlice(animation.Naked.Frames[dr.AnimationDirection])
	legacy.Nox_xxx_drawObject_4C4770_draw(vp, dr, frames[frameIndex])
	// GAME.EXE 004B9298 and 004B92E8 pass the entire NPC weapon mask, including the quiver.
	if weaponLayersBeforeArmor_4B925F(dr) {
		c.DrawWeapon(vp, dr, npc.WeaponEquipMask, &npc.WeaponSlots, animation, frameIndex)
		c.DrawArmor(vp, dr, npc.ArmorEquipMask, &npc.ArmorSlots, animation, frameIndex)
	} else {
		c.DrawArmor(vp, dr, npc.ArmorEquipMask, &npc.ArmorSlots, animation, frameIndex)
		c.DrawWeapon(vp, dr, npc.WeaponEquipMask, &npc.WeaponSlots, animation, frameIndex)
	}
	var team *server.Team
	if membership := teamMembershipByNetCode_418C80(int(dr.NetCode32)); membership != nil {
		team = c.Server.Teams.ByID(membership.ID)
	}
	c.DrawObjectName(vp, dr, team, "")
	c.DrawEnchantsTop(vp, dr)
	c.DrawMonsterHP(vp, dr)
	// GAME.EXE 4B9442 resets slots 0..5 only after the top effects and HP.
	for i := range colors {
		c.r.Data().SetMaterial(i, nox_color_white_2523948)
	}
	return 1
}

const (
	npcAttackWeaponMask_49A50E   = uint32(0xFFFFFFFC)
	npcGreatSwordEquipBit_49A54A = uint32(1 << 10)
	npcStaffBlockWeapons_49A57B  = uint32(0x07FF8000)
	npcShieldEquipMask_49A58A    = uint32(1<<24 | 1<<25)
)

// selectNPCAnimation_49A4B0 maps the NPC's wire state to a player sprite sequence.
func (c *Client) selectNPCAnimation_49A4B0(dr *client.Drawable, weaponMask, armorMask uint32) int {
	animationState := dr.UnionNPC()
	cachedAttackAnimation := int(animationState.CachedAttackAnimation)
	animationState.CachedAttackAnimation = 0
	switch dr.AnimationState {
	case 1, 2, 3, 4:
		attackWeapons := weaponMask & npcAttackWeaponMask_49A50E
		if attackWeapons != 0 {
			return weaponAttackAnimationIndex_4FA280(attackWeapons)
		}
		if cachedAttackAnimation == 0 || dr.AnimationFrame == 0 {
			cachedAttackAnimation = c.Server.Rand.Other.Int(server.PlayerAnimPunchLeft, server.PlayerAnimPunchRight)
		}
		animationState.CachedAttackAnimation = uint32(cachedAttackAnimation)
		return cachedAttackAnimation
	case 5, 6:
		if weaponMask&npcGreatSwordEquipBit_49A54A != 0 {
			if cachedAttackAnimation == 0 || dr.AnimationFrame == 0 {
				cachedAttackAnimation = c.Server.Rand.Other.Int(server.PlayerAnimGreatSwordBlockLeft, server.PlayerAnimGreatSwordBlockDown)
			}
			animationState.CachedAttackAnimation = uint32(cachedAttackAnimation)
			return cachedAttackAnimation
		}
		if weaponMask&npcStaffBlockWeapons_49A57B != 0 {
			return server.PlayerAnimStaffBlock
		}
		if armorMask&npcShieldEquipMask_49A58A != 0 {
			return server.PlayerAnimRaiseShield
		}
	case 7:
		return server.PlayerAnimCastSpell
	case 8:
		if weaponMask&npcGreatSwordEquipBit_49A54A != 0 {
			return server.PlayerAnimGreatSwordIdle
		}
	case 9:
		return server.PlayerAnimDie
	case 10:
		return server.PlayerAnimDead
	case 12:
		return server.PlayerAnimWalk
	case 13:
		return server.PlayerAnimRun
	case 14:
		return server.PlayerAnimElectricZap
	}
	return server.PlayerAnimIdle
}

func weaponAttackAnimationIndex_4FA280(weaponMask uint32) int {
	return int(uint32(server.PlayerWeaponAnimation(weaponMask)))
}
