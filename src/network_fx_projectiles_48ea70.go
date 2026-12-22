package opennox

import (
	"encoding/binary"
	"image"
	"math"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

type sentryRayFXState48EA70 struct {
	From image.Point
	To   image.Point
}

type sentryRayFXHooks48EA70 struct {
	connected func() bool
	queueRay  func(from, to image.Point)
	random    func(min, max int) int
	playerPos func() (image.Point, bool)
	playSound func(sound.ID, int)
	paused    func() bool
	typeID    func() int
	spawn     func(typ int, pos image.Point) *client.Drawable
	frame     func() uint32
	activate  func(*client.Drawable)
}

func decodeSentryRayFXState48EA70(data []byte) (sentryRayFXState48EA70, bool) {
	if len(data) < 9 {
		return sentryRayFXState48EA70{}, false
	}
	return sentryRayFXState48EA70{
		From: readProjectileFXPoint(data[1:5]),
		To:   readProjectileFXPoint(data[5:9]),
	}, true
}

func readProjectileFXPoint(data []byte) image.Point {
	return image.Pt(int(binary.LittleEndian.Uint16(data[:2])), int(binary.LittleEndian.Uint16(data[2:4])))
}

func readSignedProjectileFXPoint(data []byte) image.Point {
	return image.Pt(int(int16(binary.LittleEndian.Uint16(data[:2]))), int(int16(binary.LittleEndian.Uint16(data[2:4]))))
}

func sentryRayDistance_492254(delta image.Point) int {
	dx, dy := int64(delta.X), int64(delta.Y)
	return int(math.Sqrt(float64(dx*dx + dy*dy)))
}

type projectileImpactSparkSpec struct {
	minSpeed, maxSpeed int
	elevation          uint16
	verticalJitter     int
}

// initializeProjectileImpactSpark_492355 follows the Sentry and Ricochet
// writes. GAME.EXE 00492390 and 004927CD roll the lifetime before reading the frame.
func initializeProjectileImpactSpark_492355(drawable *client.Drawable, position image.Point, spec projectileImpactSparkSpec,
	random func(min, max int) int, frame func() uint32,
) {
	effect := drawable.UnionSpark()
	effect.PositionXFixed12 = uint32(position.X) << 12
	effect.PositionYFixed12 = uint32(position.Y) << 12
	drawable.AngleOrIdleState = byte(random(0, 255))
	effect.Speed = uint32(random(spec.minSpeed, spec.maxSpeed))
	setSparkFrames_4996A5(effect, 5, 20, random, frame)
	drawable.Elevation = spec.elevation
	drawable.VerticalSpeed = int8(random(-spec.verticalJitter, spec.verticalJitter))
}

// handleSentryRayFXNative48EA70 enters GAME.EXE's Sentry arm at 004921F3.
func handleSentryRayFXNative48EA70(data []byte, hooks sentryRayFXHooks48EA70) int {
	if len(data) < 9 {
		return -1
	}
	if !hooks.connected() {
		return 9
	}

	state, _ := decodeSentryRayFXState48EA70(data)
	hooks.queueRay(state.From, state.To)
	if hooks.random(0, 100) < 25 {
		if player, ok := hooks.playerPos(); ok {
			target := readProjectileFXPoint(data[5:9])
			distance := sentryRayDistance_492254(target.Sub(player))
			if distance < 600 {
				hooks.playSound(sound.SoundSentryRayHitWall, 100*(600-distance)/600)
			}
		}
	}
	if hooks.paused() {
		return 9
	}

	state, _ = decodeSentryRayFXState48EA70(data)
	delta := state.To.Sub(state.From)
	distance := sentryRayDistance_492254(delta)
	if distance == 0 {
		distance = 1
	}
	pos := image.Pt(
		state.To.X-4*delta.X/distance,
		state.To.Y-4*delta.Y/distance,
	)
	dr := hooks.spawn(hooks.typeID(), pos)
	if dr == nil {
		return 9
	}
	initializeProjectileImpactSpark_492355(dr, pos, projectileImpactSparkSpec{
		minSpeed: 1, maxSpeed: 1500, elevation: 22, verticalJitter: 4,
	}, hooks.random, hooks.frame)
	hooks.activate(dr)
	return 9
}

type ricochetFXHooks48EA70 struct {
	connected func() bool
	lookup    func(string) int
	spawn     func(typ int, pos image.Point) *client.Drawable
	random    func(min, max int) int
	frame     func() uint32
	activate  func(*client.Drawable)
}

func decodeRicochetFXPosition48EA70(data []byte) (image.Point, bool) {
	if len(data) < 5 {
		return image.Point{}, false
	}
	return readSignedProjectileFXPoint(data[1:5]), true
}

// handleRicochetFXNative48EA70 follows the original loop at 00492749.
func handleRicochetFXNative48EA70(data []byte, cachedType *int, hooks ricochetFXHooks48EA70) int {
	if len(data) < 5 {
		return -1
	}
	if !hooks.connected() {
		return 5
	}
	resolvePointSpriteFXTypeNative48EA70(cachedType, "BlueSpark", hooks.lookup)
	for range 5 {
		pos, _ := decodeRicochetFXPosition48EA70(data)
		dr := hooks.spawn(*cachedType, pos)
		if dr == nil {
			continue
		}
		initializeProjectileImpactSpark_492355(dr, dr.WorldPosition, projectileImpactSparkSpec{
			minSpeed: 1333, maxSpeed: 4000, elevation: 20, verticalJitter: 5,
		}, hooks.random, hooks.frame)
		hooks.activate(dr)
	}
	return 5
}

type greenBoltFXHooks48EA70 struct {
	connected func() bool
	lookup    func(string) int
	spawn     func(typ int, pos image.Point) *client.Drawable
}

// handleGreenBoltFXNative48EA70 follows GAME.EXE 0049200C. It uses the
// packet's current endpoints for creation and reads the packed effect after it.
func handleGreenBoltFXNative48EA70(data []byte, cachedType *int, hooks greenBoltFXHooks48EA70) int {
	if len(data) < 11 {
		return -1
	}
	resolvePointSpriteFXTypeNative48EA70(cachedType, "GreenZap", hooks.lookup)
	if !hooks.connected() {
		return 11
	}
	from, to := readProjectileFXPoint(data[1:5]), readProjectileFXPoint(data[5:9])
	if dr := hooks.spawn(*cachedType, durationRayMidpoint_49C2AE(from, to)); dr != nil {
		dr.SetGreenZapPayload_492074((*[10]byte)(data[1:]))
	}
	return 11
}

func (c *Client) handleSentryRayFXPacketNative48EA70(data []byte) int {
	return handleSentryRayFXNative48EA70(data, sentryRayFXHooks48EA70{
		connected: nox_client_isConnected,
		queueRay:  legacy.AddSentryRay4C5020,
		random:    c.srv.Rand.Other.Int,
		playerPos: func() (image.Point, bool) {
			player := c.ClientPlayerUnit()
			if player == nil {
				return image.Point{}, false
			}
			return player.WorldPosition, true
		},
		playSound: clientPlaySoundSpecial,
		paused:    isGamePaused_413A50,
		typeID:    legacy.ClientVioletSparkType_6F9830,
		spawn:     c.LoadAndLinkDrawable_45A360,
		frame:     c.srv.Frame,
		activate:  c.Objs.LinkEvictableDrawable_45A110,
	})
}

func (c *Client) handleRicochetFXPacketNative48EA70(data []byte) int {
	return handleRicochetFXNative48EA70(data, &c.ricochetSparkType_6F9870, ricochetFXHooks48EA70{
		connected: nox_client_isConnected,
		lookup:    c.Things.IndByID,
		spawn:     c.LoadAndLinkDrawable_45A360,
		random:    c.srv.Rand.Other.Int,
		frame:     c.srv.Frame,
		activate:  c.Objs.LinkEvictableDrawable_45A110,
	})
}

func (c *Client) handleGreenBoltFXPacketNative48EA70(data []byte) int {
	return handleGreenBoltFXNative48EA70(data, &c.greenBoltType_6F9860, greenBoltFXHooks48EA70{
		connected: nox_client_isConnected,
		lookup:    c.Things.IndByID,
		spawn:     c.LoadAndLinkDrawable_45A360,
	})
}
