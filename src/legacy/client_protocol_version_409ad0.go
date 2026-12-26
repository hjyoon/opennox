package legacy

import "github.com/opennox/opennox/v1/server"

const legacyProtocolVersion = server.GameProtocolVersion

// ClientProtocolVersionInWorld_409AD0 reads the version used by the joining client.
func ClientProtocolVersionInWorld_409AD0(world *server.Server) uint32 {
	return clientGameSettingsState(world).ProtocolVersion_5D532C
}

// SetClientProtocolVersionInWorld_409AE0 stores a changed version before marking settings dirty.
func SetClientProtocolVersionInWorld_409AE0(world *server.Server, version uint32) {
	state := clientGameSettingsState(world)
	if state.ProtocolVersion_5D532C != version {
		state.ProtocolVersion_5D532C = version
		MarkServerSettingsDirtyInWorld_40A670(world)
	}
}
