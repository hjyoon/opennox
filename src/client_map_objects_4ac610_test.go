//go:build !server

package opennox

import (
	"encoding/binary"
	"image"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

const (
	testMapObjectTypeCode = 0x1234
	testMapObjectNetCode  = 0x43fe
)

func runIsolatedClientMapObjectTest(t *testing.T, childEnv string) bool {
	t.Helper()
	// The map stream and table of contents also serve the legacy entry points.
	if os.Getenv(childEnv) == "" {
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(executable, "-test.run=^"+t.Name()+"$")
		cmd.Env = append(os.Environ(), childEnv+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated map object load: %v\n%s", err, out)
		}
		return false
	}
	handles.Init()
	t.Cleanup(handles.Release)
	return true
}

func newClientMapObjectTestClient(t *testing.T, names ...string) *Client {
	t.Helper()
	world := &Server{Server: server.New(nil, console.NewMultiPrinter(), strman.New())}
	t.Cleanup(world.Close)
	front := client.NewClient(nil, nil, world.Server)
	t.Cleanup(front.Close)
	front.Objs.Init(4)
	t.Cleanup(front.Objs.Free)
	loadClientMapObjectTestTypes(t, front, names...)
	t.Cleanup(front.Things.Nox_things_free_44C580_B)
	return &Client{Client: front, srv: world, r: NewNoxRender(front.Render())}
}

func loadClientMapObjectTestTypes(t *testing.T, front *client.Client, names ...string) {
	t.Helper()
	front.Things.Nox_things_free_44C580_B()
	var records []byte
	for _, name := range names {
		records = append(records, byte(len(name)))
		records = append(records, name...)
		records = append(records, 0)
	}
	path := filepath.Join(t.TempDir(), "things.bin")
	if err := os.WriteFile(path, records, 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := binfile.LoadMemFile(path, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Free()
	for _, name := range names {
		if err := front.Things.ReadType(file, nil); err != nil {
			t.Fatal(err)
		}
		typ := front.Things.TypeByID(name)
		typ.ObjClass = object.ClassImmobile
		if name == "PressurePlate" {
			typ.ObjClass |= object.ClassTrigger
		}
	}
}

func testLegacyMapObjectPayload() []byte {
	payload := binary.LittleEndian.AppendUint16(nil, 1) // Object version.
	for _, word := range [...]uint32{testMapObjectNetCode, 0, 72, 98} {
		payload = binary.LittleEndian.AppendUint32(payload, word)
	}
	return payload
}

func testExtendedMapObjectPayload(teamID byte) []byte {
	payload := binary.LittleEndian.AppendUint16(nil, 61)    // Object version.
	payload = binary.LittleEndian.AppendUint16(payload, 61) // Base version.
	for _, word := range [...]uint32{testMapObjectNetCode, 0, math.Float32bits(72), math.Float32bits(98)} {
		payload = binary.LittleEndian.AppendUint32(payload, word)
	}
	payload = append(payload, 1)                           // Extended fields present.
	payload = binary.LittleEndian.AppendUint32(payload, 0) // Flags.
	payload = append(payload, 0, teamID, 0)                // Name length, team ID, inventory count.
	payload = binary.LittleEndian.AppendUint16(payload, 0) // Owned count.
	return binary.LittleEndian.AppendUint32(payload, 0)    // Extended status.
}

func writeClientMapObjectTestMap(t *testing.T, mapThing string, payload []byte) string {
	t.Helper()
	mapPath := filepath.Join(t.TempDir(), "probe.map")
	file, err := cryptfile.OpenFile(mapPath, cryptfile.WriteOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })
	mustWrite := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	beginSection := func(name string) {
		t.Helper()
		mustWrite(file.WriteU8(byte(len(name) + 1)))
		_, err := file.Write(append([]byte(name), 0))
		mustWrite(err)
		mustWrite(file.BeginSection_426C90())
	}
	mustWrite(file.WriteU32(maps.MagicOld))
	mustWrite(file.WriteU32(0))
	mustWrite(file.WriteU32(0))
	beginSection("ObjectTOC")
	mustWrite(file.WriteU16(1)) // Version.
	mustWrite(file.WriteU16(1)) // Type count.
	mustWrite(file.WriteU16(testMapObjectTypeCode))
	mustWrite(file.WriteU8(byte(len(mapThing))))
	_, err = file.Write([]byte(mapThing))
	mustWrite(err)
	mustWrite(file.EndSection_426D40())

	beginSection("ObjectData")
	mustWrite(file.WriteU16(1)) // Version.
	mustWrite(file.WriteU16(testMapObjectTypeCode))
	mustWrite(file.BeginSection_426C90())
	_, err = file.Write(payload)
	mustWrite(err)
	mustWrite(file.EndSection_426D40())
	mustWrite(file.WriteU16(0)) // End of objects.
	mustWrite(file.EndSection_426D40())
	mustWrite(file.WriteU8(0)) // End of sections.
	mustWrite(file.Close())
	return mapPath
}

func TestClientMapObjectsUseReceivingClient_4AC610(t *testing.T) {
	if !runIsolatedClientMapObjectTest(t, "NOX_TEST_MAP_OBJECT_OWNER_CHILD") {
		return
	}
	const mapThing = "MapProbe"
	receiving := newClientMapObjectTestClient(t, mapThing, "Filler")
	other := newClientMapObjectTestClient(t, "Filler", mapThing)
	noxClient, noxServer = other, other.srv
	mapObjectTypeCodes_6896C0 = make([]uint16, receiving.Things.TypesCnt())
	fillerIndex := receiving.Things.IndByID("Filler")
	setMapObjectTypeCode_42C310(fillerIndex, testMapObjectTypeCode)
	mapPath := writeClientMapObjectTestMap(t, mapThing, testLegacyMapObjectPayload())
	wantIndex := receiving.Things.IndByID(mapThing)
	for _, role := range []struct {
		name string
		flag noxflags.GameFlag
	}{
		{"guest", noxflags.GameClient},
		{"local host", noxflags.GameHost | noxflags.GameClient},
	} {
		t.Run(role.name, func(t *testing.T) {
			noxflags.ResetGame()
			noxflags.SetGame(role.flag)
			if role.flag&noxflags.GameHost != 0 {
				receiving.srv.Map.ObjectTypeCodes = make([]uint16, receiving.Things.TypesCnt())
				receiving.srv.Map.ObjectTypeCodes[wantIndex] = testMapObjectTypeCode
				receiving.mapObjectTypeCodes = make([]uint16, receiving.Things.TypesCnt())
				receiving.mapObjectTypeCodes[fillerIndex] = testMapObjectTypeCode
			}
			previous := receiving.Objs.DrawableHead_6D3DC0
			if err := receiving.readClientMapSections_4AC432(mapPath); err != nil {
				t.Fatal(err)
			}
			if got := mapObjectTypeIndexForCode_42C2B0(testMapObjectTypeCode); got != fillerIndex {
				t.Errorf("legacy map code resolves to %d, want %d", got, fillerIndex)
			}
			dr := receiving.Objs.DrawableHead_6D3DC0
			if dr == nil || dr == previous || dr.TypeIDVal != uint32(wantIndex) || dr.WorldPosition != image.Pt(72, 98) || dr.NetCode32 != testMapObjectNetCode {
				t.Errorf("map drawable on receiving client = %v", dr)
			}
			if other.Objs.DrawableHead_6D3DC0 != nil {
				t.Error("map drawable was attached to the unrelated client")
			}
		})
	}
}

func TestClientMapSpecialTypesFollowThingTable_4AC6E0(t *testing.T) {
	if !runIsolatedClientMapObjectTest(t, "NOX_TEST_MAP_OBJECT_TYPE_TABLE_CHILD") {
		return
	}
	initialOrder := []string{"ColorLight", "PressurePlate", "FlagMarker", "Filler"}
	newOrder := []string{"ColorLight", "Filler", "PressurePlate", "FlagMarker"}
	first := newClientMapObjectTestClient(t, initialOrder...)
	second := newClientMapObjectTestClient(t, newOrder...)
	mapObjectTypeCodes_6896C0 = make([]uint16, first.Things.TypesCnt())
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameClient)
	const plateWidth, plateHeight = 83, 94
	plate := binary.LittleEndian.AppendUint32(testLegacyMapObjectPayload(), plateWidth)
	plate = binary.LittleEndian.AppendUint32(plate, plateHeight)
	plateMap := writeClientMapObjectTestMap(t, "PressurePlate", plate)

	markerMap := writeClientMapObjectTestMap(t, "FlagMarker", testExtendedMapObjectPayload(1))

	checkTypes := func(t *testing.T, c *Client) {
		t.Helper()
		noxClient, noxServer = c, c.srv
		if err := c.readClientMapSections_4AC432(plateMap); err != nil {
			t.Fatal(err)
		}
		plate := c.Objs.DrawableHead_6D3DC0
		if plate == nil || plate.TypeIDVal != uint32(c.Things.IndByID("PressurePlate")) {
			t.Fatalf("map pressure plate = %v", plate)
		}
		if got := plate.Shape.Box; got.Width != plateWidth || got.Height != plateHeight {
			t.Errorf("pressure plate dimensions = %g × %g, want %d × %d", got.Width, got.Height, plateWidth, plateHeight)
		}
		if err := c.readClientMapSections_4AC432(markerMap); err != nil {
			t.Fatal(err)
		}
		if marker := c.Objs.DrawableHead_6D3DC0; marker == nil || marker == plate || marker.TypeIDVal != uint32(c.Things.IndByID("FlagMarker")) || marker.TeamVal.ID != 1 {
			t.Fatalf("map flag marker = %v", marker)
		}
		if c.srv.Teams.ByID(1) != nil {
			t.Error("loading a flag marker added it to a team")
		}
	}
	t.Run("first table", func(t *testing.T) { checkTypes(t, first) })
	t.Run("independent table", func(t *testing.T) { checkTypes(t, second) })
	t.Run("reloaded table", func(t *testing.T) {
		first.Objs.Free()
		first.Objs.Init(4)
		loadClientMapObjectTestTypes(t, first.Client, newOrder...)
		checkTypes(t, first)
	})
}
