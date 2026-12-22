package legacy

import (
	"image"
	"testing"

	"github.com/opennox/libs/prand"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type travelingOrbTestClient struct {
	Client
	game  client.Client
	orb   client.Drawable
	spawn image.Point
}

func (c *travelingOrbTestClient) Cli() *client.Client { return &c.game }

func (c *travelingOrbTestClient) LoadAndLinkDrawable_45A360(_ int, position image.Point) *client.Drawable {
	c.spawn = position
	return &c.orb
}

type travelingOrbTestServer struct {
	Server
	game server.Server
}

func (s *travelingOrbTestServer) S() *server.Server { return &s.game }

func TestTransientRayOrbSamplesYBeforeX(t *testing.T) {
	gameClient, gameServer := &travelingOrbTestClient{}, &travelingOrbTestServer{}
	// Seed 1 is the cursor after the original fixture's travel-speed roll.
	gameServer.game.Rand.Other = prand.New(1)
	oldClient, oldServer := GetClient, GetServer
	orbType := memmap.PtrUint32(0x5D4594, healOrbTypeOffset_712CA8)
	oldOrbType := *orbType
	t.Cleanup(func() {
		GetClient, GetServer = oldClient, oldServer
		*orbType = oldOrbType
	})
	GetClient = func() Client { return gameClient }
	GetServer = func() Server { return gameServer }
	*orbType = 106

	route := [8]byte{89, 0, 105, 0, 20, 0, 40, 0}
	maybeSpawnRayEndpointOrb_49BF33(healOrbTypeOffset_712CA8, &route, 8)
	if want := image.Pt(39, 52); gameClient.spawn != want {
		t.Fatalf("spawn position = %v, want original %v", gameClient.spawn, want)
	}
	if cursor := gameServer.game.Rand.Other.Index(); cursor != 5 {
		t.Fatalf("cosmetic RNG cursor = %d, want 5", cursor)
	}
}
