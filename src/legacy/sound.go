package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "game2_audio_native.h"
int sub_4133D0(nox_object_t* a1);
*/
import "C"
import (
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_clientPlaySoundSpecial_452D80
func nox_xxx_clientPlaySoundSpecial_452D80(id, volume C.int) {
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.ID(id), int(volume))
}

func Sub_4133D0(a1 *server.Object) int {
	return int(C.sub_4133D0(asObjectC(a1)))
}

//export nox_xxx_soundPlayerDamageSound_5328B0
func nox_xxx_soundPlayerDamageSound_5328B0(player, source *nox_object_t) int32 {
	return int32(Nox_xxx_soundPlayerDamageSound_5328B0(asObjectS(player), asObjectS(source)))
}

//export nox_xxx_soundDefaultDamageSound_532E20
func nox_xxx_soundDefaultDamageSound_532E20(target, source *nox_object_t) int32 {
	return int32(Nox_xxx_soundDefaultDamageSound_532E20(asObjectS(target), asObjectS(source)))
}
