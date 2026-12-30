package server

import (
	"context"
	"log/slog"
	"net/netip"
	"sync/atomic"
	"time"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/env"
	noxlog "github.com/opennox/libs/log"
	"github.com/opennox/libs/noxnet/netxfer"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"
	ns4 "github.com/opennox/noxscript/ns/v4"

	"github.com/opennox/libs/console"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/gsync"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	serverLast uintptr // atomic
	servers    gsync.Map[uintptr, *Server]
)

func getServer(h uintptr) *Server {
	s, _ := servers.Load(h)
	return s
}

func New(log *slog.Logger, pr console.Printer, sm *strman.StringManager) *Server {
	return newServer(log, pr, sm, false)
}

// NewHigh selects high foreign addresses for native-pointer fixtures owned by
// this server. Other servers and the ordinary New constructor remain independent.
// Object, wall, NPC and path pools retain their explicit Init/InitHigh selection.
func NewHigh(log *slog.Logger, pr console.Printer, sm *strman.StringManager) *Server {
	return newServer(log, pr, sm, true)
}

func newServer(log *slog.Logger, pr console.Printer, sm *strman.StringManager, highAddresses bool) *Server {
	if log == nil {
		log = noxlog.New("server").Logger
	} else {
		log = noxlog.WithSystem(log, "server")
	}
	s := &Server{
		highAddresses: highAddresses,
		Log:           log,
		Printer:       pr, sm: sm,
		loopHooks:               make(chan func()),
		port:                    common.GamePort,
		NetList:                 netlist.New(),
		UseNAT:                  true,
		ConnectionMode_59C56C:   2, // Initial DWORD in GAME.EXE .data.
		ServerUpdateRate_588278: DefaultServerUpdateRate_588278,
		MatchTimer: MatchTimerState{
			Enabled_588234: 1, // Initial DWORD in GAME.EXE .data.
		},
	}
	if highAddresses {
		s.gameSettings_62F048, s.releaseGameSettings = alloc.NewHigh(worldGameSettings62F048{})
	} else {
		s.gameSettings_62F048, s.releaseGameSettings = alloc.New(worldGameSettings62F048{})
	}
	*s.gameSettings_62F048 = worldGameSettings62F048{}
	s.handle = atomic.AddUintptr(&serverLast, 1)
	servers.Store(s.handle, s)

	s.Rand.init(nil)
	s.NetStr = netstr.NewStreams(s.Frame)
	s.NetStr.IsHost = func() bool {
		return noxflags.HasGame(noxflags.GameHost)
	}
	s.NetStr.IsFlag4 = func() bool {
		return noxflags.HasGame(noxflags.GameRoundEnded)
	}
	s.NetStr.GameFrame = s.Frame
	s.NetStr.KeyRand = s.Rand.Logic.IntClamp
	s.NetStr.PacketDropRand = s.Rand.Other.Int
	s.Types.highAddresses = highAddresses
	s.Types.init(s.Log)
	s.Objs.init(s.handle)
	s.Modif.init(sm)
	s.rewardDefinitions.init()
	s.Players.init(s)
	s.Teams.highAddresses = highAddresses
	s.Teams.init(s)
	s.Abils.init(s)
	s.Spells.init(s)
	s.Storage.init()
	s.tradeNative.highAddresses = highAddresses
	s.tradeNative.init()
	// The initial PE32 timer counter at 005C4BC4 is one.
	s.Activators.lastTimerID_5C4BC4 = 1
	s.NoxScriptVM.Init(s)
	s.MapSend.init(s)
	s.http.init()
	return s
}

type ObjectScriptID uint32

// ServerHost links a world to the application server that runs it.
type ServerHost interface {
	S() *Server
}

type Server struct {
	highAddresses bool
	Log           *slog.Logger
	console.Printer
	handle                 uintptr
	sm                     *strman.StringManager
	frame                  uint32 // GAME.EXE 0084EA04. Object placement reads it for both frame fields.
	tickRate               uint32 // GAME.EXE 0085B3FC. Seconds-based script timers read it at 0051232D.
	rateNext               time.Duration
	gameTickHandler_69BA98 func() bool
	tickHooks              tickHooks
	loopHooks              chan func()
	ExtServer              ServerHost

	NextServerRulesPublishFrame_69BAA4 uint32 // GAME.EXE 0043E446 stores the next rules publication frame.
	LastGameSettingsFrame_5D534C       uint32 // GAME.EXE 0048F2AB compares the last received settings frame.
	GameFlags                          noxflags.GameFlagState
	ConnectionMode_59C56C              uint32
	InternetGameFlag_85B7B0            uint32
	ServerUpdateRate_588278            uint32
	ServerConnectionType_5D53A0        uint32
	ClientSettings                     ClientGameSettingsState
	OptionsPublication                 ServerOptionsPublicationState
	MatchTimer                         MatchTimerState
	Elimination                        EliminationState
	gameSettings_62F048                *worldGameSettings62F048
	releaseGameSettings                func()

	Rand                     serverRandom
	Walls                    serverWalls
	Floor                    worldFloor
	FloorTiles               worldFloorTiles
	FloorEdges               FloorEdgeDefinitions
	PendingCollisions        PendingCollisionQueue537580
	CollisionHits            CollisionHits548630
	DoorSwings               DoorSwingQueue548B60
	WPs                      serverWaypoints
	Types                    serverObjTypes
	Armor                    serverArmor
	Weapons                  serverWeapons
	Objs                     serverObjects
	Modif                    serverModifiers
	NPCs                     serverNPCs
	Map                      serverMap
	MapSelection             MapSelection
	SoloMapRestore           SoloMapRestoreState
	NextMapItemFlags_748314  int32
	Doors                    serverDoors
	MapGroups                ServerMapGroups
	MapgenStaging            MapgenStaging
	MapgenWorkspace          MapgenWorkspace
	Audio                    serverAudio
	Activators               serverActivators
	Players                  serverPlayers
	Teams                    serverTeams
	gameBallStatus_75318C    GameBallStatusRecord
	teamFlagStatus_753190    [256]TeamFlagStatusRecord
	defaultDropTypes_753388  defaultDropTypeCache4ED290
	Abils                    serverAbilities
	Spells                   serverSpells
	Balance                  serverBalance
	boomBalance              boomCollideBalance4E9770
	AI                       serverAI
	Storage                  serverStorage
	itemDropRules            itemDropRules53EBF0
	dangerousUnitTypes547120 dangerousUnitTypeCache547120
	decay                    decayState511660
	healthLinks              healthLinksState4EE390
	antiSpellTarget53BD10    AntiSpellTargetState53BD10
	tradeNative              serverTradeNativeState
	NoxScriptVM              NoxScriptVM
	VMs                      ScriptVMs
	ScriptEvents             scriptEvents

	QuestJournal                           QuestJournalState
	QuestPlayerIdentities                  QuestPlayerIdentityStore
	QuestObserverRecoveryAfterFrame_750444 uint32
	QuestPlayerReportFrames_750460         [questPlayerStateSlots4D79C0]uint32

	rewardDefinitions           rewardDefinitionTables4F0640
	questItemEligibility        questItemEligibilityCache4F2590[*ModifierEff]
	questInventoryLimits        questInventoryLimitsCache4F2C30
	secondaryWeapons53AB90      map[*Object]*Object
	monsterSpawns50D780         monsterSpawnState50D780
	waypointSearchResult_834618 monsterWaypointPathStatus547F70 // GAME.EXE 00547F10 reads and clears this result.
	monsterGenerator54E930      monsterGeneratorState54E930
	sentryGlobe510E60           sentryGlobeState510E60
	weaponCreateTypes54C710     weaponCreateTypeCache54C710

	mapInitState4FC570       int32
	mapEntryState4FC580      int32
	queuedCoopAbility_753910 int32 // GAME.EXE 00753910. Consumed at 004FC680.

	NetStr    *netstr.Streams
	NetList   *netlist.List
	NetXfer   netxfer.State[XferConn]
	onXferExt []func(ind ntype.PlayerInd, obj NetXferExt)
	lis       netstr.Server
	OwnIPStr  string
	OwnIP     netip.Addr
	UseNAT    bool
	Announce  bool
	MapSend   serverMapSend
	port      int
	http      httpService
	nat       natService

	mainLoopCallback_69BA9C func() bool

	// CurrentMapFilename_409B30 supplies the full filename for map transfers.
	CurrentMapFilename_409B30 func() string
	// NetSendPacketXxx installs the legacy queue implementation for GAME.EXE 004E5030.
	NetSendPacketXxx func(recipient int, packet []byte, relatedObject *Object, removeIfDisconnected, sequenceMode int) int
	// ReplaceImportantPacket_4E5450 supersedes earlier reports of the same opcode for the recipient.
	ReplaceImportantPacket_4E5450 func(recipient int, packet []byte, relatedObject *Object, removeIfDisconnected int) int
	ClientConn                    func() *netstr.Client
	ObjectByNetCode               func(code int) *Object
	NetXferLocal                  func(data netxfer.Data)
}

func (s *Server) Close() {
	if s.NetStr != nil {
		s.NetStr.Host().Close()
	}
	s.MonsterSpawnFree50D820()
	s.tradeNative.free()
	s.secondaryWeapons53AB90 = nil
	s.Players.free()
	s.Teams.free()
	s.NPCs.Free()
	s.PendingCollisions = PendingCollisionQueue537580{}
	s.CollisionHits = CollisionHits548630{}
	s.DoorSwings = nil
	s.Map.PendingOwnership.Release_516F10()
	s.Map.Polygons = MapPolygonState{}
	s.Map.CompiledScript = nil
	s.QuestJournal = QuestJournalState{}
	s.QuestPlayerIdentities.Clear()
	s.Floor.Free()
	s.FloorTiles.FreeImages()
	s.FloorEdges.FreeImages()
	s.Objs.FreeObjects()
	if s.releaseGameSettings != nil {
		s.releaseGameSettings()
		s.gameSettings_62F048, s.releaseGameSettings = nil, nil
	}
	servers.Delete(s.handle)
}

func (s *Server) Strings() *strman.StringManager {
	return s.sm
}

func (s *Server) Frame() uint32 {
	return atomic.LoadUint32(&s.frame)
}

func (s *Server) SetFrame(v uint32) {
	atomic.StoreUint32(&s.frame, v)
}

func (s *Server) FrameTS() time.Duration {
	return time.Second * time.Duration(s.Frame()) / time.Duration(s.TickRate())
}

func (s *Server) IncFrame() {
	atomic.AddUint32(&s.frame, 1)
}

func (s *Server) SetInitialFrame() {
	if noxflags.HasGame(noxflags.GameHost) {
		s.SetFrame(1)
	} else {
		s.SetFrame(0)
	}
}

func (s *Server) TickRate() uint32 {
	return atomic.LoadUint32(&s.tickRate)
}

func (s *Server) SetTickRate(v uint32) {
	atomic.StoreUint32(&s.tickRate, v)
}

func (s *Server) AsFrames(dt ns4.Duration) int {
	if dt.IsInfinite() {
		return 0 // TODO: check
	}
	frames, ok := dt.Frames()
	if ok {
		return frames
	}
	dur, _ := dt.Time()
	return s.DurToFrames(dur)
}

func (s *Server) SecToFrames(sec int) uint32 {
	return s.TickRate() * uint32(sec)
}

func (s *Server) SecToFramesF(sec float64) uint32 {
	return uint32(float64(s.TickRate()) * sec)
}

func (s *Server) DurToFrames(dur time.Duration) int {
	return int(float64(s.TickRate()) * dur.Seconds())
}

// SetGameTickHandler_43DDF0 installs the main game tick at 0069BA98.
// A nil handler uses the stock successful idle tick. PE32 file offset 0x3DDF0.
func (s *Server) SetGameTickHandler_43DDF0(handler func() bool) {
	s.gameTickHandler_69BA98 = handler
}

func (s *Server) SetUpdateFunc(handler func() bool) {
	s.SetGameTickHandler_43DDF0(handler)
}

// SetMainLoopCallback_43DE40 sets the lobby or stream callback at 0069BA9C.
func (s *Server) SetMainLoopCallback_43DE40(callback func() bool) {
	s.mainLoopCallback_69BA9C = callback
}

// SetUpdateFunc2 is the existing Go entry point for installing this callback.
func (s *Server) SetUpdateFunc2(callback func() bool) {
	s.SetMainLoopCallback_43DE40(callback)
}

func (s *Server) Update() bool {
	if s.gameTickHandler_69BA98 == nil {
		return true
	}
	if !s.gameTickHandler_69BA98() {
		return false
	}
	return true
}

// RunMainLoopCallback_43E37B dispatches after the client draw stage. A nil
// callback has the same return value as the original idle function 0043DE10.
func (s *Server) RunMainLoopCallback_43E37B() bool {
	return s.mainLoopCallback_69BA9C == nil || s.mainLoopCallback_69BA9C()
}

// Update2 is the existing Go entry point for running the main loop callback.
func (s *Server) Update2() bool {
	return s.RunMainLoopCallback_43E37B()
}

func (s *Server) QueueInLoop(ctx context.Context, fnc func()) {
	select {
	case <-ctx.Done():
	case s.loopHooks <- fnc:
	}
}

const loopHookBudget = time.Millisecond

func (s *Server) RunLoopHooks() {
	s.LoopSleep(loopHookBudget)
}

// RunReadyLoopHooks handles pending work at the start of a paced frame. The
// limiter already services hooks and UDP while waiting for that frame.
func (s *Server) RunReadyLoopHooks() {
	deadline := time.Now().Add(loopHookBudget)
	network := !env.IsE2EVirtualTime()
	for {
		stream := s.loopStream(network)
		select {
		case fnc := <-s.loopHooks:
			fnc()
		case packet, ok := <-stream.DatagramsWhileWaiting():
			stream.DeferDatagram(packet, ok)
		default:
			return
		}
		if !time.Now().Before(deadline) {
			return
		}
	}
}

func (s *Server) LoopSleep(dt time.Duration) {
	s.loopSleep(dt, s.loopHooks)
}

// WaitForDraw queues UDP traffic until the client's scheduled draw. Loop
// hooks run at the frame boundary, where they can change game state.
func (s *Server) WaitForDraw(dt time.Duration) {
	s.loopSleep(dt, nil)
}

func (s *Server) loopSleep(dt time.Duration, hooks <-chan func()) {
	if dt <= 0 {
		return
	}
	tm := time.NewTimer(dt)
	defer tm.Stop()
	network := !env.IsE2EVirtualTime()
	for {
		// Keep the frame deadline even when the receive queue stays ready.
		select {
		case <-tm.C:
			return
		default:
		}
		stream := s.loopStream(network)
		select {
		case <-tm.C:
			return
		case fnc := <-hooks:
			fnc()
		case packet, ok := <-stream.DatagramsWhileWaiting():
			stream.DeferDatagram(packet, ok)
		}
	}
}

func (s *Server) loopStream(network bool) *netstr.Conn {
	if network && s.NetStr != nil && !noxflags.HasEngine(noxflags.EngineReplayRead) {
		return s.NetStr.Host()
	}
	return nil
}

func (s *Server) SetRateLimit(fps int) {
	step := time.Duration(0)
	if fps != 0 {
		step = time.Second / time.Duration(fps)
	}
	s.rateNext = platform.Ticks() + step
}

func (s *Server) RateWait() {
	ticks := platform.Ticks()
	dt := s.rateNext - ticks
	if dt > 0 {
		s.LoopSleep(dt)
	}
}

func (s *Server) SetServerPort(port int) {
	if port <= 0 {
		port = common.GamePort
	}
	s.port = port
}

func (s *Server) ServerPort() int {
	if s.port <= 0 {
		return common.GamePort
	}
	return s.port
}

func (s *Server) GameListenerPort_5545A0() int16 {
	return int16(s.ServerPort())
}

func (s *Server) HTTPPort() int {
	return InferHTTPPort(s.ServerPort())
}

func InferHTTPPort(port int) int {
	return port
}
