package opennox

import (
	"fmt"
	"image"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func init() {
	client.RegisterDraw("MonsterDraw", legacy.Get_nox_thing_monster_draw(), 7, parseMonsterDraw)
}

func parseMonsterDraw(obj *client.ObjectType, f *binfile.MemFile, _ string, _ []byte) error {
	high := obj.UsesHighNativeMemory()
	dd, _ := newDrawParserRecord(high, client.MonsterDrawData{})
	dd.Size = uint32(unsafe.Sizeof(client.MonsterDrawData{}))
	for {
		tok := f.ReadU32()
		if tok == 0x454E4420 { // "END "
			break
		}
		ind := f.ReadU8()
		if int(ind) >= len(dd.Anim) {
			return fmt.Errorf("invalid animation index: %d", int(ind))
		}
		f.SkipString8()
		f.SkipString8()
		ani := &dd.Anim[ind]
		if err := readAnimationVectorHeader_44B8B0(ani, f); err != nil {
			return err
		}
		if err := loadAnimationVectorFrames_44BC50(ani, f, high); err != nil {
			return err
		}
	}
	obj.DrawFunc = legacy.Get_nox_thing_monster_draw()
	obj.DrawData = unsafe.Pointer(dd)
	return nil
}

func (c *Client) DrawMonster(vp *noxrender.Viewport, dr *client.Drawable) int {
	dd := (*client.MonsterDrawData)(dr.DrawData)
	if !noxflags.HasGame(noxflags.GameMapEditor) {
		d := dr.UnionMonster()
		if dr.AnimationDirection != d.AcceptedDirection {
			animationIndex := dr.AnimationState
			if animationIndex != uint32(things.MonsterAnimMelee) &&
				animationIndex != uint32(things.MonsterAnimRanged) &&
				animationIndex != uint32(things.MonsterAnimDefend) {
				if (c.Server.Frame() - d.LastDirectionChangeFrame) >= c.Server.TickRate()/4 {
					d.LastDirectionChangeFrame = c.Server.Frame()
					d.AcceptedDirection = dr.AnimationDirection
				} else {
					dr.AnimationDirection = d.AcceptedDirection
				}
			}
		}
	}
	ani := &dd.Anim[dr.AnimationState]
	if ani.FrameCount == 0 {
		// no animation :(
		return 1
	}
	res := 1
	if int(dr.TypeIDVal) == c.Things.IndByID("Ghost") {
		// Ghosts are only visible up close or with infravision
		var dp image.Point
		if !noxflags.HasGame(noxflags.GameMapEditor) {
			dp = dr.PosVec.Sub(c.ClientPlayerUnit().PosVec)
		}
		if c.ClientPlayerUnit() != nil && c.ClientPlayerUnit().HasEnchant(server.ENCHANT_INFRAVISION) {
			c.r.Data().SetColorization_434600(1)
			c.r.SetColorMultAndIntensity(nox_color_green)
			c.r.Data().SetAlphaEnabled(true)
			c.r.Data().SetAlpha(255)
			c.drawMonsterUpdate(dr)
			res = c.drawAnimVector(vp, dr, ani)
			c.r.Data().SetColorization_434600(0)
		} else if dp.X*dp.X+dp.Y*dp.Y < 40000 {
			c.r.Data().SetAlphaEnabled(true)
			c.r.Data().SetAlpha(0)
			c.drawMonsterUpdate(dr)
			res = c.drawAnimVector(vp, dr, ani)
			c.r.Data().SetColorization_434600(0)
		} else {
			// do not draw the ghost at all
		}
	} else {
		c.drawMonsterUpdate(dr)
		res = c.drawAnimVector(vp, dr, ani)
		c.r.Data().SetColorization_434600(0)
	}
	var tm *server.Team
	if t := nox_xxx_objGetTeamByNetCode_418C80(int(dr.NetCode32)); t != nil {
		tm = c.Server.Teams.ByID(t.ID)
	}
	c.DrawObjectName(vp, dr, tm, "")
	c.DrawEnchantsTop(vp, dr)
	c.DrawMonsterHP(vp, dr)
	if !noxflags.HasGamePlay(noxflags.GameplayUseTeams) && (c.ClientPlayerUnit() == nil || !c.ClientPlayerUnit().TeamPtr().Has()) {
		c.r.Data().SetAlphaEnabled(false)
		return res
	}
	var plt *server.ObjectTeam
	if !noxflags.HasGame(noxflags.GameHost) {
		plt = c.ClientPlayerUnit().TeamPtr()
	} else if pl := c.Server.Players.ByInd(server.HostPlayerIndex); pl != nil && pl.PlayerUnit != nil {
		plt = pl.PlayerUnit.TeamPtr()
	}
	// If monster belongs to the same team as the player - show the colored dot.
	if plt != nil {
		drawDot := false
		ptm := c.Server.Teams.ByID(plt.ID)
		if ptm != nil && legacy.ClientFriendListed_495A80(dr.NetCode32) != 0 {
			drawDot = true
		}
		// Looks like shopkeepers are in the player's team in Quest, so they are excluded here explicitly.
		// Otherwise, they will also show a dot on top.
		if drawDot && noxflags.HasGame(noxflags.GameModeQuest) && dr.Class().Has(object.ClassMonster) && dr.SubClass().AsMonster().Has(object.MonsterShopkeeper) {
			drawDot = false
		}
		if drawDot {
			cl := c.Server.Teams.GetTeamColor(ptm)
			pos := dr.PosVec
			pos = pos.Add(image.Point{Y: -(int(dr.Elevation) + int(dr.ZSizeMax)*2)})
			pos = vp.ToScreenPos(pos)
			c.r.DrawPointRad(pos, 3, cl)
		}
	}
	c.r.Data().SetAlphaEnabled(false)
	return res
}

func (c *Client) drawMonsterUpdate(dr *client.Drawable) {
	if !dr.SubClass().AsMonster().Has(object.MonsterLookAround) {
		return
	}
	if dr.AnimationState != 8 { // IDLE
		return
	}
	if c.Server.Frame()&3 != 0 {
		return
	}
	switch dr.AnimationFrame {
	case 0:
		if v := c.Server.Rand.Other.Int(0, 100); v < 15 {
			dr.AngleOrIdleState = 0
			dr.AnimationFrame++
		}
	case 2:
		if v := c.Server.Rand.Other.Int(0, 100); v < 5 {
			dr.AngleOrIdleState = 1
			dr.AnimationFrame--
		} else if v < 10 {
			dr.AngleOrIdleState = 2
			dr.AnimationFrame++
		}
	case 4:
		if v := c.Server.Rand.Other.Int(0, 100); v < 15 {
			dr.AngleOrIdleState = 0
			dr.AnimationFrame--
		}
	default:
		switch dr.AngleOrIdleState {
		case 0:
			if dr.AnimationFrame < 2 {
				dr.AnimationFrame++
			} else {
				dr.AnimationFrame--
			}
		case 1:
			dr.AnimationFrame--
			return
		case 2:
			dr.AnimationFrame++
		default:
			dr.AnimationFrame = 2
			dr.AngleOrIdleState = 0
		}
	}
}

func (c *Client) DrawMonsterHP(vp *noxrender.Viewport, dr *client.Drawable) {
	if legacy.IsAllyHealthTracked_4951F0(int(dr.NetCode32)) {
		currentHP, maxHP, poisoned, _ := legacy.ReadAllyHealth_495180(int(dr.NetCode32))
		c.drawMonsterHealthBar_4BC080(vp, dr, currentHP, maxHP, poisoned)
	}
}

func (c *Client) drawMonsterHealthBar_4BC080(vp *noxrender.Viewport, dr *client.Drawable, currentHP int, maxHP int, poisoned bool) {
	if dr == nil {
		return
	}
	pos := dr.PosVec
	pos = pos.Add(image.Point{X: int(2 * dr.Shape.Circle.R), Y: -int(dr.Elevation)})
	pos = vp.ToScreenPos(pos)

	zExtent := int(dr.ZSizeMax - dr.ZSizeMin)
	if zExtent < 30 {
		zExtent = 30
	}
	barHeight := zExtent
	zBoundsSum := int(dr.ZSizeMin + dr.ZSizeMax)
	pos.Y -= zBoundsSum/2 + barHeight/2
	if int32(maxHP) == 0 {
		return
	}

	c.r.DrawRectFilledOpaque(pos.X, pos.Y, 2, barHeight, nox_color_black_2650656)
	barColor := nox_color_red
	if poisoned {
		barColor = nox_color_green
	}
	c.r.DrawRectFilledOpaque(pos.X, pos.Y+barHeight-barHeight*currentHP/maxHP, 2, barHeight*currentHP/maxHP, barColor)
}
