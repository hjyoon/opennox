//go:build !server

package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3_1.h"
#include "client__draw__drawrays.h"
#include "client__draw__fx.h"
#include "client__draw__glowdraw.h"
#include "client__gui__guiggovr.h"
void nox_xxx_tileDrawMB_481C20_A(nox_draw_viewport_t* vp, int v3);
void nox_xxx_tileDrawMB_481C20_B(nox_draw_viewport_t* vp, int v78);
void nox_xxx_tileDrawMB_481C20_C_textured(nox_draw_viewport_t* vp, int v72, int v78);
void  nox_xxx_cliLight16_469140(nox_drawable* dr, nox_draw_viewport_t* vp);
void nox_xxx_clientDrawAll_436100_draw_A();
void nox_xxx_clientDrawAll_436100_draw_B();
void nox_xxx_drawAllMB_475810_draw_A(nox_draw_viewport_t* vp);
int nox_xxx_drawAllMB_475810_draw_B(nox_draw_viewport_t* vp);
void nox_xxx_drawAllMB_475810_draw_C(nox_draw_viewport_t* vp, int v36, int v7);
int sub_436F50();
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_clientDrawAll_436100_draw_A() {
	nox_xxx_clientDrawAll_436100_draw_A()
}

func Nox_xxx_drawMinimapAndLines_4738E0() {
	nox_xxx_drawMinimapAndLines_4738E0()
}

func Nox_xxx_clientDrawAll_436100_draw_B() {
	nox_xxx_clientDrawAll_436100_draw_B()
}

func Sub_436F50() {
	sub_436F50()
}

func Sub_437100() {
	sub_437100()
}

func Nox_xxx_drawAllMB_475810_draw_B(vp *noxrender.Viewport) int {
	return int(nox_xxx_drawAllMB_475810_draw_B((*nox_draw_viewport_t)(vp.C())))
}
func Nox_xxx_drawWalls_473C10(vp *noxrender.Viewport, a2 *server.Wall) {
	nox_xxx_drawWalls_473C10((*nox_draw_viewport_t)(vp.C()), a2.C())
}
func Nox_xxx_sprite_4756E0_drawable(dr *client.Drawable) int {
	return int(C.nox_xxx_sprite_4756E0_drawable((*nox_drawable)(dr.C())))
}
func Nox_xxx_sprite_475740_drawable(dr *client.Drawable) int {
	return int(C.nox_xxx_sprite_475740_drawable((*nox_drawable)(dr.C())))
}
func Nox_xxx_sprite_4757A0_drawable(dr *client.Drawable) int {
	return int(C.nox_xxx_sprite_4757A0_drawable((*nox_drawable)(dr.C())))
}
func Sub_4757D0_drawable(dr *client.Drawable) int {
	return int(C.sub_4757D0_drawable((*nox_drawable)(dr.C())))
}
