package legacy

import "C"

//export nox_client_setVersion_409AE0
func nox_client_setVersion_409AE0(v uint32) {
	SetClientProtocolVersionInWorld_409AE0(activeGameSettingsWorld(), v)
}
