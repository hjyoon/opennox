package legacy

import (
	"encoding/json"
	"image"
	"os"
	"reflect"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/wall"
	"github.com/opennox/opennox/v1/server"
)

type stagedWallPlacementCall struct {
	Call   string
	Values []int
}

func readStagedWallPlacementFixture(t *testing.T, name string, cases any) {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, cases); err != nil {
		t.Fatal(err)
	}
}

func TestMapgenStagedWallPlacementAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00504330 ran with controlled grid, merge and tile services.
	var cases []struct {
		Name                        string
		Source, Replacement, Target [8]byte
		Delta                       [2]int32
		Existing, Allocate, Merge   bool
		ReplaceAfter                string
		Direction, Variations       byte
		MergeAfterFind              *bool
		VariationAfterQuery         *byte
		Empty, Result               bool
		Calls                       []stagedWallPlacementCall
		After                       [8]byte
	}
	readStagedWallPlacementFixture(t, "mapgen_staged_wall_placement_original.json", &cases)
	if len(cases) != 17 {
		t.Fatalf("original comparison has %d cases, want 17", len(cases))
	}
	newWall := func(fields [8]byte) server.Wall {
		return server.Wall{Direction: fields[0], TileIndex: fields[1], Variation: fields[2],
			SightSegments: fields[3], WallFlags: wall.Flags(fields[4]), GridX: fields[5], GridY: fields[6], Health: fields[7]}
	}
	calls := 0
	for _, test := range cases {
		calls += len(test.Calls)
		t.Run(test.Name, func(t *testing.T) {
			source, replacement, destination := newWall(test.Source), newWall(test.Replacement), newWall(test.Target)
			node := mapStagedWall{Wall: &source}
			head := &node
			if test.Empty {
				head = nil
			}
			merge := uint32(bool2int(test.Merge))
			trace := make([]stagedWallPlacementCall, 0, len(test.Calls))
			record := func(kind string, values ...int) {
				trace = append(trace, stagedWallPlacementCall{kind, values})
				if kind == test.ReplaceAfter {
					node.Wall = &replacement
				}
			}
			services := mapgenStagedWallServices{
				find: func(point image.Point) *server.Wall {
					record("find", point.X, point.Y)
					if test.MergeAfterFind != nil {
						merge = uint32(bool2int(*test.MergeAfterFind))
					}
					if test.Existing {
						return &destination
					}
					return nil
				},
				create: func(point image.Point) *server.Wall {
					record("create", point.X, point.Y)
					if test.Allocate {
						return &destination
					}
					return nil
				},
				mergeDirection: func(existing, incoming byte) byte {
					record("merge", int(existing), int(incoming))
					return test.Direction
				},
				variationCount: func(tile, direction byte) byte {
					record("variations", int(tile), int(direction), 0)
					if test.VariationAfterQuery != nil {
						destination.Variation = *test.VariationAfterQuery
					}
					return test.Variations
				},
			}
			result := mapgenPlaceStagedWalls504330(head, test.Delta[0], test.Delta[1], &merge, services) != 0
			after := [8]byte{destination.Direction, destination.TileIndex, destination.Variation,
				destination.SightSegments, byte(destination.WallFlags), destination.GridX, destination.GridY, destination.Health}
			if result != test.Result || after != test.After || !reflect.DeepEqual(trace, test.Calls) {
				t.Errorf("placement got %t, %v, %v; want %t, %v, %v", result, after, trace, test.Result, test.After, test.Calls)
			}
		})
	}
	if calls != 37 {
		t.Fatalf("original comparison has %d calls, want 37", calls)
	}
}

type stagedWallPlacementAfter struct {
	Flags                     byte
	ReplicationID             uint16
	Attachments               [3]int
	Owners                    [4]int
	SecretList, BreakableList []int
}

func TestMapgenStagedWallSpecialPlacementAgainstGameEXE(t *testing.T) {
	// The original fixture ran the actual secret and breakable list routines.
	var cases []struct {
		Name                                            string
		SourceFlags, DestinationFlags, ReplacementFlags byte
		ReplaceAfter                                    string
		Existing, Allocate, OldFirst, Result            bool
		Calls                                           []stagedWallPlacementCall
		After                                           stagedWallPlacementAfter
	}
	readStagedWallPlacementFixture(t, "mapgen_staged_wall_special_original.json", &cases)
	if len(cases) != 11 {
		t.Fatalf("original comparison has %d special cases, want 11", len(cases))
	}
	calls := 0
	for _, test := range cases {
		calls += len(test.Calls)
		t.Run(test.Name, func(t *testing.T) {
			walls := []*server.Wall{nil, {}, {}, {}}
			secrets := []*server.SecretWall{nil, {}, {}, {}, {}}
			source, replacement, destination := walls[1], walls[2], walls[3]
			for i, flags := range []byte{test.SourceFlags, test.ReplacementFlags, test.DestinationFlags} {
				target := walls[i+1]
				*target = server.Wall{Direction: 2, TileIndex: 4, Variation: 3, GridX: 5, GridY: 8,
					WallFlags: wall.Flags(flags), ReplicationID: uint16(101 + i)}
				secrets[i+1].Wall = target
				if target.WallFlags.Has(wall.FlagSecret) {
					target.AttachSecret(secrets[i+1], target.ReplicationID)
				}
			}
			cell := (**server.SecretWall)(secretWallNativeHeadCell410550())
			previousHead := *cell
			t.Cleanup(func() { *cell = previousHead })
			*cell = secrets[4]
			if destination.WallFlags.Has(wall.FlagSecret) {
				if test.OldFirst {
					secrets[3].Next = *cell
					*cell = secrets[3]
				} else {
					secrets[4].Next = secrets[3]
				}
			}
			node := mapStagedWall{Wall: source}
			trace := make([]stagedWallPlacementCall, 0, len(test.Calls))
			record := func(kind string, values ...int) {
				trace = append(trace, stagedWallPlacementCall{kind, values})
			}
			maybeReplace := func(kind string) {
				if test.ReplaceAfter == kind {
					node.Wall = replacement
				}
			}
			world := &server.Server{}
			t.Cleanup(world.Walls.ClearBreakable)
			t.Cleanup(pushSecretWallNativeObserver410550(&secretWallNativeObserver410550{
				Service: func(site uint32, args []secretWallNativeArg410550) (secretWallNativeReply410550, bool) {
					if site != 0x4107e0 && site != 0x4107f6 {
						return secretWallNativeReply410550{}, false
					}
					record("free-secret", slices.Index(secrets, (*server.SecretWall)(args[0].Pointer)))
					maybeReplace("remove-secret")
					return secretWallNativeReply410550{}, true
				},
			}))
			var merge uint32
			result := mapgenPlaceStagedWalls504330(&node, 23, -46, &merge, mapgenStagedWallServices{
				find: func(point image.Point) *server.Wall {
					record("find", point.X, point.Y)
					if test.Existing {
						return destination
					}
					return nil
				},
				create: func(point image.Point) *server.Wall {
					record("create", point.X, point.Y)
					if test.Allocate {
						return destination
					}
					return nil
				},
				variationCount: func(tile, direction byte) byte {
					record("variations", int(tile), int(direction), 0)
					return 8
				},
				removeSecret: func(secret *server.SecretWall) {
					record("remove-secret", slices.Index(secrets, secret))
					secretWallRemoveNative4107A0(unsafe.Pointer(secret))
				},
				addSecret: func(secret *server.SecretWall) {
					record("add-secret", slices.Index(secrets, secret))
					secretWallBlockNative410760(secret)
					maybeReplace("add-secret")
				},
				addBreakable: func(target *server.Wall) {
					record("add-breakable", -slices.Index(walls, target))
					world.Walls.AddBreakable(target)
					maybeReplace("add-breakable")
				},
			}) != 0
			got := stagedWallPlacementAfter{
				Flags: byte(destination.WallFlags), ReplicationID: destination.ReplicationID,
				SecretList: []int{}, BreakableList: []int{},
			}
			for i, target := range walls[1:] {
				got.Attachments[i] = slices.Index(secrets, (*server.SecretWall)(target.ServerAttachment))
			}
			for i, secret := range secrets[1:] {
				got.Owners[i] = slices.Index(walls, secret.Wall)
			}
			for secret := *cell; secret != nil; secret = secret.Next {
				if len(got.SecretList) >= len(secrets)-1 {
					t.Fatal("invalid secret wall list")
				}
				got.SecretList = append(got.SecretList, slices.Index(secrets, secret))
			}
			for entry := world.Walls.FirstBreakable(); entry != nil; entry = entry.Next() {
				got.BreakableList = append(got.BreakableList, -slices.Index(walls, entry.Wall))
			}

			want, expectedCalls := test.After, slices.Clone(test.Calls)
			for i, call := range expectedCalls {
				switch call.Call {
				case "remove-secret":
					want.Flags &^= byte(wall.FlagSecret)
					want.Attachments[2] = 0
				case "add-secret":
					// Transfer the incoming secret to its live destination.
					id := call.Values[0]
					want.Flags |= byte(wall.FlagSecret)
					want.Owners[id-1] = 3
					want.Attachments[id-1], want.Attachments[2] = 0, id
					want.ReplicationID = uint16(100 + id)
				case "add-breakable":
					// The existing OpenNox registration uses the wall itself.
					expectedCalls[i].Values = []int{-3}
					want.BreakableList = []int{-3}
				}
			}
			if result != test.Result || !reflect.DeepEqual(trace, expectedCalls) || !reflect.DeepEqual(got, want) {
				t.Errorf("special placement got %t, %v, %+v; want %t, %v, %+v", result, trace, got, test.Result, expectedCalls, want)
			}
		})
	}
	if calls != 39 {
		t.Fatalf("original comparison has %d special calls, want 39", calls)
	}
}
