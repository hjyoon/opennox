package legacy

import (
	"image"
	"testing"

	"github.com/opennox/libs/prand"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/server"
)

type sparkSpawnTimingClient struct {
	Client
	game   client.Client
	sparks []*client.Drawable
}

func (c *sparkSpawnTimingClient) Cli() *client.Client { return &c.game }

func (c *sparkSpawnTimingClient) LoadAndLinkDrawable_45A360(_ int, worldPosition image.Point) *client.Drawable {
	spark := &client.Drawable{WorldPosition: worldPosition}
	c.sparks = append(c.sparks, spark)
	return spark
}

type sparkSpawnTimingServer struct {
	Server
	game server.Server
}

func (s *sparkSpawnTimingServer) S() *server.Server { return &s.game }

func TestLightningSparkSamplesFrameAfterLifetimeRoll(t *testing.T) {
	const initialIndex = 4094
	initialFrame := ^uint32(0) - 2
	clientState, serverState := &sparkSpawnTimingClient{}, &sparkSpawnTimingServer{}
	serverState.game.Rand.Other = prand.New(initialIndex)
	oldClient, oldServer, oldFrame := GetClient, GetServer, gameFrameHook
	t.Cleanup(func() { GetClient, GetServer, gameFrameHook = oldClient, oldServer, oldFrame })
	GetClient = func() Client { return clientState }
	GetServer = func() Server { return serverState }
	gameFrameHook = func() uint32 {
		return initialFrame + uint32((serverState.game.Rand.Other.Index()-initialIndex+4096)%4096)
	}

	// GAME.EXE 00499AE3 samples the lifetime before reading the frame. The
	// first spark consumes the starting distance, angle, speed and lifetime.
	reference := prand.New(initialIndex)
	reference.Int(0, 1)
	reference.Int(0, 255)
	reference.Int(1, 3000)
	lifetime := reference.Int(5, 20)
	wantStart := initialFrame + 4
	wantExpire := wantStart + uint32(lifetime)

	spawnLightningSparks_4999D0(1, &rayPoint{}, &rayPoint{x: 1})
	if len(clientState.sparks) != 1 {
		t.Fatalf("spawned %d sparks, want 1", len(clientState.sparks))
	}
	motion := clientState.sparks[0].UnionSpark()
	if motion.StartFrame != wantStart || motion.ExpireFrame != wantExpire {
		t.Fatalf("start and expiry = %d, %d, want %d, %d", motion.StartFrame, motion.ExpireFrame, wantStart, wantExpire)
	}
}
