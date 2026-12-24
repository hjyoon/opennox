package legacy

import (
	"image"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type reflectiveShieldTestClient struct {
	Client
	core    client.Client
	missing int
	created []int
	freed   []int
}

func (c *reflectiveShieldTestClient) Cli() *client.Client { return &c.core }

func (c *reflectiveShieldTestClient) NewDrawableForThing_45A240(index int) *client.Drawable {
	c.created = append(c.created, index)
	if index == c.missing {
		return nil
	}
	return &client.Drawable{TypeIDVal: uint32(index)}
}

func (c *reflectiveShieldTestClient) FreeDrawable_45A4B0(drawable *client.Drawable) int {
	index := int(drawable.TypeIDVal)
	c.freed = append(c.freed, index)
	return 100 + index
}

func newReflectiveShieldTestClient(t *testing.T) *reflectiveShieldTestClient {
	t.Helper()
	c := new(reflectiveShieldTestClient)
	c.core.Things.Nox_things_free_44C580_B()
	t.Cleanup(c.core.Things.Nox_things_free_44C580_B)
	for _, name := range []string{
		"ReflectiveShieldNW", "ReflectiveShieldN", "ReflectiveShieldNE", "ReflectiveShieldW",
		"ReflectiveShieldE", "ReflectiveShieldSW", "ReflectiveShieldS", "ReflectiveShieldSE",
	} {
		data := append([]byte{byte(len(name))}, name...)
		data = append(data, 0)
		buf, _ := alloc.CloneSlice(data)
		file := binfile.NewMemFile(unsafe.Pointer(&buf[0]), len(buf))
		err := c.core.Things.ReadType(file, nil)
		file.Free()
		if err != nil {
			t.Fatalf("load test type %s: %v", name, err)
		}
	}
	return c
}

func TestReflectiveShieldReleasesPartialLoadInFacingOrder(t *testing.T) {
	previousClient, previousDrawables := GetClient, reflectiveShieldDrawables_6FD950
	previousTick := lastBookRewardInputTick_6FD974
	t.Cleanup(func() {
		GetClient, reflectiveShieldDrawables_6FD950 = previousClient, previousDrawables
		lastBookRewardInputTick_6FD974 = previousTick
	})
	c := newReflectiveShieldTestClient(t)
	c.missing = 4 // West allocation fails after the three northern facings.
	GetClient = func() Client { return c }
	lastBookRewardInputTick_6FD974 = 123
	if result := LoadReflectiveShieldDrawables_499360(); result != 0 || lastBookRewardInputTick_6FD974 != 123 {
		t.Fatalf("partial load returned %d with reward tick %d, want 0 and 123", result, lastBookRewardInputTick_6FD974)
	}
	if want := []int{1, 2, 3, 4, 5, 6, 7, 8}; !slices.Equal(c.created, want) {
		t.Fatalf("allocations = %v, want %v", c.created, want)
	}
	for facing, drawable := range reflectiveShieldDrawables_6FD950 {
		if facing == 3 || facing == 4 {
			if drawable != nil {
				t.Errorf("facing %d should be empty", facing)
			}
			continue
		}
		if drawable == nil || drawable.ObjFlags.Has(object.FlagEnabled) != (facing < 3) {
			t.Errorf("facing %d has drawable %p with unexpected enabled state", facing, drawable)
		}
	}
	if result := releaseReflectiveShieldDrawables_499450(); result != 108 || lastBookRewardInputTick_6FD974 != 0 {
		t.Fatalf("partial release returned %d with reward tick %d, want 108 and 0", result, lastBookRewardInputTick_6FD974)
	}
	if want := []int{1, 2, 3, 5, 6, 7, 8}; !slices.Equal(c.freed, want) {
		t.Fatalf("releases = %v, want %v", c.freed, want)
	}
	for facing, drawable := range reflectiveShieldDrawables_6FD950 {
		if drawable != nil {
			t.Errorf("released facing %d retains %p", facing, drawable)
		}
	}
}

func TestReflectiveShieldPreservesSignedDirectionalOffsets(t *testing.T) {
	previous := reflectiveShieldDrawables_6FD950
	t.Cleanup(func() { reflectiveShieldDrawables_6FD950 = previous })
	shield := &client.Drawable{}
	owner := &client.Drawable{WorldPosition: image.Pt(300, 400)}
	view := &noxrender.Viewport{}
	// Signed coordinate pairs at GAME.EXE 005AE7F0.
	offsets := [...]image.Point{
		{X: -18, Y: -18}, {Y: -18}, {X: 18, Y: -18},
		{X: -18}, {}, {X: 18},
		{X: -18, Y: 18}, {Y: 18}, {X: 18, Y: 18},
	}
	for direction, offset := range offsets {
		if direction == 4 {
			continue
		}
		reflectiveShieldDrawables_6FD950[direction] = shield
		owner.AnimationDirection = byte(direction)
		for _, elevation := range []int16{7, -17, -32768} {
			owner.Elevation = uint16(elevation)
			DrawReflectiveShield_499810(view, owner)
			want := owner.Pos().Add(offset).Add(image.Pt(0, int(elevation)))
			if got := shield.Pos(); got != want {
				t.Errorf("direction %d elevation %d draws shield at %v, want %v", direction, elevation, got, want)
			}
		}
	}
}
