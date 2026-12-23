package opennox

import (
	"fmt"
	"image"
	"image/color"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const (
	monsterTurnDelayDivisor_4BC1E3  = 4
	ghostDrawRangeSquared_4BC2CA    = 200 * 200
	monsterIdleLookFrameMask_4BC496 = 3

	monsterIdleLookFirstFrame  = 0
	monsterIdleLookMiddleFrame = 2
	monsterIdleLookLastFrame   = 4

	monsterIdleLookTowardMiddle = 0 // Drawable +0x12B, written by 004BC53E and 004BC5B5.
	monsterIdleLookTowardFirst  = 1 // Set by 004BC56C at the middle frame.
	monsterIdleLookTowardLast   = 2 // Set by 004BC587 at the middle frame.

	monsterIdleLookRollMax_4BC523     = 100
	monsterIdleReturnCutoff_4BC52F    = 15
	monsterIdleLookFirstCutoff_4BC561 = 5
	monsterIdleLookLastCutoff_4BC57C  = 10
)

func init() {
	client.RegisterDraw("MonsterDraw", legacy.Get_nox_thing_monster_draw(), client.DrawDataMonster, parseMonsterDraw_44BB80)
}

// parseMonsterDraw_44BB80 reads the indexed animation vectors in MonsterDraw.
// GAME.EXE at PE32 file offset 0x04BB80 allocates 0x304 bytes and stores the
// draw callback and record at object type offsets +0x58 and +0x5C.
func parseMonsterDraw_44BB80(objectType *client.ObjectType, file *binfile.MemFile, _ string, _ []byte) (err error) {
	high := objectType.UsesHighNativeMemory()
	drawData, _ := newDrawParserRecord(high, client.MonsterDrawData{})
	drawData.Size = uint32(unsafe.Sizeof(client.MonsterDrawData{}))
	defer func() {
		if err != nil {
			legacy.FreeDrawDataByKind_44C650(unsafe.Pointer(drawData), client.DrawDataMonster)
		}
	}()
	for {
		if sectionTag := file.ReadU32(); sectionTag == client.AnimationSectionEndTag {
			break
		}
		animationIndex := file.ReadU8()
		if int(animationIndex) >= len(drawData.Anim) {
			return fmt.Errorf("invalid animation index: %d", int(animationIndex))
		}
		file.SkipString8()
		file.SkipString8()
		animation := &drawData.Anim[animationIndex]
		if err := loadAnimationVector_44BFA0(animation, file, high); err != nil {
			return err
		}
	}
	objectType.DrawFunc = legacy.Get_nox_thing_monster_draw()
	objectType.DrawData = unsafe.Pointer(drawData)
	return nil
}

// applyMonsterFacingDelay_4BC1A9 follows the facing check in GAME.EXE
// 004BC180 at PE32 file offset 0x0BC180. The render-facing index reuses the
// last accepted facing until enough ticks have passed to turn.
func (c *Client) applyMonsterFacingDelay_4BC1A9(drawable *client.Drawable) {
	if noxflags.HasGame(noxflags.GameMapEditor) {
		return
	}
	facing := drawable.UnionMonster()
	if drawable.AnimationDirection == facing.AcceptedDirection {
		return
	}
	switch drawable.AnimationState {
	case uint32(things.MonsterAnimMelee), uint32(things.MonsterAnimRanged), uint32(things.MonsterAnimDefend):
		return
	}
	elapsedFrames := c.Server.Frame() - facing.LastDirectionChangeFrame
	turnDelayFrames := c.Server.TickRate() / monsterTurnDelayDivisor_4BC1E3
	if elapsedFrames < turnDelayFrames {
		drawable.AnimationDirection = facing.AcceptedDirection
		return
	}
	facing.LastDirectionChangeFrame = c.Server.Frame()
	facing.AcceptedDirection = drawable.AnimationDirection
}

// DrawMonster is the Go implementation of GAME.EXE 004BC180.
func (c *Client) DrawMonster(viewport *noxrender.Viewport, drawable *client.Drawable) int {
	drawData := (*client.MonsterDrawData)(drawable.DrawData)
	c.applyMonsterFacingDelay_4BC1A9(drawable)
	animation := &drawData.Anim[drawable.AnimationState]
	if animation.FrameCount == 0 {
		return 1
	}
	drawResult := 1
	if int(drawable.TypeIDVal) != c.Things.IndByID("Ghost") || c.prepareGhostBodyDraw_4BC243(drawable) {
		c.advanceMonsterIdleLook_4BC490(drawable)
		drawResult = c.drawAnimationVector_4BC6B0(viewport, drawable, animation)
		c.r.Data().SetColorization_434600(0)
	}
	var monsterTeam *server.Team
	if teamLink := teamMembershipByNetCode_418C80(int(drawable.NetCode32)); teamLink != nil {
		monsterTeam = c.Server.Teams.ByID(teamLink.ID)
	}
	c.DrawObjectName(viewport, drawable, monsterTeam, "")
	// GAME.EXE 004BC30C proceeds from the body to the ally health bar.
	c.DrawMonsterHP(viewport, drawable)
	if !noxflags.HasGamePlay(noxflags.GameplayUseTeams) && (c.ClientPlayerUnit() == nil || !c.ClientPlayerUnit().TeamPtr().Has()) {
		c.r.Data().SetAlphaEnabled(false)
		return drawResult
	}
	var viewerTeamLink *server.ObjectTeam
	if !noxflags.HasGame(noxflags.GameHost) {
		viewerTeamLink = c.ClientPlayerUnit().TeamPtr()
	} else if hostPlayer := c.Server.Players.ByInd(server.HostPlayerIndex); hostPlayer != nil && hostPlayer.PlayerUnit != nil {
		viewerTeamLink = hostPlayer.PlayerUnit.TeamPtr()
	}
	if viewerTeamLink != nil {
		viewerTeam := c.Server.Teams.ByID(viewerTeamLink.ID)
		drawAllyMarker := viewerTeam != nil && legacy.ClientFriendListed_495A80(drawable.NetCode32) != 0
		if drawAllyMarker && noxflags.HasGame(noxflags.GameModeQuest) && drawable.Class().Has(object.ClassMonster) &&
			drawable.SubClass().AsMonster().Has(object.MonsterShopkeeper) {
			drawAllyMarker = false
		}
		if drawAllyMarker {
			c.drawMonsterAllyMarker_4BC45D(monsterAllyMarkerPosition_4BC428(viewport, drawable), c.Server.Teams.GetTeamColor(viewerTeam))
		}
	}
	c.r.Data().SetAlphaEnabled(false)
	return drawResult
}

// drawMonsterAllyMarker_4BC45D uses the live primitive color if the team
// has no color entry. GAME.EXE 004BC464 only sets it after a valid lookup.
func (c *Client) drawMonsterAllyMarker_4BC45D(center image.Point, teamColor color.Color) {
	data := c.r.Data()
	if teamColor != nil {
		data.SetColor2(teamColor)
	}
	c.r.DrawPointRadPacked(center, 3, data.Color2Packed())
}

// prepareGhostBodyDraw_4BC243 uses the viewer for the range test and the live
// client palette for Infravision. The sprite draw computes the camera fade.
func (c *Client) prepareGhostBodyDraw_4BC243(drawable *client.Drawable) bool {
	viewer := c.ClientPlayerUnit()
	var distanceSquared int32
	if !noxflags.HasGame(noxflags.GameMapEditor) {
		dx := int32(drawable.WorldPosition.X) - int32(viewer.WorldPosition.X)
		dy := int32(drawable.WorldPosition.Y) - int32(viewer.WorldPosition.Y)
		distanceSquared = dx*dx + dy*dy // GAME.EXE 004BC2C8 adds and compares signed DWORDs.
	}
	data := c.r.Data()
	var alpha byte
	if viewer.HasEnchant(server.ENCHANT_INFRAVISION) {
		data.SetColorization_434600(1)
		c.r.SetColorMultAndIntensity(noxcolor.RGBA5551(legacy.ClientHighlightColor_853BAC()))
		alpha = 255 // The game backbuffer is RGB555.
	} else if distanceSquared >= ghostDrawRangeSquared_4BC2CA {
		return false
	}
	data.SetAlphaEnabled(true)
	data.SetAlpha(alpha)
	return true
}

// monsterAllyMarkerPosition_4BC428 subtracts the signed elevation and twice the
// truncated upper bound. GAME.EXE PE32 file offset 0x0BC428.
func monsterAllyMarkerPosition_4BC428(viewport *noxrender.Viewport, drawable *client.Drawable) image.Point {
	pos := viewport.ToScreenPos(drawable.Pos())
	upperBound := server.X87TruncateSignedDWORD419A70(drawable.ZSizeMax)
	pos.Y = int(int32(pos.Y) - int32(drawable.Z()) - 2*upperBound)
	return pos
}

// advanceMonsterIdleLook_4BC490 follows GAME.EXE at PE32 file offset 0x0BC490.
// The current index lives at Drawable +0x134 and the target at +0x12B.
func (c *Client) advanceMonsterIdleLook_4BC490(drawable *client.Drawable) {
	if !drawable.SubClass().AsMonster().Has(object.MonsterLookAround) ||
		drawable.AnimationState != uint32(things.MonsterAnimIdle) || c.Server.Frame()&monsterIdleLookFrameMask_4BC496 != 0 {
		return
	}
	switch drawable.AnimationFrame {
	case monsterIdleLookFirstFrame:
		if roll := c.Server.Rand.Other.Int(0, monsterIdleLookRollMax_4BC523); roll < monsterIdleReturnCutoff_4BC52F {
			drawable.AngleOrIdleState = monsterIdleLookTowardMiddle
			drawable.AnimationFrame++
		}
	case monsterIdleLookMiddleFrame:
		if roll := c.Server.Rand.Other.Int(0, monsterIdleLookRollMax_4BC523); roll < monsterIdleLookFirstCutoff_4BC561 {
			drawable.AngleOrIdleState = monsterIdleLookTowardFirst
			drawable.AnimationFrame--
		} else if roll < monsterIdleLookLastCutoff_4BC57C {
			drawable.AngleOrIdleState = monsterIdleLookTowardLast
			drawable.AnimationFrame++
		}
	case monsterIdleLookLastFrame:
		if roll := c.Server.Rand.Other.Int(0, monsterIdleLookRollMax_4BC523); roll < monsterIdleReturnCutoff_4BC52F {
			drawable.AngleOrIdleState = monsterIdleLookTowardMiddle
			drawable.AnimationFrame--
		}
	default:
		switch drawable.AngleOrIdleState {
		case monsterIdleLookTowardMiddle:
			if drawable.AnimationFrame < monsterIdleLookMiddleFrame {
				drawable.AnimationFrame++
			} else {
				drawable.AnimationFrame--
			}
		case monsterIdleLookTowardFirst:
			drawable.AnimationFrame--
		case monsterIdleLookTowardLast:
			drawable.AnimationFrame++
		default:
			drawable.AnimationFrame = monsterIdleLookMiddleFrame
			drawable.AngleOrIdleState = monsterIdleLookTowardMiddle
		}
	}
}

// DrawMonsterHP checks the drawable's full code from +0x80, as at GAME.EXE
// 004BC30C for monsters and 004B93ED for NPCs.
func (c *Client) DrawMonsterHP(viewport *noxrender.Viewport, drawable *client.Drawable) {
	if legacy.IsAllyHealthTracked_4951F0(int(drawable.NetCode32)) {
		currentHP, maximumHP, poisoned, _ := legacy.ReadAllyHealth_495180(int(drawable.NetCode32))
		drawMonsterHealthBar_4BC080(c.r, viewport, drawable, currentHP, maximumHP, poisoned)
	}
}
