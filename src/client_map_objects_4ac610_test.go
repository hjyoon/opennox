//go:build !server

package opennox

import (
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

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

func TestClientMapObjectsUseReceivingClient_4AC610(t *testing.T) {
	// The map stream and table of contents also serve the legacy entry points.
	const childEnv = "NOX_TEST_MAP_OBJECT_OWNER_CHILD"
	if os.Getenv(childEnv) == "" {
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(executable, "-test.run=^TestClientMapObjectsUseReceivingClient_4AC610$")
		cmd.Env = append(os.Environ(), childEnv+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated map object load: %v\n%s", err, out)
		}
		return
	}

	handles.Init()
	t.Cleanup(handles.Release)
	const mapThing, typeCode, netCode = "MapProbe", 0x1234, 0x43fe
	makeClient := func(names ...string) *Client {
		world := &Server{Server: server.New(nil, nil, strman.New())}
		t.Cleanup(world.Close)
		front := client.NewClient(nil, nil, world.Server)
		t.Cleanup(front.Close)
		front.Objs.Init(4)
		t.Cleanup(front.Objs.Free)
		front.Things.Nox_things_free_44C580_B()
		t.Cleanup(front.Things.Nox_things_free_44C580_B)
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
		for range names {
			if err := front.Things.ReadType(file, nil); err != nil {
				t.Fatal(err)
			}
		}
		front.Things.TypeByID(mapThing).ObjClass = object.ClassImmobile
		return &Client{Client: front, srv: world, r: NewNoxRender(front.Render())}
	}
	receiving, other := makeClient(mapThing, "Filler"), makeClient("Filler", mapThing)
	noxClient, noxServer = other, other.srv
	mapObjectTypeCodes_6896C0 = make([]uint16, receiving.Things.TypesCnt())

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
	mustWrite(file.WriteU16(typeCode))
	mustWrite(file.WriteU8(byte(len(mapThing))))
	_, err = file.Write([]byte(mapThing))
	mustWrite(err)
	mustWrite(file.EndSection_426D40())

	beginSection("ObjectData")
	mustWrite(file.WriteU16(1)) // Version.
	mustWrite(file.WriteU16(typeCode))
	mustWrite(file.BeginSection_426C90())
	mustWrite(file.WriteU16(1)) // Object version.
	mustWrite(file.WriteU32(netCode))
	mustWrite(file.WriteU32(0)) // Flags.
	mustWrite(file.WriteU32(72))
	mustWrite(file.WriteU32(98))
	mustWrite(file.EndSection_426D40())
	mustWrite(file.WriteU16(0)) // End of objects.
	mustWrite(file.EndSection_426D40())
	mustWrite(file.WriteU8(0)) // End of sections.
	mustWrite(file.Close())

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
			// The second pass acts as a host with the type code already loaded.
			previous := receiving.Objs.DrawableHead_6D3DC0
			if err := receiving.readClientMapSections_4AC432(mapPath); err != nil {
				t.Fatal(err)
			}
			if got := mapObjectTypeIndexForCode_42C2B0(typeCode); got != wantIndex {
				t.Errorf("map code resolves to %d, want %d", got, wantIndex)
			}
			dr := receiving.Objs.DrawableHead_6D3DC0
			if dr == nil || dr == previous || dr.TypeIDVal != uint32(wantIndex) || dr.WorldPosition != image.Pt(72, 98) || dr.NetCode32 != netCode {
				t.Errorf("map drawable on receiving client = %v", dr)
			}
			if other.Objs.DrawableHead_6D3DC0 != nil {
				t.Error("map drawable was attached to the unrelated client")
			}
		})
	}
}
