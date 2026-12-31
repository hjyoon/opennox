//go:build !server

package opennox

import (
	"image"
	"math"
	"math/rand"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/legacycrt"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/memmap/nox/blobdata"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestWorldDrawQueueOwnership473A40(t *testing.T) {
	c := new(client.Client)
	// 00473A40 allocates a 64 KiB block for the world queue, but
	// 004756B4 admits only 8192 entries. Go stores the usable capacity.
	for range 2 {
		c.InitDrawableLists()
		if got := [7]int{cap(c.DrawableQueue), cap(c.PreWallDrawables), cap(c.PreFloorDrawables),
			cap(c.OverlayDrawables), cap(c.BackWalls), cap(c.FrontWalls), cap(c.DepthSortedWalls)}; got != [7]int{8192, 512, 512, 512, 256, 256, 256} {
			t.Fatalf("queue capacities = %v", got)
		}
		drawable, wall := new(client.Drawable), new(server.Wall)
		c.DrawableQueue = append(c.DrawableQueue, drawable)
		c.PreWallDrawables = append(c.PreWallDrawables, drawable)
		c.PreFloorDrawables = append(c.PreFloorDrawables, drawable)
		c.OverlayDrawables = append(c.OverlayDrawables, drawable)
		c.BackWalls = append(c.BackWalls, wall)
		c.FrontWalls = append(c.FrontWalls, wall)
		c.AppendDepthSortedWall(wall)
		c.FreeDrawableLists()
		if c.DrawableQueue != nil || c.PreWallDrawables != nil || c.PreFloorDrawables != nil ||
			c.OverlayDrawables != nil || c.BackWalls != nil || c.FrontWalls != nil || c.DepthSortedWalls != nil {
			t.Fatal("draw queue retained a buffer after release")
		}
	}
}

func TestWorldDrawQueueOrder(t *testing.T) {
	if len(memmap.BlobByAddr(0x5D4594).Data) == 0 {
		blobdata.InitData()
	}
	playerSlot := memmap.PtrPtr(0x852978, 8)
	savedPlayer := *playerSlot
	t.Cleanup(func() { *playerSlot = savedPlayer })
	c := &Client{Client: &client.Client{}}
	random := rand.New(rand.NewSource(476160))
	for _, player := range []*client.Drawable{nil, {WorldPosition: image.Pt(120, 64)}} {
		c.setClientPlayerUnit(player)
		for _, count := range []int{0, 1, 12, 13, 200, 1024, 8} {
			c.DrawableQueue = make([]*client.Drawable, count)
			c.DepthSortedWalls = make([]*server.Wall, count)
			for i := range c.DrawableQueue {
				dr := &client.Drawable{
					WorldPosition:    image.Pt(random.Intn(256), random.Intn(16)),
					Elevation:        uint16(int16(random.Intn(9) - 4)),
					AngleOrIdleState: byte(random.Intn(32)),
				}
				if i%3 == 0 {
					dr.ObjClass = object.ClassDoor
				}
				c.DrawableQueue[i] = dr
				c.DepthSortedWalls[i] = &server.Wall{
					Direction: byte(random.Intn(13)),
					GridX:     byte(random.Intn(16)),
					GridY:     byte(random.Intn(6)),
				}
			}
			objects := slices.Clone(c.DrawableQueue)
			walls := slices.Clone(c.DepthSortedWalls)
			legacycrt.Sort_56624F(objects, func(a, b **client.Drawable) int {
				return int(drawableDepthKey_476160(*a, player) - drawableDepthKey_476160(*b, player))
			})
			legacycrt.Sort_56624F(walls, func(a, b **server.Wall) int {
				return int(client.WallDepthForPlayer_476080(*a, player) - client.WallDepthForPlayer_476080(*b, player))
			})
			c.sortWorldDrawQueues_475C0F()
			if !slices.Equal(c.DrawableQueue, objects) || !slices.Equal(c.DepthSortedWalls, walls) {
				t.Fatalf("draw order changed for %d entries, player=%v", count, player != nil)
			}
		}
	}
}

func TestNextSpriteDrawYMatchesPE32_475C54(t *testing.T) {
	if got := nextSpriteDrawY_475C54(nil); got != math.MaxInt32 {
		t.Fatalf("empty queue depth = %d, want %d", got, math.MaxInt32)
	}
	wideY := int64(80) - (1 << 32)
	sprite := &client.Drawable{
		WorldPosition: image.Pt(115, int(wideY)),
		Elevation:     23,
	}
	if got := nextSpriteDrawY_475C54([]*client.Drawable{sprite}); got != 80 {
		t.Fatalf("merge depth = %d, want the original signed Y coordinate 80", got)
	}
}

func TestWorldDrawQueueOriginalTieOrder(t *testing.T) {
	if len(memmap.BlobByAddr(0x5D4594).Data) == 0 {
		blobdata.InitData()
	}
	playerSlot := memmap.PtrPtr(0x852978, 8)
	savedPlayer := *playerSlot
	*playerSlot = nil
	t.Cleanup(func() { *playerSlot = savedPlayer })

	// Both orders come from the original CRT called with 00476160 for
	// drawables and 00476240 for walls. Nine entries exercise its partition.
	for _, tc := range []struct {
		depths []int
		want   []int
	}{
		{[]int{10, 10}, []int{1, 0}},
		{[]int{8, 8, 3, 8, 1, 3, 8, 2, 1}, []int{4, 8, 7, 5, 2, 6, 0, 3, 1}},
		{[]int{20, 20, 20, 16, 22, 16, 20, 20, 10, 19, 18, 18, 25}, []int{8, 5, 3, 11, 10, 9, 7, 1, 0, 2, 6, 4, 12}},
	} {
		c := &Client{Client: &client.Client{}}
		for i, depth := range tc.depths {
			c.DrawableQueue = append(c.DrawableQueue, &client.Drawable{WorldPosition: image.Pt(i, depth)})
			c.DepthSortedWalls = append(c.DepthSortedWalls, &server.Wall{GridX: byte(i), GridY: byte(depth)})
		}
		c.sortWorldDrawQueues_475C0F()
		for i, want := range tc.want {
			if sprite, wall := c.DrawableQueue[i].WorldPosition.X, int(c.DepthSortedWalls[i].GridX); sprite != want || wall != want {
				t.Fatalf("depths %v, slot %d: drawable %d, wall %d, want %d", tc.depths, i, sprite, wall, want)
			}
		}
	}
}

func TestSpriteQueuePredicatesNative4756E0(t *testing.T) {
	static := legacy.Get_nox_thing_static_draw()
	if static == nil {
		t.Fatal("static draw pointer is nil")
	}
	dr := &client.Drawable{DrawFuncPtr: static, ObjFlags: object.Flags(1 | 0x40)}
	if !canQueueBackWallDrawable_4756E0(dr) || canQueueFrontLayerDrawable_475740(dr) {
		t.Fatal("static wall drawable was not assigned exclusively to the back-wall queue")
	}
	dummyDraw := byte(0)
	dr.DrawFuncPtr = unsafe.Pointer(&dummyDraw)
	if canQueueBackWallDrawable_4756E0(dr) || !canQueueFrontLayerDrawable_475740(dr) {
		t.Fatal("non-static front drawable was assigned to the wrong queue")
	}
	dr.ObjFlags = object.Flags(0x4000 | 0x40)
	if !canQueueOverlayDrawable_4757A0(dr) {
		t.Fatal("overlay drawable was not recognized before the world queue")
	}
	dr.ObjFlags = 0
	if !canQueueWorldDrawable_4757D0(dr) {
		t.Fatal("ordinary drawable was not assigned to the world queue")
	}
	dr.ObjFlags = object.Flags(0x1000)
	if canQueueBackWallDrawable_4756E0(dr) || canQueueFrontLayerDrawable_475740(dr) || canQueueOverlayDrawable_4757A0(dr) || canQueueWorldDrawable_4757D0(dr) {
		t.Fatal("hidden drawable entered a render queue")
	}
}

func TestWorldSpriteQueueLimitsMatchGAMEEXE_475560(t *testing.T) {
	if len(memmap.BlobByAddr(0x5D4594).Data) == 0 {
		blobdata.InitData()
	}
	playerSlot := memmap.PtrPtr(0x852978, 8)
	previousPlayer := *playerSlot
	t.Cleanup(func() { *playerSlot = previousPlayer })
	static := legacy.Get_nox_thing_static_draw()
	animate := legacy.Get_nox_thing_animate_draw()

	for _, tc := range []struct {
		name     string
		limit    int
		flags    object.Flags
		callback unsafe.Pointer
		queue    func(*client.Client) *[]*client.Drawable
	}{
		{"pre-floor", 512, object.FlagBelow | object.FlagAirborne | object.FlagNoCollide, static, func(c *client.Client) *[]*client.Drawable { return &c.PreFloorDrawables }},
		{"pre-wall", 512, object.FlagBelow | object.FlagAirborne | object.FlagNoCollide, animate, func(c *client.Client) *[]*client.Drawable { return &c.PreWallDrawables }},
		{"overlay", 512, object.FlagAirborne | object.FlagNoCollide, animate, func(c *client.Client) *[]*client.Drawable { return &c.OverlayDrawables }},
		{"world", 8192, 0, animate, func(c *client.Client) *[]*client.Drawable { return &c.DrawableQueue }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &Client{Client: &client.Client{}}
			queue := tc.queue(c.Client)
			*queue = make([]*client.Drawable, tc.limit-1)

			accepted := client.Drawable{ObjFlags: tc.flags, DrawFuncPtr: tc.callback, FadingFromSight: 1}
			rejected := accepted
			c.setClientPlayerUnit(&accepted)
			c.queueWorldDrawable_475560(&accepted)
			c.setClientPlayerUnit(&rejected)
			c.queueWorldDrawable_475560(&rejected)
			if len(*queue) != tc.limit || (*queue)[tc.limit-1] != &accepted {
				t.Fatalf("queue contains %d sprites, want the first %d in order", len(*queue), tc.limit)
			}
			total := len(c.PreFloorDrawables) + len(c.PreWallDrawables) + len(c.OverlayDrawables) + len(c.DrawableQueue)
			if total != tc.limit {
				t.Fatal("sprite moved to another queue after its own queue filled")
			}
			if tc.flags == 0 && (rejected.PreviouslyVisible != 1 || rejected.FadingFromSight != 0) {
				t.Fatal("the full world queue skipped updating the sprite's sight state")
			}
		})
	}
}

func TestWorldWallQueueLimitsMatchGAMEEXE_475B3D(t *testing.T) {
	const limit = 256
	c := &Client{Client: &client.Client{}}
	c.BackWalls = make([]*server.Wall, limit-1)
	c.FrontWalls = make([]*server.Wall, limit-1)
	c.DepthSortedWalls = make([]*server.Wall, limit-1)

	wallDefinition := new(server.WallDef)
	back := &server.Wall{GridX: 9}
	front := &server.Wall{GridX: 11, WallFlags: wall.FlagFront}
	depth := &server.Wall{GridX: 13}
	c.queueWorldWall_475B3D(back, wallDefinition)
	c.queueWorldWall_475B3D(&server.Wall{GridX: 15}, wallDefinition)
	c.queueWorldWall_475B3D(front, wallDefinition)
	c.queueWorldWall_475B3D(&server.Wall{GridX: 17, WallFlags: wall.FlagFront}, wallDefinition)
	c.AppendDepthSortedWall(depth)
	c.AppendDepthSortedWall(&server.Wall{GridX: 19})

	for _, tc := range []struct {
		name string
		got  []*server.Wall
		last *server.Wall
	}{
		{"back", c.BackWalls, back},
		{"front", c.FrontWalls, front},
		{"depth-sorted", c.DepthSortedWalls, depth},
	} {
		if len(tc.got) != limit || tc.got[limit-1] != tc.last {
			t.Errorf("%s queue contains %d walls, want the first %d in order", tc.name, len(tc.got), limit)
		}
	}
}

func TestWorldWallQueuesUseFixedDefinitions_475B3D(t *testing.T) {
	world := &Server{Server: server.New(nil, console.NewMultiPrinter(), strman.New())}
	t.Cleanup(world.Server.Close)
	if world.Walls.InitHigh() == 0 {
		t.Fatal("cannot initialize the wall grid")
	}
	t.Cleanup(world.Walls.Free)
	const front = wall.FlagFront
	// GAME.EXE 00475B3D–00475BA5 with no registered definitions. Each pair
	// contains the back and front queue counts before or after checking the wall.
	for _, sample := range []struct {
		name       string
		index      byte
		definition uint32
		wall       wall.Flags
		before     [2]int
		after      [2]int
	}{
		{"back entry", 0, 0, 0, [2]int{0, 0}, [2]int{1, 0}},
		{"front entry at limit", 79, 0, front, [2]int{0, 255}, [2]int{0, 256}},
		{"depth-sorted back wall", 2, 4, 0, [2]int{8, 9}, [2]int{8, 9}},
		{"depth-sorted front wall", 79, 4, front, [2]int{8, 9}, [2]int{8, 9}},
		{"blocking and depth-sorted wall", 17, 5, front, [2]int{1, 2}, [2]int{1, 2}},
		{"full back queue", 2, 1, 0, [2]int{256, 0}, [2]int{256, 0}},
		{"full front queue", 17, 1, front, [2]int{0, 256}, [2]int{0, 256}},
		{"blocking regular wall", 79, 1, 0, [2]int{255, 256}, [2]int{256, 256}},
		// An index outside the original table must not enter either queue.
		{"invalid definition", server.WallDefinitionSlotCount, 0, front, [2]int{0, 0}, [2]int{0, 0}},
	} {
		t.Run(sample.name, func(t *testing.T) {
			world.Walls.Reset()
			grid := image.Pt(14, 14)
			cell := world.Walls.CreateAtGrid(grid)
			if cell == nil {
				t.Fatal("cannot create the test wall")
			}
			cell.TileIndex, cell.WallFlags = sample.index, sample.wall
			if definition := world.Walls.DefinitionSlot_410D40(int(sample.index)); definition != nil {
				definition.Flags = sample.definition
			}
			c := &Client{Client: &client.Client{}, srv: world}
			c.BackWalls = make([]*server.Wall, sample.before[0])
			c.FrontWalls = make([]*server.Wall, sample.before[1])
			c.queueWorldWalls_475AD3(&noxrender.Viewport{}, grid.X, grid.Y)
			if got := [2]int{len(c.BackWalls), len(c.FrontWalls)}; got != sample.after {
				t.Fatalf("back and front queue counts = %v, want %v", got, sample.after)
			}
			for i, queue := range [2][]*server.Wall{c.BackWalls, c.FrontWalls} {
				if len(queue) > sample.before[i] && queue[len(queue)-1] != cell {
					t.Fatalf("queue %d ends with a different wall", i)
				}
			}
		})
	}
}

func TestWallSpriteIgnoresDefinitionOutsideFixedTable(t *testing.T) {
	if len(memmap.BlobByAddr(0x5D4594).Data) == 0 {
		blobdata.InitData()
	}
	world := &Server{Server: server.New(nil, console.NewMultiPrinter(), strman.New())}
	t.Cleanup(world.Server.Close)
	oldServer := legacy.GetServer
	legacy.GetServer = func() legacy.Server { return world }
	t.Cleanup(func() { legacy.GetServer = oldServer })
	clip := memmap.PtrUint32(0x587000, legacy.WallAndDoorSightClippingOffset_59ABA8)
	oldClip := *clip
	*clip = 0
	t.Cleanup(func() { *clip = oldClip })
	translucent := legacy.Get_nox_client_translucentFrontWalls_805844_ptr()
	oldTranslucent := *translucent
	*translucent = 1
	t.Cleanup(func() { *translucent = oldTranslucent })

	cell := &server.Wall{
		TileIndex:     server.WallDefinitionSlotCount,
		WallFlags:     server.WallFlagDrawThisPass | wall.FlagFront | wall.FlagWindow,
		SightSegments: 9,
	}
	legacy.DrawWallSprite_473C10(&noxrender.Viewport{}, cell)
	if cell.WallFlags != wall.FlagWindow || cell.SightSegments != 0 || cell.Explored != 0 {
		t.Fatalf("invalid wall flags, segments, explored = %#x, %d, %d", cell.WallFlags, cell.SightSegments, cell.Explored)
	}
}

func TestFrontWallPassClearsVisibilityWhenHidden_475E52(t *testing.T) {
	previous := drawFrontWalls_59ABAC
	t.Cleanup(func() { drawFrontWalls_59ABAC = previous })
	viewport := new(noxrender.Viewport)
	for _, enabled := range []bool{false, true} {
		cell := &server.Wall{SightSegments: 9, WallFlags: wall.FlagFront | wall.FlagWindow, Explored: 1}
		c := &Client{Client: &client.Client{}}
		c.FrontWalls = append(c.FrontWalls, cell)
		drawFrontWalls_59ABAC = enabled
		c.drawOrClearFrontWalls_475E52(viewport)

		wantFlags, wantSegments := wall.FlagWindow, byte(0)
		if enabled {
			// The ordinary wall draw skips a wall with no draw-this-pass flag.
			wantFlags, wantSegments = wantFlags|wall.FlagFront, 9
		}
		if cell.WallFlags != wantFlags || cell.SightSegments != wantSegments || cell.Explored != 1 || len(c.FrontWalls) != 0 {
			t.Errorf("front walls enabled=%v left flags=%#x segments=%d explored=%d queued=%d", enabled,
				cell.WallFlags, cell.SightSegments, cell.Explored, len(c.FrontWalls))
		}
	}
}

func TestGroundCrownWorldDraw(t *testing.T) {
	if len(memmap.BlobByAddr(0x5D4594).Data) == 0 {
		blobdata.InitData()
	}
	const crownType = uint32(242)
	cache := memmap.PtrUint32(0x5D4594, 1096448)
	savedType := *cache
	t.Cleanup(func() { *cache = savedType })
	*cache = crownType

	for _, tc := range []struct {
		name     string
		teams    bool
		carriers []bool
		crown    bool
		wantDraw bool
	}{
		{"no teams, no players", false, nil, true, true},
		{"no teams, no carrier", false, []bool{false}, true, true},
		{"no teams, carrier", false, []bool{true}, true, false},
		{"no teams, second player carries", false, []bool{false, true}, true, false},
		{"no teams, ordinary item", false, []bool{true}, false, true},
		{"teams, no players", true, nil, true, true},
		{"teams, no carrier", true, []bool{false}, true, true},
		{"teams, carrier", true, []bool{true}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			world := server.New(nil, console.NewMultiPrinter(), strman.New())
			t.Cleanup(world.Close)
			if tc.teams {
				world.Teams.Create(server.TeamID(server.TeamRed))
				world.Teams.Create(server.TeamID(server.TeamBlue))
			}
			world.SetFrame(17)
			cl := &Client{Client: &client.Client{}, srv: &Server{Server: world}}
			for i := len(tc.carriers) - 1; i >= 0; i-- {
				player := &client.Drawable{ObjClass: object.ClassPlayer}
				if tc.carriers[i] {
					player.Buffs = 1 << server.ENCHANT_CROWN
				}
				cl.Objs.LinkPlayerDrawable_459ED0(player)
			}
			item := &client.Drawable{TypeIDVal: crownType}
			if !tc.crown {
				item.TypeIDVal++
			}
			cl.DrawableQueue = []*client.Drawable{item}

			cl.mergeWorldDrawQueues_475BFB(&noxrender.Viewport{})
			// The world draw pass records its frame after processing the drawable.
			if drew := item.LastVisibleDrawFrame == world.Frame(); drew != tc.wantDraw {
				t.Fatalf("ground item drawn = %t, want %t", drew, tc.wantDraw)
			}
		})
	}
}

func TestDepthSortedSpriteVisibilityAndFrame_475CC9(t *testing.T) {
	const frame = uint32(4)
	const previousDraw = uint32(17)
	world := server.New(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(world.Close)
	world.SetFrame(frame)
	cl := &Client{Client: &client.Client{}, srv: &Server{Server: world}}
	previousClient := noxClient
	noxClient = cl
	t.Cleanup(func() { noxClient = previousClient })
	playerSlot := memmap.PtrPtr(0x852978, 8)
	previousPlayer := *playerSlot
	t.Cleanup(func() { *playerSlot = previousPlayer })

	for _, tc := range []struct {
		name      string
		class     object.Class
		age       uint32
		animation uint32
		local     bool
		fading    uint32
		hidden    uint32
		wantDraw  bool
	}{
		{name: "stale scenery", age: 100, wantDraw: true},
		{name: "remote player at wrapped frame limit", class: object.ClassPlayer, age: 5, wantDraw: true},
		{name: "stale remote player", class: object.ClassPlayer, age: 6},
		{name: "stale local player", class: object.ClassPlayer, age: 6, local: true, wantDraw: true},
		{name: "stale living monster", class: object.ClassMonster, age: 6},
		{name: "stale dying monster", class: object.ClassMonster, age: 6, animation: uint32(things.MonsterAnimDie), wantDraw: true},
		{name: "stale dead monster", class: object.ClassMonster, age: 6, animation: uint32(things.MonsterAnimDead), wantDraw: true},
		{name: "animation comparison uses all 32 bits", class: object.ClassMonster, age: 6, animation: 256 + uint32(things.MonsterAnimDie)},
		{name: "fading sprite", fading: 1, wantDraw: true},
		{name: "hidden by server sprite", hidden: 1, wantDraw: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sprite := &client.Drawable{
				ObjClass:               tc.class,
				AnimationState:         tc.animation,
				LastNetworkUpdateFrame: frame - tc.age,
				OnVisibleSightBoundary: 1,
				LastVisibleDrawFrame:   previousDraw,
				FadingFromSight:        tc.fading,
				HiddenByServer:         tc.hidden,
			}
			cl.setClientPlayerUnit(nil)
			if tc.local {
				cl.setClientPlayerUnit(sprite)
			}
			cl.DrawableQueue = append(cl.DrawableQueue, sprite)
			cl.mergeWorldDrawQueues_475BFB(&noxrender.Viewport{})
			if drew := sprite.OnVisibleSightBoundary == 0; drew != tc.wantDraw {
				t.Fatalf("sprite drawn = %t, want %t", drew, tc.wantDraw)
			}
			wantFrame := previousDraw
			if tc.wantDraw && tc.fading == 0 && tc.hidden == 0 {
				wantFrame = frame
			}
			if sprite.LastVisibleDrawFrame != wantFrame || len(cl.DrawableQueue) != 0 {
				t.Fatalf("visible frame = %d (want %d), remaining sprites = %d", sprite.LastVisibleDrawFrame, wantFrame, len(cl.DrawableQueue))
			}
		})
	}
}
