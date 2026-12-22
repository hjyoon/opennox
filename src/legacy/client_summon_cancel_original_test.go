package legacy

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestCancelSummonEffectOriginal4B7EE0(t *testing.T) {
	var fixture struct {
		GameExeSHA256, Entry, Cancel string
		Rows                         []struct {
			Input struct {
				Name, Edit                 string
				Connected                  bool
				Effect, Blue               uint32
				ResolveEffect, ResolveBlue uint32
				ID                         uint16
				Sprites                    [][2]uint32
			}
			Events                 []string
			Sparks                 []int
			EffectCache, BlueCache uint32
		}
	}
	raw, err := os.ReadFile("testdata/summon_cancel_original_4b7ee0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		fixture.Entry != "0x00492414" || fixture.Cancel != "0x004B7EE0" || len(fixture.Rows) != 8 {
		t.Fatal("unexpected original summon cancel reference")
	}
	for _, ref := range fixture.Rows {
		if !ref.Input.Connected {
			continue // The packet receiver owns the connection gate.
		}
		t.Run(ref.Input.Name, func(t *testing.T) {
			in := ref.Input
			typeCache := memmap.PtrUint32(0x5D4594, summonEffectTypeOffset_715164)
			oldType, oldBlue := *typeCache, worldWordStorage.summonBlueSparkTypeIndex_715160
			t.Cleanup(func() {
				*typeCache, worldWordStorage.summonBlueSparkTypeIndex_715160 = oldType, oldBlue
			})
			*typeCache, worldWordStorage.summonBlueSparkTypeIndex_715160 = in.Effect, in.Blue

			var children [7]*client.Drawable
			childID := make(map[*client.Drawable]int)
			for i := range children {
				children[i] = new(client.Drawable)
				childID[children[i]] = i + 1
			}
			parentID := make(map[*client.Drawable]int)
			parents := make([]*client.Drawable, len(in.Sprites))
			for i, sprite := range in.Sprites {
				d := &client.Drawable{TypeIDVal: sprite[0], WorldPosition: image.Pt(400+i*15, 500+i*13)}
				d.UnionSummon().ID, d.UnionSummon().Child = uint16(sprite[1]), children[i]
				parents[i], parentID[d] = d, i+1
				if i > 0 {
					parents[i-1].NextDrawable = d
				}
			}
			var events []string
			var sparks []int
			CancelClientSummonEffect_4B7EE0(in.ID, SummonCancelHooks4B7EE0{
				TypeID: func(name string) uint32 {
					events = append(events, "type "+name)
					switch name {
					case "SummonEffect":
						return in.ResolveEffect
					case "BlueSpark":
						return in.ResolveBlue
					default:
						t.Fatalf("unexpected effect type %q", name)
						return 0
					}
				},
				First: func() *client.Drawable {
					events = append(events, "first")
					if in.Edit == "first" {
						*typeCache, worldWordStorage.summonBlueSparkTypeIndex_715160 = 89, 83
					}
					if len(parents) == 0 {
						return nil
					}
					return parents[0]
				},
				PointSpark: func(typ uint32, pos image.Point) {
					events = append(events, "sparks")
					sparks = []int{int(typ), 50, 1000, 30, pos.X, pos.Y}
					if in.Edit == "sparks" {
						parents[0].UnionSummon().Child = children[6]
					}
				},
				DeleteChild: func(d *client.Drawable) {
					events = append(events, fmt.Sprintf("free child %d", childID[d]))
				},
				DeleteParent: func(d *client.Drawable) {
					events = append(events, fmt.Sprintf("free parent %d", parentID[d]))
				},
			})
			want := slices.DeleteFunc(slices.Clone(ref.Events), func(event string) bool {
				return event == "connected" || strings.HasPrefix(event, "next ")
			})
			if !slices.Equal(events, want) || !slices.Equal(sparks, ref.Sparks) {
				t.Errorf("service order and burst = %v/%v, want %v/%v", events, sparks, want, ref.Sparks)
			}
			if *typeCache != ref.EffectCache || worldWordStorage.summonBlueSparkTypeIndex_715160 != ref.BlueCache {
				t.Errorf("cached effect/spark type = %d/%d, want %d/%d",
					*typeCache, worldWordStorage.summonBlueSparkTypeIndex_715160, ref.EffectCache, ref.BlueCache)
			}
		})
	}
}
