package legacy

import (
	"encoding/binary"
	"math"
	"runtime"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Observer handling precedes every typed service call. The live gamedata
// value uses the double bits. The observer carries diagnostic raw80 values
// in its explicit input transport.
func suddenDeathNativeServiceDefault40A970(site uint32, arguments []suddenDeathNativeArg40A970) suddenDeathNativeReply40A970 {
	defer func() { runtime.KeepAlive(arguments) }()
	switch site {
	case 0x40A98A, 0x40A9A1:
		var reply suddenDeathNativeReply40A970
		reply.FloatFormat = "f64"
		value := GetServer().S().Balance.Float(arguments[0].String)
		binary.LittleEndian.PutUint64(reply.FloatPayload[:8], math.Float64bits(value))
		return reply
	case 0x40A9BA:
		return suddenDeathNativeReply40A970{Pointer: unsafe.Pointer(GetServer().S().Players.First())}
	case 0x40A9D6:
		playerUnsetNative417530((*server.Player)(arguments[0].Pointer), arguments[1].Word)
		return suddenDeathNativeReply40A970{}
	case 0x40A9DF:
		return suddenDeathNativeReply40A970{Pointer: unsafe.Pointer(GetServer().S().Players.Next((*server.Player)(arguments[0].Pointer)))}
	case 0x40A9F2:
		noxflags.UnsetGame(noxflags.GameFlag(arguments[0].Word))
		return suddenDeathNativeReply40A970{}
	default:
		panic("unknown sudden death service site")
	}
}
