package opennox

import (
	"fmt"
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const (
	monsterHealthBarWidth_4BC133     = 2
	monsterHealthBarMinHeight_4BC0D6 = 30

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
	if int(drawable.TypeIDVal) == c.Things.IndByID("Ghost") {
		var offsetFromViewer image.Point
		if !noxflags.HasGame(noxflags.GameMapEditor) {
			offsetFromViewer = drawable.WorldPosition.Sub(c.ClientPlayerUnit().WorldPosition)
		}
		if c.ClientPlayerUnit() != nil && c.ClientPlayerUnit().HasEnchant(server.ENCHANT_INFRAVISION) {
			c.r.Data().SetColorization_434600(1)
			c.r.SetColorMultAndIntensity(nox_color_green)
			c.r.Data().SetAlphaEnabled(true)
			c.r.Data().SetAlpha(255)
			c.advanceMonsterIdleLook_4BC490(drawable)
			drawResult = c.drawAnimationVector_4BC6B0(viewport, drawable, animation)
			c.r.Data().SetColorization_434600(0)
		} else if offsetFromViewer.X*offsetFromViewer.X+offsetFromViewer.Y*offsetFromViewer.Y < ghostDrawRangeSquared_4BC2CA {
			c.r.Data().SetAlphaEnabled(true)
			c.r.Data().SetAlpha(0)
			c.advanceMonsterIdleLook_4BC490(drawable)
			drawResult = c.drawAnimationVector_4BC6B0(viewport, drawable, animation)
			c.r.Data().SetColorization_434600(0)
		}
	} else {
		c.advanceMonsterIdleLook_4BC490(drawable)
		drawResult = c.drawAnimationVector_4BC6B0(viewport, drawable, animation)
		c.r.Data().SetColorization_434600(0)
	}
	var monsterTeam *server.Team
	if teamLink := teamMembershipByNetCode_418C80(int(drawable.NetCode32)); teamLink != nil {
		monsterTeam = c.Server.Teams.ByID(teamLink.ID)
	}
	c.DrawObjectName(viewport, drawable, monsterTeam, "")
	c.DrawEnchantsTop(viewport, drawable)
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
			markerColor := c.Server.Teams.GetTeamColor(viewerTeam)
			c.r.DrawPointRad(monsterAllyMarkerPosition_4BC428(viewport, drawable), 3, markerColor)
		}
	}
	c.r.Data().SetAlphaEnabled(false)
	return drawResult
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
		c.drawMonsterHealthBar_4BC080(viewport, drawable, currentHP, maximumHP, poisoned)
	}
}

// drawMonsterHealthBar_4BC080 draws the health bar in GAME.EXE at PE32 file
// offset 0x0BC080. Drawable +0x30 stores the horizontal radius, +0x60 and
// +0x64 store the vertical bounds, and +0x68 stores the elevation.
func (c *Client) drawMonsterHealthBar_4BC080(viewport *noxrender.Viewport, drawable *client.Drawable, currentHP, maximumHP int, poisoned bool) {
	if drawable == nil {
		return
	}
	screenOrigin, worldOrigin := viewport.Screen.Min, viewport.World.Min
	worldPosition := drawable.WorldPosition
	radiusOffset := server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(2 * float64(drawable.Shape.Circle.Radius)))
	barLeft := int32(screenOrigin.X) - int32(worldOrigin.X) + int32(worldPosition.X) + radiusOffset
	anchorY := int32(screenOrigin.Y) - int32(worldOrigin.Y) + int32(worldPosition.Y) - int32(int16(drawable.Elevation))
	lowerZ, upperZ := float64(drawable.ZSizeMin), float64(drawable.ZSizeMax)
	height := legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(upperZ, -lowerZ))
	barHeight := max(monsterHealthBarMinHeight_4BC0D6, server.X87TruncateSignedDWORD419A70(height))
	verticalBoundsSum := server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(lowerZ, upperZ)))
	barTop := anchorY - verticalBoundsSum/2 - barHeight/2
	maximum := int32(uint16(maximumHP))
	if maximum == 0 {
		return
	}

	fillHeight := barHeight * int32(uint16(currentHP)) / maximum
	backgroundColor := noxcolor.RGBA5551(legacy.Get_nox_color_black_2650656())
	c.r.Data().SetColor2(backgroundColor)
	c.r.DrawRectFilledOpaque(int(barLeft), int(barTop), monsterHealthBarWidth_4BC133, int(barHeight), backgroundColor)
	fillColor := noxcolor.RGBA5551(memmap.Uint32(0x85B3FC, legacy.DefaultRedColorOffset_85B7A8))
	if poisoned {
		fillColor = noxcolor.RGBA5551(legacy.ClientHighlightColor_853BAC())
	}
	c.r.Data().SetColor2(fillColor)
	c.r.DrawRectFilledOpaque(int(barLeft), int(barTop+barHeight-fillHeight), monsterHealthBarWidth_4BC133, int(fillHeight), fillColor)
}
