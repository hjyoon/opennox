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
	client.RegisterDraw("YellowSparkDraw", sparkDrawIDs.yellow, 0, nil)
	client.BindDrawGo(sparkDrawIDs.yellow, drawYellowSpark)
	client.RegisterDraw("RedSparkDraw", sparkDrawIDs.red, 0, nil)
	client.BindDrawGo(sparkDrawIDs.red, drawRedSpark)
	client.RegisterDraw("BlueSparkDraw", sparkDrawIDs.blue, 0, nil)
	client.BindDrawGo(sparkDrawIDs.blue, drawBlueSpark)
	client.RegisterDraw("CyanSparkDraw", sparkDrawIDs.cyan, 0, nil)
	client.BindDrawGo(sparkDrawIDs.cyan, drawCyanSpark)
	client.RegisterDraw("GreenSparkDraw", sparkDrawIDs.green, 0, nil)
	client.BindDrawGo(sparkDrawIDs.green, drawGreenSpark)
	client.RegisterDraw("VioletSparkDraw", sparkDrawIDs.violet, 0, nil)
	client.BindDrawGo(sparkDrawIDs.violet, drawVioletSpark)
	client.RegisterDraw("WhiteSparkDraw", sparkDrawIDs.white, 0, nil)
	client.BindDrawGo(sparkDrawIDs.white, drawWhiteSpark)
	client.RegisterDraw("DeathBallSparkDraw", sparkDrawIDs.deathBall, 0, nil)
	client.BindDrawGo(sparkDrawIDs.deathBall, drawDeathBallSpark)
}

func Get_nox_thing_yellow_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.yellow
}

func drawYellowSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, uint32(legacyWords.dword_5d4594_1313532), memmap.Uint32(0x5D4594, 1313576))
}

func Get_nox_thing_red_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.red
}

func drawRedSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, uint32(legacyWords.dword_5d4594_1313532), memmap.Uint32(0x5D4594, 1313528))
}

func Get_nox_thing_blue_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.blue
}

func drawBlueSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, uint32(legacyWords.dword_5d4594_1313540), uint32(legacyWords.dword_5d4594_1313536))
}

func Get_nox_thing_cyan_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.cyan
}

func drawCyanSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, memmap.Uint32(0x5D4594, 1313548), memmap.Uint32(0x5D4594, 1313544))
}

func Get_nox_thing_green_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.green
}

func drawGreenSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, memmap.Uint32(0x5D4594, 1313584), memmap.Uint32(0x5D4594, 1313580))
}

func Get_nox_thing_violet_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.violet
}

func drawVioletSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, memmap.Uint32(0x5D4594, 1313556), memmap.Uint32(0x5D4594, 1313552))
}

func Get_nox_thing_white_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.white
}

func drawWhiteSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, clientRenderColors.white, uint32(legacyWords.dword_5d4594_1313540))
}

func Get_nox_thing_death_ball_spark_draw() unsafe.Pointer {
	return sparkDrawIDs.deathBall
}

func drawDeathBallSpark(vp *noxrender.Viewport, d *client.Drawable) int32 {
	return drawMovingSpark(vp, d, memmap.Uint32(0x5D4594, 1313572), memmap.Uint32(0x5D4594, 1313568))
}
