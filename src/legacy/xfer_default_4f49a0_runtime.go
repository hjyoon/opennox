package legacy

import (
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_XFerDefaultNative4F49A0(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return defaultXfer4F49A0(object, mapObjectTransferRuntimeDeps(cf, transferMapObjectInventory))
}
