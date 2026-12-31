package opennox

import (
	"bytes"
	"encoding/binary"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMapCleanupDiscardsOnlyTheDepartingWorld(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	newWorld := func() (*Server, *server.Object) {
		world := NewServer(nil, noxConsole, strman.New())
		t.Cleanup(world.Close)
		world.spells.Init(world)
		if !world.Objs.Init(2) {
			t.Fatal("could not initialize the object pool")
		}
		t.Cleanup(world.Objs.FreeObjects)
		world.Map.Init()
		t.Cleanup(world.Map.Free)
		if world.Walls.Init() == 0 {
			t.Fatal("could not initialize the wall grid")
		}
		t.Cleanup(world.Walls.Free)
		obj := world.Objs.NewObject(&server.ObjectType{})
		world.CreateObjectAt(obj, nil, types.Ptf(150, 150))
		return world, obj
	}
	active, activeObject := newWorld()
	departing, departingObject := newWorld()
	previousServer := noxServer
	noxServer = active
	t.Cleanup(func() { noxServer = previousServer })
	const activeFlags = noxflags.GameModeArena | noxflags.GameMapCleanup
	active.GameFlags.Flags_5D53A4 = activeFlags
	departing.GameFlags.Flags_5D53A4 = noxflags.GameModeCoop
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	active.ObjectsAddPending()
	active.DecaySetTime511660(activeObject, 5)
	legacy.ClearScriptObjectCache_511E20()
	defer legacy.ClearScriptObjectCache_511E20()
	const scriptID = 0x1234567
	activeObject.ScriptIDVal, departingObject.ScriptIDVal = scriptID, scriptID
	if got := active.noxScript.ScriptToObject(scriptID); got != activeObject {
		t.Fatalf("active script lookup = %p, want %p", got, activeObject)
	}
	if got := departing.noxScript.ScriptToObject(scriptID); got != departingObject {
		t.Errorf("departing script lookup = %p, want %p", got, departingObject)
	}

	departing.resetServerMapState_4D12E0(legacy.MapCleanupDiscardPlayerState)

	if departing.Objs.First() != nil || departing.Objs.PendingDeletionList != nil {
		t.Error("departing objects were not deleted and drained")
	}
	if active.Objs.First() != activeObject || active.Objs.PendingDeletionList != nil || activeObject.Flags().Has(object.FlagDestroyed) {
		t.Error("map cleanup altered the active world's objects")
	}
	if active.GameFlags.Flags_5D53A4 != activeFlags || departing.GameFlags.Flags_5D53A4 != noxflags.GameModeCoop {
		t.Error("map cleanup did not preserve each world's game flags")
	}
	if got := legacy.FindCachedScriptObject_511C50(scriptID); got != activeObject {
		t.Errorf("cache after other world's cleanup = %p, want %p", got, activeObject)
	}
	if got := departing.noxScript.ScriptToObject(scriptID); got != nil {
		t.Errorf("the departing world still resolves script object %p", got)
	}
	active.SetFrame(6)
	var expiring *server.Object
	active.DecayTick511750(func(obj *server.Object) { expiring = obj })
	if expiring != activeObject {
		t.Error("map cleanup cleared the active world's decay queue")
	}
	active.ObjectDeleteLast(activeObject)
	if got := legacy.FindCachedScriptObject_511C50(scriptID); got != nil {
		t.Errorf("unlinked script object %p remained cached", got)
	}
}

func TestMapEntryIOAndCreatureReportsUseTheirWorld(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	active := &Server{Server: server.New(nil, nil, strman.New())}
	loading := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(active.Server.Close)
	t.Cleanup(loading.Server.Close)
	previousServer := noxServer
	noxServer = active
	t.Cleanup(func() { noxServer = previousServer })
	active.GameFlags.Flags_5D53A4 = noxflags.GameModeArena | noxflags.GameMapIOInProgress
	loading.GameFlags.Flags_5D53A4 = noxflags.GameModeCoop
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()

	var packet []byte
	loading.NetSendPacketXxx = func(recipient int, data []byte, _ *server.Object, remove, sequence int) int {
		if recipient != 7 || remove != 1 || sequence != server.ImportantPacketSequenced {
			t.Errorf("send arguments = %d, %d, %d", recipient, remove, sequence)
		}
		packet = append(packet[:0], data...)
		return -7
	}
	creature := &server.Object{NetCode: 0x1234, TypeInd: 0x5678}
	if got := loading.ReportLostCreature_4D9200(7, creature); got != -7 {
		t.Errorf("lost creature result = %d, want -7", got)
	}
	if want := []byte{byte(netmsg.MSG_REPORT_LOSE_CREATURE), 0x34, 0x12}; !bytes.Equal(packet, want) {
		t.Errorf("lost creature packet = %x, want %x", packet, want)
	}
	legacy.ReportAcquiredCreatureInWorld_4D91A0(loading.Server, 7, creature)
	if want := []byte{byte(netmsg.MSG_REPORT_ACQUIRE_CREATURE), 0x34, 0x12, 0x78, 0x56}; !bytes.Equal(packet, want) {
		t.Errorf("acquired creature packet = %x, want %x", packet, want)
	}

	loading.restoreMapEntryState_4D1DD0()
	if !active.GameFlags.Flags_5D53A4.Has(noxflags.GameMapIOInProgress) ||
		loading.GameFlags.Flags_5D53A4 != noxflags.GameModeCoop || loading.MapEntryState4FC580() != 1 {
		t.Error("saved-map restore altered the active I/O flag or left the loading world's state incomplete")
	}
	active.GameFlags.Flags_5D53A4 &^= noxflags.GameMapIOInProgress
	loading.GameFlags.Flags_5D53A4 |= noxflags.GameMapIOInProgress
	legacy.ReportAcquiredCreatureInWorld_4D91A0(loading.Server, 7, creature)
	if want := []byte{byte(netmsg.MSG_REPORT_ACQUIRE_CREATURE), 0x34, 0x12, 0x78, 0xd6}; !bytes.Equal(packet, want) {
		t.Errorf("creature acquired during map I/O = %x, want %x", packet, want)
	}
	loading.ReportLostCreature_4D9200(7, creature)
	if want := []byte{byte(netmsg.MSG_REPORT_LOSE_CREATURE), 0x34, 0x92}; !bytes.Equal(packet, want) {
		t.Errorf("creature lost during map I/O = %x, want %x", packet, want)
	}
}

func TestSwitchMapPreservesFilenameCaseAndWaypointRequest4D2450(t *testing.T) {
	oldData, oldName := datapath.Data(), legacy.CurrentMapFilename_409B30()
	oldServer := noxServer
	metadata := legacy.CurrentMapMetadata_974880()
	oldMetadata, oldFlags, oldDirty := *metadata, legacy.QuestDefaultItemFlags_4CFE00(), legacy.ServerSettingsDirty_40A680()
	t.Cleanup(func() {
		datapath.SetData(oldData)
		noxServer = oldServer
		legacy.SetCurrentMapFilename_409D70(oldName)
		*metadata = oldMetadata
		legacy.SetQuestDefaultItemFlags_4CFDF0(int(oldFlags))
		if oldDirty == 0 {
			legacy.ClearServerSettingsDirty_40A690()
		} else {
			legacy.MarkServerSettingsDirty_40A670()
		}
	})
	datapath.SetData(t.TempDir())
	writeCatalogTestMap(t, "current", &maps.MapInfo{
		Format: 3, Flags: uint32(mapModeQuest), QuestIntro: "CurrentIntro", QuestGraphics: "CurrentArt",
	})
	writeCatalogTestMap(t, "war01a", &maps.MapInfo{
		Format: 3, Flags: uint32(mapModeCampaign), QuestIntro: "NextIntro", QuestGraphics: strings.Repeat("g", 32),
	})
	writeCatalogTestMap(t, "oldmap", &maps.MapInfo{Format: 0})
	metadata[0x5B6], metadata[0x5B7] = 0xA4, 0x5C
	legacy.SetCurrentMapFilename_409D70("current.map")
	if err := readNamedMapMetadata_4CFE10("current"); err != nil {
		t.Fatal(err)
	}
	currentMetadata := *metadata
	s := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(s.Server.Close)
	noxServer = s
	s.mapEntryWaypointName_74E68C = "old"
	s.mapEntryWaypointPending_74E70C = true
	for _, tc := range []struct {
		request, filename, waypoint string
		pending                     bool
		wantMode                    mapModeFlags
	}{
		// GAME.EXE 004D248B looks up "War01A.map:" and can inherit the
		// previous map's item flags. Use the actual destination for Gate.
		{"War01A.map:Gate", "War01A.map", "Gate", true, mapModeCampaign},
		{"War01A.map:Gate:East", "War01A.map", "Gate:East", true, mapModeCampaign},
		{"War01A.map:", "War01A.map", "", true, mapModeCampaign},
		{"War01A.map:West", "War01A.map", "West", true, mapModeCampaign},
		{"War01A.map", "War01A.map", "West", false, mapModeCampaign},
		{"OldMap.map", "OldMap.map", "West", false, mapModeQuest},
		{"Missing.map", "Missing.map", "West", false, mapModeQuest},
	} {
		t.Run(tc.request, func(t *testing.T) {
			s.mapTransitionPending_74E680 = 0
			s.SwitchMap(tc.request)
			if legacy.CurrentMapFilename_409B30() != tc.filename || !s.mapTransitionPending() ||
				s.mapEntryWaypointName_74E68C != tc.waypoint || s.mapEntryWaypointPending_74E70C != tc.pending {
				t.Fatalf("filename %q, map pending %t, waypoint %q/%t", legacy.CurrentMapFilename_409B30(),
					s.mapTransitionPending(), s.mapEntryWaypointName_74E68C, s.mapEntryWaypointPending_74E70C)
			}
			if *metadata != currentMetadata || uint32(legacy.QuestDefaultItemFlags_4CFE00()) != uint32(tc.wantMode) {
				t.Fatal("switch must retain current MapInfo and publish the destination item flags")
			}
		})
	}
	other := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(other.Server.Close)
	binary.LittleEndian.PutUint32(other.Map.Metadata[legacy.MapMetadataModeFlagsFieldOffset_4CFFA4:], uint32(mapModeCTF))
	otherMetadata := other.Map.Metadata
	other.SwitchMap("Missing.map")
	if other.Map.Metadata != otherMetadata || *metadata != currentMetadata ||
		uint32(legacy.QuestDefaultItemFlagsInWorld_4CFE00(other.Server)) != uint32(mapModeCTF) ||
		uint32(legacy.QuestDefaultItemFlags_4CFE00()) != uint32(mapModeQuest) {
		t.Fatal("a failed probe changed another server's item flags or ignored its previous MapInfo")
	}
}

func TestMapEntryWaypointConsumesAnEmptyName4D1E2C(t *testing.T) {
	oldServer, oldFlags := noxServer, noxflags.GetGame()
	t.Cleanup(func() {
		noxServer = oldServer
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	noxflags.ResetGame()
	s := NewServer(nil, nil, strman.New())
	noxServer = s
	t.Cleanup(s.Close)
	if !s.Objs.Init(2) {
		t.Fatal("could not initialize the object pool")
	}
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	var units [2]*server.Object
	var updates [2]*server.PlayerUpdateData
	for i, slot := range []ntype.PlayerInd{0, 7} {
		player := s.Players.ResetInd(slot)
		fixture, update := playerObjectTestUnit518C30(server.PlayerStateIdle)
		unit := s.Objs.NewObject(&server.ObjectType{})
		unit.ObjClass, unit.UpdateData = object.ClassPlayer, fixture.UpdateData
		update.Player, player.PlayerUnit = player, unit
		units[i], updates[i] = unit, update
	}
	unnamed := &server.Waypoint{WorldPosition: types.Ptf(180, 190)}
	gate := &server.Waypoint{WorldPosition: types.Ptf(300, 400), WpNext: unnamed}
	gate.SetName("Gate")
	s.WPs.List = gate
	for _, tc := range []struct {
		name    string
		active  bool
		arrival types.Pointf
	}{
		{"", false, types.Ptf(24, 24)},
		{"", true, unnamed.Pos()},
		{"Gate", true, gate.Pos()},
		{"Missing", true, types.Ptf(24, 24)},
	} {
		for _, unit := range units {
			unit.WorldPosition = types.Ptf(24, 24)
		}
		s.mapEntryWaypointName_74E68C, s.mapEntryWaypointPending_74E70C = tc.name, tc.active
		s.applyMapEntryWaypoint_4D1E2C()
		if s.mapEntryWaypointPending_74E70C || s.mapEntryWaypointName_74E68C != tc.name {
			t.Errorf("using %q/%t left a pending request or changed its name", tc.name, tc.active)
		}
		for _, unit := range units {
			if unit.WorldPosition != tc.arrival {
				t.Errorf("using %q/%t put player at %v, want %v", tc.name, tc.active, unit.WorldPosition, tc.arrival)
			}
		}
	}
	runtime.KeepAlive(updates)
}

func TestRoundIntermissionUsesTheFullClockAndListingGate4D2670(t *testing.T) {
	oldPlatform, oldServer := platform.Get(), noxServer
	oldGame, oldEngine, oldMode := noxflags.GetGame(), noxflags.GetEngine(), legacy.ConnectionMode_43AF70()
	oldInternet, oldInput := legacy.InternetGameFlag_85B7B0(), legacyInputSlotFrames_62EFD8[12]
	oldReplay := replay
	t.Cleanup(func() {
		platform.Set(oldPlatform)
		noxServer = oldServer
		noxflags.ResetGame()
		noxflags.SetGame(oldGame)
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngine)
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
		legacyInputSlotFrames_62EFD8[12] = oldInput
		replay = oldReplay
	})
	s := &Server{Server: server.New(nil, nil, strman.New())}
	noxServer = s
	t.Cleanup(s.Server.Close)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameRoundEnded | noxflags.GameModeCoopTeam)
	// The dedicated server reads the next replay header during intermission.
	record := binary.LittleEndian.AppendUint32(nil, s.Frame()+1)
	replay.playbackReader = bytes.NewReader(append(record, replayOpSessionEnd))
	replay.playbackHandle_5B7334 = nil
	replay.playbackError = nil
	replay.playbackHeaderReady = false
	noxflags.SetEngine(noxflags.EngineReplayRead)
	legacy.SetConnectionMode_43AF50(2)
	legacyInputSlotFrames_62EFD8[12] = 9
	setClock := func(tick uint64) {
		platform.Set(clientLinkTestClock{Platform: oldPlatform, tick: time.Duration(tick) * time.Millisecond})
	}
	const start uint64 = 1<<32 - 2
	const deadline = start + 10_000
	setClock(start)
	s.beginRoundEndDelay_4D2670()
	setClock(start + 500)
	s.beginRoundEndDelay_4D2670()
	if s.roundEndDeadline_74E718 != deadline {
		t.Fatalf("round end deadline = %d, want %d", s.roundEndDeadline_74E718, deadline)
	}
	for _, tc := range []struct {
		tick        uint64
		waitListing bool
	}{
		{deadline - 1, false},
		{deadline, false},
		{deadline + 1, true},
	} {
		setClock(tc.tick)
		s.waitForNextRound_4D26EE(tc.waitListing)
		if s.roundEndDeadline_74E718 != deadline || s.mapTransitionPending() || !noxflags.HasGame(noxflags.GameRoundEnded) {
			t.Fatalf("intermission changed at tick %d with listing pending %t", tc.tick, tc.waitListing)
		}
	}
	setClock(deadline + 1)
	s.waitForNextRound_4D26EE(false)
	if s.roundEndDeadline_74E718 != 0 || !s.mapTransitionPending() ||
		noxflags.HasGame(noxflags.GameRoundEnded) || legacyInputSlotFrames_62EFD8[12] != 0 {
		t.Fatal("round restart must clear the deadline and input, and queue the next map")
	}
}
