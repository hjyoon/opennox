package opennox

import (
	"bytes"
	"image"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/netalias"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func highAddressUpdateStreamDrawable494A60(t *testing.T) *client.Drawable {
	t.Helper()
	dr := new(client.Drawable)
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(math.MaxUint32) {
		t.Skipf("allocator returned a low address: %p", dr)
	}
	return dr
}

func updateStreamTestHooks494A60(
	entries *[netalias.Count]netalias.Entry,
	frame uint32,
) updateStreamHooks494A60 {
	return updateStreamHooks494A60{
		frame:             func() uint32 { return frame },
		lookupAlias:       func(ind byte) netalias.Entry { return entries[ind] },
		storeAlias:        func(ind byte, entry netalias.Entry) { entries[ind] = entry },
		sendAlias:         func(byte, netalias.Entry) {},
		placeDrawable:     func(int, uint16, int, int) *client.Drawable { return nil },
		updateCamera:      func(int, int) {},
		updateSpatialCell: func(*client.Drawable) {},
	}
}

func TestClientUpdateStreamResolvesAliasesPerConnection(t *testing.T) {
	activeClient := noxClient
	t.Cleanup(func() { noxClient = activeClient })

	const alias = 0x34
	var connections [2]struct {
		client   *Client
		drawable *client.Drawable
	}
	for i, code := range []uint16{0x1234, 0x2234} {
		world := &Server{Server: server.New(nil, nil, strman.New())}
		t.Cleanup(world.Close)
		world.SetFrame(77)
		world.NetList.Init()
		t.Cleanup(world.NetList.Free)

		view := client.NewClient(nil, nil, world.Server)
		t.Cleanup(view.Close)
		t.Cleanup(view.Render().Part.Free)
		t.Cleanup(func() { alloc.FreePtr(view.Viewport().C()) })
		view.Viewport().CameraShakeY = i
		view.Objs.Init(1)
		t.Cleanup(view.Objs.Free)
		c := &Client{Client: view, srv: world}
		drawable := view.Objs.New()
		drawable.NetCode32 = uint32(code)
		drawable.ObjClass = object.ClassComplex
		view.Objs.DrawableHead_6D3DC0 = drawable
		connections[i].client, connections[i].drawable = c, drawable
		if i == 0 {
			noxClient = c
		}

		typeID := byte(7 + i)
		explicit := []byte{
			byte(netmsg.MSG_UPDATE_STREAM), netalias.NoAlias, byte(code), byte(code >> 8), typeID, 0,
			100, 0, 200, 0, 0, 1,
			0, 0, 0,
		}
		if got := c.handleUpdateStreamPacketNative494A60(server.HostPlayerIndex, explicit); got != len(explicit) {
			t.Fatalf("client %d explicit packet consumed %d bytes, want %d", i+1, got, len(explicit))
		}
		ack := world.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0)
		want := []byte{byte(netmsg.MSG_NEW_ALIAS), alias, byte(code), byte(code >> 8), typeID, 0, 0xff, 0xff, 0xff, 0xff}
		if !bytes.Equal(ack, want) {
			t.Errorf("client %d alias acknowledgement = %x, want %x", i+1, ack, want)
		}
	}

	compressed := []byte{
		byte(netmsg.MSG_UPDATE_STREAM), alias, 105, 0, 205, 0, 0, 1,
		alias, 3, 4, 2,
		0, 0, 0,
	}
	for i, connection := range connections {
		if got := connection.client.handleUpdateStreamPacketNative494A60(server.HostPlayerIndex, compressed); got != len(compressed) {
			t.Errorf("client %d compressed packet consumed %d bytes, want %d", i+1, got, len(compressed))
		}
		if got, want := connection.drawable.WorldPosition, image.Pt(108, 209); got != want {
			t.Errorf("client %d compressed position = %v, want %v", i+1, got, want)
		}
	}
	for i, connection := range connections {
		if got, want := connection.client.Viewport().World.Max, image.Pt(105, 205+i); got != want {
			t.Errorf("client %d camera center = %v, want %v", i+1, got, want)
		}
		if got, want := connection.client.PreviousCameraCenter_69A6F8(), [2]int32{100, 200 + int32(i)}; got != want {
			t.Errorf("client %d previous camera center = %v, want %v", i+1, got, want)
		}
	}
}

func TestHandleUpdateStreamNative494A60PreservesHighAddressPlayer(t *testing.T) {
	const (
		code   = uint16(0x1234)
		typeID = uint16(0x5678)
		frame  = uint32(77)
	)
	entries := new([netalias.Count]netalias.Entry)
	hooks := updateStreamTestHooks494A60(entries, frame)
	dr := highAddressUpdateStreamDrawable494A60(t)
	dr.ObjClass = object.ClassComplex | object.ClassPlayer
	var creates int
	hooks.placeDrawable = func(gotType int, gotCode uint16, x, y int) *client.Drawable {
		creates++
		if gotType != int(typeID) || gotCode != code {
			t.Fatalf("create %d type/code = %#x/%#x, want %#x/%#x", creates, gotType, gotCode, typeID, code)
		}
		wantX, wantY := 1000, 1200
		if creates == 2 {
			wantX, wantY = 1005, 1197
		}
		if x != wantX || y != wantY {
			t.Fatalf("create %d position = (%d,%d), want (%d,%d)", creates, x, y, wantX, wantY)
		}
		dr.WorldPosition.X, dr.WorldPosition.Y = x, y
		return dr
	}
	var cameraX, cameraY int
	hooks.updateCamera = func(x, y int) { cameraX, cameraY = x, y }
	var sent []struct {
		alias byte
		entry netalias.Entry
	}
	hooks.sendAlias = func(alias byte, entry netalias.Entry) {
		sent = append(sent, struct {
			alias byte
			entry netalias.Entry
		}{alias: alias, entry: entry})
	}
	hooks.updateSpatialCell = func(*client.Drawable) { t.Fatal("complex drawable was re-added as simple") }

	packet := []byte{
		byte(netmsg.MSG_UPDATE_STREAM),
		0xff, 0x34, 0x12, 0x78, 0x56,
		0xe8, 0x03, 0xb0, 0x04,
		0xd0, 9, 2,
		0x34, 5, 0xfd, 0xa7, 11, 4,
		0, 0, 0,
	}
	if got := handleUpdateStreamNative494A60(packet, hooks); got != len(packet) {
		t.Fatalf("consumed bytes = %d, want %d", got, len(packet))
	}
	if creates != 2 {
		t.Fatalf("create calls = %d, want 2", creates)
	}
	if cameraX != 1000 || cameraY != 1200 {
		t.Fatalf("camera = (%d,%d), want (1000,1200)", cameraX, cameraY)
	}
	if len(sent) != 1 || sent[0].alias != 0x34 || sent[0].entry != (netalias.Entry{
		Code: code, TypeID: typeID, Deadline: math.MaxUint32,
	}) {
		t.Fatalf("alias notifications = %+v", sent)
	}
	if entries[0x34] != sent[0].entry {
		t.Fatalf("stored alias = %+v, want %+v", entries[0x34], sent[0].entry)
	}
	if dr.WorldPosition.X != 1005 || dr.WorldPosition.Y != 1197 || dr.LastNetworkUpdateFrame != frame ||
		dr.AnimationDirection != 2 || dr.AnimationFrame != 11 || dr.AnimationState != 4 || dr.AnimationStartFrame != frame {
		t.Fatalf("final player drawable = pos %v, tick %d, dir %d, frame %d, anim %d, start %d",
			dr.WorldPosition, dr.LastNetworkUpdateFrame, dr.AnimationDirection, dr.AnimationFrame, dr.AnimationState, dr.AnimationStartFrame)
	}
}

func TestHandleUpdateStreamNative494A60FullComplexRecordWithoutFrame(t *testing.T) {
	entries := new([netalias.Count]netalias.Entry)
	entries[2] = netalias.Entry{Code: 0x2345, TypeID: 0x3456, Deadline: math.MaxUint32}
	hooks := updateStreamTestHooks494A60(entries, 91)
	dr := highAddressUpdateStreamDrawable494A60(t)
	dr.ObjClass = object.ClassComplex
	dr.AnimationFrame = 99
	hooks.placeDrawable = func(typeID int, code uint16, x, y int) *client.Drawable {
		if typeID != 0x3456 || code != 0x2345 || x != 300 || y != 400 {
			t.Fatalf("create = type %#x, code %#x, pos (%d,%d)", typeID, code, x, y)
		}
		dr.WorldPosition.X, dr.WorldPosition.Y = x, y
		return dr
	}

	packet := []byte{
		byte(netmsg.MSG_UPDATE_STREAM),
		1, 100, 0, 200, 0, 0x10, 1,
		0, 2, 0x2c, 0x01, 0x90, 0x01, 0x65,
		0, 0, 0,
	}
	if got := handleUpdateStreamNative494A60(packet, hooks); got != len(packet) {
		t.Fatalf("consumed bytes = %d, want %d", got, len(packet))
	}
	if dr.WorldPosition.X != 300 || dr.WorldPosition.Y != 400 || dr.LastNetworkUpdateFrame != 91 ||
		dr.AnimationDirection != 7 || dr.AnimationFrame != 99 || dr.AnimationState != 5 || dr.AnimationStartFrame != 91 {
		t.Fatalf("complex drawable = pos %v, tick %d, dir %d, frame %d, anim %d, start %d",
			dr.WorldPosition, dr.LastNetworkUpdateFrame, dr.AnimationDirection, dr.AnimationFrame, dr.AnimationState, dr.AnimationStartFrame)
	}
}

func TestHandleUpdateStreamNative494A60SimpleDeltaRecord(t *testing.T) {
	entries := new([netalias.Count]netalias.Entry)
	entries[3] = netalias.Entry{Code: 0x3456, TypeID: 0x4567, Deadline: math.MaxUint32}
	hooks := updateStreamTestHooks494A60(entries, 123)
	dr := highAddressUpdateStreamDrawable494A60(t)
	dr.ObjClass = object.ClassSimple
	hooks.placeDrawable = func(typeID int, code uint16, x, y int) *client.Drawable {
		if typeID != 0x4567 || code != 0x3456 || x != 105 || y != 194 {
			t.Fatalf("create = type %#x, code %#x, pos (%d,%d)", typeID, code, x, y)
		}
		dr.WorldPosition.X, dr.WorldPosition.Y = x, y
		return dr
	}
	var indexed *client.Drawable
	hooks.updateSpatialCell = func(got *client.Drawable) { indexed = got }

	packet := []byte{
		byte(netmsg.MSG_UPDATE_STREAM),
		1, 100, 0, 200, 0, 0x10, 1,
		3, 5, 0xfa,
		0, 0, 0,
	}
	if got := handleUpdateStreamNative494A60(packet, hooks); got != len(packet) {
		t.Fatalf("consumed bytes = %d, want %d", got, len(packet))
	}
	if indexed != dr || dr.LastNetworkUpdateFrame != 123 {
		t.Fatalf("simple drawable index/tick = %p/%d, want %p/123", indexed, dr.LastNetworkUpdateFrame, dr)
	}
}

func TestHandleUpdateStreamNative494A60RejectsTruncatedPackets(t *testing.T) {
	packet := []byte{
		byte(netmsg.MSG_UPDATE_STREAM),
		0xff, 0x34, 0x12, 0x78, 0x56,
		0xe8, 0x03, 0xb0, 0x04,
		0xd0, 9, 2,
		0x34, 5, 0xfd, 0xa7, 11, 4,
		0, 0, 0,
	}
	for n := 0; n < len(packet); n++ {
		entries := new([netalias.Count]netalias.Entry)
		hooks := updateStreamTestHooks494A60(entries, 77)
		dr := &client.Drawable{ObjClass: object.ClassComplex | object.ClassPlayer}
		hooks.placeDrawable = func(_ int, _ uint16, x, y int) *client.Drawable {
			dr.WorldPosition.X, dr.WorldPosition.Y = x, y
			return dr
		}
		if got := handleUpdateStreamNative494A60(packet[:n], hooks); got != 0 {
			t.Fatalf("prefix of %d bytes consumed %d, want 0", n, got)
		}
	}
}

func TestHandleUpdateStreamNative494A60StopsAtInvalidPosition(t *testing.T) {
	entries := new([netalias.Count]netalias.Entry)
	entries[2] = netalias.Entry{Code: 2, TypeID: 3, Deadline: math.MaxUint32}
	hooks := updateStreamTestHooks494A60(entries, 10)
	creates := 0
	hooks.placeDrawable = func(int, uint16, int, int) *client.Drawable { creates++; return &client.Drawable{} }
	packet := []byte{
		byte(netmsg.MSG_UPDATE_STREAM),
		1, 0x70, 0x17, 100, 0, 0x10, 1,
		2, 1, 0,
		0, 0, 0,
	}
	if got := handleUpdateStreamNative494A60(packet, hooks); got != 11 {
		t.Fatalf("consumed bytes = %d, want invalid-record prefix 11", got)
	}
	if creates != 0 {
		t.Fatalf("create calls = %d, want 0", creates)
	}
}

func TestUpdateStreamIdentity494A60UsesMatchExpiryAndFullSentinel(t *testing.T) {
	entries := new([netalias.Count]netalias.Entry)
	hooks := updateStreamTestHooks494A60(entries, 50)
	readExplicitIdentity := func(wireCode, typeID uint16) (byte, bool) {
		t.Helper()
		replyAlias, sent := byte(netalias.NoAlias), false
		hooks.sendAlias = func(alias byte, entry netalias.Entry) {
			replyAlias, sent = alias, true
			if entry != entries[alias] {
				t.Fatalf("acknowledged alias %+v, registered %+v", entry, entries[alias])
			}
		}
		reader := updateStreamReader494A60{
			data: []byte{netalias.NoAlias, byte(wireCode), byte(wireCode >> 8), byte(typeID), byte(typeID >> 8)},
		}
		if code, decodedType, ok := readUpdateStreamIdentity494A60(&reader, hooks, false); !ok || code != wireCode || decodedType != typeID {
			t.Fatalf("explicit identity = %#x/%#x/%t", code, decodedType, ok)
		}
		return replyAlias, sent
	}

	entries[0x34] = netalias.Entry{Code: 0x1234, TypeID: 7, Deadline: 100}
	if ind, ok := readExplicitIdentity(0x1234, 7); !ok || ind != 0x34 {
		t.Fatalf("matching alias = %#x/%v, want 0x34/true", ind, ok)
	}
	if entries[0x34].Deadline != 110 {
		t.Fatalf("matching alias deadline = %d, want 110", entries[0x34].Deadline)
	}

	entries[1] = netalias.Entry{Code: 9, TypeID: 9, Deadline: 49}
	if ind, ok := readExplicitIdentity(0xff00, 8); !ok || ind != 1 {
		t.Fatalf("expired alias = %#x/%v, want 1/true", ind, ok)
	}

	for i := 1; i < 0xff; i++ {
		entries[i] = netalias.Entry{Code: uint16(i + 1), TypeID: 1, Deadline: math.MaxUint32}
	}
	if ind, ok := readExplicitIdentity(1, 2); ok || ind != 0xff {
		t.Fatalf("full alias table = %#x/%v, want 0xff/false", ind, ok)
	}
}

func TestWorldUpdateAlias494C30ReadsLiveDeadlines(t *testing.T) {
	entries := new([netalias.Count]netalias.Entry)
	hooks := updateStreamTestHooks494A60(entries, 0)
	serverFrame := uint32(100)
	hooks.frame = func() uint32 {
		serverFrame++
		return serverFrame
	}
	var acknowledged netalias.Entry
	hooks.sendAlias = func(alias byte, entry netalias.Entry) {
		if alias != 0x34 || entries[alias].Deadline != 162 {
			t.Fatalf("registered alias %#x = %+v", alias, entries[alias])
		}
		acknowledged = entry
	}
	reader := updateStreamReader494A60{data: []byte{netalias.NoAlias, 0x34, 0x12, 7, 0}}
	if _, _, ok := readUpdateStreamIdentity494A60(&reader, hooks, false); !ok {
		t.Fatal("explicit world identity was rejected")
	}
	if acknowledged != (netalias.Entry{Code: 0x1234, TypeID: 7, Deadline: 163}) {
		t.Fatalf("acknowledged alias = %+v", acknowledged)
	}
}
