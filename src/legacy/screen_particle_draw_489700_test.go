//go:build !server

package legacy

import (
	"encoding/json"
	"image"
	"image/color"
	"os"
	"slices"
	"testing"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/prand"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

type originalScreenParticleCase struct {
	Particles, Final [][10]uint32
	Viewport         [6]int
	Seed, Capacity   int
	Loop, Change     bool
	Trace            [][6]int64
	Result           int32
	Dirty            int32
	Clip             [4]int32
	LastInk          uint32
	RandomIndex      int
}

type screenParticleReferenceClient struct {
	Client
	game   client.Client
	render *screenParticleTraceRender
}

func (c *screenParticleReferenceClient) Cli() *client.Client { return &c.game }
func (c *screenParticleReferenceClient) R2() Render2         { return c.render }

type screenParticleTraceRender struct {
	Render2
	state *noxrender.RenderData
	trace [][6]int64
	// The stock fixture can change the first particle during its glow call.
	changeTarget *ScreenParticle
}

func (r *screenParticleTraceRender) Data() *noxrender.RenderData { return r.state }

func (r *screenParticleTraceRender) DrawGlow_4B6720(point image.Point, ink color.Color, radius, brightness int) {
	r.trace = append(r.trace, [6]int64{1, int64(point.X), int64(point.Y), int64(radius), int64(brightness), int64(noxcolor.ToRGBA5551Color(ink))})
	if r.changeTarget != nil {
		r.changeTarget.RadiusPixels = 6
		r.changeTarget.CoreColor = 0x7c0003e0
	}
}

func (r *screenParticleTraceRender) DrawPoint(point image.Point, radius int, _ color.Color) {
	r.DrawPointPacked(point, radius, r.state.Color2Packed())
}

func (r *screenParticleTraceRender) DrawPointPacked(point image.Point, radius int, word uint32) {
	r.trace = append(r.trace, [6]int64{2, int64(point.X), int64(point.Y), int64(radius), 0, int64(word)})
}

// Run the stock draw and list callbacks against the packed screen-particle
// records. Their RNG uses the original table and their draw services are traced.
func TestOriginalScreenParticleDraw489700(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_SCREEN_PARTICLE_DRAW")
	if path == "" {
		path = "testdata/screen_particle_draw_489700.json"
	}
	input, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []originalScreenParticleCase
	if err := json.Unmarshal(input, &cases); err != nil || len(cases) == 0 {
		t.Fatalf("unusable original screen particle corpus %s: %v", path, err)
	}
	state, free := noxrender.NewRenderData()
	t.Cleanup(free)
	render := &screenParticleTraceRender{state: state}
	clientState := &screenParticleReferenceClient{game: client.Client{GUI: &gui.GUI{}}, render: render}
	serverState := &sparkSpawnTimingServer{}
	serverState.game.Rand.Other = prand.New(0)
	previousParticles, previousClient, previousServer := *screenParticles, GetClient, GetServer
	clipLeft, clipTop := &legacyWords.viewportClipLeft_975D38, &legacyWords.viewportClipTop_975D34
	clipRight, clipBottom := &legacyWords.viewportClipRight_975D20, &legacyWords.viewportClipBottom_975D44
	oldLeft, oldTop, oldRight, oldBottom := *clipLeft, *clipTop, *clipRight, *clipBottom
	palette := memmap.Slice(0x5D4594, screenParticleBlueCoreOffset_699208)[:40]
	savedPalette := slices.Clone(palette)
	t.Cleanup(func() {
		*screenParticles, GetClient, GetServer = previousParticles, previousClient, previousServer
		*clipLeft, *clipTop, *clipRight, *clipBottom = oldLeft, oldTop, oldRight, oldBottom
		copy(palette, savedPalette)
	})
	GetClient = func() Client { return clientState }
	GetServer = func() Server { return serverState }
	handles.Init()
	t.Cleanup(handles.Release)
	LoadScreenParticlePalette_4313E0()

	var mismatches, events, particles int
	for i, tc := range cases {
		pool := alloc.NewClass("ScreenParticleReference", unsafe.Sizeof(ScreenParticle{}), tc.Capacity)
		screenParticles.pool_699230, screenParticles.head_699234, screenParticles.tail_699238 = pool.UPtr(), nil, nil
		serverState.game.Rand.Other.Reset(tc.Seed)
		clientState.game.GUI.ViewportMarginsDirty_973F78 = 0
		*clipLeft, *clipTop, *clipRight, *clipBottom = 101, 102, 103, 104
		state.SetColor2Packed(0x76651234)
		render.trace = render.trace[:0]
		render.changeTarget = nil
		for _, values := range tc.Particles {
			particle := (*ScreenParticle)(pool.NewObject())
			*particle = ScreenParticle{
				DrawCallback: screenParticleDrawIdentity_489700,
				PaletteIndex: values[0], GlowColor: values[1], CoreColor: values[2],
				VelocityXFixed: values[3], VelocityYFixed: values[4], PositionXFixed: values[5], PositionYFixed: values[6],
				TrailSpawnFlags: values[7], VerticalAccelFixed: values[8],
				RadiusPixels: byte(values[9]), ResizeCountdown: byte(values[9] >> 8),
				ResizeMode: byte(values[9] >> 16), ResizeInterval: byte(values[9] >> 24),
			}
			linkScreenParticle_431680(particle)
		}
		var result int32
		viewport := &noxrender.Viewport{
			Screen: image.Rect(tc.Viewport[0], tc.Viewport[1], tc.Viewport[2], tc.Viewport[3]),
			Size:   image.Pt(tc.Viewport[4], tc.Viewport[5]),
		}
		if tc.Change {
			render.changeTarget = screenParticles.head_699234
		}
		if tc.Loop {
			DrawScreenParticles_431720(viewport)
		} else {
			result = drawScreenParticle_489700(viewport, screenParticles.head_699234)
		}
		var final [][10]uint32
		var previous *ScreenParticle
		for p := screenParticles.head_699234; p != nil; p = p.Next {
			if len(final) >= tc.Capacity || p.Previous != previous || !pool.HasActiveObject(unsafe.Pointer(p)) {
				t.Fatalf("case %d left an invalid screen particle list", i)
			}
			final = append(final, [10]uint32{
				p.PaletteIndex, p.GlowColor, p.CoreColor, p.VelocityXFixed, p.VelocityYFixed,
				p.PositionXFixed, p.PositionYFixed, p.TrailSpawnFlags, p.VerticalAccelFixed,
				uint32(p.RadiusPixels) | uint32(p.ResizeCountdown)<<8 | uint32(p.ResizeMode)<<16 | uint32(p.ResizeInterval)<<24,
			})
			previous = p
		}
		clip := [4]int32{int32(*clipLeft), int32(*clipTop), int32(*clipRight), int32(*clipBottom)}
		if !slices.Equal(render.trace, tc.Trace) || !slices.Equal(final, tc.Final) || result != tc.Result ||
			int32(clientState.game.GUI.ViewportMarginsDirty_973F78) != tc.Dirty || clip != tc.Clip ||
			state.Color2Packed() != tc.LastInk || serverState.game.Rand.Other.Index() != tc.RandomIndex ||
			screenParticles.tail_699238 != previous {
			mismatches++
			if mismatches <= 5 {
				t.Logf("case %d viewport %v got trace %v, records %v, RNG %d, clip %v, ink %#x, result %d; want %v %v %d %v %#x %d",
					i, tc.Viewport, render.trace, final, serverState.game.Rand.Other.Index(), clip, state.Color2Packed(), result,
					tc.Trace, tc.Final, tc.RandomIndex, tc.Clip, tc.LastInk, tc.Result)
			}
		}
		events += len(tc.Trace)
		particles += len(tc.Final)
		pool.Free()
	}
	t.Logf("%d original screen particle calls, %d draw events and %d surviving records, %d mismatches", len(cases), events, particles, mismatches)
	if mismatches != 0 {
		t.Fail()
	}
}
