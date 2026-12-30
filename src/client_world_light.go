//go:build !server

package opennox

import (
	"image"
	"math"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func (c *Client) updateVisibleLightGrid_468F80(vp *noxrender.Viewport) {
	c.tiles.lightGridOriginX_85B7C8 = alignLightGridAxis_468F91(int32(vp.World.Min.X))
	c.tiles.lightGridOriginY_85B7CC = alignLightGridAxis_468F91(int32(vp.World.Min.Y))
	legacy.SetLightGridOriginX_85B7C8(c.tiles.lightGridOriginX_85B7C8)
	legacy.SetLightGridOriginY_85B7CC(c.tiles.lightGridOriginY_85B7CC)
	if noxflags.HasEngine(noxflags.EngineNoSoftLights) {
		c.tiles.resetLightGrid(noxrender.RGB{R: 255 << 16, G: 255 << 16, B: 255 << 16})
		return
	}
	cl := c.r.Data().GetLightColor()
	if legacy.PauseFXActive_57AF20() != 0 {
		cl = noxrender.RGB{R: 50, G: 50, B: 50}
	}
	// GAME.EXE 0046908F shifts each ambient channel in its DWORD register.
	c.tiles.resetLightGrid(noxrender.RGB{
		R: int(int32(cl.R) << 16),
		G: int(int32(cl.G) << 16),
		B: int(int32(cl.B) << 16),
	})
	rect := visibleLightSearchBounds_4690FB(vp)
	c.Objs.ForEachDrawableInRect_49AB00(rect, c.addDrawableLight_469140)
}

// alignLightGridAxis_468F91 preserves the signed DWORD rounding and wrapping
// used for X at 00468F91 and Y at 00468FBE.
func alignLightGridAxis_468F91(viewOrigin int32) int {
	const alignment = 2 * common.GridStep
	const bias = 11
	return int(alignment*((viewOrigin+bias)/alignment-1) - bias)
}

// visibleLightSearchBounds_4690FB pads the original viewport in DWORDs.
// Preserve the start and end fields when an addition wraps.
func visibleLightSearchBounds_4690FB(vp *noxrender.Viewport) image.Rectangle {
	const padding = 100
	x, y := int32(vp.World.Min.X), int32(vp.World.Min.Y)
	return image.Rectangle{
		Min: image.Pt(int(x-padding), int(y-padding)),
		Max: image.Pt(int(x+int32(vp.Size.X)+padding), int(y+int32(vp.Size.Y)+padding)),
	}
}

const (
	// GAME.EXE has identical read-only settings for cone and radial lights.
	lightMaxIntensity_5A9BE4  = 0x1f0000 // Radial: 005A9BF0.
	lightDistanceScale_5A9BE8 = 961      // Radial: 005A9BF4.
	lightBias_5A9BEC          = 0x40000  // Radial: 005A9BF8.

	minimumDrawableLightIntensityOffset_5ACD58 = 0x5ACD58 - 0x587000
)

func (c *Client) applyDrawableLightOverrides_45A840(dr *client.Drawable) bool {
	if dr.HasEnchant(server.ENCHANT_INVULNERABLE) {
		dr.SetLightColor(128, 128, 255)
		dr.SetLightIntensity(300.0)
		return true
	} else if dr.HasEnchant(server.ENCHANT_LIGHT) || dr == c.ClientPlayerUnit() && legacy.ClientItemEnchantments_467430()&legacy.ClientItemLightEnchantment != 0 {
		dr.SetLightColor(255, 255, 255)
		dr.SetLightIntensity(200.0)
		return true
	} else if !dr.Class().Has(object.ClassMonster) || dr.Class().Has(object.ClassLight) {
		return false
	} else if dr.AnimationState == uint32(things.MonsterAnimDead) {
		dr.SetLightIntensity(0.0)
		return true
	}
	dr.SetLightColor(255, 255, 255)
	monsterSize := dr.SubClass().AsMonster()
	if monsterSize.Has(object.MonsterSmall) {
		dr.SetLightIntensity(25.0)
	} else if monsterSize.Has(object.MonsterMedium) {
		dr.SetLightIntensity(35.0)
	} else if monsterSize.Has(object.MonsterLarge) {
		dr.SetLightIntensity(45.0)
	}
	return true
}

func (c *Client) addDrawableLight_469140(dr *client.Drawable) {
	if !(c.applyDrawableLightOverrides_45A840(dr) || dr.Class().Has(object.ClassLight) &&
		dr.Flags().Has(object.FlagEnabled) && int32(dr.LightRadius) > 0 && dr.Flags().Has(object.FlagActive)) {
		return
	}
	if !(legacy.PauseFXActive_57AF20() == 0 || dr == c.ClientPlayerUnit() || dr.DrawFuncPtr == legacy.Get_nox_thing_glow_orb_draw()) {
		return
	}
	// The map stores raw DWORDs. GAME.EXE 0046917B and 00469213 compare
	// radius and 16.16 intensity as signed values.
	intensityFixed := int32(dr.LightIntensityFixed16)
	radius := int(int32(dr.LightRadius))
	if dr.Flags().Has(object.FlagFlicker) {
		maximumFlicker := int(intensityFixed >> 18)
		if maximumFlicker == -1 {
			return // A zero divisor at GAME.EXE 00416022 would fault.
		}
		intensityFixed += int32(c.srv.Rand.Other.Int(0, maximumFlicker)) << 16
		// GAME.EXE 004691ED stores this radius argument in binary32 toward zero.
		radius = client.LightRadius_484C60(legacycrt.Float32TowardZero(float64(intensityFixed) / 0x10000))
	}
	if intensityFixed <= drawableLightCutoffFixed16_4691FA() {
		return
	}
	position := dr.Pos()
	gridOffset := image.Pt(
		int(int32(position.X)-int32(c.tiles.lightGridOriginX_85B7C8)),
		int(int32(position.Y)-int32(c.tiles.lightGridOriginY_85B7CC)),
	)
	if dr.LightDirectionMode == client.DrawableLightRadialMode {
		c.accumulateRadialLight_469265(dr, gridOffset, radius, uint32(intensityFixed))
		return
	}
	c.accumulateDirectionalLight_469421(dr, gridOffset, radius, uint32(intensityFixed))
}

// drawableLightCutoffFixed16_4691FA reads the live minimum before converting
// it to a signed 16.16 intensity. Keep the minimum of one for a raw value
// outside that range, so a fractional intensity cannot reach the divisor.
func drawableLightCutoffFixed16_4691FA() int32 {
	minimum := memmap.Float32(0x587000, minimumDrawableLightIntensityOffset_5ACD58)
	return max(legacycrt.TruncateSignedDWORD(minimum*0x10000), 0x10000)
}

// accumulateRadialLight_469265 shades grid cells inside the light's radius.
// GAME.EXE PE32 file offset 0x069265.
func (c *Client) accumulateRadialLight_469265(dr *client.Drawable, gridOffset image.Point, radius int, intensity uint32) {
	biasedIntensity := min(intensity, lightMaxIntensity_5A9BE4) + lightBias_5A9BEC
	centerX, centerY, radius32 := int32(gridOffset.X), int32(gridOffset.Y), int32(radius)
	// GAME.EXE divides the lower bounds signed and the upper bounds unsigned.
	minColumn := max(0, int((centerX-radius32)/common.GridStep))
	maxColumn := min(lightGridW-1, int(uint32(centerX+radius32)/common.GridStep))
	minRow := max(0, int((centerY-radius32)/common.GridStep))
	maxRow := min(lightGridH-1, int(uint32(centerY+radius32)/common.GridStep))
	// GAME.EXE 00469361 compares the low DWORDs of the squared distances.
	radiusSquared := uint32(radius32 * radius32)
	wholeIntensity := intensity >> 16
	intensitySquared := wholeIntensity * wholeIntensity
	for row := minRow; row <= maxRow; row++ {
		dy := centerY - int32(common.GridStep*row)
		for column := minColumn; column <= maxColumn; column++ {
			dx := centerX - int32(common.GridStep*column)
			distanceSquared := uint32(dx*dx + dy*dy)
			if distanceSquared > radiusSquared {
				continue
			}
			if contribution, ok := lightCellIntensity_46936A(distanceSquared, intensitySquared, biasedIntensity); ok {
				c.accumulateLightCell_4695E0(column, row, dr.LightColor, contribution, dr.SubtractLight != 0)
			}
		}
	}
}

// accumulateDirectionalLight_469421 rasterizes the cone's two halves in order.
// GAME.EXE PE32 file offset 0x069421.
func (c *Client) accumulateDirectionalLight_469421(dr *client.Drawable, gridOffset image.Point, radius int, intensity uint32) {
	// The PE32 shift keeps the low DWORD before the signed division by GridStep.
	coneOrigin := image.Pt(
		int((int32(gridOffset.X)<<16)/common.GridStep),
		int((int32(gridOffset.Y)<<16)/common.GridStep),
	)
	radiusFixed := int((int32(radius) << 16) / common.GridStep)
	axisEnd := coneOrigin.Add(coneLightVector(radiusFixed, dr.LightDir))
	firstEdgeEnd := coneOrigin.Add(coneLightVector(radiusFixed, dr.LightDir+dr.LightPenumbra))
	// GAME.EXE 00469520 subtracts the penumbra angle for the opposite edge.
	secondEdgeEnd := coneOrigin.Add(coneLightVector(radiusFixed, dr.LightDir-dr.LightPenumbra))
	c.rasterizeLightTriangle_4696B0(coneOrigin, firstEdgeEnd, axisEnd, gridOffset, intensity, dr.LightColor)
	c.rasterizeLightTriangle_4696B0(coneOrigin, axisEnd, secondEdgeEnd, gridOffset, intensity, dr.LightColor)
}

func coneLightVector(radiusFixed int, angle uint16) image.Point {
	// GAME.EXE 004C1C60 multiplies signed fixed-point operands.
	cosine := noxrender.FixedSine_85E3E0(int((angle + 0x4000) >> 4))
	sine := noxrender.FixedSine_85E3E0(int(angle >> 4))
	return image.Pt(
		mulFixed16_4C1C60(radiusFixed, int(cosine)<<4),
		mulFixed16_4C1C60(radiusFixed, int(sine)<<4),
	)
}

func mulFixed16_4C1C60(lhs, rhs int) int {
	product := int64(int32(lhs)) * int64(int32(rhs))
	return int(int32(product >> 16))
}

func (c *Client) accumulateLightCell_4695E0(column, row int, lightColor noxrender.RGB, intensity int, subtract bool) {
	signedIntensity := intensity
	if subtract {
		signedIntensity = -intensity
	}
	redDelta := mulFixed16_4C1C60(signedIntensity, lightColor.R) << 8
	greenDelta := mulFixed16_4C1C60(signedIntensity, lightColor.G) << 8
	blueDelta := mulFixed16_4C1C60(signedIntensity, lightColor.B) << 8

	cell := &c.tiles.lightGrid_853BC0[column][row]

	// GAME.EXE 00469650 adds the channel deltas as signed DWORDs before clipping.
	*cell = noxrender.RGB{
		R: min(max(int(int32(redDelta+cell.R)), 0), 0xFF0000),
		G: min(max(int(int32(greenDelta+cell.G)), 0), 0xFF0000),
		B: min(max(int(int32(blueDelta+cell.B)), 0), 0xFF0000),
	}
	c.tiles.dirtyLightCols[column] = true
}

func (c *Client) rasterizeLightTriangle_4696B0(vertexA, vertexB, vertexC, lightOrigin image.Point, intensity uint32, lightColor noxrender.RGB) {
	var otherEnd, topVertex, firstEnd image.Point
	if vertexA.Y > vertexB.Y {
		if vertexB.Y <= vertexC.Y {
			topVertex = vertexB
			firstEnd = vertexC
			otherEnd = vertexA
		} else {
			topVertex = vertexC
			firstEnd = vertexA
			otherEnd = vertexB
		}
	} else {
		if vertexA.Y <= vertexC.Y {
			topVertex = vertexA
			firstEnd = vertexB
			otherEnd = vertexC
		} else {
			topVertex = vertexC
			firstEnd = vertexA
			otherEnd = vertexB
		}
	}
	var closingEdge, otherSide, firstSide [lightGridH + 2]int
	rasterizeLightEdge_484DC0(topVertex, firstEnd, firstSide[:])
	rasterizeLightEdge_484DC0(topVertex, otherEnd, otherSide[:])
	c.shadeLightTriangleRows_4697C0(firstSide[:], otherSide[:], lightOrigin, intensity, lightColor)
	if firstEnd.Y < otherEnd.Y {
		rasterizeLightEdge_484DC0(firstEnd, otherEnd, closingEdge[:])
		c.shadeLightTriangleRows_4697C0(closingEdge[:], otherSide[:], lightOrigin, intensity, lightColor)
	} else if firstEnd.Y > otherEnd.Y {
		rasterizeLightEdge_484DC0(otherEnd, firstEnd, closingEdge[:])
		c.shadeLightTriangleRows_4697C0(firstSide[:], closingEdge[:], lightOrigin, intensity, lightColor)
	}
}

func (c *Client) shadeLightTriangleRows_4697C0(firstEdge, secondEdge []int, lightOrigin image.Point, intensity uint32, lightColor noxrender.RGB) {
	firstRow := max(firstEdge[0], secondEdge[0])
	rowLimit := min(firstEdge[0]+firstEdge[1], secondEdge[0]+secondEdge[1])
	if rowLimit-firstRow <= 1 {
		return
	}
	biasedIntensity := min(intensity, lightMaxIntensity_5A9BE4) + lightBias_5A9BEC
	wholeIntensity := intensity >> 16
	intensitySquared := wholeIntensity * wholeIntensity
	dy := common.GridStep*firstRow - lightOrigin.Y
	for row := firstRow; row < rowLimit; row++ {
		rightColumn := secondEdge[row+2]
		leftColumn := firstEdge[row+2]
		dx := common.GridStep*leftColumn - lightOrigin.X
		dySquared := dy * dy
		for column := leftColumn; column < rightColumn; column++ {
			distanceSquared := uint32(dySquared + dx*dx)
			if contribution, ok := lightCellIntensity_46936A(distanceSquared, intensitySquared, biasedIntensity); ok {
				c.accumulateLightCell_4695E0(column, row, lightColor, contribution, false)
			}
			dx += common.GridStep
		}
		dy += common.GridStep
	}
}

// lightCellIntensity_46936A starts with the radial distance scaling at
// 0046936A. The cone uses the same scale at 0046988C. Both divide the
// scaled DWORD distance unsigned before the signed 16.16 division.
func lightCellIntensity_46936A(distanceSquared, intensitySquared, biasedIntensity uint32) (int, bool) {
	scaledDistance := 66 * distanceSquared * lightDistanceScale_5A9BE8
	falloff := int32(scaledDistance/intensitySquared + 0x10000)
	attenuated := uint32(divFixed16_4C1C70(int32(biasedIntensity), falloff))
	if attenuated <= lightBias_5A9BEC { // GAME.EXE uses JA after the signed division.
		return 0, false
	}
	return int(int32((attenuated - lightBias_5A9BEC) << 3)), true
}

func rasterizeLightEdge_484DC0(start, end image.Point, scanlines []int) {
	scanlines[0] = (start.Y + 0x8000) >> 16
	scanlines[1] = ((end.Y + 0x8000) >> 16) - scanlines[0] + 1
	if scanlines[1] <= 0 {
		return
	}
	xStep := (end.X - start.X) / scanlines[1]
	rowLimit := scanlines[0] + scanlines[1]
	if int(scanlines[0]) < 0 {
		scanlines[0] = 0
		scanlines[1] = rowLimit
	}
	// The last row and column are needed to interpolate light at the grid edge.
	if rowLimit > lightGridH-1 {
		scanlines[1] += lightGridH - 1 - rowLimit
		rowLimit = lightGridH - 1
	}
	firstRow := scanlines[0]
	if firstRow >= rowLimit {
		return
	}
	xFixed := start.X + 0x8000
	crossings := scanlines[firstRow+2:]
	for rowsLeft := rowLimit - firstRow; rowsLeft != 0; rowsLeft-- {
		crossings[0] = min(max(xFixed>>16, 0), lightGridW-2)
		xFixed += xStep
		crossings = crossings[1:]
	}
}

func divFixed16_4C1C70(numerator, denominator int32) int32 {
	if denominator == 0 {
		return 0
	}
	quotient := (int64(numerator) << 16) / int64(denominator)
	if quotient < math.MinInt32 || quotient > math.MaxInt32 {
		// Keep the cell unchanged if the original IDIV would fault.
		return 0
	}
	return int32(quotient)
}
