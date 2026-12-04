package opennox

import (
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func init() {
	client.RegisterDraw("NPCDraw", legacy.Get_nox_thing_npc_draw(), 0, nil)
}

// DrawNPC draws the material colors, body and equipment selected by GAME.EXE 004B9050.
func (c *Client) DrawNPC(vp *noxrender.Viewport, dr *client.Drawable) int {
	if noxflags.HasGame(noxflags.GameFlag22) {
		playerType := c.Things.TypeByID("NewPlayer")
		drawData := (*client.PlayerDrawData)(playerType.DrawData)
		animation := &drawData.Anim[0]
		if animation.Base.FrameCount == 0 {
			return 1
		}
		// TODO: This looks very suspicious. It's just drawing a static frame.
		//       It would only makes sense if the engine is drawing a map preview of some sort.
		//       So maybe GameFlag22 means "preview" or even "editor"?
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
	c.DrawArmorAndWeapon(vp, dr, npc, animation, frameIndex)
	var team *server.Team
	if membership := nox_xxx_objGetTeamByNetCode_418C80(int(dr.NetCode32)); membership != nil {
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
func (c *Client) selectNPCAnimation_49A4B0(dr *client.Drawable, weaponMask, armorMask uint32) int {
	// GAME.EXE 0049A4BB reads the previous attack animation at PE32 Drawable +0x1B0.
	cachedAttackAnimation := (*uint32)(unsafe.Pointer(&dr.Union))
	attackAnimation := int(*cachedAttackAnimation)
	*cachedAttackAnimation = 0
	switch dr.AnimationState - 1 {
	case 0, 1, 2, 3:
		if weaponMask&0xFFFFFFFC == 0 {
			if attackAnimation == 0 || dr.AnimationFrame == 0 {
				attackAnimation = c.Server.Rand.Other.Int(23, 24)
			}
			*cachedAttackAnimation = uint32(attackAnimation)
			return attackAnimation
		}
		return weaponAttackAnimationIndex_4FA280(weaponMask & 0xFFFFFFFC)
	case 4, 5:
		if weaponMask&0x400 != 0 {
			if attackAnimation != 0 && dr.AnimationFrame != 0 {
				*cachedAttackAnimation = uint32(attackAnimation)
			} else {
				attackAnimation = c.Server.Rand.Other.Int(47, 49)
				*cachedAttackAnimation = uint32(attackAnimation)
			}
			return attackAnimation
		} else if weaponMask&0x7FF8000 != 0 {
			return 30
		} else if armorMask&0x3000000 == 0 {
			if (weaponMask & 0x400) != 0 {
				return 0x26
			}
			return 0
		}
		return 40
	case 6:
		return 21
	case 7:
		if (weaponMask & 0x400) != 0 {
			return 0x26
		}
		return 0
	case 8:
		return 1
	case 9:
		return 2
	case 11:
		return 4
	case 12:
		return 6
	case 13:
		return 50
	default:
		return 0
	}
}

func weaponAttackAnimationIndex_4FA280(weaponMask uint32) int {
	return int(uint32(server.PlayerWeaponAnimation(weaponMask)))
}
