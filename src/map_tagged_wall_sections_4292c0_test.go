//go:build !server

package opennox

import (
	"bytes"
	"encoding/binary"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func taggedWallTestPayload(version uint16, positions ...image.Point) []byte {
	payload := binary.LittleEndian.AppendUint16(nil, version)
	payload = binary.LittleEndian.AppendUint16(payload, uint16(len(positions)))
	for _, pos := range positions {
		payload = binary.LittleEndian.AppendUint32(payload, uint32(pos.X))
		payload = binary.LittleEndian.AppendUint32(payload, uint32(pos.Y))
	}
	return payload
}

func TestTaggedMapWallsUseLoadingWorld_4292C0(t *testing.T) {
	if !runIsolatedClientMapObjectTest(t, "NOX_TEST_TAGGED_WALL_WORLD_CHILD") {
		return
	}
	windowAt, breakableAt := image.Pt(12, 14), image.Pt(14, 14)
	secondBreakableAt, secretAt := image.Pt(16, 14), image.Pt(18, 14)
	const dwell = 21
	secret := binary.LittleEndian.AppendUint32(taggedWallTestPayload(1, secretAt), dwell)
	secret = append(secret, server.SecretWallFlagDefaultOpen)
	mapPath := writeWallMapTestFile(t,
		wallMapTestSection{"WallMap", testWallGridPayload(7, 12, 14, 0xff)}, // Reset the two replication counters.
		wallMapTestSection{"WindowWalls", taggedWallTestPayload(1, windowAt)},
		wallMapTestSection{"DestructableWalls", taggedWallTestPayload(1, breakableAt, secondBreakableAt)},
		wallMapTestSection{"SecretWalls", secret},
	)
	for _, host := range []bool{false, true} {
		name := "guest"
		if host {
			name = "server"
		}
		t.Run(name, func(t *testing.T) {
			loading, other := newWallMapTestClient(t), newWallMapTestClient(t)
			t.Cleanup(loading.srv.Walls.ClearBreakable)
			t.Cleanup(other.srv.Walls.ClearBreakable)
			t.Cleanup(legacy.ClearSecretWalls_410730)
			for _, c := range []*Client{loading, other} {
				for _, pos := range []image.Point{windowAt, breakableAt, secondBreakableAt, secretAt} {
					if w := c.srv.Walls.CreateAtGrid(pos); w != nil {
						w.Variation = 7
					} else {
						t.Fatalf("create wall at %v", pos)
					}
				}
			}

			noxClient, noxServer = other, other.srv
			loadWallMapForTest(t, loading, mapPath, host)

			window := loading.srv.Walls.GetWallAtGrid(windowAt)
			if !window.WallFlags.Has(wall.FlagWindow) || window.Variation != 0 {
				t.Error("loading world's version-one window did not receive its flag and cleared variation")
			}
			list := loading.srv.Walls.FirstBreakable()
			for i, pos := range []image.Point{secondBreakableAt, breakableAt} {
				w := loading.srv.Walls.GetWallAtGrid(pos)
				if !w.WallFlags.Has(wall.FlagBreakable) || w.ReplicationID != uint16(1-i) || list == nil || list.Wall != w {
					t.Errorf("breakable wall %v is missing from the expected position in the replication list", pos)
				}
				if list != nil {
					list = list.Next()
				}
			}
			if list != nil {
				t.Error("loading world has an extra breakable wall")
			}
			secretTile := loading.srv.Walls.GetWallAtGrid(secretAt)
			node := secretTile.Secret()
			if node == nil || node.Wall != secretTile || node.DwellSeconds != dwell || node.State != server.SecretWallOpen ||
				node.SlideProgress != server.SecretWallFullyOpenProgress || node.OpenStateRecipientMask != ^uint32(0) || secretTile.ReplicationID != 0 {
				t.Error("loading world's secret wall is missing its default-open state or replication ID")
			}
			for _, pos := range []image.Point{windowAt, breakableAt, secondBreakableAt, secretAt} {
				if w := other.srv.Walls.GetWallAtGrid(pos); w.WallFlags != 0 || w.Variation != 7 {
					t.Errorf("tagged wall changed in the unrelated world at %v", pos)
				}
			}
			if other.srv.Walls.FirstBreakable() != nil {
				t.Error("the unrelated world acquired breakable walls")
			}
			if host {
				savedSecret := binary.LittleEndian.AppendUint32(taggedWallTestPayload(2, secretAt), dwell)
				savedSecret = append(savedSecret, server.SecretWallFlagDefaultOpen, server.SecretWallOpen, server.SecretWallFullyOpenProgress)
				savedSecret = binary.LittleEndian.AppendUint32(savedSecret, 0)
				savedSecret = binary.LittleEndian.AppendUint32(savedSecret, ^uint32(0))
				assertTaggedWallSave(t, loading.srv.Server, []wallMapTestSection{
					{"WindowWalls", taggedWallTestPayload(2, windowAt)},
					{"DestructableWalls", taggedWallTestPayload(1, secondBreakableAt, breakableAt)},
					{"SecretWalls", savedSecret},
				})
			}
		})
	}
}

func assertTaggedWallSave(t *testing.T, world *server.Server, fixtures []wallMapTestSection) {
	t.Helper()
	for _, fixture := range fixtures {
		fileName := filepath.Join(t.TempDir(), fixture.name)
		file, err := cryptfile.OpenFile(fileName, cryptfile.WriteOnly, -1)
		if err != nil {
			t.Fatal(err)
		}
		section := mapSectionByName[fixture.name]
		err = section.transfer(file, nil, world)
		closeErr := file.Close()
		if err != nil || closeErr != nil {
			t.Fatalf("save %s: write error %v, close error %v", fixture.name, err, closeErr)
		}
		got, err := os.ReadFile(fileName)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, fixture.payload) {
			t.Errorf("%s saved %x, want %x", fixture.name, got, fixture.payload)
		}
	}
}
