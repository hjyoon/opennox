package opennox

import (
	"bytes"
	"slices"
	"sync"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var mapTransitionTestFlagDropOnce sync.Once
var mapTransitionTestFlagDropIdentity byte

func TestMapTransitionDispatchesTheOutgoingPlayersFlagDrop(t *testing.T) {
	const name = "MapTransitionTestFlagDrop"
	mapTransitionTestFlagDropOnce.Do(func() {
		// Stop at the first drop so the fixture exercises the transition entry
		// without having to load a replacement map.
		server.RegisterObjectDrop(name, unsafe.Pointer(&mapTransitionTestFlagDropIdentity),
			func(owner, _ *server.Object, _ *types.Pointf) int32 { panic(owner) })
	})
	handler, _ := server.ObjectDropHandler(name)
	newWorld := func(netCode uint32) (*Server, *server.Object) {
		t.Helper()
		core := server.New(nil, nil, strman.New())
		t.Cleanup(core.Close)
		if core.Walls.Init() == 0 {
			t.Fatal("could not initialize walls")
		}
		t.Cleanup(core.Walls.Free)
		host := &Server{Server: core}
		core.ExtServer = host
		owner := &server.Object{ObjClass: object.ClassPlayer, NetCode: netCode, WorldPosition: types.Ptf(800, 800)}
		owner.InvFirstItem = &server.Object{ObjClass: object.ClassFlag, Drop: handler, InvHolder: owner}
		player := core.Players.ResetInd(0)
		player.Active, player.PlayerUnit, player.NetCodeVal = 1, owner, netCode
		return host, owner
	}
	active, activeOwner := newWorld(44)
	outgoing, wanted := newWorld(99)
	old := noxServer
	noxServer = active
	t.Cleanup(func() { noxServer = old })

	defer func() {
		got := recover()
		if got == activeOwner {
			t.Fatalf("dropped the active carrier's flag (%#x), want carrier %#x", activeOwner.NetCode, wanted.NetCode)
		}
		if got != wanted {
			t.Fatalf("drop dispatcher stopped before the outgoing carrier: %v", got)
		}
	}()
	outgoing.performPendingMapTransition_4D2877()
}

func TestCarriedFlagDropUsesOutgoingInventoryFrameAndPackets(t *testing.T) {
	legacy.InitBlobData()
	type fixture struct {
		host       *Server
		carrier    *server.Object
		player     *server.Player
		flag       *server.Object
		flagUpdate *server.FlagUpdateData4EA490
	}
	newWorld := func(frame uint32, mode noxflags.GameFlag) fixture {
		t.Helper()
		core := server.New(nil, console.NewMultiPrinter(), strman.New())
		t.Cleanup(core.Close)
		if core.Walls.Init() == 0 || !core.Objs.Init(3) {
			t.Fatal("could not initialize the object and wall pools")
		}
		t.Cleanup(core.Walls.Free)
		core.FreeObjectTypes()
		t.Cleanup(core.FreeObjectTypes)
		core.NetList.Init()
		t.Cleanup(core.NetList.Free)
		core.SetFrame(frame)
		core.GameFlags.Flags_5D53A4 = noxflags.GameHost | mode
		core.GameFlags.GameplayFlags_654D60 = noxflags.GameplayUseTeams
		host := &Server{Server: core}
		core.ExtServer = host
		for _, name := range []string{"FlagCarrierFixture", "Flag"} {
			if err := core.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
				t.Fatal(err)
			}
		}
		carrier, flag := core.NewObjectByTypeID("FlagCarrierFixture"), core.NewObjectByTypeID("Flag")
		player := core.Players.ResetInd(0)
		player.PlayerUnit, player.NetCodeVal, player.WeaponEquip = carrier, carrier.NetCode, 1
		playerUpdate, freePlayer := alloc.New(server.PlayerUpdateData{})
		t.Cleanup(freePlayer)
		playerUpdate.Player = player
		carrier.ObjClass, carrier.UpdateData = object.ClassPlayer, unsafe.Pointer(playerUpdate)
		carrier.InvFirstItem, carrier.WorldPosition = flag, types.Ptf(800, 800)
		flagUpdate, freeFlag := alloc.New(server.FlagUpdateData4EA490{})
		t.Cleanup(freeFlag)
		modifiers, freeModifiers := alloc.New(server.ModifierInitData{})
		t.Cleanup(freeModifiers)
		flag.ObjClass, flag.UpdateData, flag.InitData = object.ClassFlag, unsafe.Pointer(flagUpdate), unsafe.Pointer(modifiers)
		flag.InvHolder = carrier
		flag.Drop, _ = server.ObjectDropHandler("DefaultDrop")
		core.Teams.GetOrCreate(1)
		core.Teams.AttachObject(&flag.TeamVal, 1)
		return fixture{host, carrier, player, flag, flagUpdate}
	}
	active := newWorld(80, noxflags.GameModeArena)
	outgoing := newWorld(380, noxflags.GameModeCTF)
	oldServer := noxServer
	noxServer = active.host
	t.Cleanup(func() { noxServer = oldServer })
	defer noxflags.BindGameFlagState(&active.host.GameFlags, &active.host.ServerRuleWords().Dirty_5D5360)()
	outgoing.host.InitializeWeaponTypeTable_4157C0()
	active.host.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int {
		t.Error("the active match received a packet for the outgoing flag")
		return 0
	}

	var opcodes []netmsg.Op
	var recipients []int
	outgoing.host.NetSendPacketXxx = func(recipient int, packet []byte, _ *server.Object, _, _ int) int {
		opcodes = append(opcodes, netmsg.Op(packet[0]))
		recipients = append(recipients, recipient)
		return 1
	}
	legacy.DropCarriedFlagsInWorld_4EDD70(outgoing.host)

	if active.carrier.InvFirstItem != active.flag || active.flag.InvHolder != active.carrier {
		t.Fatal("the active carrier lost its flag")
	}
	if outgoing.carrier.InvFirstItem != nil || outgoing.flag.InvHolder != nil ||
		outgoing.host.Objs.Pending != outgoing.flag || outgoing.flagUpdate.State != 380 ||
		outgoing.player.WeaponEquip != 0 || outgoing.player.MinimapTrackCount() != 1 {
		t.Fatalf("outgoing flag was not detached, placed and reported at frame 380: frame %d", outgoing.flagUpdate.State)
	}
	status := outgoing.host.TeamFlagStatusRecord_4E8320(1)
	if status.TeamID != 1 || status.State != server.TeamFlagDropped || status.CarrierNetCode != 0 {
		t.Fatalf("outgoing flag status = %+v", *status)
	}
	wantOpcodes := []netmsg.Op{netmsg.MSG_REPORT_WEAPON_DEQUIP, netmsg.MSG_REPORT_DROP, netmsg.MSG_REPORT_FLAG_STATUS}
	if !slices.Equal(opcodes, wantOpcodes) ||
		!slices.Equal(recipients, []int{server.ImportantBroadcastRecipient, 0, server.ImportantBroadcastRecipient}) {
		t.Fatalf("outgoing flag reports = %v to %v", opcodes, recipients)
	}
	inform := server.EncodeInformTwoValues(server.InformFlagDropped, outgoing.carrier.NetCode, 0)
	if got := outgoing.host.NetList.CopyPacketsA(0, netlist.Kind1); !bytes.Equal(got, inform[:]) {
		t.Fatalf("outgoing drop announcement = %x, want %x", got, inform)
	}
	if got := active.host.NetList.CopyPacketsA(0, netlist.Kind1); len(got) != 0 {
		t.Fatalf("active match received the outgoing drop announcement: %x", got)
	}
}
