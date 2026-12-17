package legacy

import (
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

type sparkDrawIdentities struct {
	yellow, red, blue, cyan, green, violet, white, deathBall unsafe.Pointer
}

var DrawLifetimeSparkle func(*client.Drawable, *noxrender.Viewport, noxcolor.RGBA5551, noxcolor.RGBA5551) int

func init() {
	client.RegisterDraw("YellowSparkDraw", sparkDrawIDs.yellow, client.DrawDataNone, nil)
	client.BindDrawGo(sparkDrawIDs.yellow, drawYellowSpark)
	client.RegisterDraw("RedSparkDraw", sparkDrawIDs.red, client.DrawDataNone, nil)
	client.BindDrawGo(sparkDrawIDs.red, drawRedSpark)
	client.RegisterDraw("BlueSparkDraw", sparkDrawIDs.blue, client.DrawDataNone, nil)
	client.BindDrawGo(sparkDrawIDs.blue, drawBlueSpark)
	client.RegisterDraw("CyanSparkDraw", sparkDrawIDs.cyan, client.DrawDataNone, nil)
	client.BindDrawGo(sparkDrawIDs.cyan, drawCyanSpark)
	client.RegisterDraw("GreenSparkDraw", sparkDrawIDs.green, client.DrawDataNone, nil)
	client.BindDrawGo(sparkDrawIDs.green, drawGreenSpark)
	client.RegisterDraw("VioletSparkDraw", sparkDrawIDs.violet, client.DrawDataNone, nil)
	client.BindDrawGo(sparkDrawIDs.violet, drawVioletSpark)
	client.RegisterDraw("WhiteSparkDraw", sparkDrawIDs.white, client.DrawDataNone, nil)
	client.BindDrawGo(sparkDrawIDs.white, drawWhiteSpark)
	client.RegisterDraw("DeathBallSparkDraw", sparkDrawIDs.deathBall, client.DrawDataNone, nil)
	client.BindDrawGo(sparkDrawIDs.deathBall, drawDeathBallSpark)
}

func Get_nox_thing_yellow_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.yellow
}

func drawYellowSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, uint32(legacyWords.effectYellowColor_715090), memmap.Uint32(0x5D4594, yellowSparkGlowColorOffset_7150BC))
}

func Get_nox_thing_red_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.red
}

func drawRedSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, uint32(legacyWords.effectYellowColor_715090), memmap.Uint32(0x5D4594, effectOrangeColorOffset_71508C))
}

func Get_nox_thing_blue_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.blue
}

func drawBlueSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, uint32(legacyWords.effectLightBlueColor_715098), uint32(legacyWords.effectBlueColor_715094))
}

func Get_nox_thing_cyan_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.cyan
}

func drawCyanSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, memmap.Uint32(0x5D4594, effectBrightCyanColorOffset_7150A0), memmap.Uint32(0x5D4594, effectCyanColorOffset_71509C))
}

func Get_nox_thing_green_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.green
}

func drawGreenSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, memmap.Uint32(0x5D4594, effectPaleGreenColorOffset_7150C4), memmap.Uint32(0x5D4594, effectGreenColorOffset_7150C0))
}

func Get_nox_thing_violet_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.violet
}

func drawVioletSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, memmap.Uint32(0x5D4594, effectAmberColorOffset_7150A8), memmap.Uint32(0x5D4594, effectPaleMagentaColorOffset_7150A4))
}

func Get_nox_thing_white_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.white
}

func drawWhiteSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, clientRenderColors.white, uint32(legacyWords.effectLightBlueColor_715098))
}

func Get_nox_thing_death_ball_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.deathBall
}

func drawDeathBallSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, memmap.Uint32(0x5D4594, deathBallSparkCoreColorOffset_7150B8), memmap.Uint32(0x5D4594, deathBallSparkGlowColorOffset_7150B4))
}
