package opennox

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash"
	"image"
	"image/png"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"golang.org/x/crypto/blake2b"
	"golang.org/x/exp/maps"
	"gopkg.in/yaml.v2"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/log"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/xwis"
)

var (
	e2eLog = log.New("E2E")

	e2ePlay     = os.Getenv("NOX_E2E")
	e2eRecord   = os.Getenv("NOX_E2E_RECORD")
	e2eSlow     = os.Getenv("NOX_E2E_SLOW")
	e2eOverride = os.Getenv("NOX_E2E_OVERRIDE") == "true"
	e2eFailFast = os.Getenv("NOX_E2E_FAILFAST") != "false"
)

const e2eDefaultDelay = 15 * time.Millisecond

type e2eHUDMeterState struct {
	Current         uint32
	Maximum         uint32
	PrimaryColor    uint32
	SecondaryColor  uint32
	Poisoned        bool
	MeterPos        image.Point
	RootPos         image.Point
	PoisonTubeReady bool
}

type e2eHUDPixelStats struct {
	Rect       image.Rectangle
	FillHeight int
	Filled     int
	Empty      int
	Total      int
}

var e2e struct {
	recording bool
	path      string
	p         *platformE2E
	onInput   []func(ev seat.InputEvent)

	slow       time.Duration
	real       seat.Seat
	realMouse  image.Point
	realEnable bool

	done             chan<- struct{}
	steps            []e2eStep
	input            []e2eQueuedInput
	inputToWindow    func(image.Point) image.Point
	scenarioToWindow func(image.Point) image.Point
	recorded         []e2eRecordedEvent
	err              error
	checkSave        *e2eCheckSave

	highObjectAddresses bool

	shopMerchant           *server.Object
	shopMerchantWireCode   uint16
	shopSession            *server.TradeSession
	shopPurchaseItem       *server.Object
	shopPurchaseGold       uint32
	shopPurchasePrice      uint32
	fieldGuideID           int
	fieldGuideCreature     string
	monster                *server.Object
	monsterPlayerHP        uint16
	urchinStoneSeen        bool
	urchinPlayerDamageSeen bool
	urchinPlayerDamage     int16
	urchinFleeSeen         bool
	urchinFleeFrame        uint32
	urchinFleeOrigin       types.Pointf
	urchinFleeThreat       types.Pointf
	urchinFleeDistance     float64
	urchinRangedOffset     types.Pointf
	urchinPixieSeen        bool
	urchinPixieState       bool
	urchinPixieHealth      uint16
	urchinPixieDamage      int16
	urchinMagicMissileSeen bool
	urchinMagicHealth      uint16
	monsterShield          *server.Object
	monsterShieldHP        uint16
	monsterShieldCarry     uint32
	monsterWorldTarget     *server.Object
	monsterWorldTargetHP   uint16
	groundItem             *server.Object
	groundItemTypeID       string
	groundItemPickupName   string
	groundItemPickupPtr    unsafe.Pointer
	groundItemDropName     string
	groundItemDropPtr      unsafe.Pointer
	groundItemOwned        bool
	groundItemBefore       int
	groundItemWireCode     uint16
	groundItemLivesBefore  uint32
	groundItemDropped      *server.Object
	groundItemDropChecks   uint32
	engageItem             *server.Object
	engageItemTypeID       string
	engageModifier         *server.ModifierEff
	engageOwner            *server.Object
	engageOwnerMask        uint32
	engageOwnerMaskBefore  uint32
	deadPlayer             *server.Object
	reloadPlayer           *server.Object
	reloadPos              types.Pointf
	lavaPlayer             *server.Object
	lavaOriginalPos        types.Pointf
	lavaPos                types.Pointf
	lavaHealthBefore       uint16
	lavaFrameBefore        uint32
	lavaGroundItem         *server.Object
	lavaGroundOriginalPos  types.Pointf
	lavaGroundHealth       uint16
	lavaGroundFrame        uint32
	flamePlayer            *server.Object
	flameObject            *server.Object
	flameHealthBefore      uint16
	flameFrameBefore       uint32
	foodMonster            *server.Object
	foodItem               *server.Object
	foodItemTypeID         string
	foodItemIsMushroom     bool
	foodHealthBefore       uint16
	foodPoisonBefore       uint8
	foodFrameBefore        uint32
	poisonPlayer           *server.Object
	poisonHealthBefore     uint16
	poisonManaBefore       uint16
	poisonFrameBefore      uint32
	poisonClearFrame       uint32
	poisonCureMethod       string
	hudHealthCurrent       uint16
	hudHealthMaximum       uint16
	hudManaCurrent         uint16
	hudManaMaximum         uint16
	hudHealthPrimary       uint32
	hudManaPrimary         uint32
	hudFrameBefore         uint32
	hudBaseline            *image.NRGBA
	ovalShieldPlayer       *server.Object
	ovalShieldRecord       *server.DurSpell
	ovalShieldFrameBefore  uint32
	channelLifePlayer      *server.Object
	channelLifeRecord      *server.DurSpell
	channelLifeFrame       uint32
	channelLifeHP          uint16
	firewalkPlayer         *server.Object
	firewalkRecord         *server.DurSpell
	firewalkFrame          uint32
	greaterHealPlayer      *server.Object
	greaterHealRecord      *server.DurSpell
	greaterHealFrame       uint32
	greaterHealHP          uint16
	greaterHealMana        uint16
	forceOfNaturePlayer    *server.Object
	forceOfNatureRecord    *server.DurSpell
	forceOfNatureCharge    *server.Object
	forceOfNatureFrame     uint32
	forceOfNatureLaunches  uint64
	deathBallFrag          *server.Object
	deathBallFragFrame     uint32
	manaBombPlayer         *server.Object
	manaBombRecord         *server.DurSpell
	manaBombCharge         *server.Object
	manaBombFrame          uint32
	manaBombMass           uint32
	manaBombPower          int32
	chainLightningPlayer   *server.Object
	chainLightningTarget   *server.Object
	chainLightningRecord   *server.DurSpell
	chainLightningFrame    uint32
	chainLightningHealth   uint16
	energyBoltRecord       *server.DurSpell
	energyBoltFrame        uint32
	energyBoltHealth       uint16
	energyBoltTargetOrigin types.Pointf
	drainManaRecord        *server.DurSpell
	drainManaFrame         uint32
	drainManaBefore        uint16
	durationRayDrawSource  uint16
	durationRayDrawTarget  uint16
	durationRayDrawFrame   uint32
	durationRayDrawables   [6]*client.Drawable
	turnUndeadRecord       *server.DurSpell
	turnUndeadFrame        uint32
	blinkPlayer            *server.Object
	blinkRecord            *server.DurSpell
	blinkFrame             uint32
	blinkOrigin            types.Pointf
	swapCaster             *server.Object
	swapTarget             *server.Object
	swapRecord             *server.DurSpell
	swapFrame              uint32
	swapCasterOrigin       types.Pointf
	swapTargetOrigin       types.Pointf
	teleportTargetPlayer   *server.Object
	teleportTargetRecord   *server.DurSpell
	teleportTargetOrigin   types.Pointf
	teleportTargetPos      types.Pointf
	teleportTargetFrame    uint32
	teleportPopPlayer      *server.Object
	teleportPopRecord      *server.DurSpell
	teleportPopMarker      *server.Object
	teleportPopOrigin      types.Pointf
	teleportPopMarkerPos   types.Pointf
	teleportPopFrame       uint32
	teleportMarkPlayer     *server.Object
	teleportMarkRecord     *server.DurSpell
	teleportMarkOrigin     types.Pointf
	teleportMarkPos        types.Pointf
	teleportMarkFrame      uint32
	moonglowPlayer         *server.Object
	moonglowRecord         *server.DurSpell
	moonglowVisual         *server.Object
	moonglowFrameBefore    uint32
	colorLightDrawable     *client.Drawable
	colorLightBaseline     *image.NRGBA
	colorLightScreenPos    image.Point
	colorLightFrameBefore  uint32
	advancedServerRoot     *gui.Window
	advancedServerSettings server.Settings
	advancedServerSaved    bool
	advancedServerFrame    uint32
	rankRoot               *gui.Window
	rankBaseline           *image.NRGBA
	rankRect               image.Rectangle
	rankFrame              uint32
	rankHostNetCode        uint32
	smokeBlastBaseline     map[*client.Drawable]struct{}
	smokeBlastPos          image.Point
}

func e2eError(err error) {
	if e2eFailFast {
		panic(err)
	}
	e2eLog.Println(err)
	e2e.err = err
}

type e2eStep struct {
	name        string
	time        time.Duration
	fnc         func()
	ready       func() bool
	waited      time.Duration
	waitTimeout time.Duration
}

type e2eScenario struct {
	steps                 []e2eStep
	done                  chan struct{}
	screenReferences      e2eScreenReferences
	highObjectAddresses   bool
	wizard1InitialUrchins map[*server.Object]struct{}
	wizard1UrchinsBefore  int
	wizard1UrchinHPBefore int
	wizard1LightningStart uint32
	objective             e2eObjectiveFixture
}

func (sc *e2eScenario) Exec() {
	sc.done = make(chan struct{})
	e2eJobs <- sc
	<-sc.done
	sc.steps = nil
}

func (sc *e2eScenario) add(dt time.Duration, name string, fnc func()) {
	var last time.Duration
	if n := len(sc.steps); n != 0 {
		last = sc.steps[n-1].time
	}
	sc.steps = append(sc.steps, e2eStep{name: name, time: last + dt, fnc: fnc})
}

func (sc *e2eScenario) addWhen(dt time.Duration, name string, timeout time.Duration, ready func() bool, fnc func()) {
	var last time.Duration
	if n := len(sc.steps); n != 0 {
		last = sc.steps[n-1].time
	}
	sc.steps = append(sc.steps, e2eStep{
		name:        name,
		time:        last + dt,
		fnc:         fnc,
		ready:       ready,
		waitTimeout: timeout,
	})
}

func (sc *e2eScenario) Slow(dt time.Duration) {
	sc.add(0, "", func() {
		e2e.slow = dt
	})
}

func (sc *e2eScenario) Wait(dt time.Duration, name string) {
	if dt == 0 && name == "" {
		return
	}
	sc.add(dt, name, nil)
}

func (sc *e2eScenario) Input(dt time.Duration, name string, evs ...seat.InputEvent) {
	sc.add(dt, name, func() {
		for _, ev := range evs {
			e2e.input = append(e2e.input, e2eQueuedInput{event: ev, space: e2eScenarioInputSpace})
		}
	})
}

func (sc *e2eScenario) RawInput(dt time.Duration, evs ...seat.InputEvent) {
	sc.add(dt, "", func() {
		e2eQueueRawInput(evs...)
	})
}

func (sc *e2eScenario) Quit(dt time.Duration) {
	sc.Input(dt, "", seat.WindowClosed)
	sc.Input(1, "", seat.WindowClosed)
}

func (sc *e2eScenario) Move(x, y int, name string) {
	sc.Input(0, name, &seat.MouseMoveEvent{Pos: image.Point{X: x, Y: y}, Relative: false})
}

func (sc *e2eScenario) Click(pos image.Point, btn seat.MouseButton, name string) {
	sc.Input(0, name,
		&seat.MouseMoveEvent{Pos: pos, Relative: false},
		&seat.MouseButtonEvent{Button: btn, Pressed: true},
	)
	sc.Input(1, "", &seat.MouseButtonEvent{Button: btn, Pressed: false})
}

func (sc *e2eScenario) ClickSlow(pos image.Point, btn seat.MouseButton, name string) {
	sc.Input(0, name, &seat.MouseMoveEvent{Pos: pos, Relative: false})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: btn, Pressed: true})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: btn, Pressed: false})
}

func (sc *e2eScenario) Key(key keybind.Key, name string) {
	sc.Input(0, name, &seat.KeyboardEvent{Key: key, Pressed: true})
	sc.Input(1, "", &seat.KeyboardEvent{Key: key, Pressed: false})
}

func (sc *e2eScenario) AssertLastSpellSlot(slot int, name string) {
	sc.add(0, name, func() {
		got := memmap.Int32(0x587000, 133484)
		if got != int32(slot-1) {
			e2eError(fmt.Errorf("last spell slot: got %d, want %d", got, slot-1))
			return
		}
		e2eLog.Printf("LAST SPELL SLOT: %d", got)
	})
}

func (sc *e2eScenario) AssertSpellSetRow(row int, name string) {
	sc.add(0, name, func() {
		got := legacy.Nox_xxx_buttonsGetSelectedRow_45E180()
		if got != row {
			e2eError(fmt.Errorf("spell set row: got %d, want %d", got, row))
			return
		}
		e2eLog.Printf("SPELL SET ROW: %d", got)
	})
}

func (sc *e2eScenario) AssertQuickbarExpanded(active bool, name string) {
	sc.add(0, name, func() {
		got := memmap.Int32(0x5D4594, legacy.QuickbarExpandedOffset_6D4918) == 1
		if got != active {
			e2eError(fmt.Errorf("expanded quickbar: got %t, want %t", got, active))
			return
		}
		e2eLog.Printf("EXPANDED QUICKBAR: %t", got)
	})
}

func (sc *e2eScenario) AssertEscapeMenu(active bool, name string) {
	sc.add(0, name, func() {
		got := legacy.EscapeMenuVisible_446360() == 1
		if got != active {
			e2eError(fmt.Errorf("escape menu active: got %t, want %t", got, active))
			return
		}
		if active && !noxflags.HasGame(noxflags.GameModeCoop) {
			// The demo quit menu has no Vote button.
			if vote := noxClient.GUI.ChildByID(9009); vote != nil {
				want := strMan.GetStringInFile("Vote", "guiquit.c")
				if got := vote.DrawData().Text(); vote.GetFlags().IsHidden() || got != want {
					e2eError(fmt.Errorf("escape menu Vote button: hidden=%t text=%q, want visible with text %q", vote.GetFlags().IsHidden(), got, want))
					return
				}
			}
		}
		e2eLog.Printf("ESCAPE MENU ACTIVE: %t", got)
	})
}

func (sc *e2eScenario) SetQuickbarSpell(spell, slot int, name string) {
	sc.add(0, name, func() {
		if spell <= 0 || slot < 0 || slot >= 5 {
			e2eError(fmt.Errorf("quickbar spell/slot: invalid %d/%d", spell, slot))
			return
		}
		legacy.Nox_xxx_quickBarSetSpell(spell, slot)
		e2eLog.Printf("QUICKBAR SPELL: spell=%d slot=%d", spell, slot)
	})
}

func (sc *e2eScenario) AssertQuickbarSpell(spell, slot int, name string) {
	sc.add(0, name, func() {
		got := legacy.Nox_xxx_quickBarSpell(slot)
		if got != spell {
			e2eError(fmt.Errorf("quickbar spell at slot %d: got %d, want %d", slot, got, spell))
			return
		}
		e2eLog.Printf("QUICKBAR SPELL: slot=%d spell=%d", slot, got)
	})
}

func e2eExitWithDestination() *server.Object {
	for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
		if obj.Xfer != legacy.Get_nox_xxx_XFerExit_4F4B90() || obj.CollideData == nil {
			continue
		}
		data := exitCollideData4DB600(obj)
		if data.DestinationX != 0 || data.DestinationY != 0 {
			return obj
		}
	}
	return nil
}

func (sc *e2eScenario) AssertNativeExitSaveLocation(name string) {
	sc.add(0, name, func() {
		player := noxServer.Players.HostUnit()
		if player == nil {
			e2eError(fmt.Errorf("exit save location: host player is missing"))
			return
		}
		exit := e2eExitWithDestination()
		if exit == nil {
			e2eError(fmt.Errorf("exit save location: map %q has no loaded exit with a destination", legacy.CurrentMapName_409B40()))
			return
		}
		before := make(map[*server.Object]struct{})
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if typ := obj.ObjectTypeC(); typ != nil && typ.ID() == "SaveGameLocation" {
				before[obj] = struct{}{}
			}
		}
		if !createSavePlayerLocation_4DB600(exit) {
			e2eError(fmt.Errorf("exit save location: creation failed for exit %p", exit))
			return
		}
		data := exitCollideData4DB600(exit)
		want := types.Pointf{X: data.DestinationX, Y: data.DestinationY}
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if typ := obj.ObjectTypeC(); typ != nil && typ.ID() == "SaveGameLocation" {
				if _, existed := before[obj]; existed {
					continue
				}
				if obj.WorldPosition != want || obj.ScriptIDVal != player.ScriptIDVal {
					e2eError(fmt.Errorf("exit save location: got pos=%v script=%d, want pos=%v script=%d", obj.WorldPosition, obj.ScriptIDVal, want, player.ScriptIDVal))
					return
				}
				e2eLog.Printf("EXIT SAVE LOCATION: map=%q exit=%p collide=%p saved=%p destination=%v pointers=native", legacy.CurrentMapName_409B40(), exit, exit.CollideData, obj, want)
				return
			}
		}
		e2eError(fmt.Errorf("exit save location: no new SaveGameLocation object was linked"))
	})
}

func (sc *e2eScenario) AssertNativeExitCoopSave(name string) {
	sc.add(0, name, func() {
		exit := e2eExitWithDestination()
		if exit == nil {
			e2eError(fmt.Errorf("exit coop save: map %q has no loaded exit with a destination", noxServer.getServerMap()))
			return
		}
		previousExit := coopSave.exit
		coopSave.exit = exit
		defer func() { coopSave.exit = previousExit }()
		mapIOWasInProgress := noxflags.HasGame(noxflags.GameMapIOInProgress)
		noxflags.SetGame(noxflags.GameMapIOInProgress)
		defer func() {
			if !mapIOWasInProgress {
				noxflags.UnsetGame(noxflags.GameMapIOInProgress)
			}
		}()
		if !saveCoopGame(common.SaveTmp) {
			e2eError(fmt.Errorf("exit coop save: saveCoopGame failed for exit %p", exit))
			return
		}
		mapName := noxServer.getServerMap()
		for _, path := range []string{
			datapath.Save(common.SaveTmp, mapName, mapName+".map"),
			datapath.Save(common.SaveTmp, common.PlayerFile),
		} {
			info, err := ifs.Stat(path)
			if err != nil || info.Size() == 0 {
				e2eError(fmt.Errorf("exit coop save: invalid output %q: %v", path, err))
				return
			}
		}
		exitData := exitCollideData4DB600(exit)
		e2eLog.Printf("EXIT COOP SAVE: map=%q exit=%p destination=(%.3f,%.3f)", mapName, exit,
			exitData.DestinationX, exitData.DestinationY)
	})
}

func (sc *e2eScenario) ClickLeft(x, y int, name string) {
	sc.Click(image.Point{X: x, Y: y}, seat.MouseButtonLeft, name)
}

func (sc *e2eScenario) ClickSlowLeft(x, y int, name string) {
	sc.ClickSlow(image.Point{X: x, Y: y}, seat.MouseButtonLeft, name)
}

func (sc *e2eScenario) SetPlayerEquipmentPalette(index int, name string) {
	sc.add(0, name, func() {
		if !legacy.Nox_client_selColorSetEquipmentPalette(index) {
			e2eError(fmt.Errorf("cannot set player equipment palette index %d", index))
			return
		}
		e2eLog.Printf("PLAYER EQUIPMENT PALETTE: index=%d", index)
	})
}

func e2eAngToPos(ang float64, dist int) image.Point {
	sz := image.Point{X: 1024, Y: 768}
	rad := (0.5 - ang) * math.Pi
	return image.Point{
		X: sz.X/2 + int(math.Cos(rad)*float64(dist)),
		Y: sz.Y/2 - int(math.Sin(rad)*float64(dist)),
	}
}

func (sc *e2eScenario) runStart(ang float64, dist int, name string) {
	sc.add(0, name, func() {
		pos := e2eAngToPos(ang, dist)
		e2eQueueInput(
			&seat.MouseMoveEvent{Pos: pos, Relative: false},
			&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: true},
		)
	})
}

func (sc *e2eScenario) runDir(ang float64, dist int, name string) {
	sc.add(0, name, func() {
		pos := e2eAngToPos(ang, dist)
		e2eQueueInput(&seat.MouseMoveEvent{Pos: pos, Relative: false})
	})
}

func (sc *e2eScenario) runEnd(dt time.Duration) {
	sc.Input(dt, "", &seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: false})
	sc.Wait(5, "")
}

func (sc *e2eScenario) runFor(ang float64, dist int, dt time.Duration, name string) {
	sc.runStart(ang, dist, name)
	sc.runEnd(dt)
}

const (
	e2eWalkDist = 50
	e2eRunDist  = 200
)

func (sc *e2eScenario) WalkFor(ang float64, dt time.Duration, name string) {
	sc.runFor(ang, e2eWalkDist, dt, name)
}

func (sc *e2eScenario) WalkStart(ang float64, dt time.Duration, name string) {
	sc.runStart(ang, e2eWalkDist, name)
	sc.Wait(dt, "")
}

func (sc *e2eScenario) WalkDir(ang float64, dt time.Duration, name string) {
	sc.runDir(ang, e2eWalkDist, name)
	sc.Wait(dt, "")
}

func (sc *e2eScenario) WalkEnd() {
	sc.runEnd(0)
}

func (sc *e2eScenario) RunFor(ang float64, dt time.Duration, name string) {
	sc.runFor(ang, e2eRunDist, dt, name)
}

func (sc *e2eScenario) RunStart(ang float64, dt time.Duration, name string) {
	sc.runStart(ang, e2eRunDist, name)
	sc.Wait(dt, "")
}

func (sc *e2eScenario) RunDir(ang float64, dt time.Duration, name string) {
	sc.runDir(ang, e2eRunDist, name)
	sc.Wait(dt, "")
}

func (sc *e2eScenario) RunEnd() {
	sc.runEnd(0)
}

func (sc *e2eScenario) Melee(ang float64, name string) {
	sc.add(0, name, func() {
		pos := e2eAngToPos(ang, 20)
		e2eQueueInput(
			&seat.MouseMoveEvent{Pos: pos, Relative: false},
			&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true},
		)
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
}

func e2eMapBaseName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	return strings.ToLower(strings.TrimSuffix(name, filepath.Ext(name)))
}

func (sc *e2eScenario) SwitchMap(mapName, name string) {
	sc.add(0, name, func() {
		if e2eMapBaseName(mapName) == "" {
			e2eError(fmt.Errorf("empty E2E map name"))
			return
		}
		e2e.lavaPlayer = nil
		e2e.lavaHealthBefore = 0
		fileName := mapName
		if filepath.Ext(fileName) == "" {
			fileName += ".map"
		}
		e2eLog.Printf("MAP SWITCH: current=%q requested=%q", legacy.CurrentMapName_409B40(), fileName)
		noxServer.SwitchMap(fileName)
	})
}

func (sc *e2eScenario) WaitMap(mapName, name string) {
	want := e2eMapBaseName(mapName)
	sc.addWhen(0, name, 2400, func() bool {
		return legacy.MapTransitionPending_74E680() == 0 &&
			e2eMapBaseName(legacy.CurrentMapName_409B40()) == want &&
			noxServer.Players.HostUnit() != nil && noxClient.ClientPlayerUnit() != nil && nox_client_isConnected()
	}, func() {
		player := noxServer.Players.HostUnit()
		e2eLog.Printf("MAP READY: map=%q frame=%d player=%p drawable=%p pos=(%.3f,%.3f)",
			legacy.CurrentMapName_409B40(), noxServer.Frame(), player,
			noxClient.ClientPlayerUnit(), player.WorldPosition.X, player.WorldPosition.Y)
	})
}

func (sc *e2eScenario) WaitClientConnected(name string) {
	// addWhen counts engine iterations, matching the original peer wait budget.
	sc.addWhen(0, name, 500, func() bool {
		if noxClient == nil || !nox_client_isConnected() {
			return false
		}
		unit := noxClient.ClientPlayerUnit()
		code := legacy.ClientPlayerNetCode()
		return unit != nil && code > 0 && int(unit.NetCode32) == code
	}, func() {
		e2eLog.Printf("CLIENT CONNECTED: netcode=%d drawable_netcode=%d frame=%d",
			legacy.ClientPlayerNetCode(), noxClient.ClientPlayerUnit().NetCode32, noxServer.Frame())
	})
}

func (sc *e2eScenario) WaitForcedCoopAutosave(name string) {
	sc.add(0, name+" resume", func() {
		if !coopSaveRequested_4DB1B0() {
			return
		}
		// A forced E2E map switch does not generate client input while the
		// cooperative map-entry autosave delay is active. Release that input
		// pause and let the normal server save path finish and clear its gate.
		setTimedCoopPause_413980(0)
		setCoopPaused_413A00(0)
		e2eLog.Printf("FORCED MAP AUTOSAVE: resumed frame=%d", noxServer.Frame())
	})
	sc.addWhen(0, name, 1200, func() bool {
		return !coopSaveRequested_4DB1B0()
	}, func() {
		e2eLog.Printf("FORCED MAP AUTOSAVE: completed frame=%d", noxServer.Frame())
	})
}

func (sc *e2eScenario) CallNoxScriptFunction(function, name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil && legacy.MapTransitionPending_74E680() == 0
	}, func() {
		if function == "" {
			e2eError(fmt.Errorf("empty E2E NoxScript function name"))
			return
		}
		_, index := noxServer.S().NoxScriptVM.FuncByName(function)
		if index < 0 {
			e2eError(fmt.Errorf("NoxScript function %q not found on map %q", function, legacy.CurrentMapName_409B40()))
			return
		}
		player := noxServer.Players.HostUnit()
		if err := noxServer.S().NoxScriptVM.CallByIndex(index, player, player); err != nil {
			e2eError(fmt.Errorf("NoxScript function %q failed: %w", function, err))
			return
		}
		e2eLog.Printf("NOXSCRIPT FUNCTION: map=%q function=%q frame=%d", legacy.CurrentMapName_409B40(), function, noxServer.Frame())
	})
}

func (sc *e2eScenario) RunCon02aNecromancerSetpiece(name string) {
	var (
		arrival       *server.Object
		start         *server.Object
		summonTrigger *server.Object
		necro         *server.Object
		clyde         *server.Object
		host          *server.Object
		player        *server.Player
		initial       map[*server.Object]struct{}
		startFrame    uint32
		arrivalFrame  uint32
		dialogFrame   uint32
		swordHitFrame uint32
		spider        *server.Object
		spiderCode    uint16
		summonEnabled bool
	)
	distanceSquared := func(a, b types.Pointf) float32 {
		dx, dy := a.X-b.X, a.Y-b.Y
		return dx*dx + dy*dy
	}

	sc.addWhen(0, name+" inspect map event", 1200, func() bool {
		return e2eMapBaseName(legacy.CurrentMapName_409B40()) == "con02a" &&
			noxServer.Players.HostUnit() != nil && noxClient.ClientPlayerUnit() != nil &&
			legacy.MapTransitionPending_74E680() == 0
	}, func() {
		_, arrivalIndex := noxServer.S().NoxScriptVM.FuncByName("NecroInPosition")
		_, startIndex := noxServer.S().NoxScriptVM.FuncByName("StartNecroPiece")
		if arrivalIndex < 0 || startIndex < 0 {
			e2eError(fmt.Errorf("Con02A necromancer callbacks are missing: arrival=%d start=%d", arrivalIndex, startIndex))
			return
		}

		host = noxServer.Players.HostUnit()
		drawable := noxClient.ClientPlayerUnit()
		player = noxServer.Players.ByID(int(drawable.NetCode32))
		if player == nil || player.PlayerUnit != host {
			e2eError(fmt.Errorf("Con02A player mapping is invalid: drawable=%p player=%p host=%p", drawable, player, host))
			return
		}

		initial = make(map[*server.Object]struct{})
		bestRank := 4
		bestDistance := float32(math.MaxFloat32)
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			initial[obj] = struct{}{}
			switch {
			case obj.EqualID("Necromancer"):
				necro = obj
			case obj.EqualID("Clyde"):
				clyde = obj
			case obj.EqualID("SummonTrigger"):
				summonTrigger = obj
			}
			if !obj.Class().Has(object.ClassTrigger) || obj.UpdateData == nil {
				continue
			}
			ud := obj.UpdateDataTrigger()
			if ud.ScriptActivate.Func == int32(arrivalIndex) {
				if arrival != nil {
					e2eError(fmt.Errorf("multiple Con02A triggers invoke NecroInPosition"))
					return
				}
				arrival = obj
			}
			if !obj.Flags().Has(object.FlagEnabled) {
				continue
			}
			rank := 4
			switch {
			case ud.ScriptActivate.Func == int32(startIndex):
				rank = 0
			case ud.ScriptCollide.Func == int32(startIndex):
				rank = 1
			case ud.ScriptDeactivate.Func == int32(startIndex):
				rank = 2
			}
			if rank == 4 {
				continue
			}
			distance := distanceSquared(obj.WorldPosition, host.WorldPosition)
			if rank < bestRank || rank == bestRank && distance < bestDistance {
				start, bestRank, bestDistance = obj, rank, distance
			}
		}
		if arrival == nil || start == nil || summonTrigger == nil || necro == nil || clyde == nil {
			e2eError(fmt.Errorf("Con02A event objects missing: arrival=%p start=%p summon=%p Necromancer=%p Clyde=%p",
				arrival, start, summonTrigger, necro, clyde))
			return
		}
		arrivalData := arrival.UpdateDataTrigger()
		if arrival.TriggerCollideTarget() != nil || arrivalData.State != 0 {
			e2eError(fmt.Errorf("Con02A NecroInPosition trigger was consumed before simulation: target=%p state=%d flags=%#x",
				arrival.TriggerCollideTarget(), arrivalData.State, arrivalData.Flags))
			return
		}
		for _, index := range []int{145, 146, 149} {
			value, ok := noxServer.S().NoxScriptVM.GetGlobal(index)
			if !ok || value != 0 {
				e2eError(fmt.Errorf("Con02A event global %d has invalid initial value: value=%#x valid=%t", index, value, ok))
				return
			}
		}
		e2eLog.Printf("CON02A NECROMANCER READY: frame=%d arrival=%v start=%v summon=%v Necromancer=%v start-callback-rank=%d",
			noxServer.Frame(), arrival.WorldPosition, start.WorldPosition, summonTrigger.WorldPosition, necro.WorldPosition, bestRank)
		for _, index := range []int{125, 126, 129, 130} {
			id, _ := noxServer.S().NoxScriptVM.GetGlobal(index)
			actor := noxServer.S().ObjectByScriptID4ECF10(int32(id))
			if actor == nil || actor.UpdateData == nil || actor.HealthData == nil ||
				actor.UpdateDataMonster().DefinitionLoadOptions&0xff00 == 0 || actor.HealthData.Max != 0 || actor.HealthData.Cur != 0 {
				e2eError(fmt.Errorf("Con02A setpiece actor %d was not loaded with its original dormant health: %v", index, actor))
				return
			}
			e2eLog.Printf("CON02A DORMANT ACTOR: id=%q health=%d/%d", actor.ID(), actor.HealthData.Cur, actor.HealthData.Max)
		}
	})
	sc.add(0, name+" enter natural start trigger", func() {
		if arrival.TriggerCollideTarget() != nil || arrival.UpdateDataTrigger().State != 0 {
			e2eError(fmt.Errorf("Con02A arrival was consumed before the setpiece started: target=%p state=%d",
				arrival.TriggerCollideTarget(), arrival.UpdateDataTrigger().State))
			return
		}
		drawable := noxClient.ClientPlayerUnit()
		if drawable == nil || noxClient.Viewport() == nil || host == nil || player == nil {
			e2eError(fmt.Errorf("Con02A start-trigger client state is unavailable"))
			return
		}
		pos := start.WorldPosition
		asObjectS(host).SetPos(pos)
		player.SetViewCenter(pos)
		drawable.SetPos(image.Pt(int(pos.X), int(pos.Y)))
		noxClient.Viewport().World.Max = image.Pt(int(pos.X), int(pos.Y))
		startFrame = noxServer.Frame()
		e2eLog.Printf("CON02A START TRIGGER ENTERED: frame=%d pos=%v trigger=%p callbacks=%d/%d/%d",
			startFrame, pos, start, start.UpdateDataTrigger().ScriptCollide.Func,
			start.UpdateDataTrigger().ScriptActivate.Func, start.UpdateDataTrigger().ScriptDeactivate.Func)
	})

	sc.addWhen(0, name+" wait for setpiece start", 360, func() bool {
		return startFrame != 0 && host != nil && host.Flags().Has(object.FlagNoUpdate)
	}, func() {
		e2eLog.Printf("CON02A SETPIECE STARTED: frame=%d elapsed=%d player-flags=%#x Necromancer=%v",
			noxServer.Frame(), noxServer.Frame()-startFrame, uint32(host.Flags()), necro.WorldPosition)
	})

	sc.addWhen(0, name+" wait for Necromancer arrival", 1200, func() bool {
		return arrival != nil && necro != nil && arrival.TriggerCollideTarget() == necro &&
			arrival.UpdateDataTrigger().State != 0
	}, func() {
		arrivalFrame = noxServer.Frame()
		e2eLog.Printf("CON02A NECROMANCER ARRIVED: frame=%d elapsed=%d pos=%v target=%q state=%d flags=%#x",
			arrivalFrame, arrivalFrame-startFrame, necro.WorldPosition, arrival.TriggerCollideTarget().ID(),
			arrival.UpdateDataTrigger().State, arrival.UpdateDataTrigger().Flags)
	})

	sc.addWhen(0, name+" wait for Necromancer dialog", 1200, func() bool {
		dialog := legacy.NPCDialogWindow_6E6A58()
		if dialog == nil || dialog.GetFlags().IsHidden() {
			return false
		}
		done := dialog.ChildByID(3906)
		return done != nil && !done.GetFlags().IsHidden() && done.GetFlags().IsEnabled()
	}, func() {
		dialogFrame = noxServer.Frame()
		e2eLog.Printf("CON02A NECROMANCER DIALOG READY: frame=%d elapsed=%d", dialogFrame, dialogFrame-arrivalFrame)
	})

	sc.Wait(30, name+" play Necromancer dialog")
	sc.ClickNPCDialogDone(name + " finish Necromancer dialog")

	sc.addWhen(0, name+" wait for NecroDone", 600, func() bool {
		value, ok := noxServer.S().NoxScriptVM.GetGlobal(149)
		return ok && value != 0
	}, func() {
		e2eLog.Printf("CON02A NECROMANCER DIALOG ACKNOWLEDGED: frame=%d elapsed=%d",
			noxServer.Frame(), noxServer.Frame()-dialogFrame)
		e2eLog.Printf("CON02A NECRODONE: frame=%d global149=1", noxServer.Frame())
	})

	sc.addWhen(0, name+" wait for summoned spider", 2400, func() bool {
		if summonTrigger != nil && summonTrigger.Flags().Has(object.FlagEnabled) {
			summonEnabled = true
		}
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if _, existed := initial[obj]; existed || obj.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
				continue
			}
			typ := obj.ObjectTypeC()
			if typ == nil || typ.ID() != "Spider" {
				continue
			}
			code := noxServer.GetUnitNetCode(obj)
			if code <= 0 || code > int(^uint16(0)) || noxClient.Objs.ByNetCode(uint16(code)) == nil {
				continue
			}
			spider, spiderCode = obj, uint16(code)
			return true
		}
		return false
	}, func() {
		arrivals, arrivalsOK := noxServer.S().NoxScriptVM.GetGlobal(145)
		summoned, summonedOK := noxServer.S().NoxScriptVM.GetGlobal(146)
		dialogDone, dialogDoneOK := noxServer.S().NoxScriptVM.GetGlobal(149)
		if !arrivalsOK || arrivals < 4 || !summonedOK || summoned == 0 || !dialogDoneOK || dialogDone == 0 {
			e2eError(fmt.Errorf("Con02A summon globals are invalid: arrivals=%d/%t summoned=%#x/%t dialog=%#x/%t",
				arrivals, arrivalsOK, summoned, summonedOK, dialogDone, dialogDoneOK))
			return
		}
		if !summonEnabled {
			e2eError(fmt.Errorf("Con02A SummonTrigger was never enabled"))
			return
		}
		if dialog := legacy.NPCDialogWindow_6E6A58(); dialog != nil && !dialog.GetFlags().IsHidden() {
			e2eError(fmt.Errorf("Con02A Necromancer dialog remained visible after NecroDone"))
			return
		}
		if spider == nil || spiderCode == 0 || noxClient.Objs.ByNetCode(spiderCode) == nil {
			e2eError(fmt.Errorf("Con02A summoned spider is not synchronized: spider=%p code=%#x drawable=%p",
				spider, spiderCode, noxClient.Objs.ByNetCode(spiderCode)))
			return
		}
		health, maximum := spider.Health()
		if health <= 0 || maximum <= 0 || spider.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			e2eError(fmt.Errorf("Con02A summoned spider is not alive: health=%d/%d flags=%#x",
				health, maximum, uint32(spider.Flags())))
			return
		}
		want := types.Ptf(1374, 3207)
		if distanceSquared(spider.WorldPosition, want) > 96*96 {
			e2eError(fmt.Errorf("Con02A spider spawned too far from the scripted location: pos=%v want=%v", spider.WorldPosition, want))
			return
		}
		e2eLog.Printf("CON02A NECROMANCER SUMMON VERIFIED: frame=%d start=%d elapsed=%d arrivals=%d spider=%p wire=%#x pos=%v health=%d/%d client=%p dialog-closed=true player-frozen=%t",
			noxServer.Frame(), startFrame, noxServer.Frame()-startFrame, arrivals, spider, spiderCode,
			spider.WorldPosition, health, maximum, noxClient.Objs.ByNetCode(spiderCode), host.Flags().Has(object.FlagNoUpdate))
	})
	// The original Con02a map script keeps the player frozen through the summon and
	// attack; only SetpieceOver removes the Necromancer and releases control.
	sc.addWhen(0, name+" wait for natural setpiece completion", 2400, func() bool {
		// A guard's enemy probe can also invoke NecroHit. Require the real Sword
		// damage prefix rather than relying only on the script's global 148.
		if swordHitFrame == 0 && noxServer.Objs.GetObjectByID("Necromancer") == necro {
			update := necro.UpdateDataMonster()
			weapon := necro.DamageSource
			if weapon != nil && weapon.InvHolder == clyde && weapon.Class().Has(object.ClassWeapon) &&
				weapon.ObjectTypeC() != nil && weapon.ObjectTypeC().ID() == "Sword" &&
				update.LastHitKind == 1 && update.LastHitCode == uint32(weapon.TypeInd) &&
				necro.DamageType == uint32(object.DamageBlade) {
				swordHitFrame = necro.DamageFrame
				health, maximum := necro.Health()
				e2eLog.Printf("CON02A NPC SWORD HIT VERIFIED: frame=%d source=%q weapon-type=%d hit-latch=%d health=%d/%d",
					swordHitFrame, clyde.ID(), weapon.TypeInd, update.LastHitKind, health, maximum)
			}
		}
		hit, ok := noxServer.S().NoxScriptVM.GetGlobal(148)
		return ok && hit != 0 && noxServer.Objs.GetObjectByID("Necromancer") == nil &&
			!host.Flags().Has(object.FlagNoUpdate) && inGameHUDHidden_477600() == 0
	}, func() {
		if swordHitFrame == 0 {
			e2eError(fmt.Errorf("Con02A setpiece ended without a real Clyde Sword hit"))
			return
		}
		if dialog := legacy.NPCDialogWindow_6E6A58(); dialog != nil && !dialog.GetFlags().IsHidden() {
			e2eError(fmt.Errorf("Con02A Necromancer dialog remained visible after the setpiece ended"))
			return
		}
		e2eLog.Printf("CON02A NECROMANCER SETPIECE COMPLETED: frame=%d elapsed=%d sword-hit-frame=%d necro-hit=true necro-removed=true player-released=true dialog-closed=true cinematic=false",
			noxServer.Frame(), noxServer.Frame()-startFrame, swordHitFrame)
	})
}

func (sc *e2eScenario) RunCon02aCharmWolfSetpiece(name string) {
	var (
		start          *server.Object
		pepper         *server.Object
		henrick        *server.Object
		host           *server.Object
		player         *server.Player
		startIndex     int
		startFrame     uint32
		attackFrame    uint32
		charmFrame     uint32
		pepperWireCode uint16
		pepperDormant  bool
	)
	distanceSquared := func(a, b types.Pointf) float32 {
		dx, dy := a.X-b.X, a.Y-b.Y
		return dx*dx + dy*dy
	}

	sc.addWhen(0, name+" inspect map event", 1200, func() bool {
		return e2eMapBaseName(legacy.CurrentMapName_409B40()) == "con02a" &&
			noxServer.Players.HostUnit() != nil && noxClient.ClientPlayerUnit() != nil &&
			legacy.MapTransitionPending_74E680() == 0
	}, func() {
		vm := &noxServer.S().NoxScriptVM
		for _, function := range []string{
			"SetupCreatures", "StartWolfAttack", "ActivateWolf", "HenrickWarning", "CharmPepper", "CharmEnd",
		} {
			fn, index := vm.FuncByName(function)
			if fn == nil || index < 0 {
				e2eError(fmt.Errorf("Con02A Charm callback %q is missing", function))
				return
			}
			if function == "StartWolfAttack" {
				startIndex = index
			}
		}

		host = noxServer.Players.HostUnit()
		drawable := noxClient.ClientPlayerUnit()
		player = noxServer.Players.ByID(int(drawable.NetCode32))
		if player == nil || player.PlayerUnit != host {
			e2eError(fmt.Errorf("Con02A Charm player mapping is invalid: drawable=%p player=%p host=%p", drawable, player, host))
			return
		}

		bestDistance := float32(math.MaxFloat32)
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			switch {
			case obj.EqualID("Pepper"):
				pepper = obj
			case obj.EqualID("Henrick"):
				henrick = obj
			}
		}
		if pepper == nil || henrick == nil {
			e2eError(fmt.Errorf("Con02A Charm actors are missing: Pepper=%p Henrick=%p", pepper, henrick))
			return
		}

		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if !obj.Class().Has(object.ClassTrigger) || obj.UpdateData == nil || !obj.Flags().Has(object.FlagEnabled) {
				continue
			}
			data := obj.UpdateDataTrigger()
			if data.ScriptCollide.Func != int32(startIndex) {
				continue
			}
			distance := distanceSquared(obj.WorldPosition, henrick.WorldPosition)
			if start == nil || distance < bestDistance {
				start, bestDistance = obj, distance
			}
		}
		if start == nil {
			e2eError(fmt.Errorf("Con02A StartWolfAttack collision trigger is missing or disabled"))
			return
		}
		if !pepper.Class().Has(object.ClassMonster) || pepper.UpdateData == nil || pepper.HealthData == nil ||
			!henrick.Class().Has(object.ClassMonster) || henrick.UpdateData == nil {
			e2eError(fmt.Errorf("Con02A Charm actors are not initialized monsters: Pepper=%#x/%p Henrick=%#x/%p",
				uint32(pepper.Class()), pepper.UpdateData, uint32(henrick.Class()), henrick.UpdateData))
			return
		}
		for _, index := range []int{220, 221} {
			value, ok := vm.GetGlobal(index)
			if !ok || value != 0 {
				e2eError(fmt.Errorf("Con02A Charm global %d has invalid initial value: value=%#x valid=%t", index, value, ok))
				return
			}
		}
		if pepper.ObjOwner != host || pepper.FindOwnerChainPlayer() != host {
			e2eError(fmt.Errorf("Con02A Pepper setup ownership is invalid: direct=%p chain=%p host=%p",
				pepper.ObjOwner, pepper.FindOwnerChainPlayer(), host))
			return
		}
		wireCode := noxServer.GetUnitNetCode(pepper)
		if wireCode <= 0 || wireCode > int(^uint16(0)) {
			e2eError(fmt.Errorf("Con02A Pepper has invalid wire code: %d", wireCode))
			return
		}
		pepperWireCode = uint16(wireCode)
		pepperDormant = pepper.UpdateDataMonster().DefinitionLoadOptions&0xff00 != 0
		health, maximum := pepper.Health()
		if pepperDormant && (health != 0 || maximum != 0) ||
			!pepperDormant && (health <= 0 || maximum <= 0) ||
			pepper.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			e2eError(fmt.Errorf("Con02A Pepper initial health is invalid: dormant=%t health=%d/%d flags=%#x",
				pepperDormant, health, maximum, uint32(pepper.Flags())))
			return
		}
		e2eLog.Printf("CON02A CHARM READY: frame=%d trigger=%v Pepper=%v Henrick=%v wire=%#x owner=%p client=%p callbacks=start:%d dormant=%t health=%d/%d",
			noxServer.Frame(), start.WorldPosition, pepper.WorldPosition, henrick.WorldPosition, pepperWireCode, pepper.ObjOwner,
			noxClient.Objs.ByNetCode(pepperWireCode), startIndex, pepperDormant, health, maximum)
	})

	sc.add(0, name+" enter natural wolf trigger", func() {
		if start == nil || pepper == nil || henrick == nil || host == nil || player == nil {
			e2eError(fmt.Errorf("Con02A Charm setup did not complete"))
			return
		}
		drawable := noxClient.ClientPlayerUnit()
		if drawable == nil || noxClient.Viewport() == nil {
			e2eError(fmt.Errorf("Con02A Charm client state is unavailable"))
			return
		}
		pos := start.WorldPosition
		asObjectS(host).SetPos(pos)
		player.SetViewCenter(pos)
		drawable.SetPos(image.Pt(int(pos.X), int(pos.Y)))
		noxClient.Viewport().World.Max = image.Pt(int(pos.X), int(pos.Y))
		startFrame = noxServer.Frame()
		e2eLog.Printf("CON02A CHARM TRIGGER ENTERED: frame=%d pos=%v trigger=%p", startFrame, pos, start)
	})

	sc.addWhen(0, name+" wait for Pepper attack", 240, func() bool {
		if startFrame == 0 || pepper == nil || host == nil {
			return false
		}
		started, ok := noxServer.S().NoxScriptVM.GetGlobal(220)
		return ok && started != 0 && host.Flags().Has(object.FlagNoUpdate)
	}, func() {
		attackFrame = noxServer.Frame()
		update := pepper.UpdateDataMonster()
		if math.Abs(float64(update.Aggression-0.83)) > 0.001 || math.Abs(float64(update.ConfiguredAggression-0.83)) > 0.001 {
			e2eError(fmt.Errorf("Con02A Pepper did not enter the scripted attack: aggression=%g/%g",
				update.Aggression, update.ConfiguredAggression))
			return
		}
		if start.Flags().Has(object.FlagEnabled) {
			e2eError(fmt.Errorf("Con02A wolf trigger group stayed enabled after activation: flags=%#x", uint32(start.Flags())))
			return
		}
		e2eLog.Printf("CON02A PEPPER ATTACK STARTED: frame=%d elapsed=%d aggression=%g player-frozen=%t",
			attackFrame, attackFrame-startFrame, update.Aggression, host.Flags().Has(object.FlagNoUpdate))
	})

	sc.addWhen(0, name+" wait for Charm effect", 240, func() bool {
		if attackFrame == 0 || pepper == nil || henrick == nil || host == nil {
			return false
		}
		pulses, ok := noxServer.S().NoxScriptVM.GetGlobal(221)
		return ok && pulses > 0 && pulses < 60 && host.Flags().Has(object.FlagNoUpdate) &&
			pepper.Flags().Has(object.FlagNoUpdate) && henrick.Flags().Has(object.FlagNoUpdate)
	}, func() {
		charmFrame = noxServer.Frame()
		pulses, _ := noxServer.S().NoxScriptVM.GetGlobal(221)
		if noxClient.Objs.ByNetCode(pepperWireCode) == nil {
			e2eError(fmt.Errorf("Con02A Pepper drawable disappeared during Charm: wire=%#x", pepperWireCode))
			return
		}
		e2eLog.Printf("CON02A CHARM EFFECT STARTED: frame=%d elapsed-from-attack=%d pulses=%d Pepper-frozen=%t Henrick-frozen=%t",
			charmFrame, charmFrame-attackFrame, pulses, pepper.Flags().Has(object.FlagNoUpdate), henrick.Flags().Has(object.FlagNoUpdate))
	})

	sc.addWhen(0, name+" wait for Charm completion", 240, func() bool {
		if charmFrame == 0 || pepper == nil || henrick == nil || host == nil {
			return false
		}
		pulses, ok := noxServer.S().NoxScriptVM.GetGlobal(221)
		return ok && pulses >= 60 && !host.Flags().Has(object.FlagNoUpdate) &&
			!pepper.Flags().Has(object.FlagNoUpdate) && !henrick.Flags().Has(object.FlagNoUpdate)
	}, func() {
		started, startedOK := noxServer.S().NoxScriptVM.GetGlobal(220)
		pulses, pulsesOK := noxServer.S().NoxScriptVM.GetGlobal(221)
		if !startedOK || started == 0 || !pulsesOK || pulses != 60 {
			e2eError(fmt.Errorf("Con02A Charm globals are invalid after completion: started=%d/%t pulses=%d/%t",
				started, startedOK, pulses, pulsesOK))
			return
		}
		if pepper.ObjOwner != host || pepper.FindOwnerChainPlayer() != host {
			e2eError(fmt.Errorf("Con02A Pepper ownership was not restored: direct=%p chain=%p host=%p",
				pepper.ObjOwner, pepper.FindOwnerChainPlayer(), host))
			return
		}
		update := pepper.UpdateDataMonster()
		if math.Abs(float64(update.Aggression-0.16)) > 0.001 || math.Abs(float64(update.ConfiguredAggression-0.16)) > 0.001 {
			e2eError(fmt.Errorf("Con02A Pepper did not become friendly: aggression=%g/%g",
				update.Aggression, update.ConfiguredAggression))
			return
		}
		head := update.AIStackHead()
		if head == nil || head.Type() != ai.ACTION_ESCORT || head.ArgObj(2) != henrick {
			var action ai.ActionType
			var target *server.Object
			if head != nil {
				action, target = head.Type(), head.ArgObj(2)
			}
			e2eError(fmt.Errorf("Con02A Pepper did not follow Henrick after Charm: action=%s target=%p Henrick=%p",
				action, target, henrick))
			return
		}
		health, maximum := pepper.Health()
		// The original tutorial Wolf is dormant/invulnerable (Cur=Max=0),
		// not dead. Verify that state survives Charm rather than requiring HP.
		if pepperDormant && (health != 0 || maximum != 0) ||
			!pepperDormant && (health <= 0 || maximum <= 0) ||
			pepper.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			e2eError(fmt.Errorf("Con02A Pepper is not alive after Charm: health=%d/%d flags=%#x",
				health, maximum, uint32(pepper.Flags())))
			return
		}
		if noxClient.Objs.ByNetCode(pepperWireCode) == nil {
			e2eError(fmt.Errorf("Con02A Pepper is not synchronized after Charm: wire=%#x", pepperWireCode))
			return
		}
		e2eLog.Printf("CON02A CHARM WOLF VERIFIED: frame=%d total-elapsed=%d pulses=%d aggression=%g owner=%p follow=%q health=%d/%d dormant=%t client=%p",
			noxServer.Frame(), noxServer.Frame()-startFrame, pulses, update.Aggression, pepper.ObjOwner,
			head.ArgObj(2).ID(), health, maximum, pepperDormant, noxClient.Objs.ByNetCode(pepperWireCode))
	})
}

func (sc *e2eScenario) RunWar01aWizardSetpiece(name string) {
	type npcState struct {
		id           string
		obj          *server.Object
		initialPos   types.Pointf
		initialFlags object.Flags
		initialAI    int8
		changed      bool
	}
	var (
		startFrame uint32
		polygonID  uint32
		host       *server.Object
		player     *server.Player
		npcs       [3]npcState
	)

	sc.addWhen(0, name+" enter polygon", 1200, func() bool {
		return noxClient.ClientPlayerUnit() != nil && noxClient.Viewport() != nil &&
			noxServer.Players.HostUnit() != nil && legacy.FirstActiveMapPolygon_4210A0() != nil &&
			legacy.MapTransitionPending_74E680() == 0
	}, func() {
		if got := strings.ToLower(legacy.CurrentMapName_409B40()); got != "war01a" {
			e2eError(fmt.Errorf("War01a setpiece simulation is on map %q", got))
			return
		}
		_, functionIndex := noxServer.S().NoxScriptVM.FuncByName("StartWizardSetpiece")
		if functionIndex < 0 {
			e2eError(fmt.Errorf("StartWizardSetpiece is missing"))
			return
		}

		var (
			polygon *legacy.Nox_player_polygon_check_data
			inside  [2]int32
		)
		for cur := legacy.FirstActiveMapPolygon_4210A0(); cur != nil; cur = legacy.NextActiveMapPolygon_4210E0(cur) {
			if int32(cur.Words[legacy.MapPolygonEnterFunctionWord]) == int32(functionIndex) {
				if point, ok := e2ePolygonInsidePoint(cur); ok {
					polygon, inside = cur, point
				}
			}
		}
		if polygon == nil {
			e2eError(fmt.Errorf("War01A:Setpiece polygon with StartWizardSetpiece callback is missing"))
			return
		}
		polygonID = polygon.Words[legacy.MapPolygonIndexWord]
		minX, minY := int32(polygon.Words[legacy.MapPolygonMinXWord]), int32(polygon.Words[legacy.MapPolygonMinYWord])
		maxX, maxY := int32(polygon.Words[legacy.MapPolygonMaxXWord]), int32(polygon.Words[legacy.MapPolygonMaxYWord])
		midX, midY := (minX+maxX)/2, (minY+maxY)/2
		var outside [2]int32
		outsideFound := false
		for pad := int32(1); pad <= 512 && !outsideFound; pad++ {
			for _, point := range [][2]int32{
				{minX - pad, midY}, {maxX + pad, midY}, {midX, minY - pad}, {midX, maxY + pad},
				{minX - pad, minY - pad}, {maxX + pad, minY - pad},
				{minX - pad, maxY + pad}, {maxX + pad, maxY + pad},
			} {
				if polygonAtIntPointNative4217B0(point, 0) == nil {
					outside, outsideFound = point, true
					break
				}
			}
		}
		if !outsideFound {
			e2eError(fmt.Errorf("could not find a safe point adjacent to War01A:Setpiece bounds=(%d,%d)-(%d,%d)", minX, minY, maxX, maxY))
			return
		}

		drawable := noxClient.ClientPlayerUnit()
		player = noxServer.Players.ByID(int(drawable.NetCode32))
		host = noxServer.Players.HostUnit()
		if player == nil || host == nil || player.PlayerUnit != host {
			e2eError(fmt.Errorf("War01a setpiece player mapping is invalid: drawable=%p player=%p host=%p", drawable, player, host))
			return
		}
		for i, id := range []string{"War01A:Jerry", "War01A:Bryan", "War01A:Wizard"} {
			var found *server.Object
			for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
				if obj.EqualID(id) {
					found = obj
					break
				}
			}
			if found == nil || !found.Class().Has(object.ClassMonster) {
				e2eError(fmt.Errorf("War01a setpiece NPC %q is missing", id))
				return
			}
			npcs[i] = npcState{
				id: id, obj: found, initialPos: found.WorldPosition, initialFlags: found.Flags(),
				initialAI: found.UpdateDataMonster().AIStackIndex,
			}
		}
		if latch, ok := noxServer.S().NoxScriptVM.GetGlobal(135); !ok || latch != 0 {
			e2eError(fmt.Errorf("War01a setpiece already started before polygon entry: global135=%#x valid=%t", latch, ok))
			return
		}

		// Establish a real client-side outside state first, then cross into the
		// setpiece and let the normal server polygon callback dispatch the script.
		outsidePos := types.Ptf(float32(outside[0]), float32(outside[1]))
		asObjectS(host).SetPos(outsidePos)
		drawable.SetPos(image.Pt(int(outside[0]), int(outside[1])))
		noxClient.Viewport().World.Max = image.Pt(int(outside[0]), int(outside[1]))
		player.SetLocalPolygonID(playerPolygonUninitialized421C70)
		if !e2eRunClientPolygonDrawColor() {
			return
		}
		if player.LocalPolygonID() != 0 {
			e2eError(fmt.Errorf("War01a setpiece outside transition selected polygon %d", player.LocalPolygonID()))
			return
		}
		player.SetCurrentPolygonID(0)

		insidePos := types.Ptf(float32(inside[0]), float32(inside[1]))
		asObjectS(host).SetPos(insidePos)
		drawable.SetPos(image.Pt(int(inside[0]), int(inside[1])))
		noxClient.Viewport().World.Max = image.Pt(int(inside[0]), int(inside[1]))
		player.SetLocalPolygonID(playerPolygonUninitialized421C70)
		if !e2eRunClientPolygonDrawColor() {
			return
		}
		if player.LocalPolygonID() != polygonID {
			e2eError(fmt.Errorf("War01a setpiece client entry selected polygon %d, want %d", player.LocalPolygonID(), polygonID))
			return
		}
		noxServer.questCheckSecretAreaNative421C70(host)
		startFrame = noxServer.Frame()
		latch, ok := noxServer.S().NoxScriptVM.GetGlobal(135)
		if player.CurrentPolygonID() != polygonID || !ok || latch == 0 || !host.Flags().Has(object.FlagNoUpdate) {
			e2eError(fmt.Errorf("War01a setpiece did not start naturally: polygon=%d/%d latch=%#x valid=%t player-flags=%#x",
				player.CurrentPolygonID(), polygonID, latch, ok, uint32(host.Flags())))
			return
		}
		e2eLog.Printf("WAR01A SETPIECE STARTED: frame=%d polygon=%d point=%v latch=%#x player-flags=%#x",
			startFrame, polygonID, inside, latch, uint32(host.Flags()))
	})

	sc.addWhen(0, name+" wait for release", 3600, func() bool {
		if startFrame == 0 || host == nil || player == nil {
			return false
		}
		for i := range npcs {
			state := &npcs[i]
			obj := state.obj
			if obj == nil {
				continue
			}
			changed := obj.WorldPosition != state.initialPos || obj.Flags() != state.initialFlags ||
				obj.UpdateDataMonster().AIStackIndex != state.initialAI
			if changed && !state.changed {
				state.changed = true
				e2eLog.Printf("WAR01A SETPIECE NPC ACTED: frame=%d id=%q pos=%v->%v flags=%#x->%#x ai=%d->%d",
					noxServer.Frame(), state.id, state.initialPos, obj.WorldPosition,
					uint32(state.initialFlags), uint32(obj.Flags()), state.initialAI, obj.UpdateDataMonster().AIStackIndex)
			}
		}
		return noxServer.Frame() > startFrame+45 && !host.Flags().Has(object.FlagNoUpdate)
	}, func() {
		e2eLog.Printf("WAR01A SETPIECE PLAYER RELEASED: frame=%d elapsed=%d player-flags=%#x",
			noxServer.Frame(), noxServer.Frame()-startFrame, uint32(host.Flags()))
	})

	sc.Wait(90, name+" settle after release")
	sc.add(0, name+" verify completion", func() {
		if host == nil || player == nil || startFrame == 0 {
			e2eError(fmt.Errorf("War01a setpiece completion state is missing"))
			return
		}
		if host.Flags().Has(object.FlagNoUpdate) {
			e2eError(fmt.Errorf("War01a setpiece left the player frozen: flags=%#x", uint32(host.Flags())))
			return
		}
		var unchanged []string
		for i := range npcs {
			if !npcs[i].changed {
				unchanged = append(unchanged, npcs[i].id)
			}
		}
		if len(unchanged) != 0 {
			e2eError(fmt.Errorf("War01a setpiece did not exercise all three NPCs: unchanged=%v", unchanged))
			return
		}
		latch, ok := noxServer.S().NoxScriptVM.GetGlobal(135)
		if !ok || latch == 0 {
			e2eError(fmt.Errorf("War01a setpiece completion latch is invalid: global135=%#x valid=%t", latch, ok))
			return
		}
		for i := range npcs {
			state := &npcs[i]
			e2eLog.Printf("WAR01A SETPIECE NPC FINAL: id=%q pos=%v flags=%#x enabled=%t ai=%d",
				state.id, state.obj.WorldPosition, uint32(state.obj.Flags()), state.obj.Flags().Has(object.FlagEnabled),
				state.obj.UpdateDataMonster().AIStackIndex)
		}
		e2eLog.Printf("WAR01A SETPIECE VERIFIED: start=%d end=%d elapsed=%d polygon=%d latch=%#x three-npcs=true player-released=true",
			startFrame, noxServer.Frame(), noxServer.Frame()-startFrame, polygonID, latch)
	})
}

func (sc *e2eScenario) RunCon01aBearSetpiece(name string) {
	var (
		startFrame    uint32
		polygonID     uint32
		inside        [2]int32
		host          *server.Object
		player        *server.Player
		bear          *server.Object
		bearCode      uint16
		initialHealth int
		damageSeen    bool
		clientSeen    bool
		clientDamage  int16
		clientHitSeen bool
	)

	sc.addWhen(0, name+" enter polygon", 1200, func() bool {
		return noxClient.ClientPlayerUnit() != nil && noxClient.Viewport() != nil &&
			noxServer.Players.HostUnit() != nil && legacy.FirstActiveMapPolygon_4210A0() != nil &&
			legacy.MapTransitionPending_74E680() == 0
	}, func() {
		if got := strings.ToLower(legacy.CurrentMapName_409B40()); got != "con01a" {
			e2eError(fmt.Errorf("Con01a bear setpiece simulation is on map %q", got))
			return
		}
		_, functionIndex := noxServer.S().NoxScriptVM.FuncByName("BeginCollapseSetPiece")
		if functionIndex < 0 {
			e2eError(fmt.Errorf("BeginCollapseSetPiece is missing"))
			return
		}

		var polygon *legacy.Nox_player_polygon_check_data
		for cur := legacy.FirstActiveMapPolygon_4210A0(); cur != nil; cur = legacy.NextActiveMapPolygon_4210E0(cur) {
			if int32(cur.Words[legacy.MapPolygonEnterFunctionWord]) != int32(functionIndex) {
				continue
			}
			if point, ok := e2ePolygonInsidePoint(cur); ok {
				if polygon != nil {
					e2eError(fmt.Errorf("multiple Con01A polygons invoke BeginCollapseSetPiece"))
					return
				}
				polygon, inside = cur, point
			}
		}
		if polygon == nil {
			e2eError(fmt.Errorf("Con01A collapse polygon with BeginCollapseSetPiece callback is missing"))
			return
		}
		polygonID = polygon.Words[legacy.MapPolygonIndexWord]

		drawable := noxClient.ClientPlayerUnit()
		player = noxServer.Players.ByID(int(drawable.NetCode32))
		host = noxServer.Players.HostUnit()
		if player == nil || host == nil || player.PlayerUnit != host {
			e2eError(fmt.Errorf("Con01a bear setpiece player mapping is invalid: drawable=%p player=%p host=%p", drawable, player, host))
			return
		}
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if obj.EqualID("BigSpider") {
				bear = obj
				break
			}
		}
		if bear == nil || !bear.Class().Has(object.ClassMonster) || bear.ObjectTypeC() == nil || bear.ObjectTypeC().ID() != "Bear" {
			e2eError(fmt.Errorf("Con01A BigSpider bear is missing or has the wrong type: bear=%p", bear))
			return
		}
		initialHealth, _ = bear.Health()
		if initialHealth <= 0 || host.Flags().Has(object.FlagNoUpdate) {
			e2eError(fmt.Errorf("Con01A bear setpiece has invalid initial state: health=%d player-flags=%#x", initialHealth, uint32(host.Flags())))
			return
		}
		wireCode := noxServer.GetUnitNetCode(bear)
		if wireCode <= 0 || wireCode > int(^uint16(0)) {
			e2eError(fmt.Errorf("Con01A bear setpiece has invalid bear wire code: %d", wireCode))
			return
		}
		bearCode = uint16(wireCode)
		outside, entryInside, ok := e2ePolygonEntryPoints(polygon, bear.WorldPosition, func(point [2]int32) bool {
			return noxServer.MapTraceRayAt(
				types.Ptf(float32(point[0]), float32(point[1])), bear.WorldPosition, nil, nil, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows|server.MapTraceSightBlockingWallsOnly,
			)
		})
		if !ok {
			e2eError(fmt.Errorf("could not find a safe Con01A collapse entry adjacent to the bear at %v", bear.WorldPosition))
			return
		}
		inside = entryInside

		// Establish a real client-side outside state first, then cross into the
		// collapse polygon and let the normal server callback start the timers.
		outsidePos := types.Ptf(float32(outside[0]), float32(outside[1]))
		asObjectS(host).SetPos(outsidePos)
		player.SetViewCenter(outsidePos)
		drawable.SetPos(image.Pt(int(outside[0]), int(outside[1])))
		noxClient.Viewport().World.Max = image.Pt(int(outside[0]), int(outside[1]))
		player.SetLocalPolygonID(playerPolygonUninitialized421C70)
		if !e2eRunClientPolygonDrawColor() {
			return
		}
		if player.LocalPolygonID() != 0 {
			e2eError(fmt.Errorf("Con01a collapse outside transition selected polygon %d", player.LocalPolygonID()))
			return
		}
		player.SetCurrentPolygonID(0)

		e2eLog.Printf("CON01A BEAR SETPIECE READY: frame=%d polygon=%d outside=%v inside=%v bear=%p bear-pos=%v wire=%#x type=%q health=%d flags=%#x class=%#x sync=%#x/%#x",
			noxServer.Frame(), polygonID, outside, inside, bear, bear.WorldPosition, bearCode, bear.ObjectTypeC().ID(), initialHealth,
			uint32(bear.Flags()), uint32(bear.Class()), bear.KnownPlayerMask, bear.PendingSyncMask)
	})

	sc.Wait(3, name+" settle outside collapse polygon")
	sc.add(0, name+" cross collapse polygon boundary", func() {
		drawable := noxClient.ClientPlayerUnit()
		if drawable == nil || noxClient.Viewport() == nil || host == nil || player == nil {
			e2eError(fmt.Errorf("Con01a collapse client entry state is unavailable"))
			return
		}
		insidePos := types.Ptf(float32(inside[0]), float32(inside[1]))
		asObjectS(host).SetPos(insidePos)
		player.SetViewCenter(insidePos)
		drawable.SetPos(image.Pt(int(inside[0]), int(inside[1])))
		noxClient.Viewport().World.Max = image.Pt(int(inside[0]), int(inside[1]))
		player.SetLocalPolygonID(playerPolygonUninitialized421C70)
		if !e2eRunClientPolygonDrawColor() {
			return
		}
		if player.LocalPolygonID() != polygonID {
			e2eError(fmt.Errorf("Con01a collapse client entry selected polygon %d, want %d", player.LocalPolygonID(), polygonID))
			return
		}
		noxServer.questCheckSecretAreaNative421C70(host)
		startFrame = noxServer.Frame()
		if player.CurrentPolygonID() != polygonID || !host.Flags().Has(object.FlagNoUpdate) {
			e2eError(fmt.Errorf("Con01a collapse setpiece did not start naturally: polygon=%d/%d player-flags=%#x",
				player.CurrentPolygonID(), polygonID, uint32(host.Flags())))
			return
		}
		clientSeen = noxClient.Objs.ByNetCode(bearCode) != nil
		e2eLog.Printf("CON01A BEAR SETPIECE STARTED: frame=%d polygon=%d point=%v bear=%p drawable=%p wire=%#x type=%q health=%d player-flags=%#x",
			startFrame, polygonID, inside, bear, noxClient.Objs.ByNetCode(bearCode), bearCode,
			bear.ObjectTypeC().ID(), initialHealth, uint32(host.Flags()))
	})

	sc.addWhen(0, name+" wait for bear damage and player release", 3600, func() bool {
		if startFrame == 0 || host == nil || bear == nil {
			return false
		}
		health, _ := bear.Health()
		if noxClient.Objs.ByNetCode(bearCode) != nil {
			clientSeen = true
		}
		if delta, ok := legacy.HealthChangeForDrawable(uint32(bearCode)); ok && delta < 0 {
			clientDamage = delta
			clientHitSeen = true
		}
		if health < initialHealth && !damageSeen {
			damageSeen = true
			e2eLog.Printf("CON01A BEAR DAMAGED: frame=%d health=%d->%d flags=%#x client-visible=%t client-damage=%d",
				noxServer.Frame(), initialHealth, health, uint32(bear.Flags()), clientSeen, clientDamage)
		}
		defeated := health <= 0 || bear.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
		return defeated && noxServer.Frame() > startFrame+100 && !host.Flags().Has(object.FlagNoUpdate)
	}, func() {
		health, _ := bear.Health()
		e2eLog.Printf("CON01A BEAR SETPIECE RELEASED: frame=%d elapsed=%d health=%d flags=%#x player-flags=%#x",
			noxServer.Frame(), noxServer.Frame()-startFrame, health, uint32(bear.Flags()), uint32(host.Flags()))
	})

	sc.Wait(30, name+" settle after release")
	sc.add(0, name+" verify completion", func() {
		if host == nil || player == nil || bear == nil || startFrame == 0 {
			e2eError(fmt.Errorf("Con01a bear setpiece completion state is missing"))
			return
		}
		health, _ := bear.Health()
		if !damageSeen || health > 0 {
			e2eError(fmt.Errorf("Con01a scripted bear did not take lethal damage: health=%d->%d flags=%#x",
				initialHealth, health, uint32(bear.Flags())))
			return
		}
		if !clientSeen || !clientHitSeen || clientDamage != int16(-initialHealth) {
			e2eError(fmt.Errorf("Con01a scripted bear damage was not visible to the client: drawable=%t hit=%t delta=%d want=%d",
				clientSeen, clientHitSeen, clientDamage, -initialHealth))
			return
		}
		if host.Flags().Has(object.FlagNoUpdate) {
			e2eError(fmt.Errorf("Con01a bear setpiece left the player frozen: flags=%#x", uint32(host.Flags())))
			return
		}
		e2eLog.Printf("CON01A BEAR SETPIECE VERIFIED: start=%d end=%d elapsed=%d polygon=%d health=%d->%d client-damage=%d bear-defeated=true player-released=true",
			startFrame, noxServer.Frame(), noxServer.Frame()-startFrame, polygonID, initialHealth, health, clientDamage)
	})
}

func wizard1UrchinStats() (int, int, *server.Object) {
	var horvath *server.Object
	var urchins, health int
	for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
		if obj.EqualID("Horvath") {
			horvath = obj
		}
		typ := obj.ObjectTypeC()
		if typ == nil || typ.ID() != "Urchin" || obj.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			continue
		}
		urchins++
		cur, _ := obj.Health()
		health += cur
	}
	return urchins, health, horvath
}

func wizard1UrchinObjects() []*server.Object {
	var out []*server.Object
	for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
		typ := obj.ObjectTypeC()
		if typ != nil && typ.ID() == "Urchin" {
			out = append(out, obj)
		}
	}
	return out
}

func (sc *e2eScenario) CaptureWizard1Urchins(name string) {
	sc.add(0, name, func() {
		count, health, horvath := wizard1UrchinStats()
		if horvath == nil || count < 12 {
			e2eError(fmt.Errorf("WIZARD1 setup incomplete: Horvath=%p Urchins=%d", horvath, count))
			return
		}
		sc.wizard1InitialUrchins = make(map[*server.Object]struct{})
		for _, obj := range wizard1UrchinObjects() {
			sc.wizard1InitialUrchins[obj] = struct{}{}
		}
		sc.wizard1UrchinsBefore, sc.wizard1UrchinHPBefore = count, health
		e2eLog.Printf("WIZARD1 LIGHTNING BASELINE: frame=%d Urchins=%d HP=%d", noxServer.Frame(), count, health)
	})
}

func (sc *e2eScenario) EnterWizard1UrchinSetupTrigger(name string) {
	sc.add(0, name, func() {
		player := noxServer.Players.HostUnit()
		if player == nil {
			e2eError(fmt.Errorf("Wizard 1 player is missing"))
			return
		}
		_, setupIndex := noxServer.S().NoxScriptVM.FuncByName("UrchinSetup")
		if setupIndex < 0 {
			e2eError(fmt.Errorf("WIZARD1 UrchinSetup NoxScript function is missing"))
			return
		}
		var trigger *server.Object
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if !obj.Class().Has(object.ClassTrigger) || !obj.Flags().Has(object.FlagEnabled) ||
				obj.UpdateDataTrigger().ScriptCollide.Func != int32(setupIndex) {
				continue
			}
			trigger = obj
			break
		}
		if trigger == nil {
			e2eError(fmt.Errorf("WIZARD1 UrchinSetup collision trigger is missing"))
			return
		}
		asObjectS(player).SetPos(trigger.WorldPosition)
		e2eLog.Printf("WIZARD1 PLAYER ENTERED SETUP TRIGGER: frame=%d id=%d pos=%v", noxServer.Frame(), trigger.ScriptID(), player.WorldPosition)
	})
}

func (sc *e2eScenario) AssertWizard1UrchinsSpawned(name string) {
	spawned := make(map[*server.Object]struct{})
	sc.addWhen(0, name, 1200, func() bool {
		for _, obj := range wizard1UrchinObjects() {
			if _, initial := sc.wizard1InitialUrchins[obj]; !initial {
				spawned[obj] = struct{}{}
			}
		}
		return len(spawned) >= 12
	}, func() {
		count, health, _ := wizard1UrchinStats()
		e2eLog.Printf("WIZARD1 URCHINS SPAWNED: frame=%d cumulative=%d alive=%d->%d HP=%d->%d",
			noxServer.Frame(), len(spawned), sc.wizard1UrchinsBefore, count, sc.wizard1UrchinHPBefore, health)
		sc.wizard1UrchinsBefore, sc.wizard1UrchinHPBefore = count, health
	})
}

func (sc *e2eScenario) AssertWizard1LightningKills(name string) {
	sc.add(0, name, func() {
		count, health, horvath := wizard1UrchinStats()
		if horvath == nil || horvath.Flags().HasAny(object.FlagDead|object.FlagDestroyed) ||
			sc.wizard1UrchinsBefore-count < 5 || sc.wizard1UrchinHPBefore-health < 40 {
			e2eError(fmt.Errorf("WIZARD1 lightning encounter: Horvath=%p Urchins=%d->%d HP=%d->%d frame=%d",
				horvath, sc.wizard1UrchinsBefore, count, sc.wizard1UrchinHPBefore, health, noxServer.Frame()))
			return
		}
		e2eLog.Printf("WIZARD1 LIGHTNING KILLS: frame=%d Urchins=%d->%d HP=%d->%d",
			noxServer.Frame(), sc.wizard1UrchinsBefore, count, sc.wizard1UrchinHPBefore, health)
	})
}

func (sc *e2eScenario) WaitWizard1MultipleLightningHits(name string) {
	hits := make(map[int]uint32)
	sc.addWhen(0, name, 1200, func() bool {
		_, _, horvath := wizard1UrchinStats()
		if horvath == nil {
			return false
		}
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			typ := obj.ObjectTypeC()
			if typ == nil || typ.ID() != "Urchin" || obj.DamageSource != horvath ||
				obj.DamageFrame < sc.wizard1LightningStart {
				continue
			}
			hitType := object.DamageType(obj.DamageType)
			if hitType != object.DamageElectric && hitType != object.DamageAirborneElectric {
				continue
			}
			hits[obj.ScriptID()] = obj.DamageFrame
		}
		return len(hits) >= 5
	}, func() {
		e2eLog.Printf("WIZARD1 HORVATH LIGHTNING HITS: frame=%d distinct Urchins=%d", noxServer.Frame(), len(hits))
	})
}

func (sc *e2eScenario) MoveWizard1PlayerNearHorvath(name string) {
	sc.add(0, name, func() {
		player := noxServer.Players.HostUnit()
		if player == nil {
			e2eError(fmt.Errorf("Wizard 1 player is missing"))
			return
		}
		asObjectS(player).SetPos(types.Ptf(2365, 3500))
		sc.wizard1LightningStart = noxServer.Frame()
		e2eLog.Printf("WIZARD1 PLAYER MOVED: frame=%d pos=%v", noxServer.Frame(), player.WorldPosition)
	})
}

func e2eDoorTileCoordinate4F4CB0(component int32, position float32) int32 {
	offset := component / 2
	scaled := (float64(offset) + float64(position)) * float64(math.Float32frombits(0x3d321643))
	return int32(int64(math.Trunc(scaled)))
}

func (sc *e2eScenario) AssertDoorXferLoaded(name string) {
	sc.highObjectAddresses = true
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil && legacy.MapTransitionPending_74E680() == 0
	}, func() {
		xfer := legacy.Get_nox_xxx_XFerDoor_4F4CB0()
		var count int
		var sample *server.Object
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if obj.Xfer != xfer {
				continue
			}
			count++
			if !obj.Class().Has(object.ClassDoor) || obj.UpdateData == nil {
				e2eError(fmt.Errorf("DoorXfer object is not a native Door: object=%p class=%#x update=%p", obj, uint32(obj.Class()), obj.UpdateData))
				return
			}
			if unsafe.Sizeof(uintptr(0)) == 8 &&
				(uintptr(obj.CObj()) <= math.MaxUint32 || uintptr(obj.UpdateData) <= math.MaxUint32) {
				e2eError(fmt.Errorf("DoorXfer object used a low native address: object=%p update=%p", obj, obj.UpdateData))
				return
			}
			update := obj.UpdateDataDoor()
			if update.CurrentDirection < 0 || update.CurrentDirection >= 32 ||
				update.TargetDirection < 0 || update.TargetDirection >= 32 ||
				update.SyncedDirection < 0 || update.SyncedDirection >= 32 {
				e2eError(fmt.Errorf("DoorXfer directions are outside 0..31: object=%p current=%d target=%d synced=%d",
					obj, update.CurrentDirection, update.TargetDirection, update.SyncedDirection))
				return
			}
			if got := int32(update.FractionalDir) * 32 / 256; got != update.CurrentDirection {
				e2eError(fmt.Errorf("DoorXfer fractional direction mismatch: object=%p fractional=%d current=%d derived=%d",
					obj, update.FractionalDir, update.CurrentDirection, got))
				return
			}
			wantTileX := e2eDoorTileCoordinate4F4CB0(server.DoorDirectionX(update.TargetDirection), obj.WorldPosition.X)
			wantTileY := e2eDoorTileCoordinate4F4CB0(server.DoorDirectionY(update.TargetDirection), obj.WorldPosition.Y)
			if update.TileX != wantTileX || update.TileY != wantTileY {
				e2eError(fmt.Errorf("DoorXfer tile mismatch: object=%p tile=(%d,%d) want=(%d,%d) pos=(%.3f,%.3f) target=%d",
					obj, update.TileX, update.TileY, wantTileX, wantTileY, obj.WorldPosition.X, obj.WorldPosition.Y, update.TargetDirection))
				return
			}
			if sample == nil {
				sample = obj
			}
		}
		if count == 0 {
			e2eError(fmt.Errorf("map %q contains no object bound to DoorXfer", legacy.CurrentMapName_409B40()))
			return
		}
		update := sample.UpdateDataDoor()
		e2eLog.Printf("DOOR XFER LOADED: map=%q count=%d callback=%p object=%p update=%p direction=%d/%d/%d fractional=%d tile=(%d,%d) pointers=native",
			legacy.CurrentMapName_409B40(), count, xfer, sample, sample.UpdateData,
			update.CurrentDirection, update.TargetDirection, update.SyncedDirection, update.FractionalDir,
			update.TileX, update.TileY)
	})
}

func (sc *e2eScenario) AssertTriggerXferLoaded(name string) {
	sc.highObjectAddresses = true
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil && legacy.MapTransitionPending_74E680() == 0
	}, func() {
		xfer := legacy.Get_nox_xxx_UnitTriggerXfer_4F4E50()
		var count int
		var sample *server.Object
		var scriptDataCount int
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if obj.Xfer != xfer {
				continue
			}
			count++
			if !obj.Class().Has(object.ClassTrigger) || obj.UpdateData == nil {
				e2eError(fmt.Errorf("TriggerXfer object is not a native Trigger: object=%p class=%#x update=%p", obj, uint32(obj.Class()), obj.UpdateData))
				return
			}
			if obj.Shape.Box.Width > 60 || obj.Shape.Box.Height > 60 {
				e2eError(fmt.Errorf("TriggerXfer box escaped load clamp: object=%p size=(%.3f,%.3f)", obj, obj.Shape.Box.Width, obj.Shape.Box.Height))
				return
			}
			wantBox := obj.Shape.Box
			wantBox.Calc()
			if obj.Shape.Box.NorthX != wantBox.NorthX ||
				obj.Shape.Box.NorthY != wantBox.NorthY ||
				obj.Shape.Box.EastX != wantBox.EastX ||
				obj.Shape.Box.EastY != wantBox.EastY {
				e2eError(fmt.Errorf("TriggerXfer box was not recalculated after load: object=%p size=(%.3f,%.3f)", obj, obj.Shape.Box.Width, obj.Shape.Box.Height))
				return
			}
			if unsafe.Sizeof(uintptr(0)) == 8 &&
				(uintptr(obj.CObj()) <= math.MaxUint32 || uintptr(obj.UpdateData) <= math.MaxUint32) {
				e2eError(fmt.Errorf("TriggerXfer object used a low native address: object=%p update=%p", obj, obj.UpdateData))
				return
			}
			if obj.ExtendedMapData != nil {
				scriptDataCount++
				if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(obj.ExtendedMapData) <= math.MaxUint32 {
					e2eError(fmt.Errorf("TriggerXfer script data used a low native address: object=%p script=%p", obj, obj.ExtendedMapData))
					return
				}
			}
			if sample == nil {
				sample = obj
			}
		}
		if count == 0 {
			e2eError(fmt.Errorf("map %q contains no object bound to TriggerXfer", legacy.CurrentMapName_409B40()))
			return
		}
		update := sample.UpdateDataTrigger()
		e2eLog.Printf("TRIGGER XFER LOADED: map=%q count=%d scripts=%d callback=%p object=%p update=%p script=%p size=(%.3f,%.3f) flags=%#x state=%d/%d class=%#x/%#x team=%d/%d colors=%v pointers=native",
			legacy.CurrentMapName_409B40(), count, scriptDataCount, xfer, sample, sample.UpdateData, sample.ExtendedMapData,
			sample.Shape.Box.Width, sample.Shape.Box.Height, update.Flags, update.State, update.SavedStateByte,
			update.ClassInclude, update.ClassExclude, update.TeamInclude, update.TeamExclude, update.Colors)
	})
}

func (sc *e2eScenario) AssertHoleXferLoaded(name string) {
	sc.highObjectAddresses = true
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil && legacy.MapTransitionPending_74E680() == 0
	}, func() {
		xfer := legacy.Get_nox_xxx_XFerHole_4F51D0()
		var count int
		var sample *server.Object
		var scriptDataCount int
		var destinationCount int
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if obj.Xfer != xfer {
				continue
			}
			count++
			if !obj.Class().Has(object.ClassHole) || obj.CollideData == nil {
				e2eError(fmt.Errorf("HoleXfer object is not a native Hole: object=%p class=%#x collide=%p", obj, uint32(obj.Class()), obj.CollideData))
				return
			}
			if unsafe.Sizeof(uintptr(0)) == 8 &&
				(uintptr(obj.CObj()) <= math.MaxUint32 || uintptr(obj.CollideData) <= math.MaxUint32) {
				e2eError(fmt.Errorf("HoleXfer object used a low native address: object=%p collide=%p", obj, obj.CollideData))
				return
			}
			if obj.ExtendedMapData != nil {
				scriptDataCount++
				if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(obj.ExtendedMapData) <= math.MaxUint32 {
					e2eError(fmt.Errorf("HoleXfer script data used a low native address: object=%p script=%p", obj, obj.ExtendedMapData))
					return
				}
			}
			data := (*server.HoleCollideData)(obj.CollideData)
			if data.DestinationX != 0 || data.DestinationY != 0 {
				destinationCount++
			}
			if sample == nil {
				sample = obj
			}
		}
		if count == 0 {
			e2eError(fmt.Errorf("map %q contains no object bound to HoleXfer", legacy.CurrentMapName_409B40()))
			return
		}
		if destinationCount == 0 {
			e2eError(fmt.Errorf("map %q HoleXfer objects contain no destination payload", legacy.CurrentMapName_409B40()))
			return
		}
		data := (*server.HoleCollideData)(sample.CollideData)
		e2eLog.Printf("HOLE XFER LOADED: map=%q count=%d destinations=%d scripts=%d callback=%p object=%p collide=%p script=%p callback_data=%#x/%d destination=(%d,%d) extent=%d netcode=%d reserved=%d activated=%#x pointers=native",
			legacy.CurrentMapName_409B40(), count, destinationCount, scriptDataCount, xfer, sample, sample.CollideData, sample.ExtendedMapData,
			data.Script.Flags, data.Script.Func, data.DestinationX, data.DestinationY,
			data.DestinationExtent, data.DestinationNetCode, data.Reserved22, data.Activated)
	})
}

func (sc *e2eScenario) AssertTransporterXferLoaded(name string) {
	sc.highObjectAddresses = true
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil && legacy.MapTransitionPending_74E680() == 0
	}, func() {
		xfer := legacy.Get_nox_xxx_XFerTransporter_4F5300()
		var count int
		var linkedCount int
		var sample *server.Object
		var sampleTarget *server.Object
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if obj.Xfer != xfer {
				continue
			}
			count++
			if !obj.Class().Has(object.ClassTransporter) || obj.UpdateData == nil {
				e2eError(fmt.Errorf("TransporterXfer object is not a native Transporter: object=%p class=%#x update=%p", obj, uint32(obj.Class()), obj.UpdateData))
				return
			}
			if unsafe.Sizeof(uintptr(0)) == 8 &&
				(uintptr(obj.CObj()) <= math.MaxUint32 || uintptr(obj.UpdateData) <= math.MaxUint32) {
				e2eError(fmt.Errorf("TransporterXfer object used a low native address: object=%p update=%p", obj, obj.UpdateData))
				return
			}
			data := obj.UpdateDataTransporter()
			if data.TargetPE32 != 0 {
				e2eError(fmt.Errorf("TransporterXfer retained a PE32 target pointer: object=%p target_pe32=%#x extent=%d", obj, data.TargetPE32, data.TargetExtent))
				return
			}
			target := obj.TransporterTargetFor(data)
			if target != nil {
				linkedCount++
				if !target.Class().Has(object.ClassTransporter) || target.Extent != data.TargetExtent {
					e2eError(fmt.Errorf("TransporterXfer native target is inconsistent: object=%p target=%p class=%#x extent=%d/%d", obj, target, uint32(target.Class()), target.Extent, data.TargetExtent))
					return
				}
				if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(target.CObj()) <= math.MaxUint32 {
					e2eError(fmt.Errorf("TransporterXfer target used a low native address: object=%p target=%p", obj, target))
					return
				}
			} else if data.TargetExtent != 0 {
				e2eError(fmt.Errorf("TransporterXfer extent has no native target: object=%p extent=%d", obj, data.TargetExtent))
				return
			}
			if sample == nil || (sampleTarget == nil && target != nil) {
				sample = obj
				sampleTarget = target
			}
		}
		if count == 0 {
			e2eError(fmt.Errorf("map %q contains no object bound to TransporterXfer", legacy.CurrentMapName_409B40()))
			return
		}
		if linkedCount == 0 {
			e2eError(fmt.Errorf("map %q TransporterXfer objects contain no native target links", legacy.CurrentMapName_409B40()))
			return
		}
		data := sample.UpdateDataTransporter()
		e2eLog.Printf("TRANSPORTER XFER LOADED: map=%q count=%d linked=%d callback=%p object=%p update=%p target=%p target_pe32=%#x extent=%d pointers=native",
			legacy.CurrentMapName_409B40(), count, linkedCount, xfer, sample, sample.UpdateData, sampleTarget,
			data.TargetPE32, data.TargetExtent)
	})
}

func (sc *e2eScenario) AssertElevatorXferLoaded(name string) {
	sc.highObjectAddresses = true
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil && legacy.MapTransitionPending_74E680() == 0
	}, func() {
		xfer := legacy.Get_nox_xxx_XFerElevator_4F53D0()
		shaftXfer := legacy.Get_nox_xxx_XFerElevatorShaft_4F54A0()
		var count int
		var linkedCount int
		var sample *server.Object
		var sampleShaft *server.Object
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if obj.Xfer != xfer {
				continue
			}
			count++
			if !obj.Class().Has(object.ClassElevator) || obj.UpdateData == nil {
				e2eError(fmt.Errorf("ElevatorXfer object is not a native Elevator: object=%p class=%#x update=%p", obj, uint32(obj.Class()), obj.UpdateData))
				return
			}
			if unsafe.Sizeof(uintptr(0)) == 8 &&
				(uintptr(obj.CObj()) <= math.MaxUint32 || uintptr(obj.UpdateData) <= math.MaxUint32) {
				e2eError(fmt.Errorf("ElevatorXfer object used a low native address: object=%p update=%p", obj, obj.UpdateData))
				return
			}
			data := obj.UpdateDataElevator()
			if data.ShaftPointerPE32 != 0 {
				e2eError(fmt.Errorf("ElevatorXfer retained a PE32 shaft pointer: object=%p shaft_pe32=%#x extent=%d", obj, data.ShaftPointerPE32, data.ShaftExtent))
				return
			}
			shaft := obj.ElevatorLinkFor(obj.UpdateData)
			if shaft != nil {
				linkedCount++
				if shaft.Xfer != shaftXfer {
					e2eError(fmt.Errorf("ElevatorShaftXfer object has the wrong callback: object=%p shaft=%p callback=%p want=%p",
						obj, shaft, shaft.Xfer, shaftXfer))
					return
				}
				if !shaft.Class().Has(object.ClassElevatorShaft) || shaft.UpdateData == nil || shaft.Extent != data.ShaftExtent {
					e2eError(fmt.Errorf("ElevatorXfer native shaft is inconsistent: object=%p shaft=%p class=%#x update=%p extent=%d/%d",
						obj, shaft, uint32(shaft.Class()), shaft.UpdateData, shaft.Extent, data.ShaftExtent))
					return
				}
				if shaft.ElevatorLinkFor(shaft.UpdateData) != obj {
					e2eError(fmt.Errorf("ElevatorXfer shaft link is not reciprocal: object=%p shaft=%p back=%p",
						obj, shaft, shaft.ElevatorLinkFor(shaft.UpdateData)))
					return
				}
				shaftData := shaft.UpdateDataElevatorShaft()
				if shaftData.ElevatorPointerPE32 != 0 {
					e2eError(fmt.Errorf("ElevatorShaftXfer retained a PE32 elevator pointer: object=%p shaft=%p elevator_pe32=%#x",
						obj, shaft, shaftData.ElevatorPointerPE32))
					return
				}
				if unsafe.Sizeof(uintptr(0)) == 8 &&
					(uintptr(shaft.CObj()) <= math.MaxUint32 || uintptr(shaft.UpdateData) <= math.MaxUint32) {
					e2eError(fmt.Errorf("ElevatorXfer shaft used a low native address: object=%p shaft=%p update=%p", obj, shaft, shaft.UpdateData))
					return
				}
			} else if data.ShaftExtent != 0 {
				e2eError(fmt.Errorf("ElevatorXfer extent has no native shaft: object=%p extent=%d", obj, data.ShaftExtent))
				return
			}
			if sample == nil || (sampleShaft == nil && shaft != nil) {
				sample = obj
				sampleShaft = shaft
			}
		}
		if count == 0 {
			e2eError(fmt.Errorf("map %q contains no object bound to ElevatorXfer", legacy.CurrentMapName_409B40()))
			return
		}
		if linkedCount == 0 {
			e2eError(fmt.Errorf("map %q ElevatorXfer objects contain no native shaft links", legacy.CurrentMapName_409B40()))
			return
		}
		data := sample.UpdateDataElevator()
		shaftData := sampleShaft.UpdateDataElevatorShaft()
		e2eLog.Printf("ELEVATOR XFER LOADED: map=%q count=%d linked=%d callback=%p shaft_callback=%p elevator=%p update=%p shaft=%p shaft_update=%p link_pe32=%#x shaft_link_pe32=%#x extent=%d pointers=native",
			legacy.CurrentMapName_409B40(), count, linkedCount, xfer, shaftXfer, sample, sample.UpdateData,
			sampleShaft, sampleShaft.UpdateData, data.ShaftPointerPE32, shaftData.ElevatorPointerPE32, data.ShaftExtent)
	})
}

func (sc *e2eScenario) ExerciseElevatorRoundTrip(name string) {
	var (
		elevator        *server.Object
		shaft           *server.Object
		player          *server.Object
		originalPos     types.Pointf
		originalNewPos  types.Pointf
		originalPrev    types.Pointf
		originalVel     types.Pointf
		originalForce   types.Pointf
		originalPos24   types.Pointf
		originalZ       float32
		originalField27 float32
		originalSupport object.Flags
	)
	const supportFlags = object.FlagOnObject | object.FlagInHole

	sc.addWhen(0, name+" board", 2400, func() bool {
		player = noxServer.Players.HostUnit()
		if player == nil || player.UpdateData == nil {
			return false
		}
		xfer := legacy.Get_nox_xxx_XFerElevator_4F53D0()
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if obj.Xfer != xfer || obj.UpdateData == nil {
				continue
			}
			data := obj.UpdateDataElevator()
			linked := obj.ElevatorLinkFor(obj.UpdateData)
			if linked == nil || linked.UpdateData == nil || data.MovementState != 0 || data.PlatformHeight != 0 {
				continue
			}
			elevator, shaft = obj, linked
			return true
		}
		return false
	}, func() {
		originalPos = player.WorldPosition
		originalNewPos = player.NextPosition
		originalPrev = player.PreviousPosition
		originalVel = player.HorizontalVelocity
		originalForce = player.MovementForce
		originalPos24 = player.ExternalAccel
		originalZ = player.Elevation
		originalField27 = player.VerticalSpeed
		originalSupport = player.ObjFlags & supportFlags

		asObjectS(player).SetPos(elevator.WorldPosition)
		player.Raise(float32(int32(elevator.UpdateDataElevator().PlatformHeight)))
		player.ObjFlags &^= supportFlags
		player.HorizontalVelocity = types.Pointf{}
		player.MovementForce = types.Pointf{}
		player.ExternalAccel = types.Pointf{}
		player.VerticalSpeed = 0
		legacy.QueueObjectCollision_537610(player)
		e2eLog.Printf("ELEVATOR RIDE ARMED: frame=%d player=%p elevator=%p shaft=%p state=%d height=%d flags=%#x pos=%v z=%g",
			noxServer.Frame(), player, elevator, shaft, elevator.UpdateDataElevator().MovementState,
			elevator.UpdateDataElevator().PlatformHeight, uint32(elevator.ObjFlags), player.WorldPosition, player.Elevation)
	})

	sc.addWhen(0, name+" contact", 1200, func() bool {
		if elevator == nil || player == nil {
			return false
		}
		height := float32(int32(elevator.UpdateDataElevator().PlatformHeight))
		return player.WorldPosition == elevator.WorldPosition && player.ObjFlags.Has(object.FlagOnObject) &&
			!player.ObjFlags.Has(object.FlagInHole) && math.Abs(float64(player.Elevation-(height+4))) < 0.01
	}, func() {
		e2eLog.Printf("ELEVATOR PLAYER BOARDED: frame=%d state=%d height=%d pos=%v z=%g flags=%#x",
			noxServer.Frame(), elevator.UpdateDataElevator().MovementState, elevator.UpdateDataElevator().PlatformHeight,
			player.WorldPosition, player.Elevation, uint32(player.ObjFlags))
	})

	// War01a's story scripts control this elevator. Let any pending callback
	// settle, then exercise the same public ObjectOn path used by map scripts so
	// the real update and collision schedulers own the complete ride.
	sc.add(30, name+" activate", func() {
		legacy.TurnObjectOn_4E75B0(elevator)
		e2eLog.Printf("ELEVATOR RIDE ACTIVATED: frame=%d state=%d height=%d flags=%#x",
			noxServer.Frame(), elevator.UpdateDataElevator().MovementState,
			elevator.UpdateDataElevator().PlatformHeight, uint32(elevator.ObjFlags))
	})

	sc.addWhen(0, name+" upper stop", 2400, func() bool {
		if elevator == nil || shaft == nil || player == nil {
			return false
		}
		data := elevator.UpdateDataElevator()
		return data.MovementState == 2 && data.PlatformHeight == 64 && player.WorldPosition == shaft.WorldPosition &&
			!elevator.ObjFlags.HasAny(object.FlagShort|object.FlagNoCollide) &&
			player.ObjFlags.Has(object.FlagOnObject) && !player.ObjFlags.Has(object.FlagInHole) &&
			math.Abs(float64(player.Elevation-4)) < 0.01
	}, func() {
		e2eLog.Printf("ELEVATOR PLAYER AT UPPER STOP: frame=%d pos=%v z=%g player_flags=%#x elevator_flags=%#x",
			noxServer.Frame(), player.WorldPosition, player.Elevation, uint32(player.ObjFlags), uint32(elevator.ObjFlags))
	})

	// The story callback switches the platform off at the upper stop. A second
	// script activation is the normal return-trip command.
	sc.add(30, name+" activate descent", func() {
		legacy.TurnObjectOn_4E75B0(elevator)
		e2eLog.Printf("ELEVATOR DESCENT ACTIVATED: frame=%d state=%d height=%d flags=%#x",
			noxServer.Frame(), elevator.UpdateDataElevator().MovementState,
			elevator.UpdateDataElevator().PlatformHeight, uint32(elevator.ObjFlags))
	})

	sc.addWhen(0, name+" lower stop", 2400, func() bool {
		if elevator == nil || player == nil {
			return false
		}
		data := elevator.UpdateDataElevator()
		return data.MovementState == 0 && data.PlatformHeight == 0 && player.WorldPosition == elevator.WorldPosition &&
			elevator.ObjFlags.Has(object.FlagShort) && !elevator.ObjFlags.Has(object.FlagNoCollide) &&
			player.ObjFlags.Has(object.FlagOnObject) && !player.ObjFlags.Has(object.FlagInHole) &&
			math.Abs(float64(player.Elevation-4)) < 0.01
	}, func() {
		e2eLog.Printf("ELEVATOR PLAYER ROUND TRIP: frame=%d pos=%v z=%g flags=%#x",
			noxServer.Frame(), player.WorldPosition, player.Elevation, uint32(player.ObjFlags))

		asObjectS(player).SetPos(originalPos)
		player.NextPosition = originalNewPos
		player.PreviousPosition = originalPrev
		player.Raise(originalZ)
		player.HorizontalVelocity = originalVel
		player.MovementForce = originalForce
		player.ExternalAccel = originalPos24
		player.VerticalSpeed = originalField27
		player.ObjFlags = (player.ObjFlags &^ supportFlags) | originalSupport
	})
}

func e2eEquippedNPCMasks(obj *server.Object) (uint32, uint32, []string) {
	var weaponMask, armorMask uint32
	var items []string
	if obj == nil {
		return 0, 0, nil
	}
	for item := obj.InvFirstItem; item != nil; item = item.InvNextItem {
		if !item.Flags().Has(object.FlagEquipped) {
			continue
		}
		class := item.Class()
		var kind string
		var bit uint32
		if class.HasAny(object.ClassFlag | object.ClassWeapon | object.ClassWand) {
			kind = "weapon"
			bit = noxServer.Weapons.Nox_xxx_weaponInventoryEquipFlags_415820(item)
			weaponMask |= bit
		} else if class.Has(object.ClassArmor) {
			kind = "armor"
			bit = noxServer.Armor.Nox_xxx_unitArmorInventoryEquipFlags_415C70(item)
			armorMask |= bit
		} else {
			continue
		}
		typeID := fmt.Sprintf("type-%d", item.TypeInd)
		if typ := noxServer.Types.ByInd(int(item.TypeInd)); typ != nil {
			typeID = typ.ID()
		}
		items = append(items, fmt.Sprintf("%s:%s:%#x", kind, typeID, bit))
	}
	return weaponMask, armorMask, items
}

// AssertNPCEquipmentVisible follows the complete live rendering path: an
// equipped server inventory item must be replayed into the client NPC record,
// retained in its native-width equipment slot, attached to an NPCDraw
// drawable, and have a directional image layer in the active player animation.
func (sc *e2eScenario) AssertNPCEquipmentVisible(name string) {
	var (
		target         *server.Object
		drawable       *client.Drawable
		clientNPC      *server.NPC
		wireCode       uint16
		expectedWeapon uint32
		expectedArmor  uint32
		items          []string
	)

	sc.addWhen(0, name+" select equipped server NPC", 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && noxClient.Viewport() != nil
	}, func() {
		player := noxServer.Players.HostUnit()
		bestKinds := -1
		bestDistance := float32(math.MaxFloat32)
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if !obj.Class().Has(object.ClassMonster) || obj.UpdateData == nil ||
				obj.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
				continue
			}
			weaponMask, armorMask, equipped := e2eEquippedNPCMasks(obj)
			if weaponMask|armorMask == 0 {
				continue
			}
			code := noxServer.GetUnitNetCode(obj)
			if code <= 0 || code > int(^uint16(0)) {
				continue
			}
			kinds := 0
			if weaponMask != 0 {
				kinds++
			}
			if armorMask != 0 {
				kinds++
			}
			dx := obj.WorldPosition.X - player.WorldPosition.X
			dy := obj.WorldPosition.Y - player.WorldPosition.Y
			distance := dx*dx + dy*dy
			if target != nil && (kinds < bestKinds || kinds == bestKinds && distance >= bestDistance) {
				continue
			}
			target = obj
			wireCode = uint16(code)
			expectedWeapon = weaponMask
			expectedArmor = armorMask
			items = append(items[:0], equipped...)
			bestKinds = kinds
			bestDistance = distance
		}
		if target == nil {
			e2eError(fmt.Errorf("map has no live NPC with equipped weapon or armor"))
			return
		}
		update := target.UpdateDataMonster()
		if update.WeaponEquipFlags != expectedWeapon || update.ArmorEquipFlags != expectedArmor {
			e2eError(fmt.Errorf("equipped NPC %q server masks = weapon:%#x armor:%#x, inventory says weapon:%#x armor:%#x",
				target.ID(), update.WeaponEquipFlags, update.ArmorEquipFlags, expectedWeapon, expectedArmor))
			return
		}
		originalPos := target.WorldPosition
		pos := player.WorldPosition.Add(types.Ptf(72, 0))
		asObjectS(target).SetPos(pos)
		target.NextPosition = pos
		target.PreviousPosition = pos
		target.HorizontalVelocity = types.Pointf{}
		target.MovementForce = types.Pointf{}
		target.ExternalAccel = types.Pointf{}
		target.ObjFlags |= object.FlagNoUpdate
		e2eLog.Printf("NPC EQUIPMENT TARGET: object=%p id=%q wire=%#x original_pos=%v pos=%v server_weapon=%#x server_armor=%#x items=[%s]",
			target, target.ID(), wireCode, originalPos, target.WorldPosition, expectedWeapon, expectedArmor, strings.Join(items, ","))
	})

	sc.addWhen(0, name+" equipped NPC visible", 1200, func() bool {
		if target == nil || wireCode == 0 || noxClient.Viewport() == nil {
			return false
		}
		dr := noxClient.Objs.ByNetCode(wireCode)
		npc := noxServer.NPCs.ByNetCode_49A340(int(wireCode))
		if dr == nil || npc == nil || !noxClient.Viewport().ToScreenPos(dr.Pos()).In(noxClient.Viewport().Screen) {
			return false
		}
		drawable = dr
		clientNPC = npc
		return true
	}, nil)

	sc.addWhen(0, name+" client equipment replay", 1200, func() bool {
		return clientNPC != nil && clientNPC.WeaponEquipMask == expectedWeapon && clientNPC.ArmorEquipMask == expectedArmor
	}, func() {
		if drawable == nil || noxClient.Objs.ByNetCode(wireCode) != drawable {
			e2eError(fmt.Errorf("equipped NPC %#x lost its client drawable", wireCode))
			return
		}
		if drawable.DrawFuncPtr != legacy.Get_nox_thing_npc_draw() {
			e2eError(fmt.Errorf("equipped NPC %#x draw callback = %p, want NPCDraw %p",
				wireCode, drawable.DrawFuncPtr, legacy.Get_nox_thing_npc_draw()))
			return
		}
		for i := uint(0); i < 32; i++ {
			bit := uint32(1) << i
			if expectedWeapon&bit != 0 {
				found := false
				for _, entry := range clientNPC.WeaponSlots {
					if entry.AppearanceBit == bit {
						found = true
						break
					}
				}
				if !found {
					e2eError(fmt.Errorf("equipped NPC %#x weapon bit %#x has no client equipment record", wireCode, bit))
					return
				}
			}
			if expectedArmor&bit != 0 {
				found := false
				for _, entry := range clientNPC.ArmorSlots {
					if entry.AppearanceBit == bit {
						found = true
						break
					}
				}
				if !found {
					e2eError(fmt.Errorf("equipped NPC %#x armor bit %#x has no client equipment record", wireCode, bit))
					return
				}
			}
		}

		playerDrawable := noxClient.ClientPlayerUnit()
		if playerDrawable == nil || playerDrawable.DrawData == nil {
			e2eError(fmt.Errorf("equipped NPC %#x cannot resolve player animation data", wireCode))
			return
		}
		probe := *drawable
		animation := noxClient.selectNPCAnimation_49A4B0(&probe, clientNPC.WeaponEquipMask, clientNPC.ArmorEquipMask)
		drawData := (*client.PlayerDrawData)(playerDrawable.DrawData)
		if animation < 0 || animation >= len(drawData.Anim) {
			e2eError(fmt.Errorf("equipped NPC %#x selected animation %d", wireCode, animation))
			return
		}
		panim := &drawData.Anim[animation]
		direction := int(drawable.AnimationDirection)
		if panim.Naked == nil || direction < 0 || direction >= len(panim.Naked.Frames) || panim.Base.FrameCount == 0 {
			e2eError(fmt.Errorf("equipped NPC %#x has unusable animation %d direction %d", wireCode, animation, direction))
			return
		}
		var renderableWeapon, renderableArmor uint32
		for i, layer := range panim.Weapon {
			bit := uint32(1) << i
			if clientNPC.WeaponEquipMask&bit != 0 && layer != nil && layer.Frames[direction] != nil {
				renderableWeapon |= bit
			}
		}
		for i, layer := range panim.Armor {
			bit := uint32(1) << i
			if clientNPC.ArmorEquipMask&bit != 0 && layer != nil && layer.Frames[direction] != nil {
				renderableArmor |= bit
			}
		}
		if missing := expectedWeapon &^ renderableWeapon; missing != 0 {
			e2eError(fmt.Errorf("equipped NPC %#x weapon mask %#x is missing renderable layers %#x in animation %d direction %d",
				wireCode, expectedWeapon, missing, animation, direction))
			return
		}
		if missing := expectedArmor &^ renderableArmor; missing != 0 {
			e2eError(fmt.Errorf("equipped NPC %#x armor mask %#x is missing renderable layers %#x in animation %d direction %d",
				wireCode, expectedArmor, missing, animation, direction))
			return
		}
		e2eLog.Printf("NPC EQUIPMENT VISIBLE: object=%p id=%q wire=%#x drawable=%p client_weapon=%#x client_armor=%#x renderable_weapon=%#x renderable_armor=%#x animation=%d direction=%d",
			target, target.ID(), wireCode, drawable, clientNPC.WeaponEquipMask, clientNPC.ArmorEquipMask,
			renderableWeapon, renderableArmor, animation, direction)
	})
}

func e2eFindLavaTile() (types.Pointf, bool) {
	// GAME.EXE 00411160 accepts only the interior 128x128 tile grid. Sampling
	// every half-cell visits both halves of the diamond floor representation.
	const (
		minimum = float32(92)
		maximum = float32(5750)
		step    = float32(23)
	)
	for y := minimum; y <= maximum; y += step {
		for x := minimum; x <= maximum; x += step {
			pos := types.Ptf(x, y)
			if legacy.Nox_xxx_tileNFromPoint_411160(pos) == 6 {
				return pos, true
			}
		}
	}
	return types.Pointf{}, false
}

func (sc *e2eScenario) PlacePlayerOnLava(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && player.HealthData != nil && player.HealthData.Cur != 0 &&
			!player.Flags().HasAny(object.FlagDead|object.FlagDestroyed) &&
			!player.HasEnchant(server.ENCHANT_INVULNERABLE)
	}, func() {
		player := noxServer.Players.HostUnit()
		pos, ok := e2eFindLavaTile()
		if !ok {
			e2eError(fmt.Errorf("map %q contains no tile index 6", legacy.CurrentMapName_409B40()))
			return
		}
		if player.Damage == nil {
			e2eError(fmt.Errorf("host player has no damage callback"))
			return
		}
		e2e.lavaPlayer = player
		e2e.lavaOriginalPos = player.WorldPosition
		e2e.lavaPos = pos
		e2e.lavaHealthBefore = player.HealthData.Cur
		e2e.lavaFrameBefore = noxServer.Frame()
		flagsBefore := player.ObjFlags
		queuedBefore := player.CollisionQueueFlags
		asObjectS(player).SetPos(pos)
		player.NextPosition = pos
		player.PreviousPosition = pos
		player.HorizontalVelocity = types.Pointf{}
		player.MovementForce = types.Pointf{}
		player.ExternalAccel = types.Pointf{}
		// The scripted teleport itself has no movement input. Queue the player as
		// the ordinary movement scheduler does before 005118A0, so this fixture
		// exercises the real 005118A0 -> 00548630 -> 00548740 collision dispatch
		// instead of calling the damage callback directly.
		legacy.QueueObjectCollision_537610(player)
		tileName := ""
		if tiles := legacy.FloorTileDefinitions_8632E0(); len(tiles) > 6 {
			tileName = tiles[6].Name()
		}
		e2eLog.Printf("LAVA CONTACT ARMED: map=%q tile=6/%q pos=(%.3f,%.3f) player=%p update=%p collide=%p damage=%p health=%d/%d frame=%d flags=%#x->%#x buffs=%#x active=%d queue=%#x->%#x pending=%d tiles=%d/%d",
			legacy.CurrentMapName_409B40(), tileName, pos.X, pos.Y, player, player.Update, player.Collide, player.Damage,
			player.HealthData.Cur, player.HealthData.Max, e2e.lavaFrameBefore, uint32(flagsBefore), uint32(player.ObjFlags),
			player.Buffs, player.InUpdateList, queuedBefore, player.CollisionQueueFlags, legacy.PendingCollisionHeadWord_833EB0(),
			legacy.Nox_xxx_tileNFromPoint_411160(player.WorldPosition), legacy.Nox_xxx_tileNFromPoint_411160(player.NextPosition))
	})
}

func (sc *e2eScenario) AssertPlayerLavaDamage(name string) {
	sc.add(0, name, func() {
		player := e2e.lavaPlayer
		if player == nil || player.HealthData == nil {
			e2eError(fmt.Errorf("LAVA player fixture is unavailable: player=%p", player))
			return
		}
		after := player.HealthData.Cur
		frame := noxServer.Frame()
		posBeforeRestore := player.WorldPosition
		newPosBeforeRestore := player.NextPosition
		flagsBeforeRestore := player.ObjFlags
		queuedBeforeRestore := player.CollisionQueueFlags
		pendingBeforeRestore := legacy.PendingCollisionHeadWord_833EB0()
		tilePosBeforeRestore := legacy.Nox_xxx_tileNFromPoint_411160(posBeforeRestore)
		tileNewBeforeRestore := legacy.Nox_xxx_tileNFromPoint_411160(newPosBeforeRestore)
		update := player.UpdateDataPlayer()
		markerBeforeRestore := update.LastHitCode
		markerStateBeforeRestore := update.LastHitKind
		damageTypeBeforeRestore := player.DamageType
		playerStateBeforeRestore := uint32(0)
		if update.Player != nil {
			playerStateBeforeRestore = update.Player.StatusFlags
		}
		asObjectS(player).SetPos(e2e.lavaOriginalPos)
		player.NextPosition = e2e.lavaOriginalPos
		player.PreviousPosition = e2e.lavaOriginalPos
		player.HorizontalVelocity = types.Pointf{}
		player.MovementForce = types.Pointf{}
		player.ExternalAccel = types.Pointf{}
		if after >= e2e.lavaHealthBefore {
			e2eError(fmt.Errorf("LAVA did not reduce player health: before=%d after=%d frames=%d->%d pos=%v new=%v tiles=%d/%d flags=%#x active=%d queue=%#x pending=%d marker=%#x/%#x type=%d player-state=%#x",
				e2e.lavaHealthBefore, after, e2e.lavaFrameBefore, frame, posBeforeRestore, newPosBeforeRestore,
				tilePosBeforeRestore, tileNewBeforeRestore, uint32(flagsBeforeRestore), player.InUpdateList,
				queuedBeforeRestore, pendingBeforeRestore, markerBeforeRestore, markerStateBeforeRestore,
				damageTypeBeforeRestore, playerStateBeforeRestore))
			return
		}
		if after == 0 || player.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			e2eError(fmt.Errorf("LAVA fixture killed player: health=%d flags=%#x", after, uint32(player.Flags())))
			return
		}
		if update.LastHitKind != 2 || update.LastHitCode != uint32(object.DamageLava) ||
			player.DamageSource != nil || player.DamageType != uint32(object.DamageLava) || player.DamageOrigin != (types.Pointf{}) {
			e2eError(fmt.Errorf("LAVA metadata = marker:%#x/%#x source:%p type:%d hit-pos:%v",
				update.LastHitCode, update.LastHitKind, player.DamageSource, player.DamageType, player.DamageOrigin))
			return
		}
		e2eLog.Printf("LAVA DAMAGE: player=%p health=%d->%d damage=%d frames=%d->%d type=%d restored=(%.3f,%.3f)",
			player, e2e.lavaHealthBefore, after, e2e.lavaHealthBefore-after,
			e2e.lavaFrameBefore, frame, player.DamageType, e2e.lavaOriginalPos.X, e2e.lavaOriginalPos.Y)
	})
}

// ArmPlayerFlameDamage creates the stock Flame object directly on the host
// player. The following game ticks therefore exercise the normal spatial
// collision dispatcher and the live Flame -> PlayerDamage callback chain.
func (sc *e2eScenario) ArmPlayerFlameDamage(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && player.HealthData != nil && player.HealthData.Cur != 0 &&
			!player.Flags().HasAny(object.FlagDead|object.FlagDestroyed) &&
			!player.HasEnchant(server.ENCHANT_INVULNERABLE)
	}, func() {
		player := noxServer.Players.HostUnit()
		typ := noxServer.Types.ByID("Flame")
		if typ == nil {
			e2eError(fmt.Errorf("stock Flame object type is unavailable"))
			return
		}
		flame := noxServer.NewObjectByTypeID("Flame")
		if flame == nil {
			e2eError(fmt.Errorf("cannot create stock Flame object"))
			return
		}
		if !flame.Class().Has(object.ClassFire) || flame.Collide == nil {
			e2eError(fmt.Errorf("stock Flame callbacks are incomplete: object=%p class=%#x collide=%p damage=%p update=%p",
				flame, uint32(flame.Class()), flame.Collide, flame.Damage, flame.Update))
			return
		}
		e2e.flamePlayer = player
		e2e.flameObject = flame
		e2e.flameHealthBefore = player.HealthData.Cur
		e2e.flameFrameBefore = noxServer.Frame()
		pos := player.WorldPosition
		noxServer.CreateObjectAt(flame, nil, pos)
		noxServer.ObjectsAddPending()
		// Movement normally queues a creature for collision processing. This
		// fixture changes no input position, so explicitly enqueue the player
		// while leaving collision detection and callback dispatch untouched.
		legacy.QueueObjectCollision_537610(player)
		e2eLog.Printf("FLAME CONTACT ARMED: player=%p flame=%p type=%s pos=(%.3f,%.3f) health=%d/%d frame=%d class=%#x flags=%#x collide=%p damage=%p update=%p",
			player, flame, typ.ID(), pos.X, pos.Y, player.HealthData.Cur, player.HealthData.Max,
			e2e.flameFrameBefore, uint32(flame.Class()), uint32(flame.Flags()), flame.Collide, flame.Damage, flame.Update)
	})
}

func (sc *e2eScenario) AssertPlayerFlameDamage(name string) {
	sc.add(0, name, func() {
		player, flame := e2e.flamePlayer, e2e.flameObject
		if player == nil || player.HealthData == nil || flame == nil {
			e2eError(fmt.Errorf("Flame fixture is unavailable: player=%p flame=%p", player, flame))
			return
		}
		after := player.HealthData.Cur
		frame := noxServer.Frame()
		update := player.UpdateDataPlayer()
		if after >= e2e.flameHealthBefore {
			e2eError(fmt.Errorf("Flame did not reduce player health: before=%d after=%d frames=%d->%d flame=%p flags=%#x marker=%#x/%#x source=%p type=%d",
				e2e.flameHealthBefore, after, e2e.flameFrameBefore, frame, flame, uint32(flame.Flags()),
				update.LastHitCode, update.LastHitKind, player.DamageSource, player.DamageType))
			return
		}
		if after == 0 || player.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			e2eError(fmt.Errorf("Flame fixture killed player: health=%d flags=%#x", after, uint32(player.Flags())))
			return
		}
		if !e2ePlayerFlameMetadata(player, flame) {
			e2eError(fmt.Errorf("Flame metadata = marker:%#x/%#x source:%p want:%p type:%d hit-pos:%v",
				update.LastHitCode, update.LastHitKind, player.DamageSource, flame, player.DamageType, player.DamageOrigin))
			return
		}
		noxServer.DelayedDelete(flame)
		e2eLog.Printf("FLAME DAMAGE: player=%p flame=%p health=%d->%d damage=%d frames=%d->%d type=%d",
			player, flame, e2e.flameHealthBefore, after, e2e.flameHealthBefore-after,
			e2e.flameFrameBefore, frame, player.DamageType)
		e2e.flameObject = nil
	})
}

// ArmMonsterFoodConsumption prepares a deterministic high-aggression live-AI
// state and puts a stock food object inside the 75-unit edible search radius
// but outside the direct collision radius. The monster is still processed by
// the ordinary server update loop; only the fixture state (injury and a live
// FIGHT target) is controlled here. High aggression exercises the
// attack-at-will branch used by ordinary hostile field monsters.
func (sc *e2eScenario) ArmMonsterFoodConsumption(monsterTypeID, foodTypeID, name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil
	}, func() {
		if e2e.foodItem != nil {
			e2eError(fmt.Errorf("food fixture %q is still active: %p", e2e.foodItemTypeID, e2e.foodItem))
			return
		}
		player := noxServer.Players.HostUnit()
		monster := e2e.foodMonster
		if monster == nil || monster.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			typ := noxServer.Types.ByID(monsterTypeID)
			if typ == nil || !typ.Class().Has(object.ClassMonster) {
				e2eError(fmt.Errorf("invalid food-test monster type %q", monsterTypeID))
				return
			}
			monster = noxServer.NewObjectByTypeID(monsterTypeID)
			if monster == nil {
				e2eError(fmt.Errorf("cannot create food-test monster %q", monsterTypeID))
				return
			}
			pos := player.WorldPosition.Add(types.Ptf(128, 0))
			noxServer.CreateObjectAt(monster, nil, pos)
			noxServer.ObjectsAddPending()
			e2e.foodMonster = monster
		}
		if monster.UpdateData == nil || monster.HealthData == nil || monster.HealthData.Max < 4 {
			e2eError(fmt.Errorf("food-test monster is incomplete: object=%p update=%p health=%p", monster, monster.UpdateData, monster.HealthData))
			return
		}
		update := monster.UpdateDataMonster()
		if update.MonsterDef == nil || update.MonsterDef.DefaultStatusFlags&object.MonStatusCanDodge != 0 {
			e2eError(fmt.Errorf("food-test monster cannot enter deterministic combat state: object=%p def=%p def-status=%#x",
				monster, update.MonsterDef, func() uint32 {
					if update.MonsterDef == nil {
						return 0
					}
					return uint32(update.MonsterDef.DefaultStatusFlags)
				}()))
			return
		}

		pos := player.WorldPosition.Add(types.Ptf(128, 0))
		asObjectS(monster).SetPos(pos)
		monster.NextPosition = pos
		monster.PreviousPosition = pos
		monster.HorizontalVelocity = types.Pointf{}
		monster.MovementForce = types.Pointf{}
		monster.ExternalAccel = types.Pointf{}
		monster.ObjFlags |= object.FlagEnabled
		monster.Buffs = 0
		monster.XStatusFlags = 0
		monster.HealthData.Cur = monster.HealthData.Max / 2
		monster.HealthData.Baseline = monster.HealthData.Cur
		// Keep the assertion window shorter than one second and reset the
		// regeneration origin as a second guard. Any health increase observed by
		// this fixture must come from ConsumeUse, not monsterRegenerateHP.
		monster.DamageFrame = noxServer.Frame()
		update.AIStackIndex = 0
		update.AIStack[0] = server.AIStackItem{
			Action: uint32(ai.ACTION_FIGHT),
			Args: [4]uintptr{
				uintptr(math.Float32bits(player.WorldPosition.X)),
				uintptr(math.Float32bits(player.WorldPosition.Y)),
				uintptr(noxServer.Frame()),
			},
			Started: 1,
		}
		update.Aggression = 0.8
		update.RetreatLevel = 0
		update.FleeRange = 0
		update.SightRange = 300
		update.MoveProgressFrame = noxServer.Frame()
		update.MoveProgressXBits = math.Float32bits(pos.X)
		update.MoveProgressYBits = math.Float32bits(pos.Y)
		update.MoveAttemptFrame = noxServer.Frame()
		update.ActionResetFrame = uint32(byte(monster.NetCode))
		update.StatusFlags = object.MonStatusAlert | object.MonStatusRunning | object.MonStatusInjured
		update.CurrentEnemy = player
		update.PreferredEnemy = player
		update.SightTargetCount = 0
		update.SightTargets = [16]*server.Object{}
		update.WeaponEquipFlags = 0
		update.ArmorEquipFlags = 0

		foodType := noxServer.Types.ByID(foodTypeID)
		if foodType == nil || !foodType.Class().Has(object.ClassFood) {
			e2eError(fmt.Errorf("invalid food fixture type %q", foodTypeID))
			return
		}
		food := noxServer.NewObjectByTypeID(foodTypeID)
		if food == nil {
			e2eError(fmt.Errorf("cannot create food fixture %q", foodTypeID))
			return
		}
		handler, ok := server.ObjectPickupHandler("FoodPickup")
		if !ok || handler.Ptr == nil || food.Pickup.Ptr != handler.Ptr || food.Use.Ptr == nil {
			e2eError(fmt.Errorf("food fixture %q has incomplete callbacks: pickup=%p want=%p use=%p",
				foodTypeID, food.Pickup.Ptr, handler.Ptr, food.Use.Ptr))
			return
		}
		if food.SubClass().AsFood().Has(object.FoodMushroom) {
			monster.PoisonLevel = 4
		} else {
			monster.PoisonLevel = 0
		}
		// Hosted-game food is NoCollide, so it cannot be picked up by incidental
		// contact. Put it within the 75-unit AI search radius, then prove that the
		// live spatial index and vision trace can find this exact object before the
		// ordinary update loop gets a chance to consume it.
		foodPos := pos.Add(types.Ptf(-40, 0))
		noxServer.CreateObjectAt(food, nil, foodPos)
		noxServer.ObjectsAddPending()
		if !food.Flags().Has(object.FlagNoCollide) {
			e2eError(fmt.Errorf("food fixture %q can collide in hosted game: flags=%#x", foodTypeID, uint32(food.Flags())))
			return
		}
		// Pick an unobstructed approach around the live player. The food is on
		// the same ray, 40 units closer to the target, so a fighting monster
		// cannot leave the 75-unit search radius merely by following its target.
		placements := []struct {
			monster types.Pointf
			food    types.Pointf
		}{
			{monster: types.Ptf(128, 0), food: types.Ptf(-40, 0)},
			{monster: types.Ptf(-128, 0), food: types.Ptf(40, 0)},
			{monster: types.Ptf(0, 128), food: types.Ptf(0, -40)},
			{monster: types.Ptf(0, -128), food: types.Ptf(0, 40)},
			{monster: types.Ptf(96, 96), food: types.Ptf(-28, -28)},
			{monster: types.Ptf(-96, 96), food: types.Ptf(28, -28)},
			{monster: types.Ptf(96, -96), food: types.Ptf(-28, 28)},
			{monster: types.Ptf(-96, -96), food: types.Ptf(28, 28)},
		}
		placed := false
		for _, placement := range placements {
			pos = player.WorldPosition.Add(placement.monster)
			asObjectS(monster).SetPos(pos)
			monster.NextPosition = pos
			monster.PreviousPosition = pos
			if !noxServer.S().CanInteract(monster, player, 0) {
				continue
			}
			foodPos = pos.Add(placement.food)
			asObjectS(food).SetPos(foodPos)
			if noxServer.S().MonsterSearchEdible544A00(monster, 75) == food {
				placed = true
				break
			}
		}
		nearest := noxServer.S().MonsterSearchEdible544A00(monster, 75)
		if !placed || nearest != food {
			e2eError(fmt.Errorf("food fixture %q is not discoverable after placement: monster=%p pos=%v food=%p pos=%v nearest=%p can-interact=%t",
				foodTypeID, monster, monster.WorldPosition, food, food.WorldPosition, nearest,
				noxServer.S().CanInteract(monster, food, 0)))
			return
		}
		update.MoveProgressFrame = noxServer.Frame()
		update.MoveProgressXBits = math.Float32bits(pos.X)
		update.MoveProgressYBits = math.Float32bits(pos.Y)
		e2e.foodItem = food
		e2e.foodItemTypeID = foodTypeID
		e2e.foodItemIsMushroom = food.SubClass().AsFood().Has(object.FoodMushroom)
		e2e.foodHealthBefore = monster.HealthData.Cur
		e2e.foodPoisonBefore = monster.PoisonLevel
		e2e.foodFrameBefore = noxServer.Frame()
		e2eLog.Printf("MONSTER FOOD ARMED: monster=%p type=%s netcode=%d pos=(%.3f,%.3f) radius=%.3f health=%d/%d poison=%d carry=%d frame=%d ai=%d/%d status=%#x aggression=%g enemy=%p food=%p type=%s pos=(%.3f,%.3f) radius=%.3f flags=%#x subclass=%#x material=%#x pickup=%p use=%p nearest=%p",
			monster, monsterTypeID, monster.NetCode, pos.X, pos.Y, monster.Shape.Circle.Radius, monster.HealthData.Cur,
			monster.HealthData.Max, monster.PoisonLevel, monster.CarryCapacity, e2e.foodFrameBefore, update.AIStackIndex,
			update.AIStackHead().Type(), uint32(update.StatusFlags), update.Aggression, update.CurrentEnemy,
			food, foodTypeID, foodPos.X, foodPos.Y,
			food.Shape.Circle.Radius, uint32(food.Flags()), uint32(food.SubClass()), food.Material, food.Pickup.Ptr, food.Use.Ptr, nearest)
	})
}

func (sc *e2eScenario) AssertMonsterFoodConsumed(name string) {
	sc.add(0, name, func() {
		monster, food := e2e.foodMonster, e2e.foodItem
		if monster == nil || monster.HealthData == nil || food == nil {
			e2eError(fmt.Errorf("monster food fixture is unavailable: monster=%p food=%p", monster, food))
			return
		}
		listed := false
		for candidate := noxServer.Objs.First(); candidate != nil; candidate = candidate.Next() {
			if candidate == food {
				listed = true
				break
			}
		}
		after := monster.HealthData.Cur
		poisonAfter := monster.PoisonLevel
		effectApplied := after > e2e.foodHealthBefore
		if e2e.foodItemIsMushroom {
			effectApplied = e2e.foodPoisonBefore != 0 && poisonAfter == 0
		}
		if !effectApplied {
			update := monster.UpdateDataMonster()
			var nearest *server.Object
			canInteract := false
			if listed && !food.Flags().Has(object.FlagDestroyed) {
				nearest = noxServer.S().MonsterSearchEdible544A00(monster, 75)
				canInteract = noxServer.S().CanInteract(monster, food, 0)
			}
			e2eError(fmt.Errorf("monster did not consume %s: health=%d->%d/%d poison=%d->%d frames=%d->%d item-listed=%t monster-pos=(%.3f,%.3f) food-pos=(%.3f,%.3f) nearest=%p can-interact=%t ai=%d/%d status=%#x aggression=%g enemy=%p movement-frame=%d movement-pos=(%.3f,%.3f)",
				e2e.foodItemTypeID, e2e.foodHealthBefore, after, monster.HealthData.Max,
				e2e.foodPoisonBefore, poisonAfter, e2e.foodFrameBefore, noxServer.Frame(), listed, monster.WorldPosition.X, monster.WorldPosition.Y,
				food.WorldPosition.X, food.WorldPosition.Y, nearest, canInteract, update.AIStackIndex,
				update.AIStackHead().Type(), uint32(update.StatusFlags), update.Aggression, update.CurrentEnemy,
				update.MoveProgressFrame, math.Float32frombits(update.MoveProgressXBits), math.Float32frombits(update.MoveProgressYBits)))
			return
		}
		// DelayedDelete marks the food destroyed immediately, but final object
		// unlink/free happens at the deletion-finalization boundary. Depending on
		// which frame in the monster's 16-frame food-search cadence consumed it,
		// the object may therefore still be present in the global list here.
		// It must never remain as a live object after applying its effect.
		destroyed := false
		var holder *server.Object
		if listed {
			destroyed = food.Flags().Has(object.FlagDestroyed)
			holder = food.InvHolder
		}
		if listed && !destroyed {
			update := monster.UpdateDataMonster()
			nearest := noxServer.S().MonsterSearchEdible544A00(monster, 75)
			e2eError(fmt.Errorf("monster was affected by %s but the consumed food remains live: health=%d->%d poison=%d->%d frames=%d->%d monster-pos=%v food=%p food-pos=%v flags=%#x holder=%p nearest=%p can-interact=%t ai=%d/%d status=%#x aggression=%g enemy=%p",
				e2e.foodItemTypeID, e2e.foodHealthBefore, after, e2e.foodPoisonBefore, poisonAfter, e2e.foodFrameBefore, noxServer.Frame(),
				monster.WorldPosition, food, food.WorldPosition, uint32(food.Flags()), holder, nearest,
				noxServer.S().CanInteract(monster, food, 0), update.AIStackIndex,
				update.AIStackHead().Type(), uint32(update.StatusFlags), update.Aggression, update.CurrentEnemy))
			return
		}
		e2eLog.Printf("MONSTER FOOD CONSUMED: monster=%p food=%p type=%s health=%d->%d poison=%d->%d frames=%d->%d item-listed=%t destroyed=%t holder=%p",
			monster, food, e2e.foodItemTypeID, e2e.foodHealthBefore, after, e2e.foodPoisonBefore, poisonAfter,
			e2e.foodFrameBefore, noxServer.Frame(), listed, destroyed, holder)
		e2e.foodItem = nil
		e2e.foodItemTypeID = ""
		e2e.foodItemIsMushroom = false
		e2e.foodPoisonBefore = 0
	})
}

func e2eHUDDominantPixel(r, g, b uint8, channel byte) bool {
	ri, gi, bi := int(r), int(g), int(b)
	switch channel {
	case 'r':
		return ri >= 80 && ri >= gi+32 && ri >= bi+32
	case 'g':
		return gi >= 80 && gi >= ri+32 && gi >= bi+32
	case 'b':
		return bi >= 80 && bi >= ri+32 && bi >= gi+32
	default:
		return false
	}
}

func e2eHUDMeterPixels(img *image.NRGBA, state e2eHUDMeterState, channel byte) e2eHUDPixelStats {
	stats := e2eHUDPixelStats{}
	if img == nil || state.Maximum == 0 {
		return stats
	}
	fill := int(125 * state.Current / state.Maximum)
	if fill < 0 {
		fill = 0
	} else if fill > 125 {
		fill = 125
	}
	stats.FillHeight = fill
	stats.Rect = image.Rect(state.MeterPos.X+5, state.MeterPos.Y,
		state.MeterPos.X+20, state.MeterPos.Y+125).Intersect(img.Bounds())
	fillTop := state.MeterPos.Y + 125 - fill
	for y := stats.Rect.Min.Y; y < stats.Rect.Max.Y; y++ {
		for x := stats.Rect.Min.X; x < stats.Rect.Max.X; x++ {
			pixel := img.NRGBAAt(x, y)
			if !e2eHUDDominantPixel(pixel.R, pixel.G, pixel.B, channel) {
				continue
			}
			stats.Total++
			if y >= fillTop {
				stats.Filled++
			} else {
				stats.Empty++
			}
		}
	}
	return stats
}

func e2eAssertHUDMeterPixels(img *image.NRGBA, state e2eHUDMeterState, channel byte, label string) (e2eHUDPixelStats, error) {
	stats := e2eHUDMeterPixels(img, state, channel)
	if state.Maximum == 0 || state.Current == 0 || state.Current >= state.Maximum {
		return stats, fmt.Errorf("%s HUD state is not a partial meter: %d/%d", label, state.Current, state.Maximum)
	}
	expected := stats.Rect.Dx() * stats.FillHeight
	minimum := expected / 4
	if minimum < 24 {
		minimum = 24
	}
	if stats.Filled < minimum || stats.Filled <= stats.Empty {
		return stats, fmt.Errorf("%s HUD has no visible %c fill: state=%d/%d pixels=filled:%d empty:%d total:%d minimum:%d rect=%v",
			label, channel, state.Current, state.Maximum, stats.Filled, stats.Empty, stats.Total, minimum, stats.Rect)
	}
	return stats, nil
}

func (sc *e2eScenario) ArmPlayerHUDBars(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		if player == nil || player.HealthData == nil || player.UpdateDataPlayer() == nil ||
			player.UpdateDataPlayer().Player == nil || player.HealthData.Max < 4 ||
			player.UpdateDataPlayer().ManaMax < 4 {
			return false
		}
		_, healthReady := e2eClientHUDMeter(0)
		_, manaReady := e2eClientHUDMeter(1)
		return healthReady && manaReady
	}, func() {
		player := noxServer.Players.HostUnit()
		update := player.UpdateDataPlayer()
		e2e.hudHealthMaximum = player.HealthData.Max
		e2e.hudHealthCurrent = e2e.hudHealthMaximum / 2
		e2e.hudManaMaximum = update.ManaMax
		e2e.hudManaCurrent = e2e.hudManaMaximum / 2
		e2e.hudFrameBefore = noxServer.Frame()
		e2e.hudBaseline = nil
		e2e.hudHealthPrimary = 0
		e2e.hudManaPrimary = 0
		asObjectS(player).SetHealth(int(e2e.hudHealthCurrent))
		asObjectS(player).SetMana(int(e2e.hudManaCurrent))
		player.DamageFrame = e2e.hudFrameBefore
		if player.HealthData.Cur != e2e.hudHealthCurrent || update.ManaCur != e2e.hudManaCurrent {
			e2eError(fmt.Errorf("PLAYER HUD fixture values: health=%d/%d mana=%d/%d", player.HealthData.Cur,
				player.HealthData.Max, update.ManaCur, update.ManaMax))
			return
		}

		wireCode := uint16(noxServer.GetUnitNetCode(player))
		var healthPacket [7]byte
		healthPacket[0] = byte(netmsg.MSG_REPORT_TOTAL_HEALTH)
		binary.LittleEndian.PutUint16(healthPacket[1:], wireCode)
		binary.LittleEndian.PutUint16(healthPacket[3:], e2e.hudHealthCurrent)
		binary.LittleEndian.PutUint16(healthPacket[5:], e2e.hudHealthMaximum)
		noxServer.QueueSequencedImportantPacket_4E5390(update.Player.Index(), healthPacket[:], nil, 1)

		var manaPacket [7]byte
		manaPacket[0] = byte(netmsg.MSG_REPORT_TOTAL_MANA)
		binary.LittleEndian.PutUint16(manaPacket[1:], wireCode)
		binary.LittleEndian.PutUint16(manaPacket[3:], e2e.hudManaCurrent)
		binary.LittleEndian.PutUint16(manaPacket[5:], e2e.hudManaMaximum)
		noxServer.QueueSequencedImportantPacket_4E5390(update.Player.Index(), manaPacket[:], nil, 1)
		e2eLog.Printf("PLAYER HUD ARMED: player=%p netcode=%d health=%d/%d mana=%d/%d frame=%d",
			player, wireCode, e2e.hudHealthCurrent, e2e.hudHealthMaximum,
			e2e.hudManaCurrent, e2e.hudManaMaximum, e2e.hudFrameBefore)
	})
}

func (sc *e2eScenario) AssertPlayerHUDBars(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		health, healthReady := e2eClientHUDMeter(0)
		mana, manaReady := e2eClientHUDMeter(1)
		return healthReady && manaReady && noxServer.Frame() >= e2e.hudFrameBefore+2 &&
			health.Current == uint32(e2e.hudHealthCurrent) && health.Maximum == uint32(e2e.hudHealthMaximum) &&
			mana.Current == uint32(e2e.hudManaCurrent) && mana.Maximum == uint32(e2e.hudManaMaximum)
	}, func() {
		health, healthReady := e2eClientHUDMeter(0)
		mana, manaReady := e2eClientHUDMeter(1)
		if !healthReady || !manaReady || health.Poisoned || mana.Poisoned ||
			!health.PoisonTubeReady || !mana.PoisonTubeReady || health.RootPos != mana.RootPos ||
			health.PrimaryColor == 0 || mana.PrimaryColor == 0 || health.PrimaryColor == mana.PrimaryColor {
			e2eError(fmt.Errorf("PLAYER HUD state: health=%+v ready=%t mana=%+v ready=%t", health, healthReady, mana, manaReady))
			return
		}
		img := noxClient.r.CopyPixBuffer()
		healthPixels, err := e2eAssertHUDMeterPixels(img, health, 'r', "health")
		if err != nil {
			e2eError(err)
			return
		}
		manaPixels, err := e2eAssertHUDMeterPixels(img, mana, 'b', "mana")
		if err != nil {
			e2eError(err)
			return
		}
		e2e.hudHealthPrimary = health.PrimaryColor
		e2e.hudManaPrimary = mana.PrimaryColor
		e2e.hudBaseline = img
		e2eLog.Printf("PLAYER HUD BARS: health=%d/%d red=%d/%d mana=%d/%d blue=%d/%d root=%v health-pos=%v mana-pos=%v",
			health.Current, health.Maximum, healthPixels.Filled, healthPixels.Total,
			mana.Current, mana.Maximum, manaPixels.Filled, manaPixels.Total,
			health.RootPos, health.MeterPos, mana.MeterPos)
	})
}

func (sc *e2eScenario) ArmPlayerPoison(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && player.HealthData != nil && player.HealthData.Cur > 0 &&
			!player.Flags().HasAny(object.FlagDead|object.FlagDestroyed) &&
			!player.HasEnchant(server.ENCHANT_INVULNERABLE)
	}, func() {
		player := noxServer.Players.HostUnit()
		if player.Damage == nil || player.PoisonLevel != 0 {
			e2eError(fmt.Errorf("player poison fixture is unavailable: damage=%p poison=%d", player.Damage, player.PoisonLevel))
			return
		}
		e2e.poisonPlayer = player
		e2e.poisonHealthBefore = player.HealthData.Cur
		e2e.poisonManaBefore = player.UpdateDataPlayer().ManaCur
		e2e.poisonFrameBefore = noxServer.Frame()
		e2e.hudBaseline = noxClient.r.CopyPixBuffer()
		// Keep normal health regeneration from landing between arming poison and
		// its first tick, so the observed one-point delta is unambiguous.
		player.DamageFrame = e2e.poisonFrameBefore
		// A value of 2 reaches the normal poison-tick loop after its 60-frame
		// grace period, then deals one point every 64 frames.
		noxServer.S().SetPoison4EEA90(player, 2)
		e2eLog.Printf("PLAYER POISON ARMED: player=%p health=%d mana=%d frame=%d poison=%d damage=%p",
			player, e2e.poisonHealthBefore, e2e.poisonManaBefore, e2e.poisonFrameBefore, player.PoisonLevel, player.Damage)
	})
}

func (sc *e2eScenario) AssertPlayerHUDPoisoned(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		health, healthReady := e2eClientHUDMeter(0)
		mana, manaReady := e2eClientHUDMeter(1)
		return healthReady && manaReady && health.Poisoned && mana.Poisoned &&
			noxServer.Frame() >= e2e.poisonFrameBefore+3 &&
			health.Current == uint32(e2e.poisonHealthBefore) && health.Maximum == uint32(e2e.hudHealthMaximum) &&
			mana.Current == uint32(e2e.poisonManaBefore) && mana.Maximum == uint32(e2e.hudManaMaximum)
	}, func() {
		health, healthReady := e2eClientHUDMeter(0)
		mana, manaReady := e2eClientHUDMeter(1)
		baseline := e2e.hudBaseline
		if !healthReady || !manaReady || baseline == nil || !health.PoisonTubeReady ||
			health.PrimaryColor == e2e.hudHealthPrimary || mana.PrimaryColor != e2e.hudManaPrimary {
			e2eError(fmt.Errorf("PLAYER POISON HUD state: health=%+v ready=%t mana=%+v ready=%t baseline=%p red=%#x blue=%#x",
				health, healthReady, mana, manaReady, baseline, e2e.hudHealthPrimary, e2e.hudManaPrimary))
			return
		}
		current := noxClient.r.CopyPixBuffer()
		healthPixels, err := e2eAssertHUDMeterPixels(current, health, 'g', "poisoned health")
		if err != nil {
			e2eError(err)
			return
		}
		manaPixels, err := e2eAssertHUDMeterPixels(current, mana, 'b', "poisoned mana")
		if err != nil {
			e2eError(err)
			return
		}

		roi := image.Rect(health.RootPos.X, health.RootPos.Y,
			health.RootPos.X+91, health.RootPos.Y+159).
			Intersect(baseline.Bounds()).Intersect(current.Bounds())
		healthRect := image.Rect(health.MeterPos.X, health.MeterPos.Y,
			health.MeterPos.X+25, health.MeterPos.Y+125)
		manaRect := image.Rect(mana.MeterPos.X, mana.MeterPos.Y,
			mana.MeterPos.X+25, mana.MeterPos.Y+125)
		changed, maximumDelta := 0, 0
		for y := roi.Min.Y; y < roi.Max.Y; y++ {
			for x := roi.Min.X; x < roi.Max.X; x++ {
				point := image.Pt(x, y)
				if point.In(healthRect) || point.In(manaRect) {
					continue
				}
				before := baseline.NRGBAAt(x, y)
				after := current.NRGBAAt(x, y)
				deltaR := int(after.R) - int(before.R)
				if deltaR < 0 {
					deltaR = -deltaR
				}
				deltaG := int(after.G) - int(before.G)
				if deltaG < 0 {
					deltaG = -deltaG
				}
				deltaB := int(after.B) - int(before.B)
				if deltaB < 0 {
					deltaB = -deltaB
				}
				delta := max(deltaR, deltaG, deltaB)
				if delta >= 8 {
					changed++
					maximumDelta = max(maximumDelta, delta)
				}
			}
		}
		if changed < 12 {
			e2eError(fmt.Errorf("PLAYER POISON HUD overlay is not visible outside the meter fills: changed=%d max-delta=%d roi=%v",
				changed, maximumDelta, roi))
			return
		}
		e2eLog.Printf("PLAYER POISON HUD: health=%d/%d green=%d/%d mana-blue=%d/%d overlay-changed=%d max-delta=%d roi=%v",
			health.Current, health.Maximum, healthPixels.Filled, healthPixels.Total,
			manaPixels.Filled, manaPixels.Total, changed, maximumDelta, roi)
	})
}

func (sc *e2eScenario) AssertPlayerPoisonDamage(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := e2e.poisonPlayer
		return player != nil && player.HealthData != nil && player.HealthData.Cur < e2e.poisonHealthBefore
	}, func() {
		player := e2e.poisonPlayer
		after := player.HealthData.Cur
		update := player.UpdateDataPlayer()
		if after != e2e.poisonHealthBefore-1 || player.Flags().HasAny(object.FlagDead|object.FlagDestroyed) ||
			update.LastHitKind != 2 || update.LastHitCode != uint32(object.DamagePoison) ||
			player.DamageSource != nil || player.DamageType != uint32(object.DamagePoison) || player.DamageOrigin != (types.Pointf{}) ||
			player.PoisonLevel == 0 {
			e2eError(fmt.Errorf("POISON tick state: health=%d->%d flags=%#x marker=%#x/%#x source=%p type=%d hit-pos=%v",
				e2e.poisonHealthBefore, after, uint32(player.Flags()), update.LastHitCode, update.LastHitKind,
				player.DamageSource, player.DamageType, player.DamageOrigin))
			return
		}
		e2eLog.Printf("PLAYER POISON DAMAGE: player=%p health=%d->%d frames=%d->%d type=%d poison=%d",
			player, e2e.poisonHealthBefore, after, e2e.poisonFrameBefore, noxServer.Frame(), player.DamageType, player.PoisonLevel)
	})
}

func (sc *e2eScenario) CurePlayerPoison(method, name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := e2e.poisonPlayer
		health, ready := e2eClientHUDMeter(0)
		return player != nil && player.PoisonLevel != 0 && ready && health.Poisoned
	}, func() {
		player := e2e.poisonPlayer
		before := player.PoisonLevel
		var item *server.Object
		switch method {
		case "antidote":
			item = noxServer.NewObjectByTypeID("CurePoisonPotion")
		case "mushroom":
			item = noxServer.NewObjectByTypeID("Mushroom")
		case "spell":
			arg := &server.SpellAcceptArg{Obj: player, Pos: player.WorldPosition}
			if !noxServer.Nox_xxx_spellAccept4FD400(spell.SPELL_CURE_POISON, player, player, player, arg, 3) {
				e2eError(fmt.Errorf("CURE POISON spell dispatch failed: player=%p poison=%d", player, before))
				return
			}
		default:
			e2eError(fmt.Errorf("unknown poison cure method %q", method))
			return
		}
		if item != nil {
			use := item.Use.Get()
			if use == nil {
				e2eError(fmt.Errorf("POISON CURE %s item has no Use callback: item=%p type=%d", method, item, item.TypeInd))
				return
			}
			if !use(player, item) {
				e2eError(fmt.Errorf("POISON CURE %s Use callback failed: item=%p poison=%d", method, item, before))
				return
			}
			if !item.Flags().Has(object.FlagDestroyed) {
				e2eError(fmt.Errorf("POISON CURE %s did not consume item %p", method, item))
				return
			}
		}
		status := player.UpdateDataPlayer().Player.StatusFlags
		if player.PoisonLevel != 0 || status&0x400 != 0 {
			e2eError(fmt.Errorf("POISON CURE %s left poison active: poison=%d status=%#x", method, player.PoisonLevel, status))
			return
		}
		confused := player.HasEnchant(server.ENCHANT_CONFUSED)
		if method == "mushroom" && !confused {
			e2eError(fmt.Errorf("POISON CURE mushroom did not apply its confusion side effect"))
			return
		}
		if method != "mushroom" && confused {
			e2eError(fmt.Errorf("POISON CURE %s unexpectedly confused the player", method))
			return
		}
		e2e.poisonCureMethod = method
		e2e.poisonClearFrame = noxServer.Frame()
		e2eLog.Printf("PLAYER POISON CURED: method=%s player=%p poison=%d->%d status=%#x item=%p consumed=%t confused=%t frame=%d",
			method, player, before, player.PoisonLevel, status, item,
			item != nil && item.Flags().Has(object.FlagDestroyed), confused, e2e.poisonClearFrame)
	})
}

func (sc *e2eScenario) AssertPlayerHUDPoisonCleared(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := e2e.poisonPlayer
		_, healthReady := e2eClientHUDMeter(0)
		_, manaReady := e2eClientHUDMeter(1)
		return player != nil && player.HealthData != nil && healthReady && manaReady &&
			noxServer.Frame() >= e2e.poisonClearFrame+3
	}, func() {
		health, healthReady := e2eClientHUDMeter(0)
		mana, manaReady := e2eClientHUDMeter(1)
		player := e2e.poisonPlayer
		update := player.UpdateDataPlayer()
		if !healthReady || !manaReady || health.Poisoned || mana.Poisoned ||
			health.Current != uint32(player.HealthData.Cur) || health.Maximum != uint32(player.HealthData.Max) ||
			mana.Current != uint32(update.ManaCur) || mana.Maximum != uint32(e2e.hudManaMaximum) ||
			health.PrimaryColor != e2e.hudHealthPrimary || mana.PrimaryColor != e2e.hudManaPrimary {
			e2eError(fmt.Errorf("PLAYER POISON HUD clear state: health=%+v server-health=%d/%d ready=%t mana=%+v server-mana=%d/%d ready=%t red=%#x blue=%#x",
				health, player.HealthData.Cur, player.HealthData.Max, healthReady,
				mana, update.ManaCur, e2e.hudManaMaximum, manaReady,
				e2e.hudHealthPrimary, e2e.hudManaPrimary))
			return
		}
		img := noxClient.r.CopyPixBuffer()
		healthPixels, err := e2eAssertHUDMeterPixels(img, health, 'r', "cleared health")
		if err != nil {
			e2eError(err)
			return
		}
		manaPixels, err := e2eAssertHUDMeterPixels(img, mana, 'b', "cleared mana")
		if err != nil {
			e2eError(err)
			return
		}
		e2eLog.Printf("PLAYER POISON HUD CLEARED: method=%s health=%d/%d red=%d/%d mana=%d/%d blue=%d/%d frames=%d->%d",
			e2e.poisonCureMethod,
			health.Current, health.Maximum, healthPixels.Filled, healthPixels.Total,
			mana.Current, mana.Maximum, manaPixels.Filled, manaPixels.Total,
			e2e.poisonClearFrame, noxServer.Frame())
	})
}

func (sc *e2eScenario) ArmOvalShield(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && player.HealthData != nil && player.HealthData.Cur > 0 &&
			!player.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player := noxServer.Players.HostUnit()
		if player.HasEnchant(server.ENCHANT_REFLECTIVE_SHIELD) {
			e2eError(fmt.Errorf("OVAL SHIELD fixture already has the reflective-shield buff"))
			return
		}
		arg := &server.SpellAcceptArg{Obj: player, Pos: player.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_OVAL_SHIELD, player, player, player, arg, 1,
			legacy.SpellOvalShieldCreatePointer_531490(), legacy.SpellOvalShieldUpdatePointer_5314F0(), legacy.SpellOvalShieldDestroyPointer_531560(), 600) {
			e2eError(fmt.Errorf("OVAL SHIELD duration creation failed for player %p", player))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		if record == nil || record.Spell != uint32(spell.SPELL_OVAL_SHIELD) ||
			record.Caster != player || record.Target != player ||
			record.Create != legacy.SpellOvalShieldCreatePointer_531490() || record.Update != legacy.SpellOvalShieldUpdatePointer_5314F0() ||
			record.Destroy != legacy.SpellOvalShieldDestroyPointer_531560() ||
			!player.HasEnchant(server.ENCHANT_REFLECTIVE_SHIELD) {
			e2eError(fmt.Errorf("OVAL SHIELD creation state: record=%p player=%p buff=%t", record, player,
				player.HasEnchant(server.ENCHANT_REFLECTIVE_SHIELD)))
			return
		}
		// The Linux SIGSEGV interpreted the old PE32 Target offset as this
		// binary32 coordinate, then dereferenced 0x3fdcccdc. The target stays
		// valid at the native-width field while real game ticks call Update.
		record.CastOrigin.X = math.Float32frombits(0x3fdccccc)
		e2e.ovalShieldPlayer = player
		e2e.ovalShieldRecord = record
		e2e.ovalShieldFrameBefore = noxServer.Frame()
		e2eLog.Printf("OVAL SHIELD ARMED: record=%p target=%p update=%p pos-bits=%#x frame=%d buff=%#x",
			record, record.Target, record.Update, math.Float32bits(record.CastOrigin.X), e2e.ovalShieldFrameBefore, player.Buffs)
	})
}

func (sc *e2eScenario) AssertOvalShieldUpdate(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.ovalShieldRecord != nil && noxServer.Frame() >= e2e.ovalShieldFrameBefore+3
	}, func() {
		record, player := e2e.ovalShieldRecord, e2e.ovalShieldPlayer
		found := false
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == record {
				found = true
				break
			}
		}
		if !found {
			e2eError(fmt.Errorf("OVAL SHIELD duration disappeared before update: record=%p frames=%d->%d",
				record, e2e.ovalShieldFrameBefore, noxServer.Frame()))
			return
		}
		if record.Target != player || record.Update != legacy.SpellOvalShieldUpdatePointer_5314F0() ||
			math.Float32bits(record.CastOrigin.X) != 0x3fdccccc || record.StateFlags&server.DurationSpellPendingRemoval != 0 ||
			!player.HasEnchant(server.ENCHANT_REFLECTIVE_SHIELD) {
			e2eError(fmt.Errorf("OVAL SHIELD update state: found=%t record=%p target=%p flags=%#x pos-bits=%#x buff=%t",
				found, record, record.Target, record.StateFlags, math.Float32bits(record.CastOrigin.X),
				player.HasEnchant(server.ENCHANT_REFLECTIVE_SHIELD)))
			return
		}
		e2eLog.Printf("OVAL SHIELD UPDATED: record=%p target=%p frames=%d->%d pos-bits=%#x buff=%#x",
			record, player, e2e.ovalShieldFrameBefore, noxServer.Frame(), math.Float32bits(record.CastOrigin.X), player.Buffs)
	})
}

func (sc *e2eScenario) AssertShieldDamage(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && player.HealthData != nil && player.HealthData.Cur > 4 &&
			!player.Flags().HasAny(object.FlagDead|object.FlagDestroyed) &&
			!player.HasEnchant(server.ENCHANT_INVULNERABLE)
	}, func() {
		player := noxServer.Players.HostUnit()
		if player.HasEnchant(server.ENCHANT_SHIELD) {
			e2eError(fmt.Errorf("SHIELD damage fixture already has the Shield buff"))
			return
		}
		arg := &server.SpellAcceptArg{Obj: player, Pos: player.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_SHIELD, player, player, player, arg, 1,
			legacy.SpellShieldCreatePointer_52F5A0(), legacy.SpellShieldUpdatePointer_52F650(), legacy.SpellShieldDestroyPointer_52F670(), 600) {
			e2eError(fmt.Errorf("SHIELD duration creation failed for player %p", player))
			return
		}
		var record *server.DurSpell
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur.Spell == uint32(spell.SPELL_SHIELD) && cur.Target == player {
				record = cur
				break
			}
		}
		shieldHealth := int32(0)
		if record != nil {
			shieldHealth = record.EffectData0
		}
		if record == nil || shieldHealth <= 2 || !player.HasEnchant(server.ENCHANT_SHIELD) {
			e2eError(fmt.Errorf("SHIELD creation state: record=%p health=%d player=%p buff=%t",
				record, shieldHealth, player, player.HasEnchant(server.ENCHANT_SHIELD)))
			return
		}
		if unsafe.Sizeof(uintptr(0)) == 8 &&
			(uintptr(player.CObj()) <= math.MaxUint32 || uintptr(record.C()) <= math.MaxUint32) {
			e2eError(fmt.Errorf("SHIELD fixture used a low native address: player=%p record=%p", player, record))
			return
		}

		beforeHP, beforeShield := player.HealthData.Cur, record.EffectData0
		if !player.CallDamage(nil, nil, 4, object.DamageLava) {
			e2eError(fmt.Errorf("SHIELD source-less LAVA damage returned false: player=%p record=%p", player, record))
			return
		}
		afterHP, afterShield := player.HealthData.Cur, record.EffectData0
		if afterHP != beforeHP-2 || afterShield != beforeShield-2 ||
			!player.HasEnchant(server.ENCHANT_SHIELD) || player.DamageSource != nil ||
			player.DamageType != uint32(object.DamageLava) || player.DamageOrigin != (types.Pointf{}) {
			e2eError(fmt.Errorf("SHIELD damage state: hp=%d->%d shield=%d->%d buff=%t source=%p type=%d hit-pos=%v",
				beforeHP, afterHP, beforeShield, afterShield, player.HasEnchant(server.ENCHANT_SHIELD),
				player.DamageSource, player.DamageType, player.DamageOrigin))
			return
		}
		e2eLog.Printf("SHIELD DAMAGE: player=%p record=%p hp=%d->%d shield=%d->%d type=%d pointers=native",
			player, record, beforeHP, afterHP, beforeShield, afterShield, player.DamageType)
	})
}

func (sc *e2eScenario) ArmChannelLife(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && player.HealthData != nil && player.HealthData.Cur > 15 &&
			player.Class().Has(object.ClassPlayer) && player.UpdateDataPlayer() != nil &&
			player.UpdateDataPlayer().ManaMax > 0 &&
			!player.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player := noxServer.Players.HostUnit()
		update := player.UpdateDataPlayer()
		update.ManaPrev = update.ManaCur
		update.ManaCur = 0
		arg := &server.SpellAcceptArg{Obj: player, Pos: player.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_CHANNEL_LIFE, player, player, player, arg, 1,
			nil, legacy.SpellChannelLifeUpdatePointer_52F460(), nil, 600) {
			e2eError(fmt.Errorf("CHANNEL LIFE duration creation failed for player %p", player))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		if record == nil || record.Spell != uint32(spell.SPELL_CHANNEL_LIFE) ||
			record.Caster != player || record.Target != player ||
			record.GlyphCastMode != 0 || record.Update != legacy.SpellChannelLifeUpdatePointer_52F460() {
			e2eError(fmt.Errorf("CHANNEL LIFE creation state: record=%p player=%p", record, player))
			return
		}
		record.CastOrigin.X = math.Float32frombits(0x3fdccccc)
		e2e.channelLifePlayer = player
		e2e.channelLifeRecord = record
		e2e.channelLifeFrame = noxServer.Frame()
		e2e.channelLifeHP = player.HealthData.Cur
		e2eLog.Printf("CHANNEL LIFE ARMED: record=%p target=%p caster=%p frame=%d hp=%d mana=%d/%d pos-bits=%#x",
			record, player, player, e2e.channelLifeFrame, e2e.channelLifeHP,
			update.ManaCur, update.ManaMax, math.Float32bits(record.CastOrigin.X))
	})
}

func (sc *e2eScenario) AssertChannelLifeUpdate(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.channelLifeRecord != nil && noxServer.Frame() >= e2e.channelLifeFrame+10
	}, func() {
		record, player := e2e.channelLifeRecord, e2e.channelLifePlayer
		found := false
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == record {
				found = true
				break
			}
		}
		update := player.UpdateDataPlayer()
		if !found || record.Target != player || record.Caster != player ||
			record.Update != legacy.SpellChannelLifeUpdatePointer_52F460() || math.Float32bits(record.CastOrigin.X) != 0x3fdccccc ||
			player.HealthData.Cur >= e2e.channelLifeHP || update.ManaCur == 0 {
			e2eError(fmt.Errorf("CHANNEL LIFE update state: found=%t record=%p hp=%d->%d mana=%d/%d pos-bits=%#x",
				found, record, e2e.channelLifeHP, player.HealthData.Cur,
				update.ManaCur, update.ManaMax, math.Float32bits(record.CastOrigin.X)))
			return
		}
		e2eLog.Printf("CHANNEL LIFE UPDATED: record=%p target=%p frames=%d->%d hp=%d->%d mana=%d/%d fraction=%g",
			record, player, e2e.channelLifeFrame, noxServer.Frame(), e2e.channelLifeHP,
			player.HealthData.Cur, update.ManaCur, update.ManaMax,
			math.Float32frombits(uint32(record.EffectData0)))
		noxServer.Spells.Dur.CancelSpell(record)
	})
}

func (sc *e2eScenario) ArmFirewalk(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && player.Class().Has(object.ClassPlayer) &&
			!player.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player := noxServer.Players.HostUnit()
		arg := &server.SpellAcceptArg{Obj: player, Pos: player.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_FIREWALK, player, player, player, arg, 4,
			nil, legacy.SpellFirewalkUpdatePointer_52ED40(), nil, 600) {
			e2eError(fmt.Errorf("FIREWALK duration creation failed for player %p", player))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		if record == nil || record.Spell != uint32(spell.SPELL_FIREWALK) ||
			record.Target != player || record.Update != legacy.SpellFirewalkUpdatePointer_52ED40() ||
			record.StartFrame != record.InitializationMarker {
			e2eError(fmt.Errorf("FIREWALK creation state: record=%p player=%p", record, player))
			return
		}
		record.CastOrigin.X = math.Float32frombits(0x3fdccccc)
		e2e.firewalkPlayer = player
		e2e.firewalkRecord = record
		e2e.firewalkFrame = noxServer.Frame()
		e2eLog.Printf("FIREWALK ARMED: record=%p target=%p frame=%d pos-bits=%#x",
			record, player, e2e.firewalkFrame, math.Float32bits(record.CastOrigin.X))
	})
}

func (sc *e2eScenario) AssertFirewalkUpdate(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.firewalkRecord != nil && noxServer.Frame() >= e2e.firewalkFrame+4
	}, func() {
		record, player := e2e.firewalkRecord, e2e.firewalkPlayer
		found := false
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == record {
				found = true
				break
			}
		}
		if !found || record.Target != player || record.InitializationMarker != record.StartFrame+1 ||
			record.Update != legacy.SpellFirewalkUpdatePointer_52ED40() ||
			math.Float32bits(record.CastOrigin.X) != 0x3fdccccc ||
			math.Float32frombits(uint32(record.EffectData0)) != player.WorldPosition.X ||
			math.Float32frombits(uint32(record.EffectData1)) != player.WorldPosition.Y {
			e2eError(fmt.Errorf("FIREWALK update state: found=%t record=%p target=%p frame=%d/%d pos-bits=%#x previous=(%g,%g) player=%v",
				found, record, record.Target, record.StartFrame, record.InitializationMarker,
				math.Float32bits(record.CastOrigin.X), math.Float32frombits(uint32(record.EffectData0)),
				math.Float32frombits(uint32(record.EffectData1)), player.WorldPosition))
			return
		}
		e2eLog.Printf("FIREWALK UPDATED: record=%p target=%p frames=%d->%d previous=(%g,%g)",
			record, player, e2e.firewalkFrame, noxServer.Frame(),
			math.Float32frombits(uint32(record.EffectData0)), math.Float32frombits(uint32(record.EffectData1)))
		noxServer.Spells.Dur.CancelSpell(record)
	})
}

func (sc *e2eScenario) ArmGreaterHeal(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && player.Class().Has(object.ClassPlayer) &&
			player.HealthData != nil && player.HealthData.Max > 15 &&
			player.UpdateDataPlayer() != nil && player.UpdateDataPlayer().ManaMax > 0 &&
			!player.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player := noxServer.Players.HostUnit()
		player.HealthData.Cur = player.HealthData.Max - 15
		update := player.UpdateDataPlayer()
		update.ManaCur = update.ManaMax
		update.ManaPrev = update.ManaCur
		arg := &server.SpellAcceptArg{Obj: player, Pos: player.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_GREATER_HEAL, player, player, player, arg, 1,
			legacy.SpellGreaterHealCreatePointer_52F220(), legacy.SpellGreaterHealUpdatePointer_52F2E0(), nil, 600) {
			e2eError(fmt.Errorf("GREATER HEAL duration creation failed for player %p", player))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		if record == nil || record.Spell != uint32(spell.SPELL_GREATER_HEAL) ||
			record.Caster != player || record.Target != player ||
			record.Create != legacy.SpellGreaterHealCreatePointer_52F220() || record.Update != legacy.SpellGreaterHealUpdatePointer_52F2E0() {
			e2eError(fmt.Errorf("GREATER HEAL creation state: record=%p player=%p", record, player))
			return
		}
		record.CastOrigin.X = math.Float32frombits(0x3fdccccc)
		e2e.greaterHealPlayer = player
		e2e.greaterHealRecord = record
		e2e.greaterHealFrame = noxServer.Frame()
		e2e.greaterHealHP = player.HealthData.Cur
		e2e.greaterHealMana = update.ManaCur
		e2eLog.Printf("GREATER HEAL ARMED: record=%p target=%p frame=%d hp=%d/%d mana=%d/%d pos-bits=%#x",
			record, player, e2e.greaterHealFrame, e2e.greaterHealHP, player.HealthData.Max,
			e2e.greaterHealMana, update.ManaMax, math.Float32bits(record.CastOrigin.X))
	})
}

func (sc *e2eScenario) AssertGreaterHealUpdate(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.greaterHealRecord != nil && noxServer.Frame() >= e2e.greaterHealFrame+3
	}, func() {
		record, player := e2e.greaterHealRecord, e2e.greaterHealPlayer
		found := false
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == record {
				found = true
				break
			}
		}
		update := player.UpdateDataPlayer()
		if !found || record.Target != player || record.Caster != player ||
			record.Update != legacy.SpellGreaterHealUpdatePointer_52F2E0() || math.Float32bits(record.CastOrigin.X) != 0x3fdccccc ||
			update.ManaCur >= e2e.greaterHealMana || player.HealthData.Cur < e2e.greaterHealHP {
			e2eError(fmt.Errorf("GREATER HEAL update state: found=%t record=%p hp=%d->%d mana=%d->%d pos-bits=%#x",
				found, record, e2e.greaterHealHP, player.HealthData.Cur,
				e2e.greaterHealMana, update.ManaCur, math.Float32bits(record.CastOrigin.X)))
			return
		}
		e2eLog.Printf("GREATER HEAL UPDATED: record=%p target=%p frames=%d->%d hp=%d->%d mana=%d->%d fraction=%g",
			record, player, e2e.greaterHealFrame, noxServer.Frame(), e2e.greaterHealHP,
			player.HealthData.Cur, e2e.greaterHealMana, update.ManaCur,
			math.Float32frombits(uint32(record.EffectData0)))
		noxServer.Spells.Dur.CancelSpell(record)
	})
}

func (sc *e2eScenario) ArmForceOfNature(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && player.Class().Has(object.ClassPlayer) &&
			!player.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player := noxServer.Players.HostUnit()
		arg := &server.SpellAcceptArg{Obj: player, Pos: player.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_FORCE_OF_NATURE, player, player, player, arg, 1,
			legacy.SpellForceOfNatureCreatePointer_52EF30(), legacy.SpellForceOfNatureUpdatePointer_52EFD0(), legacy.SpellForceOfNatureDestroyPointer_52F1D0(), 12) {
			e2eError(fmt.Errorf("FORCE OF NATURE duration creation failed for player %p", player))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		charge := noxServer.spells.duration.forceOfNatureCharges[record]
		if record == nil || record.Spell != uint32(spell.SPELL_FORCE_OF_NATURE) ||
			record.Caster != player || charge == nil || record.Update != legacy.SpellForceOfNatureUpdatePointer_52EFD0() {
			e2eError(fmt.Errorf("FORCE OF NATURE creation state: record=%p caster=%p charge=%p", record, player, charge))
			return
		}
		record.EffectData1 = uintptr(0x3fdccccc)
		e2e.forceOfNaturePlayer = player
		e2e.forceOfNatureRecord = record
		e2e.forceOfNatureCharge = charge
		e2e.forceOfNatureFrame = noxServer.Frame()
		e2e.forceOfNatureLaunches = noxServer.spells.duration.forceOfNatureLaunches
		e2eLog.Printf("FORCE OF NATURE ARMED: record=%p caster=%p charge=%p frame=%d field76=%#x",
			record, player, charge, e2e.forceOfNatureFrame, record.EffectData1)
	})
}

func (sc *e2eScenario) AssertForceOfNatureChargeRemoved(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.forceOfNatureRecord != nil && noxServer.Frame() >= e2e.forceOfNatureFrame+6
	}, func() {
		record := e2e.forceOfNatureRecord
		found := false
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == record {
				found = true
				break
			}
		}
		if !found || noxServer.spells.duration.forceOfNatureCharges[record] != nil ||
			record.EffectData1 != uintptr(0x3fdccccc) || record.Caster != e2e.forceOfNaturePlayer {
			e2eError(fmt.Errorf("FORCE OF NATURE charge state: found=%t charge=%p field76=%#x caster=%p",
				found, noxServer.spells.duration.forceOfNatureCharges[record], record.EffectData1, record.Caster))
			return
		}
		e2eLog.Printf("FORCE OF NATURE CHARGE REMOVED: record=%p charge=%p frame=%d field76=%#x",
			record, e2e.forceOfNatureCharge, noxServer.Frame(), record.EffectData1)
	})
}

func (sc *e2eScenario) AssertForceOfNatureLaunched(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.forceOfNatureRecord != nil && noxServer.Frame() >= e2e.forceOfNatureFrame+12
	}, func() {
		count := noxServer.spells.duration.forceOfNatureLaunches
		if count != e2e.forceOfNatureLaunches+1 {
			e2eError(fmt.Errorf("FORCE OF NATURE launch count = %d, want %d at frame %d",
				count, e2e.forceOfNatureLaunches+1, noxServer.Frame()))
			return
		}
		e2eLog.Printf("FORCE OF NATURE LAUNCHED: caster=%p frame=%d count=%d",
			e2e.forceOfNaturePlayer, noxServer.Frame(), count)
	})
}

func (sc *e2eScenario) AssertForceOfNatureCompleted(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.forceOfNatureRecord != nil && noxServer.Frame() >= e2e.forceOfNatureFrame+14
	}, func() {
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == e2e.forceOfNatureRecord {
				e2eError(fmt.Errorf("FORCE OF NATURE duration still linked at frame %d", noxServer.Frame()))
				return
			}
		}
		if noxServer.spells.duration.forceOfNatureCharges[e2e.forceOfNatureRecord] != nil {
			e2eError(fmt.Errorf("FORCE OF NATURE charge retained after destroy: %p", e2e.forceOfNatureRecord))
			return
		}
		e2eLog.Printf("FORCE OF NATURE COMPLETED: record=%p caster=%p frame=%d",
			e2e.forceOfNatureRecord, e2e.forceOfNaturePlayer, noxServer.Frame())
	})
}

func (sc *e2eScenario) ArmDeathBallFragment(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && !player.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player := noxServer.Players.HostUnit()
		fragment := noxServer.NewObjectByTypeID("DeathBallFragment")
		if fragment == nil {
			e2eError(fmt.Errorf("cannot create DeathBallFragment fixture"))
			return
		}
		callback, size, ok := server.ObjectUpdateHandler("DeathBallFragmentUpdate")
		if !ok || callback == nil || size != 0 || fragment.Update != callback {
			e2eError(fmt.Errorf("DeathBallFragment update contract = object:%p registered:%p/%d/%t",
				fragment.Update, callback, size, ok))
			return
		}
		pos := player.Pos().Add(types.Ptf(192, 0))
		noxServer.CreateObjectAt(fragment, player, pos)
		noxServer.ObjectsAddPending()
		if !fragment.Flags().Has(object.FlagActive) || fragment.Flags().Has(object.FlagDestroyed) ||
			fragment.LifetimeStartFrame != noxServer.Frame() || fragment.Owner() != player {
			e2eError(fmt.Errorf("DeathBallFragment creation state: object=%p owner=%p frame=%d/%d flags=%#x",
				fragment, fragment.Owner(), fragment.LifetimeStartFrame, noxServer.Frame(), uint32(fragment.Flags())))
			return
		}
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(fragment.CObj()) <= math.MaxUint32 {
			e2eError(fmt.Errorf("DeathBallFragment fixture used a low address: %p", fragment))
			return
		}
		e2e.deathBallFrag = fragment
		e2e.deathBallFragFrame = fragment.LifetimeStartFrame
		e2eLog.Printf("DEATH BALL FRAGMENT ARMED: object=%p owner=%p frame=%d pos=%v pointers=native",
			fragment, player, fragment.LifetimeStartFrame, fragment.Pos())
	})
}

func (sc *e2eScenario) AssertDeathBallFragmentLifetimeBoundary(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		fragment := e2e.deathBallFrag
		return fragment != nil && noxServer.Frame() >= e2e.deathBallFragFrame+2*noxServer.TickRate()
	}, func() {
		fragment := e2e.deathBallFrag
		boundary := e2e.deathBallFragFrame + 2*noxServer.TickRate()
		if fragment.Flags().Has(object.FlagDestroyed) || noxServer.Frame() != boundary {
			e2eError(fmt.Errorf("DeathBallFragment lifetime boundary: object=%p frame=%d want=%d flags=%#x",
				fragment, noxServer.Frame(), boundary, uint32(fragment.Flags())))
			return
		}
		e2eLog.Printf("DEATH BALL FRAGMENT BOUNDARY: object=%p created=%d frame=%d flags=%#x",
			fragment, e2e.deathBallFragFrame, noxServer.Frame(), uint32(fragment.Flags()))
	})
}

func (sc *e2eScenario) AssertDeathBallFragmentExpired(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		fragment := e2e.deathBallFrag
		return fragment != nil && fragment.Flags().Has(object.FlagDestroyed)
	}, func() {
		fragment := e2e.deathBallFrag
		boundary := e2e.deathBallFragFrame + 2*noxServer.TickRate()
		if fragment.DeletionMarkedFrame <= boundary {
			e2eError(fmt.Errorf("DeathBallFragment expiry state: object=%p deleted=%d boundary=%d flags=%#x",
				fragment, fragment.DeletionMarkedFrame, boundary, uint32(fragment.Flags())))
			return
		}
		e2eLog.Printf("DEATH BALL FRAGMENT EXPIRED: object=%p created=%d deleted=%d frame=%d flags=%#x",
			fragment, e2e.deathBallFragFrame, fragment.DeletionMarkedFrame, noxServer.Frame(), uint32(fragment.Flags()))
	})
}

func (sc *e2eScenario) ArmManaBomb(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && player.Class().Has(object.ClassPlayer) &&
			player.UpdateDataPlayer() != nil && player.UpdateDataPlayer().ManaMax >= 20 &&
			!player.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player := noxServer.Players.HostUnit()
		update := player.UpdateDataPlayer()
		update.ManaCur = update.ManaMax
		update.ManaPrev = update.ManaCur
		mass := math.Float32bits(player.Mass)
		arg := &server.SpellAcceptArg{Obj: player, Pos: player.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_MANA_BOMB, player, player, player, arg, 1,
			legacy.SpellManaBombCreatePointer_530F90(), legacy.SpellManaBombUpdatePointer_5310C0(), legacy.SpellManaBombDestroyPointer_531290(), 24) {
			e2eError(fmt.Errorf("MANA BOMB duration creation failed for player %p", player))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		charge := noxServer.spells.duration.manaBombCharges[record]
		if record == nil || record.Spell != uint32(spell.SPELL_MANA_BOMB) ||
			record.Caster != player || charge == nil || record.Update != legacy.SpellManaBombUpdatePointer_5310C0() {
			e2eError(fmt.Errorf("MANA BOMB creation state: record=%p caster=%p charge=%p", record, player, charge))
			return
		}
		record.EffectData1 = uintptr(0x3fdccccc)
		e2e.manaBombPlayer = player
		e2e.manaBombRecord = record
		e2e.manaBombCharge = charge
		e2e.manaBombFrame = noxServer.Frame()
		e2e.manaBombMass = mass
		e2e.manaBombPower = record.EffectData0
		e2eLog.Printf("MANA BOMB ARMED: record=%p caster=%p charge=%p frame=%d power=%d field76=%#x",
			record, player, charge, e2e.manaBombFrame, record.EffectData0, record.EffectData1)
	})
}

func (sc *e2eScenario) AssertManaBombUpdateAndCancel(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.manaBombRecord != nil && noxServer.Frame() >= e2e.manaBombFrame+3
	}, func() {
		record, player := e2e.manaBombRecord, e2e.manaBombPlayer
		found := false
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == record {
				found = true
				break
			}
		}
		if !found || record.Caster != player || record.EffectData1 != uintptr(0x3fdccccc) ||
			noxServer.spells.duration.manaBombCharges[record] != e2e.manaBombCharge ||
			record.EffectData0 <= e2e.manaBombPower || math.Float32bits(player.Mass) != 1203982323 {
			e2eError(fmt.Errorf("MANA BOMB update state: found=%t record=%p caster=%p charge=%p power=%d->%d mass=%#x field76=%#x",
				found, record, record.Caster, noxServer.spells.duration.manaBombCharges[record],
				e2e.manaBombPower, record.EffectData0, math.Float32bits(player.Mass), record.EffectData1))
			return
		}
		e2eLog.Printf("MANA BOMB UPDATED: record=%p frame=%d power=%d->%d charge=%p",
			record, noxServer.Frame(), e2e.manaBombPower, record.EffectData0, e2e.manaBombCharge)
		noxServer.Spells.Dur.CancelSpell(record)
		// The duration loop unlinks canceled spells during a later server frame.
		e2e.manaBombFrame = noxServer.Frame()
	})
}

func (sc *e2eScenario) AssertManaBombCompleted(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.manaBombRecord != nil && noxServer.Frame()-e2e.manaBombFrame >= 2
	}, func() {
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == e2e.manaBombRecord {
				e2eError(fmt.Errorf("MANA BOMB duration still linked at frame %d", noxServer.Frame()))
				return
			}
		}
		if noxServer.spells.duration.manaBombCharges[e2e.manaBombRecord] != nil ||
			math.Float32bits(e2e.manaBombPlayer.Mass) != e2e.manaBombMass {
			e2eError(fmt.Errorf("MANA BOMB cleanup state: charge=%p mass=%#x want=%#x",
				noxServer.spells.duration.manaBombCharges[e2e.manaBombRecord],
				math.Float32bits(e2e.manaBombPlayer.Mass), e2e.manaBombMass))
			return
		}
		e2eLog.Printf("MANA BOMB COMPLETED: record=%p charge=%p frame=%d mass=%#x",
			e2e.manaBombRecord, e2e.manaBombCharge, noxServer.Frame(), e2e.manaBombMass)
	})
}

func (sc *e2eScenario) ArmChainLightning(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && player.Class().Has(object.ClassPlayer) &&
			player.UpdateDataPlayer() != nil && player.UpdateDataPlayer().ManaMax >= 10 &&
			e2e.monster != nil && !e2e.monster.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player, target := noxServer.Players.HostUnit(), e2e.monster
		update := player.UpdateDataPlayer()
		update.ManaCur = update.ManaMax
		update.ManaPrev = update.ManaCur
		update.CursorTarget = target
		arg := &server.SpellAcceptArg{Obj: player, Pos: player.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_CHAIN_LIGHTNING, player, player, player, arg, 1,
			legacy.SpellChainLightningCreatePointer_52F820(), legacy.SpellChainLightningUpdatePointer_52F8A0(),
			legacy.SpellChainLightningDestroyPointer_530100(), 30) {
			e2eError(fmt.Errorf("CHAIN LIGHTNING duration creation failed for player %p", player))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		if record == nil || record.Spell != uint32(spell.SPELL_CHAIN_LIGHTNING) ||
			record.Caster != player || record.Update != legacy.SpellChainLightningUpdatePointer_52F8A0() {
			e2eError(fmt.Errorf("CHAIN LIGHTNING creation state: record=%p caster=%p target=%p", record, player, target))
			return
		}
		e2e.chainLightningPlayer = player
		e2e.chainLightningTarget = target
		e2e.chainLightningRecord = record
		e2e.chainLightningFrame = noxServer.Frame()
		e2e.chainLightningHealth = target.HealthData.Cur
		e2eLog.Printf("CHAIN LIGHTNING ARMED: record=%p caster=%p target=%p frame=%d", record, player, target, e2e.chainLightningFrame)
	})
}

func (sc *e2eScenario) AssertChainLightningUpdateAndCancel(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.chainLightningRecord != nil && noxServer.Frame() >= e2e.chainLightningFrame+3
	}, func() {
		record := e2e.chainLightningRecord
		found, rayFound := false, false
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == record {
				found = true
				break
			}
		}
		for ray := record.CurrentRayHead; ray != nil; ray = ray.Next {
			if ray.Target == e2e.chainLightningTarget {
				rayFound = true
				break
			}
		}
		if !found || !rayFound || record.Caster != e2e.chainLightningPlayer {
			e2eError(fmt.Errorf("CHAIN LIGHTNING update: linked=%t ray=%t caster=%p target=%p frame=%d",
				found, rayFound, record.Caster, e2e.chainLightningTarget, noxServer.Frame()))
			return
		}
		if health := e2e.chainLightningTarget.HealthData.Cur; health >= e2e.chainLightningHealth {
			e2eError(fmt.Errorf("CHAIN LIGHTNING target health did not decrease: before=%d after=%d",
				e2e.chainLightningHealth, health))
			return
		}
		e2eLog.Printf("CHAIN LIGHTNING UPDATED: record=%p ray=%p target=%p frame=%d",
			record, record.CurrentRayHead, e2e.chainLightningTarget, noxServer.Frame())
		noxServer.Spells.Dur.CancelSpell(record)
		e2e.chainLightningFrame = noxServer.Frame()
	})
}

func (sc *e2eScenario) AssertChainLightningCompleted(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.chainLightningRecord != nil && noxServer.Frame()-e2e.chainLightningFrame >= 2
	}, func() {
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == e2e.chainLightningRecord {
				e2eError(fmt.Errorf("CHAIN LIGHTNING duration still linked at frame %d", noxServer.Frame()))
				return
			}
		}
		if wand := noxServer.spells.duration.chainLightningWeapons[e2e.chainLightningRecord]; wand != nil {
			e2eError(fmt.Errorf("CHAIN LIGHTNING wand sidecar retained %p", wand))
			return
		}
		for _, ray := range noxClient.durationRays_712B08 {
			if ray.drawable != nil {
				e2eError(fmt.Errorf("CHAIN LIGHTNING client ray retained: drawable=%p source=%#x target=%#x",
					ray.drawable, ray.source, ray.target))
				return
			}
		}
		e2eLog.Printf("CHAIN LIGHTNING COMPLETED: record=%p frame=%d", e2e.chainLightningRecord, noxServer.Frame())
	})
}

func (sc *e2eScenario) ArmEnergyBolt(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player, target := noxServer.Players.HostUnit(), e2e.monster
		return player != nil && target != nil && target.HealthData != nil &&
			!target.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player, target := noxServer.Players.HostUnit(), e2e.monster
		e2e.energyBoltTargetOrigin = target.WorldPosition
		delta := target.WorldPosition.Sub(player.WorldPosition)
		distance := float32(math.Hypot(float64(delta.X), float64(delta.Y)))
		if distance > 0 {
			asObjectS(target).SetPos(player.WorldPosition.Add(types.Ptf(delta.X*80/distance, delta.Y*80/distance)))
		}
		update := player.UpdateDataPlayer()
		update.ManaCur = update.ManaMax
		update.ManaPrev = update.ManaCur
		update.CursorTarget = target
		direction := server.DirFromVec(target.WorldPosition.Sub(player.WorldPosition))
		player.FacingDirection, player.NextFacingDirection = direction, direction
		rt := noxServer.spells.duration.energyBoltRuntime52E820()
		e2eLog.Printf("ENERGY BOLT FIXTURE: enemy=%t front=%t interact=%t cursor=%p range=%g player=%v target=%v",
			rt.IsEnemy(player, target), rt.InFront(player, target), rt.CanInteract(player, target),
			update.CursorTarget, rt.Balance("LightningRange"), player.WorldPosition, target.WorldPosition)
		arg := &server.SpellAcceptArg{Obj: target, Pos: target.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_LIGHTNING, player, player, player, arg, 1,
			legacy.SpellLightningCreatePointer_52E820(),
			legacy.SpellLightningUpdatePointer_52E850(), legacy.SpellLightningDestroyPointer_52ED30(), 30) {
			e2eError(fmt.Errorf("ENERGY BOLT duration creation failed for player %p", player))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		if record == nil || record.Spell != uint32(spell.SPELL_LIGHTNING) ||
			record.Update != legacy.SpellLightningUpdatePointer_52E850() || record.Caster != player {
			e2eError(fmt.Errorf("ENERGY BOLT creation state: record=%p player=%p", record, player))
			return
		}
		e2e.energyBoltRecord = record
		e2e.energyBoltFrame = noxServer.Frame()
		e2e.energyBoltHealth = target.HealthData.Cur
		e2eLog.Printf("ENERGY BOLT ARMED: record=%p target=%p initial=%p frame=%d expiry=%d health=%d", record,
			target, record.Target, e2e.energyBoltFrame, record.ExpirationFrame, e2e.energyBoltHealth)
	})
}

func (sc *e2eScenario) AssertEnergyBoltStem(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		if e2e.energyBoltRecord == nil || noxServer.Frame() < e2e.energyBoltFrame+2 {
			return false
		}
		for _, ray := range noxClient.durationRays_712B08 {
			if ray.kind == 4 && ray.drawable != nil && noxClient.Objs.ByNetCode(ray.source) != nil &&
				noxClient.Objs.ByNetCode(ray.target) != nil {
				return true
			}
		}
		return false
	}, func() {
		var source, target *client.Drawable
		for _, ray := range noxClient.durationRays_712B08 {
			if ray.kind == 4 && ray.drawable != nil {
				source = noxClient.Objs.ByNetCode(ray.source)
				target = noxClient.Objs.ByNetCode(ray.target)
				break
			}
		}
		if source == nil || target == nil {
			e2eError(fmt.Errorf("ENERGY BOLT visual ray endpoints are unavailable"))
			return
		}
		from := noxClient.Viewport().ToScreenPos(source.WorldPosition).Add(image.Pt(0, -20))
		to := noxClient.Viewport().ToScreenPos(target.WorldPosition).Add(image.Pt(0, -20))
		img := noxClient.r.CopyPixBuffer()
		const (
			binCount = 7
			margin   = 18
		)
		dx, dy := float64(to.X-from.X), float64(to.Y-from.Y)
		length2 := dx*dx + dy*dy
		if length2 < 32*32 {
			e2eError(fmt.Errorf("ENERGY BOLT visual ray is too short: from=%v to=%v", from, to))
			return
		}
		bounds := image.Rect(min(from.X, to.X)-margin, min(from.Y, to.Y)-margin,
			max(from.X, to.X)+margin+1, max(from.Y, to.Y)+margin+1).Intersect(img.Bounds())
		var bins [binCount]bool
		pixels := 0
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				color := img.NRGBAAt(x, y)
				white := color.R >= 240 && color.G >= 240 && color.B >= 240
				yellow := color.R >= 240 && color.G >= 240 && color.B <= 80
				if !white && !yellow {
					continue
				}
				t := (float64(x-from.X)*dx + float64(y-from.Y)*dy) / length2
				if t < 0.15 || t >= 0.85 {
					continue
				}
				perpX := float64(from.X) + t*dx - float64(x)
				perpY := float64(from.Y) + t*dy - float64(y)
				if perpX*perpX+perpY*perpY > margin*margin {
					continue
				}
				bin := int((t - 0.15) * binCount / 0.70)
				if bin >= 0 && bin < binCount {
					bins[bin] = true
					pixels++
				}
			}
		}
		covered := 0
		for _, hit := range bins {
			if hit {
				covered++
			}
		}
		if covered < 5 || pixels < 8 {
			e2eError(fmt.Errorf("ENERGY BOLT stem missing: from=%v to=%v covered=%d/%d pixels=%d",
				from, to, covered, binCount, pixels))
			return
		}
		e2eLog.Printf("ENERGY BOLT STEM DRAWN: from=%v to=%v covered=%d/%d pixels=%d",
			from, to, covered, binCount, pixels)
	})
}

func (sc *e2eScenario) AssertEnergyBoltUpdateAndCancel(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.energyBoltRecord != nil && noxServer.Frame() >= e2e.energyBoltFrame+3
	}, func() {
		record, target := e2e.energyBoltRecord, e2e.monster
		linked := false
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == record {
				linked = true
				break
			}
		}
		player := noxServer.Players.HostUnit()
		rt := noxServer.spells.duration.energyBoltRuntime52E820()
		e2eLog.Printf("ENERGY BOLT CHECK: spell=%d caster=%p flags=%#x expiry=%d cursor=%p enemy=%t front=%t interact=%t target_flags=%#x player=%v target=%v",
			record.Spell, record.Caster, record.GlyphCastMode, record.ExpirationFrame,
			player.UpdateDataPlayer().CursorTarget, rt.IsEnemy(player, target), rt.InFront(player, target),
			rt.CanInteract(player, target), uint32(target.ObjFlags), player.WorldPosition, target.WorldPosition)
		if !linked || record.Target != target || noxServer.spells.duration.durationRayTargets[record] != target ||
			target.HealthData.Cur >= e2e.energyBoltHealth {
			e2eError(fmt.Errorf("ENERGY BOLT update: linked=%t target=%p ray=%p health=%d before=%d",
				linked, record.Target, noxServer.spells.duration.durationRayTargets[record],
				target.HealthData.Cur, e2e.energyBoltHealth))
			return
		}
		e2eLog.Printf("ENERGY BOLT UPDATED: record=%p target=%p frame=%d health=%d", record, target,
			noxServer.Frame(), target.HealthData.Cur)
		noxServer.Spells.Dur.CancelSpell(record)
		e2e.energyBoltFrame = noxServer.Frame()
	})
}

func (sc *e2eScenario) AssertEnergyBoltCompleted(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.energyBoltRecord != nil && noxServer.Frame()-e2e.energyBoltFrame >= 2
	}, func() {
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == e2e.energyBoltRecord {
				e2eError(fmt.Errorf("ENERGY BOLT duration still linked at frame %d", noxServer.Frame()))
				return
			}
		}
		if ray := noxServer.spells.duration.durationRayTargets[e2e.energyBoltRecord]; ray != nil {
			e2eError(fmt.Errorf("ENERGY BOLT ray sidecar retained %p", ray))
			return
		}
		asObjectS(e2e.monster).SetPos(e2e.energyBoltTargetOrigin)
		e2eLog.Printf("ENERGY BOLT COMPLETED: record=%p frame=%d", e2e.energyBoltRecord, noxServer.Frame())
	})
}

func (sc *e2eScenario) ArmDrainMana(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player, target := noxServer.Players.HostUnit(), e2e.monster
		return player != nil && target != nil && !target.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player, target := noxServer.Players.HostUnit(), e2e.monster
		update := player.UpdateDataPlayer()
		update.ManaCur = update.ManaMax - 10
		update.ManaPrev = update.ManaCur
		target.UpdateDataMonster().StatusFlags |= 0x20
		arg := &server.SpellAcceptArg{Obj: target, Pos: target.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_DRAIN_MANA, player, player, player, arg, 2,
			nil, legacy.SpellDrainManaUpdatePointer_52E210(), nil, 30) {
			e2eError(fmt.Errorf("DRAIN MANA duration creation failed for player %p", player))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		if record == nil || record.Spell != uint32(spell.SPELL_DRAIN_MANA) ||
			record.Update != legacy.SpellDrainManaUpdatePointer_52E210() || record.Caster != player {
			e2eError(fmt.Errorf("DRAIN MANA creation state: record=%p player=%p", record, player))
			return
		}
		e2e.drainManaRecord = record
		e2e.drainManaFrame = noxServer.Frame()
		e2e.drainManaBefore = update.ManaCur
		e2eLog.Printf("DRAIN MANA ARMED: record=%p target=%p frame=%d mana=%d", record, target,
			e2e.drainManaFrame, e2e.drainManaBefore)
	})
}

func (sc *e2eScenario) AssertDrainManaUpdateAndCancel(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.drainManaRecord != nil && noxServer.Frame() >= e2e.drainManaFrame+3
	}, func() {
		record, target := e2e.drainManaRecord, e2e.monster
		linked := false
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == record {
				linked = true
				break
			}
		}
		mana := noxServer.Players.HostUnit().UpdateDataPlayer().ManaCur
		if !linked || record.Target != target || noxServer.spells.duration.durationRayTargets[record] != target ||
			mana <= e2e.drainManaBefore {
			e2eError(fmt.Errorf("DRAIN MANA update: linked=%t target=%p ray=%p mana=%d before=%d",
				linked, record.Target, noxServer.spells.duration.durationRayTargets[record],
				mana, e2e.drainManaBefore))
			return
		}
		e2eLog.Printf("DRAIN MANA UPDATED: record=%p target=%p frame=%d mana=%d", record, target,
			noxServer.Frame(), mana)
		noxServer.Spells.Dur.CancelSpell(record)
		e2e.drainManaFrame = noxServer.Frame()
	})
}

func (sc *e2eScenario) AssertDrainManaCompleted(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.drainManaRecord != nil && noxServer.Frame()-e2e.drainManaFrame >= 2
	}, func() {
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == e2e.drainManaRecord {
				e2eError(fmt.Errorf("DRAIN MANA duration still linked at frame %d", noxServer.Frame()))
				return
			}
		}
		if ray := noxServer.spells.duration.durationRayTargets[e2e.drainManaRecord]; ray != nil {
			e2eError(fmt.Errorf("DRAIN MANA ray sidecar retained %p", ray))
			return
		}
		e2eLog.Printf("DRAIN MANA COMPLETED: record=%p frame=%d", e2e.drainManaRecord, noxServer.Frame())
	})
}

func (sc *e2eScenario) ArmDurationRayDraws(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		for _, ray := range noxClient.durationRays_712B08 {
			if ray.kind == 3 && ray.drawable != nil {
				return true
			}
		}
		return false
	}, func() {
		for _, ray := range noxClient.durationRays_712B08 {
			if ray.kind == 3 && ray.drawable != nil {
				e2e.durationRayDrawSource, e2e.durationRayDrawTarget = ray.source, ray.target
				break
			}
		}
		for index, kind := range [...]byte{1, 2, 4, 5, 6, 7} {
			packet := []byte{0x9e, kind, 0,
				byte(e2e.durationRayDrawSource), byte(e2e.durationRayDrawSource >> 8),
				byte(e2e.durationRayDrawTarget), byte(e2e.durationRayDrawTarget >> 8)}
			if got := noxClient.handleDurationRayPacketNative48EA70(packet); got != len(packet) {
				e2eError(fmt.Errorf("DURATION RAY kind %d consumed %d bytes", kind, got))
				return
			}
			for _, ray := range noxClient.durationRays_712B08 {
				if ray.kind == kind && ray.source == e2e.durationRayDrawSource && ray.target == e2e.durationRayDrawTarget {
					e2e.durationRayDrawables[index] = ray.drawable
					break
				}
			}
			if e2e.durationRayDrawables[index] == nil {
				e2eError(fmt.Errorf("DURATION RAY kind %d did not spawn", kind))
				return
			}
			e2eLog.Printf("DURATION RAY kind=%d drawable=%p update=%p draw=%p", kind,
				e2e.durationRayDrawables[index], e2e.durationRayDrawables[index].ClientUpdateFuncPtr,
				e2e.durationRayDrawables[index].DrawFuncPtr)
		}
		e2e.durationRayDrawFrame = noxServer.Frame()
		e2eLog.Printf("DURATION RAYS ARMED: source=%#x target=%#x frame=%d", e2e.durationRayDrawSource,
			e2e.durationRayDrawTarget, e2e.durationRayDrawFrame)
	})
}

func (sc *e2eScenario) AssertDurationRayDrawsAndCleanup(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.durationRayDrawFrame != 0 && noxServer.Frame() >= e2e.durationRayDrawFrame+3
	}, func() {
		for index, kind := range [...]byte{1, 2, 4, 5, 6, 7} {
			found := false
			for _, ray := range noxClient.durationRays_712B08 {
				if ray.kind == kind && ray.drawable == e2e.durationRayDrawables[index] {
					found = true
					break
				}
			}
			if !found {
				e2eError(fmt.Errorf("DURATION RAY kind %d disappeared before draw check", kind))
				return
			}
			stop := []byte{0x9e, kind + 7, 0,
				byte(e2e.durationRayDrawTarget), byte(e2e.durationRayDrawTarget >> 8),
				byte(e2e.durationRayDrawSource), byte(e2e.durationRayDrawSource >> 8)}
			if got := noxClient.handleDurationRayPacketNative48EA70(stop); got != len(stop) {
				e2eError(fmt.Errorf("DURATION RAY stop kind %d consumed %d bytes", kind, got))
				return
			}
		}
		for _, ray := range noxClient.durationRays_712B08 {
			if ray.kind != 3 && ray.drawable != nil {
				e2eError(fmt.Errorf("DURATION RAY cleanup retained kind %d drawable=%p", ray.kind, ray.drawable))
				return
			}
		}
		e2eLog.Printf("DURATION RAYS DRAWN AND REMOVED: frame=%d", noxServer.Frame())
	})
}

func (sc *e2eScenario) ArmTurnUndead(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && player.Class().Has(object.ClassPlayer) &&
			!player.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player := noxServer.Players.HostUnit()
		arg := &server.SpellAcceptArg{Obj: player, Pos: player.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_TURN_UNDEAD, player, player, player, arg, 1,
			legacy.SpellTurnUndeadCreatePointer_531310(),
			legacy.SpellTurnUndeadUpdatePointer_531410(),
			legacy.SpellTurnUndeadDestroyPointer_531420(), 70) {
			e2eError(fmt.Errorf("TURN UNDEAD duration creation failed for player %p", player))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		if record == nil {
			e2eError(fmt.Errorf("TURN UNDEAD duration not linked for player %p", player))
			return
		}
		typeInd := uint16(noxServer.Types.IndByID("UndeadKiller"))
		var pending int
		for obj := noxServer.Objs.Pending; obj != nil; obj = obj.ObjNext {
			if obj.TypeInd == typeInd && obj.CollideData != nil &&
				(*server.UndeadKillerCollideData)(obj.CollideData).Spell == record {
				pending++
			}
		}
		if record.Spell != uint32(spell.SPELL_TURN_UNDEAD) ||
			record.Caster != player || record.EffectData0 <= 0 || pending != 43 ||
			record.Update != legacy.SpellTurnUndeadUpdatePointer_531410() {
			e2eError(fmt.Errorf("TURN UNDEAD creation state: record=%p player=%p budget=%d pending=%d",
				record, player, record.EffectData0, pending))
			return
		}
		record.CastOrigin.X = math.Float32frombits(0x3fdccccc)
		e2e.turnUndeadRecord = record
		e2e.turnUndeadFrame = noxServer.Frame()
		e2eLog.Printf("TURN UNDEAD ARMED: record=%p player=%p budget=%d pending=%d frame=%d",
			record, player, record.EffectData0, pending, e2e.turnUndeadFrame)
	})
}

func (sc *e2eScenario) ArmBlink(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && player.Class().Has(object.ClassPlayer) &&
			!player.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player := noxServer.Players.HostUnit()
		arg := &server.SpellAcceptArg{Obj: player, Pos: player.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_BLINK, player, player, player, arg, 1,
			legacy.SpellBlinkCreatePointer_530310(), legacy.SpellBlinkUpdatePointer_530380(), nil, 60) {
			e2eError(fmt.Errorf("BLINK duration creation failed for player %p", player))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		if record == nil || record.Spell != uint32(spell.SPELL_BLINK) ||
			record.Caster != player || record.Target != player ||
			record.Create != legacy.SpellBlinkCreatePointer_530310() ||
			record.Update != legacy.SpellBlinkUpdatePointer_530380() {
			e2eError(fmt.Errorf("BLINK creation state: record=%p player=%p", record, player))
			return
		}
		// E2E actions run between game updates. Defer the callback by one
		// full tick so ExpirationFrame-1 matches the next server update frame.
		record.ExpirationFrame = noxServer.Frame() + 2
		e2e.blinkPlayer = player
		e2e.blinkRecord = record
		e2e.blinkFrame = noxServer.Frame()
		e2e.blinkOrigin = player.WorldPosition
		e2eLog.Printf("BLINK ARMED: record=%p target=%p frame=%d trigger=%d origin=%v",
			record, player, e2e.blinkFrame, record.ExpirationFrame-1, player.WorldPosition)
	})
}

func (sc *e2eScenario) AssertBlinkCompleted(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.blinkRecord != nil && noxServer.Frame() >= e2e.blinkFrame+3
	}, func() {
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == e2e.blinkRecord {
				e2eError(fmt.Errorf("BLINK duration still linked at frame %d", noxServer.Frame()))
				return
			}
		}
		wakeType := uint16(noxServer.Types.IndByID("TeleportWake"))
		var wake *server.Object
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.ObjNext {
			if obj.TypeInd == wakeType && obj.ObjOwner == e2e.blinkPlayer && obj.CollideData != nil &&
				!obj.Flags().Has(object.FlagDestroyed) {
				wake = obj
				break
			}
		}
		if wake == nil {
			e2eError(fmt.Errorf("BLINK teleport wake missing at frame %d", noxServer.Frame()))
			return
		}
		destination := (*server.TeleportWakeCollideData)(wake.CollideData).Destination
		if destination == e2e.blinkOrigin || wake.WorldPosition != e2e.blinkOrigin ||
			e2e.blinkPlayer.WorldPosition != destination ||
			wake.StateFrame <= noxServer.Frame() {
			e2eError(fmt.Errorf("BLINK result: wake=%p origin=%v/%v destination=%v player=%v expires=%d frame=%d",
				wake, wake.WorldPosition, e2e.blinkOrigin, destination, e2e.blinkPlayer.WorldPosition,
				wake.StateFrame, noxServer.Frame()))
			return
		}
		e2eLog.Printf("BLINK COMPLETED: record=%p player=%p wake=%p origin=%v destination=%v frame=%d",
			e2e.blinkRecord, e2e.blinkPlayer, wake, e2e.blinkOrigin, destination, noxServer.Frame())
	})
}

func (sc *e2eScenario) ArmSwap(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player, target := noxServer.Players.HostUnit(), e2e.monster
		return player != nil && target != nil &&
			!player.Flags().HasAny(object.FlagDead|object.FlagDestroyed) &&
			!target.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		caster, target := noxServer.Players.HostUnit(), e2e.monster
		arg := &server.SpellAcceptArg{Obj: target, Pos: target.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_SWAP, caster, caster, caster, arg, 1,
			legacy.SpellSwapCreatePointer_530CA0(), legacy.SpellSwapUpdatePointer_530D30(), nil, 60) {
			e2eError(fmt.Errorf("SWAP duration creation failed for caster %p and target %p", caster, target))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		if record == nil || record.Spell != uint32(spell.SPELL_SWAP) ||
			record.Caster != caster || record.Target != target ||
			record.Create != legacy.SpellSwapCreatePointer_530CA0() || record.Update != legacy.SpellSwapUpdatePointer_530D30() {
			e2eError(fmt.Errorf("SWAP creation state: record=%p caster=%p target=%p", record, caster, target))
			return
		}
		// E2E actions run between updates. The glyph flag skips range/LOS so
		// this checks the native teleport path independent of map geometry.
		// The old PE32 update treated the first word of Pos as Target and
		// dereferenced this sentinel at +16 (the reported 0x3fdcccdc fault).
		record.CastOrigin.X = math.Float32frombits(0x3fdccccc)
		record.GlyphCastMode = 1
		record.ExpirationFrame = noxServer.Frame() + 2
		e2e.swapCaster, e2e.swapTarget = caster, target
		e2e.swapRecord, e2e.swapFrame = record, noxServer.Frame()
		e2e.swapCasterOrigin, e2e.swapTargetOrigin = caster.WorldPosition, target.WorldPosition
		e2eLog.Printf("SWAP ARMED: record=%p caster=%p target=%p frame=%d trigger=%d positions=%v/%v",
			record, caster, target, e2e.swapFrame, record.ExpirationFrame-1,
			e2e.swapCasterOrigin, e2e.swapTargetOrigin)
	})
}

func (sc *e2eScenario) AssertSwapCompleted(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.swapRecord != nil && noxServer.Frame() >= e2e.swapFrame+3
	}, func() {
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == e2e.swapRecord {
				e2eError(fmt.Errorf("SWAP duration still linked at frame %d", noxServer.Frame()))
				return
			}
		}
		caster, target := e2e.swapCaster, e2e.swapTarget
		casterDelta := caster.WorldPosition.Sub(e2e.swapTargetOrigin)
		targetDelta := target.WorldPosition.Sub(e2e.swapCasterOrigin)
		casterDistance := math.Hypot(float64(casterDelta.X), float64(casterDelta.Y))
		targetDistance := math.Hypot(float64(targetDelta.X), float64(targetDelta.Y))
		// Spider AI can move between arming and the scheduled tick. The
		// original positions are 48 units apart; require both to be near
		// the other's origin and to have reversed their X ordering.
		if casterDistance >= 40 || targetDistance >= 40 ||
			e2e.swapCasterOrigin.X >= e2e.swapTargetOrigin.X || caster.WorldPosition.X <= target.WorldPosition.X {
			e2eError(fmt.Errorf("SWAP positions: caster=%v target=%v, origins=%v/%v, distances=%.2f/%.2f",
				caster.WorldPosition, target.WorldPosition, e2e.swapCasterOrigin, e2e.swapTargetOrigin,
				casterDistance, targetDistance))
			return
		}
		e2eLog.Printf("SWAP COMPLETED: record=%p frame=%d caster=%v target=%v distances=%.2f/%.2f",
			e2e.swapRecord, noxServer.Frame(), caster.WorldPosition, target.WorldPosition,
			casterDistance, targetDistance)
	})
}

func (sc *e2eScenario) ArmTeleportToTarget(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && !player.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player := noxServer.Players.HostUnit()
		origin := player.WorldPosition
		destination := types.Ptf(origin.X+12, origin.Y)
		arg := &server.SpellAcceptArg{Obj: player, Pos: destination}
		if !noxServer.spells.duration.New(spell.SPELL_TELEPORT_TO_TARGET, player, player, player, arg, 1,
			legacy.SpellTeleportToTargetCreatePointer_530A30(), legacy.SpellTeleportToTargetUpdatePointer_530B70(), nil, 60) {
			e2eError(fmt.Errorf("TELEPORT TO TARGET duration creation failed: player=%p origin=%v destination=%v", player, origin, destination))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		if record == nil || record.Spell != uint32(spell.SPELL_TELEPORT_TO_TARGET) ||
			record.Caster != player || record.Target != player || record.AimPos != destination ||
			record.Create != legacy.SpellTeleportToTargetCreatePointer_530A30() ||
			record.Update != legacy.SpellTeleportToTargetUpdatePointer_530B70() {
			e2eError(fmt.Errorf("TELEPORT TO TARGET creation state: record=%p player=%p", record, player))
			return
		}
		// The old PE32 update reads this float as Target and faults at +16.
		record.CastOrigin.X = math.Float32frombits(0x3fdccccc)
		record.ExpirationFrame = noxServer.Frame() + 2
		e2e.teleportTargetPlayer, e2e.teleportTargetRecord = player, record
		e2e.teleportTargetOrigin, e2e.teleportTargetPos = origin, destination
		e2e.teleportTargetFrame = noxServer.Frame()
		e2eLog.Printf("TELEPORT TO TARGET ARMED: record=%p player=%p origin=%v destination=%v frame=%d",
			record, player, origin, destination, e2e.teleportTargetFrame)
	})
}

func (sc *e2eScenario) AssertTeleportToTargetCompleted(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.teleportTargetRecord != nil && noxServer.Frame() >= e2e.teleportTargetFrame+3
	}, func() {
		for record := noxServer.Spells.Dur.ListHead_753954; record != nil; record = record.Next {
			if record == e2e.teleportTargetRecord {
				e2eError(fmt.Errorf("TELEPORT TO TARGET duration still linked at frame %d", noxServer.Frame()))
				return
			}
		}
		wakeType := uint16(noxServer.Types.IndByID("TeleportWake"))
		var wake *server.Object
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.ObjNext {
			if obj.TypeInd == wakeType && obj.ObjOwner == e2e.teleportTargetPlayer && obj.CollideData != nil &&
				!obj.Flags().Has(object.FlagDestroyed) {
				wake = obj
				break
			}
		}
		if wake == nil || wake.WorldPosition != e2e.teleportTargetOrigin ||
			(*server.TeleportWakeCollideData)(wake.CollideData).Destination != e2e.teleportTargetPos ||
			e2e.teleportTargetPlayer.WorldPosition != e2e.teleportTargetPos || wake.StateFrame <= noxServer.Frame() {
			e2eError(fmt.Errorf("TELEPORT TO TARGET result: wake=%p player=%v origin=%v destination=%v frame=%d",
				wake, e2e.teleportTargetPlayer.WorldPosition, e2e.teleportTargetOrigin, e2e.teleportTargetPos, noxServer.Frame()))
			return
		}
		e2eLog.Printf("TELEPORT TO TARGET COMPLETED: record=%p player=%p wake=%p destination=%v frame=%d",
			e2e.teleportTargetRecord, e2e.teleportTargetPlayer, wake, e2e.teleportTargetPos, noxServer.Frame())
	})
}

func (sc *e2eScenario) ArmTeleportPop(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && !player.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player := noxServer.Players.HostUnit()
		marker := noxServer.NewObjectByTypeID("TeleportGlyph1")
		if marker == nil {
			e2eError(fmt.Errorf("TELEPORT POP cannot create TeleportGlyph1 fixture"))
			return
		}
		markerPos := player.WorldPosition.Add(types.Ptf(48, 0))
		noxServer.CreateObjectAt(marker, player, markerPos)
		noxServer.ObjectsAddPending()
		data := player.UpdateDataPlayer()
		if data.TeleportMarkers[0] != nil {
			e2eError(fmt.Errorf("TELEPORT POP marker slot already occupied: %p", data.TeleportMarkers[0]))
			return
		}
		data.TeleportMarkers[0] = marker
		data.TeleportMarkerCharges = data.TeleportMarkerCharges&^uint32(0xff) | 1
		origin := player.WorldPosition
		arg := &server.SpellAcceptArg{Obj: player, Pos: marker.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_TELEPORT_POP, player, player, player, arg, 1,
			legacy.SpellTeleportPopCreatePointer_530820(), legacy.SpellTeleportPopUpdatePointer_530880(), nil, 60) {
			e2eError(fmt.Errorf("TELEPORT POP duration creation failed: player=%p marker=%p", player, marker))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		if record == nil || record.Spell != uint32(spell.SPELL_TELEPORT_POP) ||
			record.Caster != player || record.Target != player ||
			record.Create != legacy.SpellTeleportPopCreatePointer_530820() || record.Update != legacy.SpellTeleportPopUpdatePointer_530880() {
			e2eError(fmt.Errorf("TELEPORT POP creation state: record=%p player=%p", record, player))
			return
		}
		// The old PE32 update reads this float as Target and faults at +16.
		record.CastOrigin.X = math.Float32frombits(0x3fdccccc)
		record.ExpirationFrame = noxServer.Frame() + 2
		e2e.teleportPopPlayer, e2e.teleportPopRecord, e2e.teleportPopMarker = player, record, marker
		e2e.teleportPopOrigin, e2e.teleportPopMarkerPos, e2e.teleportPopFrame = origin, marker.WorldPosition, noxServer.Frame()
		e2eLog.Printf("TELEPORT POP ARMED: record=%p player=%p marker=%p origin=%v marker_pos=%v frame=%d",
			record, player, marker, origin, marker.WorldPosition, e2e.teleportPopFrame)
	})
}

func (sc *e2eScenario) AssertTeleportPopCompleted(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.teleportPopRecord != nil && noxServer.Frame() >= e2e.teleportPopFrame+3
	}, func() {
		for record := noxServer.Spells.Dur.ListHead_753954; record != nil; record = record.Next {
			if record == e2e.teleportPopRecord {
				e2eError(fmt.Errorf("TELEPORT POP duration still linked at frame %d", noxServer.Frame()))
				return
			}
		}
		player := e2e.teleportPopPlayer
		data := player.UpdateDataPlayer()
		if data.TeleportMarkers[0] != nil || byte(data.TeleportMarkerCharges) != 0 {
			e2eError(fmt.Errorf("TELEPORT POP marker not consumed: marker=%p charge=%d", data.TeleportMarkers[0], byte(data.TeleportMarkerCharges)))
			return
		}
		wakeType := uint16(noxServer.Types.IndByID("TeleportWake"))
		var wake *server.Object
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.ObjNext {
			if obj.TypeInd == wakeType && obj.ObjOwner == player && obj.CollideData != nil &&
				obj.WorldPosition == e2e.teleportPopOrigin && !obj.Flags().Has(object.FlagDestroyed) {
				wake = obj
				break
			}
		}
		markerDelta := player.WorldPosition.Sub(e2e.teleportPopMarkerPos)
		markerDistance := math.Hypot(float64(markerDelta.X), float64(markerDelta.Y))
		if wake == nil || (*server.TeleportWakeCollideData)(wake.CollideData).Destination != e2e.teleportPopMarkerPos ||
			player.WorldPosition.X <= e2e.teleportPopOrigin.X+15 || markerDistance >= 40 || wake.StateFrame <= noxServer.Frame() {
			e2eError(fmt.Errorf("TELEPORT POP result: wake=%p player_pos=%v origin=%v marker_pos=%v distance=%.2f frame=%d",
				wake, player.WorldPosition, e2e.teleportPopOrigin, e2e.teleportPopMarkerPos, markerDistance, noxServer.Frame()))
			return
		}
		e2eLog.Printf("TELEPORT POP COMPLETED: record=%p player=%p marker=%p wake=%p destination=%v frame=%d",
			e2e.teleportPopRecord, player, e2e.teleportPopMarker, wake, player.WorldPosition, noxServer.Frame())
	})
}

func (sc *e2eScenario) ArmTeleportToMark(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && !player.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player := noxServer.Players.HostUnit()
		marker := noxServer.NewObjectByTypeID("TeleportGlyph2")
		if marker == nil {
			e2eError(fmt.Errorf("TELEPORT TO MARK cannot create TeleportGlyph2 fixture"))
			return
		}
		markerPos := player.WorldPosition.Add(types.Ptf(48, 0))
		noxServer.CreateObjectAt(marker, player, markerPos)
		noxServer.ObjectsAddPending()
		data := player.UpdateDataPlayer()
		if data.TeleportMarkers[1] != nil {
			e2eError(fmt.Errorf("TELEPORT TO MARK slot already occupied: %p", data.TeleportMarkers[1]))
			return
		}
		data.TeleportMarkers[1] = marker
		data.TeleportMarkerCharges = data.TeleportMarkerCharges&^(uint32(0xff)<<8) | 1<<8
		origin := player.WorldPosition
		arg := &server.SpellAcceptArg{Obj: player, Pos: marker.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_TELEPORT_TO_MARK_2, player, player, player, arg, 1,
			legacy.SpellTeleportToMarkCreatePointer_5305D0(), legacy.SpellTeleportToMarkUpdatePointer_530650(), nil, 60) {
			e2eError(fmt.Errorf("TELEPORT TO MARK duration creation failed: player=%p marker=%p", player, marker))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		if record == nil || record.Spell != uint32(spell.SPELL_TELEPORT_TO_MARK_2) ||
			record.Source != player || record.Caster != player || record.Target != player ||
			record.Create != legacy.SpellTeleportToMarkCreatePointer_5305D0() || record.Update != legacy.SpellTeleportToMarkUpdatePointer_530650() {
			e2eError(fmt.Errorf("TELEPORT TO MARK creation state: record=%p player=%p", record, player))
			return
		}
		// The PE32 update would interpret this float as a native target pointer.
		record.CastOrigin.X = math.Float32frombits(0x3fdccccc)
		record.ExpirationFrame = noxServer.Frame() + 2
		e2e.teleportMarkPlayer, e2e.teleportMarkRecord = player, record
		e2e.teleportMarkOrigin, e2e.teleportMarkPos, e2e.teleportMarkFrame = origin, marker.WorldPosition, noxServer.Frame()
		e2eLog.Printf("TELEPORT TO MARK ARMED: record=%p player=%p origin=%v marker_pos=%v frame=%d",
			record, player, origin, marker.WorldPosition, e2e.teleportMarkFrame)
	})
}

func (sc *e2eScenario) AssertTeleportToMarkCompleted(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.teleportMarkRecord != nil && noxServer.Frame() >= e2e.teleportMarkFrame+3
	}, func() {
		for record := noxServer.Spells.Dur.ListHead_753954; record != nil; record = record.Next {
			if record == e2e.teleportMarkRecord {
				e2eError(fmt.Errorf("TELEPORT TO MARK duration still linked at frame %d", noxServer.Frame()))
				return
			}
		}
		player := e2e.teleportMarkPlayer
		data := player.UpdateDataPlayer()
		if data.TeleportMarkers[1] != nil || byte(data.TeleportMarkerCharges>>8) != 0 {
			e2eError(fmt.Errorf("TELEPORT TO MARK glyph not consumed: marker=%p charge=%d", data.TeleportMarkers[1], byte(data.TeleportMarkerCharges>>8)))
			return
		}
		wakeType := uint16(noxServer.Types.IndByID("TeleportWake"))
		var wake *server.Object
		var wakePositions []types.Pointf
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.ObjNext {
			if obj.TypeInd == wakeType && obj.ObjOwner == player && obj.CollideData != nil &&
				!obj.Flags().Has(object.FlagDestroyed) {
				wakePositions = append(wakePositions, obj.WorldPosition)
				delta := obj.WorldPosition.Sub(e2e.teleportMarkOrigin)
				if math.Hypot(float64(delta.X), float64(delta.Y)) < 8 &&
					(*server.TeleportWakeCollideData)(obj.CollideData).Destination == e2e.teleportMarkPos {
					wake = obj
					break
				}
			}
		}
		markerDelta := player.WorldPosition.Sub(e2e.teleportMarkPos)
		markerDistance := math.Hypot(float64(markerDelta.X), float64(markerDelta.Y))
		if wake == nil || (*server.TeleportWakeCollideData)(wake.CollideData).Destination != e2e.teleportMarkPos ||
			player.WorldPosition.X <= e2e.teleportMarkOrigin.X+15 || markerDistance >= 40 || wake.StateFrame <= noxServer.Frame() {
			e2eError(fmt.Errorf("TELEPORT TO MARK result: wake=%p wake_positions=%v player_pos=%v origin=%v marker_pos=%v distance=%.2f frame=%d",
				wake, wakePositions, player.WorldPosition, e2e.teleportMarkOrigin, e2e.teleportMarkPos, markerDistance, noxServer.Frame()))
			return
		}
		e2eLog.Printf("TELEPORT TO MARK COMPLETED: record=%p player=%p wake=%p destination=%v frame=%d",
			e2e.teleportMarkRecord, player, wake, player.WorldPosition, noxServer.Frame())
	})
}

func (sc *e2eScenario) AssertTurnUndeadActiveAndCancel(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.turnUndeadRecord != nil && noxServer.Frame() >= e2e.turnUndeadFrame+3
	}, func() {
		record := e2e.turnUndeadRecord
		found := false
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == record {
				found = true
				break
			}
		}
		typeInd := uint16(noxServer.Types.IndByID("UndeadKiller"))
		var active int
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.ObjNext {
			if obj.TypeInd == typeInd && obj.CollideData != nil &&
				(*server.UndeadKillerCollideData)(obj.CollideData).Spell == record &&
				!obj.Flags().Has(object.FlagDestroyed) {
				active++
			}
		}
		if !found || active == 0 || math.Float32bits(record.CastOrigin.X) != 0x3fdccccc {
			e2eError(fmt.Errorf("TURN UNDEAD active state: found=%t active=%d pos-bits=%#x",
				found, active, math.Float32bits(record.CastOrigin.X)))
			return
		}
		e2eLog.Printf("TURN UNDEAD ACTIVE: record=%p active=%d frame=%d", record, active, noxServer.Frame())
		noxServer.Spells.Dur.CancelSpell(record)
	})
}

func (sc *e2eScenario) AssertTurnUndeadCompleted(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.turnUndeadRecord != nil && noxServer.Frame() >= e2e.turnUndeadFrame+6
	}, func() {
		record := e2e.turnUndeadRecord
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == record {
				e2eError(fmt.Errorf("TURN UNDEAD duration still linked at frame %d", noxServer.Frame()))
				return
			}
		}
		typeInd := uint16(noxServer.Types.IndByID("UndeadKiller"))
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.ObjNext {
			if obj.TypeInd == typeInd && obj.CollideData != nil &&
				(*server.UndeadKillerCollideData)(obj.CollideData).Spell == record &&
				!obj.Flags().Has(object.FlagDestroyed) {
				e2eError(fmt.Errorf("TURN UNDEAD projectile still active: %p at frame %d", obj, noxServer.Frame()))
				return
			}
		}
		e2eLog.Printf("TURN UNDEAD COMPLETED: record=%p frame=%d", record, noxServer.Frame())
	})
}

func (sc *e2eScenario) ArmMoonglow(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && player.HealthData != nil && player.HealthData.Cur > 0 &&
			!player.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player := noxServer.Players.HostUnit()
		if player.HasEnchant(server.ENCHANT_MOONGLOW) {
			e2eError(fmt.Errorf("MOONGLOW fixture already has the buff"))
			return
		}
		arg := &server.SpellAcceptArg{Obj: player, Pos: player.WorldPosition}
		if !noxServer.spells.duration.New(spell.SPELL_MOONGLOW, player, player, player, arg, 1,
			legacy.SpellMoonglowCreatePointer_531A00(), nil, legacy.SpellMoonglowDestroyPointer_531AF0(), 600) {
			e2eError(fmt.Errorf("MOONGLOW duration creation failed for player %p", player))
			return
		}
		record := noxServer.Spells.Dur.ListHead_753954
		visual := noxServer.spells.duration.moonglowVisuals[record]
		if record == nil || record.Spell != uint32(spell.SPELL_MOONGLOW) ||
			record.Target != player || record.Create != legacy.SpellMoonglowCreatePointer_531A00() ||
			record.Destroy != legacy.SpellMoonglowDestroyPointer_531AF0() || visual == nil ||
			!player.HasEnchant(server.ENCHANT_MOONGLOW) {
			e2eError(fmt.Errorf("MOONGLOW creation state: record=%p player=%p visual=%p buff=%t",
				record, player, visual, player.HasEnchant(server.ENCHANT_MOONGLOW)))
			return
		}
		record.CastOrigin.X = math.Float32frombits(0x3fdccccc)
		e2e.moonglowPlayer = player
		e2e.moonglowRecord = record
		e2e.moonglowVisual = visual
		e2e.moonglowFrameBefore = noxServer.Frame()
		e2eLog.Printf("MOONGLOW ARMED: record=%p target=%p visual=%p frame=%d",
			record, player, visual, e2e.moonglowFrameBefore)
	})
}

func (sc *e2eScenario) AssertMoonglowAndCancel(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.moonglowRecord != nil && noxServer.Frame() >= e2e.moonglowFrameBefore+3
	}, func() {
		record, player := e2e.moonglowRecord, e2e.moonglowPlayer
		found := false
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == record {
				found = true
				break
			}
		}
		if !found || noxServer.spells.duration.moonglowVisuals[record] != e2e.moonglowVisual ||
			!player.HasEnchant(server.ENCHANT_MOONGLOW) || math.Float32bits(record.CastOrigin.X) != 0x3fdccccc {
			e2eError(fmt.Errorf("MOONGLOW live state: found=%t visual=%p buff=%t pos-bits=%#x",
				found, noxServer.spells.duration.moonglowVisuals[record],
				player.HasEnchant(server.ENCHANT_MOONGLOW), math.Float32bits(record.CastOrigin.X)))
			return
		}
		noxServer.Spells.Dur.CancelSpell(record)
		e2e.moonglowFrameBefore = noxServer.Frame()
		e2eLog.Printf("MOONGLOW CANCELLED: record=%p frame=%d", record, e2e.moonglowFrameBefore)
	})
}

func (sc *e2eScenario) AssertMoonglowDestroyed(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.moonglowRecord != nil && noxServer.Frame() >= e2e.moonglowFrameBefore+3
	}, func() {
		record := e2e.moonglowRecord
		found := false
		for cur := noxServer.Spells.Dur.ListHead_753954; cur != nil; cur = cur.Next {
			if cur == record {
				found = true
				break
			}
		}
		if found || noxServer.spells.duration.moonglowVisuals[record] != nil ||
			e2e.moonglowPlayer.HasEnchant(server.ENCHANT_MOONGLOW) {
			e2eError(fmt.Errorf("MOONGLOW destroy state: found=%t visual=%p buff=%t",
				found, noxServer.spells.duration.moonglowVisuals[record],
				e2e.moonglowPlayer.HasEnchant(server.ENCHANT_MOONGLOW)))
			return
		}
		e2eLog.Printf("MOONGLOW DESTROYED: record=%p player=%p frame=%d",
			record, e2e.moonglowPlayer, noxServer.Frame())
	})
}

func (sc *e2eScenario) ArmColorLight(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return noxClient.ClientPlayerUnit() != nil && noxClient.Viewport() != nil &&
			noxClient.Things.TypeByID("ColorLight") != nil
	}, func() {
		vp := noxClient.Viewport()
		pos := vp.World.Min.Add(image.Pt(vp.Size.X/2+64, vp.Size.Y/2))
		pos.X = max(64, min(5824, pos.X))
		pos.Y = max(64, min(5824, pos.Y))
		typeInd := noxClient.Things.IndByID("ColorLight")
		dr := noxClient.LoadAndLinkDrawable_45A360(typeInd, pos)
		if dr == nil {
			e2eError(fmt.Errorf("COLOR LIGHT could not create client drawable type %d", typeInd))
			return
		}
		cleanup := true
		defer func() {
			if cleanup {
				noxClient.DeleteDrawable_45A4E0(dr)
			}
		}()

		// Build the same fixed-width light block that GAME.EXE stores in maps,
		// then apply it to the native-width drawable. The deliberately odd base
		// RGB makes it obvious that the live ColorLight callback ran.
		source := &client.Drawable{LightDirectionMode: 0xFFFF}
		source.SetLightColor(1, 2, 3)
		source.SetLightIntensity(2)
		data := source.ColorLightData()
		data[0] = 1 | 4 // loop color and intensity tracks
		copy(data[2:8], []byte{255, 0, 0, 255, 0, 0})
		data[50], data[51] = 48, 63
		data[66] = 255
		binary.LittleEndian.PutUint16(data[82:84], 45)
		binary.LittleEndian.PutUint16(data[84:86], 45)
		binary.LittleEndian.PutUint16(data[86:88], 45)
		packed := source.LightXferData()
		dr.ApplyLightXferData(&packed)
		*dr.ColorLightKeyframeCountsWord() = 2 | 2<<8 | 1<<16
		dr.SetActive()

		if dr.ClientUpdateFuncPtr != legacy.Get_nox_xxx_updDrawColorlight_4CE390() ||
			dr.InClientUpdateList == 0 || dr.Class()&0x80000 == 0 ||
			dr.Flags()&0x1000000 == 0 || dr.Flags()&object.FlagActive == 0 {
			e2eError(fmt.Errorf("COLOR LIGHT type state: drawable=%p update=%p want=%p update-list=%d class=%#x flags=%#x",
				dr, dr.ClientUpdateFuncPtr, legacy.Get_nox_xxx_updDrawColorlight_4CE390(),
				dr.InClientUpdateList, uint32(dr.Class()), uint32(dr.Flags())))
			return
		}
		if dr.LightColor.R != 1 || dr.LightColor.G != 2 || dr.LightColor.B != 3 ||
			dr.LightIntensity != 2 || dr.LightDirectionMode != 0xFFFF ||
			binary.LittleEndian.Uint16(dr.ColorLightData()[82:84]) != 45 {
			e2eError(fmt.Errorf("COLOR LIGHT PE32 block state: rgb=%+v intensity=%v radius=%d field42=%#x delay=%d",
				dr.LightColor, dr.LightIntensity, dr.LightRadius, dr.LightDirectionMode,
				binary.LittleEndian.Uint16(dr.ColorLightData()[82:84])))
			return
		}
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(^uint32(0)) {
			e2eError(fmt.Errorf("COLOR LIGHT drawable unexpectedly allocated below 4 GiB: %p", dr))
			return
		}

		existing, mapMaxChannel := 0, 0
		mapMaxIntensity := float32(0)
		for cur := noxClient.Objs.FirstDrawable_45A060(); cur != nil; cur = cur.Next() {
			if cur != dr && int(cur.TypeIDVal) == typeInd {
				existing++
				if cur.ClientUpdateFuncPtr != legacy.Get_nox_xxx_updDrawColorlight_4CE390() ||
					cur.LightColor.R < 0 || cur.LightColor.R > 255 ||
					cur.LightColor.G < 0 || cur.LightColor.G > 255 ||
					cur.LightColor.B < 0 || cur.LightColor.B > 255 ||
					cur.LightIntensity < 0 || cur.LightIntensity > 63 ||
					math.IsNaN(float64(cur.LightIntensity)) {
					e2eError(fmt.Errorf("COLOR LIGHT map-loaded state is corrupt: drawable=%p update=%p rgb=%+v intensity=%v radius=%d field42=%#x",
						cur, cur.ClientUpdateFuncPtr, cur.LightColor, cur.LightIntensity,
						cur.LightRadius, cur.LightDirectionMode))
					return
				}
				mapMaxChannel = max(mapMaxChannel, cur.LightColor.R, cur.LightColor.G, cur.LightColor.B)
				mapMaxIntensity = max(mapMaxIntensity, cur.LightIntensity)
			}
		}
		e2e.colorLightDrawable = dr
		e2e.colorLightBaseline = noxClient.r.CopyPixBuffer()
		e2e.colorLightScreenPos = vp.ToScreenPos(pos)
		e2e.colorLightFrameBefore = noxServer.Frame()
		cleanup = false
		e2eLog.Printf("COLOR LIGHT ARMED: drawable=%p type=%d existing-map-lights=%d map-max-channel=%d map-max-intensity=%v world=%v screen=%v rgb=%+v intensity=%v radius=%d frame=%d",
			dr, typeInd, existing, mapMaxChannel, mapMaxIntensity, pos, e2e.colorLightScreenPos, dr.LightColor,
			dr.LightIntensity, dr.LightRadius, e2e.colorLightFrameBefore)
	})
}

func (sc *e2eScenario) AssertColorLightRenderedAndCleanup(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		dr := e2e.colorLightDrawable
		return dr != nil && noxServer.Frame() >= e2e.colorLightFrameBefore+4 &&
			dr.LightColor.R == 255 && dr.LightColor.G == 0 && dr.LightColor.B == 0 &&
			dr.LightIntensity >= 48 && dr.LightIntensity <= 63 && dr.LightRadius > 0
	}, func() {
		dr := e2e.colorLightDrawable
		baseline := e2e.colorLightBaseline
		defer func() {
			if dr != nil {
				noxClient.DeleteDrawable_45A4E0(dr)
			}
			e2e.colorLightDrawable = nil
			e2e.colorLightBaseline = nil
		}()
		if dr == nil || baseline == nil {
			e2eError(fmt.Errorf("COLOR LIGHT fixture state was lost: drawable=%p baseline=%p", dr, baseline))
			return
		}

		// Compare the production light accumulator with the exact same scene and
		// frame, first excluding and then including only this drawable.
		vp := noxClient.Viewport()
		flags := dr.ObjFlags
		dr.ObjFlags &^= object.FlagActive
		if !e2eRebuildClientLightGrid(vp) {
			return
		}
		without := noxClient.tiles.lightGrid_853BC0
		dr.ObjFlags = flags
		if !e2eRebuildClientLightGrid(vp) {
			return
		}
		with := noxClient.tiles.lightGrid_853BC0
		gridCells, maxRedDelta := 0, 0
		for x := 0; x < lightGridW; x++ {
			for y := 0; y < lightGridH; y++ {
				delta := with[x][y].R - without[x][y].R
				if delta > 0 && with[x][y].G == without[x][y].G && with[x][y].B == without[x][y].B {
					gridCells++
					if delta > maxRedDelta {
						maxRedDelta = delta
					}
				}
			}
		}
		if gridCells == 0 || maxRedDelta == 0 {
			e2eError(fmt.Errorf("COLOR LIGHT produced no red-only soft-light grid contribution: cells=%d max-delta=%d rgb=%+v intensity=%v radius=%d",
				gridCells, maxRedDelta, dr.LightColor, dr.LightIntensity, dr.LightRadius))
			return
		}

		current := noxClient.r.CopyPixBuffer()
		roi := image.Rect(e2e.colorLightScreenPos.X-110, e2e.colorLightScreenPos.Y-110,
			e2e.colorLightScreenPos.X+111, e2e.colorLightScreenPos.Y+111).
			Intersect(baseline.Rect).Intersect(current.Rect)
		redPixels, maxPixelDelta := 0, 0
		for y := roi.Min.Y; y < roi.Max.Y; y++ {
			for x := roi.Min.X; x < roi.Max.X; x++ {
				before := baseline.NRGBAAt(x, y)
				after := current.NRGBAAt(x, y)
				rd := int(after.R) - int(before.R)
				gd := int(after.G) - int(before.G)
				bd := int(after.B) - int(before.B)
				if rd >= 8 && rd >= gd+6 && rd >= bd+6 {
					redPixels++
					if rd > maxPixelDelta {
						maxPixelDelta = rd
					}
				}
			}
		}
		if redPixels < 16 {
			e2eError(fmt.Errorf("COLOR LIGHT did not produce a visible red framebuffer region: pixels=%d max-delta=%d roi=%v grid-cells=%d",
				redPixels, maxPixelDelta, roi, gridCells))
			return
		}
		e2eLog.Printf("COLOR LIGHT RENDERED: drawable=%p frames=%d->%d rgb=%+v intensity=%v radius=%d grid-cells=%d grid-max-red=%d pixels=%d pixel-max-red=%d roi=%v",
			dr, e2e.colorLightFrameBefore, noxServer.Frame(), dr.LightColor,
			dr.LightIntensity, dr.LightRadius, gridCells, maxRedDelta,
			redPixels, maxPixelDelta, roi)
	})
}

func e2ePolygonInsidePoint(polygon *legacy.Nox_player_polygon_check_data) ([2]int32, bool) {
	if polygon == nil {
		return [2]int32{}, false
	}
	n := int(uint16(polygon.Words[legacy.MapPolygonVertexCountAndZoneWord]))
	verticesPtr := legacy.Nox_xxx_polygonGetVertexIndicesNative(polygon)
	if n < 3 || verticesPtr == nil {
		return [2]int32{}, false
	}
	vertices := unsafe.Slice(verticesPtr, n)
	var sumX, sumY float64
	for _, index := range vertices {
		angle := legacy.MapPolygonVertex_421030(index)
		if angle == nil || math.IsNaN(float64(angle.X)) || math.IsNaN(float64(angle.Y)) ||
			math.IsInf(float64(angle.X), 0) || math.IsInf(float64(angle.Y), 0) {
			return [2]int32{}, false
		}
		sumX += float64(angle.X)
		sumY += float64(angle.Y)
	}
	minX, minY := int32(polygon.Words[legacy.MapPolygonMinXWord]), int32(polygon.Words[legacy.MapPolygonMinYWord])
	maxX, maxY := int32(polygon.Words[legacy.MapPolygonMaxXWord]), int32(polygon.Words[legacy.MapPolygonMaxYWord])
	candidates := [][2]int32{
		{polygonFloatToIntNative4217B0(float32(sumX / float64(n))), polygonFloatToIntNative4217B0(float32(sumY / float64(n)))},
		{int32((int64(minX) + int64(maxX)) / 2), int32((int64(minY) + int64(maxY)) / 2)},
	}
	for _, point := range candidates {
		if polygonAtIntPointNative4217B0(point, polygon.Words[legacy.MapPolygonIndexWord]) == polygon {
			return point, true
		}
	}

	// Concave polygons can have both their vertex centroid and bounding-box
	// center outside. Probe interior grid points while staying off the edges.
	for y := int64(1); y < 64; y++ {
		for x := int64(1); x < 64; x++ {
			point := [2]int32{
				int32(int64(minX) + (int64(maxX)-int64(minX))*x/64),
				int32(int64(minY) + (int64(maxY)-int64(minY))*y/64),
			}
			if polygonAtIntPointNative4217B0(point, polygon.Words[legacy.MapPolygonIndexWord]) == polygon {
				return point, true
			}
		}
	}
	return [2]int32{}, false
}

func e2ePolygonEntryPoints(
	polygon *legacy.Nox_player_polygon_check_data,
	target types.Pointf,
	insideUsable func([2]int32) bool,
) (outside, inside [2]int32, ok bool) {
	if polygon == nil {
		return outside, inside, false
	}
	n := int(uint16(polygon.Words[legacy.MapPolygonVertexCountAndZoneWord]))
	verticesPtr := legacy.Nox_xxx_polygonGetVertexIndicesNative(polygon)
	if n < 3 || verticesPtr == nil {
		return outside, inside, false
	}
	vertices := unsafe.Slice(verticesPtr, n)
	angles := make([]*legacy.Nox_polygon_angle_data, n)
	for i, index := range vertices {
		angle := legacy.MapPolygonVertex_421030(index)
		if angle == nil || math.IsNaN(float64(angle.X)) || math.IsNaN(float64(angle.Y)) ||
			math.IsInf(float64(angle.X), 0) || math.IsInf(float64(angle.Y), 0) {
			return outside, inside, false
		}
		angles[i] = angle
	}

	bestDistance := math.Inf(1)
	for i, from := range angles {
		to := angles[(i+1)%len(angles)]
		dx, dy := float64(to.X-from.X), float64(to.Y-from.Y)
		length := math.Hypot(dx, dy)
		if length < 1 {
			continue
		}
		nx, ny := -dy/length, dx/length
		for sample := 1; sample < 64; sample++ {
			t := float64(sample) / 64
			x := float64(from.X) + dx*t
			y := float64(from.Y) + dy*t
			for _, offset := range []float64{2, 4, 8, 16, 32, 64, 96, 128} {
				points := [2][2]int32{
					{polygonFloatToIntNative4217B0(float32(x + nx*offset)), polygonFloatToIntNative4217B0(float32(y + ny*offset))},
					{polygonFloatToIntNative4217B0(float32(x - nx*offset)), polygonFloatToIntNative4217B0(float32(y - ny*offset))},
				}
				for side := range points {
					inPoint, outPoint := points[side], points[1-side]
					if inPoint == outPoint || polygonAtIntPointNative4217B0(inPoint, polygon.Words[legacy.MapPolygonIndexWord]) != polygon ||
						polygonAtIntPointNative4217B0(outPoint, 0) != nil ||
						(insideUsable != nil && !insideUsable(inPoint)) {
						continue
					}
					distance := math.Hypot(float64(outPoint[0])-float64(target.X), float64(outPoint[1])-float64(target.Y))
					if distance < bestDistance {
						outside, inside, ok = outPoint, inPoint, true
						bestDistance = distance
					}
				}
			}
		}
	}
	return outside, inside, ok
}

func (sc *e2eScenario) AssertPolygons(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return noxClient.ClientPlayerUnit() != nil && noxClient.Viewport() != nil &&
			noxServer.Players.HostUnit() != nil && legacy.FirstActiveMapPolygon_4210A0() != nil
	}, func() {
		const (
			minInt32 = int64(-1 << 31)
			maxInt32 = int64(1<<31 - 1)
		)
		var (
			count, scriptDataCount, enterCallbacks, exitCallbacks int
			angles                                                = make(map[uint32]struct{})
			insidePolygon                                         *legacy.Nox_player_polygon_check_data
			inside                                                [2]int32
			haveBounds                                            bool
			globalMinX, globalMinY, globalMaxX, globalMaxY        int32
		)
		for polygon := legacy.FirstActiveMapPolygon_4210A0(); polygon != nil; polygon = legacy.NextActiveMapPolygon_4210E0(polygon) {
			count++
			if count > 254 {
				e2eError(fmt.Errorf("polygon list is cyclic or exceeds the 254 usable records"))
				return
			}
			id := polygon.Words[legacy.MapPolygonIndexWord]
			if polygon.Words[legacy.MapPolygonActiveWord] == 0 || id == 0 || id >= 255 {
				e2eError(fmt.Errorf("invalid active polygon record: ptr=%p id=%d active=%d", polygon, id, polygon.Words[legacy.MapPolygonActiveWord]))
				return
			}
			if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(polygon)) <= uintptr(^uint32(0)) {
				e2eError(fmt.Errorf("polygon %d record unexpectedly allocated below 4 GiB: %p", id, polygon))
				return
			}
			minX, minY := int32(polygon.Words[legacy.MapPolygonMinXWord]), int32(polygon.Words[legacy.MapPolygonMinYWord])
			maxX, maxY := int32(polygon.Words[legacy.MapPolygonMaxXWord]), int32(polygon.Words[legacy.MapPolygonMaxYWord])
			if minX > maxX || minY > maxY {
				e2eError(fmt.Errorf("polygon %d has invalid bounds: (%d,%d)-(%d,%d)", id, minX, minY, maxX, maxY))
				return
			}
			if !haveBounds {
				globalMinX, globalMinY, globalMaxX, globalMaxY = minX, minY, maxX, maxY
				haveBounds = true
			} else {
				globalMinX, globalMinY = min(globalMinX, minX), min(globalMinY, minY)
				globalMaxX, globalMaxY = max(globalMaxX, maxX), max(globalMaxY, maxY)
			}

			n := int(uint16(polygon.Words[legacy.MapPolygonVertexCountAndZoneWord]))
			verticesPtr := legacy.Nox_xxx_polygonGetVertexIndicesNative(polygon)
			if n < 3 || n > 4096 || verticesPtr == nil {
				e2eError(fmt.Errorf("polygon %d has invalid native vertices: count=%d ptr=%p", id, n, verticesPtr))
				return
			}
			if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(verticesPtr)) <= uintptr(^uint32(0)) {
				e2eError(fmt.Errorf("polygon %d vertex array unexpectedly allocated below 4 GiB: %p", id, verticesPtr))
				return
			}
			if data := legacy.Nox_xxx_polygonGetDataNative(polygon); data != nil {
				scriptDataCount++
				if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(data) <= uintptr(^uint32(0)) {
					e2eError(fmt.Errorf("polygon %d script data unexpectedly allocated below 4 GiB: %p", id, data))
					return
				}
			}
			if callback := int32(polygon.Words[legacy.MapPolygonEnterFunctionWord]); callback < -1 {
				e2eError(fmt.Errorf("polygon %d has invalid enter callback %d", id, callback))
				return
			} else if callback >= 0 {
				enterCallbacks++
			}
			if callback := int32(polygon.Words[legacy.MapPolygonExitFunctionWord]); callback < -1 {
				e2eError(fmt.Errorf("polygon %d has invalid exit callback %d", id, callback))
				return
			} else if callback >= 0 {
				exitCallbacks++
			}
			for _, index := range unsafe.Slice(verticesPtr, n) {
				angle := legacy.MapPolygonVertex_421030(index)
				if angle == nil || angle.Index != index || angle.Active == 0 ||
					math.IsNaN(float64(angle.X)) || math.IsNaN(float64(angle.Y)) ||
					math.IsInf(float64(angle.X), 0) || math.IsInf(float64(angle.Y), 0) {
					e2eError(fmt.Errorf("polygon %d has invalid angle %d: ptr=%p value=%+v", id, index, angle, func() any {
						if angle == nil {
							return nil
						}
						return *angle
					}()))
					return
				}
				if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(angle)) <= uintptr(^uint32(0)) {
					e2eError(fmt.Errorf("polygon %d angle %d unexpectedly allocated below 4 GiB: %p", id, index, angle))
					return
				}
				angles[index] = struct{}{}
			}
			if insidePolygon == nil {
				if point, ok := e2ePolygonInsidePoint(polygon); ok {
					insidePolygon, inside = polygon, point
				}
			}
		}
		if count == 0 || insidePolygon == nil || !haveBounds {
			e2eError(fmt.Errorf("loaded map has no usable polygon: records=%d interior=%p", count, insidePolygon))
			return
		}

		outsideAxis := func(minimum, maximum int32) (int32, bool) {
			if value := int64(maximum) + 4096; value <= maxInt32 {
				return int32(value), true
			}
			if value := int64(minimum) - 4096; value >= minInt32 {
				return int32(value), true
			}
			return 0, false
		}
		outsideX, okX := outsideAxis(globalMinX, globalMaxX)
		outsideY, okY := outsideAxis(globalMinY, globalMaxY)
		outside := [2]int32{outsideX, outsideY}
		if !okX || !okY || polygonAtIntPointNative4217B0(outside, 0) != nil {
			e2eError(fmt.Errorf("could not find a point outside all polygon bounds: bounds=(%d,%d)-(%d,%d) candidate=%v",
				globalMinX, globalMinY, globalMaxX, globalMaxY, outside))
			return
		}

		drawable := noxClient.ClientPlayerUnit()
		player := noxServer.Players.ByID(int(drawable.NetCode32))
		host := noxServer.Players.HostUnit()
		if player == nil || host == nil || player.PlayerUnit != host {
			e2eError(fmt.Errorf("local polygon player mapping is invalid: drawable=%p netcode=%d player=%p host=%p player-unit=%p",
				drawable, drawable.NetCode32, player, host, func() *server.Object {
					if player == nil {
						return nil
					}
					return player.PlayerUnit
				}()))
			return
		}
		vp := noxClient.Viewport()
		oldWorld := vp.World
		oldLocal, oldCurrent, oldZone := player.LocalPolygonID(), player.CurrentPolygonID(), player.AudioZone()
		oldLight := noxClient.R2().Data().GetLightColor()
		cache := memmap.PtrUint32(0x5D4594, 1096312)
		oldCache := *cache
		defer func() {
			vp.World = oldWorld
			player.SetLocalPolygonID(oldLocal)
			player.SetCurrentPolygonID(oldCurrent)
			player.SetAudioZone(oldZone)
			noxClient.R2().Data().SetLightColor(oldLight)
			*cache = oldCache
		}()

		id := insidePolygon.Words[legacy.MapPolygonIndexWord]
		zone := byte(insidePolygon.Words[legacy.MapPolygonVertexCountAndZoneWord] >> legacy.MapPolygonAudioZoneShift)
		packedColor := insidePolygon.Words[legacy.MapPolygonLightColorWord]
		expectedLight := oldLight
		expectedLight.R, expectedLight.G, expectedLight.B = int(byte(packedColor)), int(byte(packedColor>>8)), int(byte(packedColor>>16))
		sentinelLight := oldLight
		sentinelLight.R, sentinelLight.G, sentinelLight.B = 257, 258, 259

		vp.World.Max = image.Pt(int(inside[0]), int(inside[1]))
		player.SetLocalPolygonID(playerPolygonUninitialized421C70)
		player.SetAudioZone(0xA5)
		noxClient.R2().Data().SetLightColor(sentinelLight)
		if !e2eRunClientPolygonDrawColor() {
			return
		}
		if player.LocalPolygonID() != id || player.AudioZone() != zone || noxClient.R2().Data().GetLightColor() != expectedLight {
			e2eError(fmt.Errorf("polygon client transition failed: id=%d/%d zone=%d/%d light=%+v/%+v point=%v",
				player.LocalPolygonID(), id, player.AudioZone(), zone, noxClient.R2().Data().GetLightColor(), expectedLight, inside))
			return
		}
		*cache = 0
		got, ok := e2eClientPolygonMinimapZone(drawable)
		if !ok {
			return
		}
		if got != int(zone) || *cache != id {
			e2eError(fmt.Errorf("polygon minimap zone failed: got-zone=%d want-zone=%d cached-id=%d want-id=%d", got, zone, *cache, id))
			return
		}
		player.SetCurrentPolygonID(playerPolygonUninitialized421C70)
		player.SetAudioZone(0xA5)
		noxServer.questCheckSecretAreaNative421C70(host)
		if player.CurrentPolygonID() != id || player.AudioZone() != zone {
			e2eError(fmt.Errorf("polygon server transition failed: current=%d/%d zone=%d/%d", player.CurrentPolygonID(), id, player.AudioZone(), zone))
			return
		}

		vp.World.Max = image.Pt(int(outside[0]), int(outside[1]))
		player.SetLocalPolygonID(playerPolygonUninitialized421C70)
		player.SetAudioZone(0xA5)
		noxClient.R2().Data().SetLightColor(sentinelLight)
		if !e2eRunClientPolygonDrawColor() {
			return
		}
		ambient := oldLight
		ambient.R = int(*memmap.PtrUint32(0x587000, 142296))
		ambient.G = int(*memmap.PtrUint32(0x587000, 142300))
		ambient.B = int(*memmap.PtrUint32(0x587000, 142304))
		if player.LocalPolygonID() != 0 || player.AudioZone() != 1 || noxClient.R2().Data().GetLightColor() != ambient {
			e2eError(fmt.Errorf("polygon client exit failed: id=%d/0 zone=%d/1 light=%+v/%+v point=%v",
				player.LocalPolygonID(), player.AudioZone(), noxClient.R2().Data().GetLightColor(), ambient, outside))
			return
		}
		*cache = 0
		got, ok = e2eClientPolygonMinimapZone(drawable)
		if !ok {
			return
		}
		if got != 1 || *cache != 0 {
			e2eError(fmt.Errorf("polygon minimap outside zone failed: got-zone=%d want-zone=1 cached-id=%d want-id=0", got, *cache))
			return
		}
		player.SetCurrentPolygonID(id)
		noxServer.questCheckSecretAreaNative421C70(host)
		if player.CurrentPolygonID() != 0 {
			e2eError(fmt.Errorf("polygon server exit failed: current=%d want=0", player.CurrentPolygonID()))
			return
		}

		e2eLog.Printf("POLYGONS VERIFIED: records=%d angles=%d script-data=%d callbacks=%d/%d record=%p vertices=%p id=%d inside=%v outside=%v zone=%d light=%+v ambient=%+v paths=lighting+minimap+audio+server",
			count, len(angles), scriptDataCount, enterCallbacks, exitCallbacks, insidePolygon,
			legacy.Nox_xxx_polygonGetVertexIndicesNative(insidePolygon), id, inside, outside, zone, expectedLight, ambient)
	})
}

func e2eCleanupAdvancedServerOptions() {
	if legacy.ServerPerformanceWindow_715E00() != nil {
		legacy.CloseServerPerformanceOptions_4BE610()
	}
	if e2e.advancedServerSaved {
		*getServerSettings() = e2e.advancedServerSettings
		noxServer.ai.setSoundFadeCutoff_501AC0(int(binary.LittleEndian.Uint32(e2e.advancedServerSettings.AudioThreshold[:])))
		e2e.advancedServerSaved = false
	}
	e2e.advancedServerRoot = nil
}

func (sc *e2eScenario) ArmAdvancedServerOptions(name string) {
	sc.add(0, name, func() {
		if root := legacy.ServerPerformanceWindow_715E00(); root != nil {
			e2eError(fmt.Errorf("advanced server options window is already open: %p", root))
			return
		}
		advancedButton := noxClient.Cli().GUI.ChildByID(10319)
		if advancedButton == nil || advancedButton.GetFlags().IsHidden() || !advancedButton.GetFlags().Has(gui.StatusEnabled) {
			e2eError(fmt.Errorf("Advanced button is unavailable in Server General"))
			return
		}
		settings := getServerSettings()
		e2e.advancedServerSettings = *settings
		e2e.advancedServerSaved = true
		binary.LittleEndian.PutUint32(settings.PlayerSkeletons[:], 1)
		binary.LittleEndian.PutUint32(settings.BroadcastGestures[:], 0)
		binary.LittleEndian.PutUint32(settings.LatencyCompensationMode[:], 2)
		binary.LittleEndian.PutUint32(settings.LatencyCompensationDelay[:], 123)
		binary.LittleEndian.PutUint32(settings.AudioThreshold[:], 37)
		size := advancedButton.Size()
		e2eQueueRawInput(&seat.MouseMoveEvent{Pos: advancedButton.GlobalPos().Add(image.Pt(size.X/2, size.Y/2))})
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
	sc.addWhen(0, "wait for Advanced from Server General", 120, func() bool {
		return legacy.ServerPerformanceWindow_715E00() != nil
	}, func() {
		root := legacy.ServerPerformanceWindow_715E00()
		fail := func(err error) {
			e2eCleanupAdvancedServerOptions()
			e2eError(err)
		}
		if root == nil {
			fail(fmt.Errorf("advanced server options window was not created"))
			return
		}
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(root)) <= uintptr(^uint32(0)) {
			fail(fmt.Errorf("advanced server options window unexpectedly allocated below 4 GiB: %p", root))
			return
		}
		for _, id := range []uint{2102, 2103, 2104, 2106, 2107, 2108, 2109, 2110, 2119, 2120, 2130} {
			if root.ChildByID(id) == nil {
				fail(fmt.Errorf("advanced server options child %d is missing from root %p", id, root))
				return
			}
		}
		if root.GetFlags().IsHidden() {
			fail(fmt.Errorf("advanced server options root %p is hidden after opening", root))
			return
		}
		e2e.advancedServerRoot = root
		e2e.advancedServerFrame = noxServer.Frame()
		e2eLog.Printf("ADVANCED SERVER OPTIONS ARMED: root=%p settings=%p frame=%d flags=%v",
			root, getServerSettings(), e2e.advancedServerFrame, root.GetFlags())
	})
}

func (sc *e2eScenario) AssertAdvancedServerOptionsAndCleanup(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.advancedServerRoot != nil && noxServer.Frame() >= e2e.advancedServerFrame+4
	}, func() {
		root := legacy.ServerPerformanceWindow_715E00()
		if root == nil || root != e2e.advancedServerRoot || root.GetFlags().IsHidden() {
			e2eError(fmt.Errorf("advanced server options root changed after rendering: got=%p want=%p flags=%v",
				root, e2e.advancedServerRoot, func() gui.StatusFlags {
					if root == nil {
						return 0
					}
					return root.GetFlags()
				}()))
			return
		}

		options := noxClient.Cli().GUI.ChildByID(10100)
		if options == nil || root.Offs() != options.Offs().Add(image.Pt(15, 55)) || root.Size().Y != 310 {
			e2eError(fmt.Errorf("Westwood Online Advanced geometry = pos %v size %v", root.Offs(), root.Size()))
			return
		}
		audioSlider := root.ChildByID(2119)
		description := root.ChildByID(2120)
		sliderData := (*gui.SliderData)(audioSlider.WidgetData)
		audioText := eventRespStr(description.DispatchWindowMessage(gui.StaticTextGetText{}))
		if audioSlider.DrawData().Window != root || sliderData == nil || sliderData.Value != 37 || !strings.Contains(audioText, "37") {
			e2eError(fmt.Errorf("Advanced audio threshold was not initialized to 37: slider=%v label=%q", sliderData, audioText))
			return
		}

		checked := func(id uint) bool {
			return root.ChildByID(id).DrawData().StateFlags&4 != 0
		}
		if !checked(2102) || checked(2103) {
			e2eError(fmt.Errorf("advanced server checkbox state is wrong: 2102=%t 2103=%t", checked(2102), checked(2103)))
			return
		}
		for _, id := range []uint{2106, 2107, 2109} {
			if checked(id) {
				e2eError(fmt.Errorf("advanced server radio %d is selected; expected only 2108", id))
				return
			}
		}
		if !checked(2108) {
			e2eError(fmt.Errorf("advanced server radio 2108 is not selected"))
			return
		}
		entry := root.ChildByID(2110)
		if got := eventRespStr(entry.DispatchWindowMessage(gui.AsWindowEvent(gui.EventEntryGetData, 0, 0))); got != "123" {
			e2eError(fmt.Errorf("advanced server latency entry = %q, want %q", got, "123"))
			return
		}
		if entry.GetFlags().Has(gui.StatusEnabled) {
			e2eError(fmt.Errorf("advanced server latency entry is enabled for mode 2"))
			return
		}

		// Exercise the native callback with full-width window pointers. Mode 3
		// enables the entry, while mode 2 disables it again.
		panel := root.ChildByID(2104)
		settings := getServerSettings()
		if panel.DispatchWindowMessage(&WindowControlActivated{Control: root.ChildByID(2109)}) == nil ||
			binary.LittleEndian.Uint32(settings.LatencyCompensationMode[:]) != 3 ||
			!entry.GetFlags().Has(gui.StatusEnabled) {
			e2eError(fmt.Errorf("advanced server mode-3 callback failed: mode=%d entry-enabled=%t",
				binary.LittleEndian.Uint32(settings.LatencyCompensationMode[:]), entry.GetFlags().Has(gui.StatusEnabled)))
			return
		}
		if panel.DispatchWindowMessage(&WindowControlActivated{Control: root.ChildByID(2108)}) == nil ||
			binary.LittleEndian.Uint32(settings.LatencyCompensationMode[:]) != 2 ||
			entry.GetFlags().Has(gui.StatusEnabled) {
			e2eError(fmt.Errorf("advanced server mode-2 callback failed: mode=%d entry-enabled=%t",
				binary.LittleEndian.Uint32(settings.LatencyCompensationMode[:]), entry.GetFlags().Has(gui.StatusEnabled)))
			return
		}
		if panel.DispatchWindowMessage(&WindowControlActivated{Control: root.ChildByID(2102)}) == nil ||
			binary.LittleEndian.Uint32(settings.PlayerSkeletons[:]) != 0 {
			e2eError(fmt.Errorf("advanced server checkbox callback did not clear setting: value=%d",
				binary.LittleEndian.Uint32(settings.PlayerSkeletons[:])))
			return
		}
		if panel.DispatchWindowMessage(&WindowControlActivated{Control: root.ChildByID(2102)}) == nil ||
			binary.LittleEndian.Uint32(settings.PlayerSkeletons[:]) != 1 {
			e2eError(fmt.Errorf("advanced server checkbox callback did not restore setting: value=%d",
				binary.LittleEndian.Uint32(settings.PlayerSkeletons[:])))
			return
		}
		e2eLog.Printf("ADVANCED SERVER OPTIONS VERIFIED: root=%p frames=%d->%d checkboxes=(%t,%t) radio=2108 text=%q callback-mode=%d",
			root, e2e.advancedServerFrame, noxServer.Frame(), checked(2102), checked(2103),
			eventRespStr(entry.DispatchWindowMessage(gui.AsWindowEvent(gui.EventEntryGetData, 0, 0))),
			binary.LittleEndian.Uint32(settings.LatencyCompensationMode[:]))

		sliderSize := audioSlider.Size()
		e2eQueueRawInput(&seat.MouseMoveEvent{Pos: audioSlider.GlobalPos().Add(image.Pt(sliderSize.X-8, sliderSize.Y/2))})
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
	sc.add(2, "verify Audio Culling responds to mouse input", func() {
		defer e2eCleanupAdvancedServerOptions()
		root := e2e.advancedServerRoot
		sliderData := (*gui.SliderData)(root.ChildByID(2119).WidgetData)
		value := binary.LittleEndian.Uint32(getServerSettings().AudioThreshold[:])
		label := eventRespStr(root.ChildByID(2120).DispatchWindowMessage(gui.StaticTextGetText{}))
		if value <= 37 || value != sliderData.Value || !strings.Contains(label, strconv.Itoa(int(value))) {
			e2eError(fmt.Errorf("Advanced audio threshold did not follow the clicked slider: value=%d slider=%d label=%q",
				value, sliderData.Value, label))
			return
		}
		e2eLog.Printf("ADVANCED SERVER AUDIO THRESHOLD: initial=37 clicked=%d label=%q", value, label)
	})
}

func e2eCleanupRankWindow() {
	root := legacy.RankWindow_6DE794()
	for i := 0; root != nil && legacy.RankViewMode_6DE7DC() != 0 && i < 6; i++ {
		cycleRankView_4703F0()
	}
	if root != nil && legacy.RankViewMode_6DE7DC() == 0 {
		root.Hide()
	}
	e2e.rankRoot = nil
	e2e.rankBaseline = nil
	e2e.rankRect = image.Rectangle{}
	e2e.rankFrame = 0
	e2e.rankHostNetCode = 0
}

func e2eRankPlayerName(netCode uint32) (string, bool) {
	count := int(memmap.Uint8(0x5D4594, 1090117))
	for i := 0; i < count; i++ {
		off := uintptr(80 * i)
		if memmap.Uint32(0x5D4594, 1084192+off) == netCode {
			return alloc.GoString16((*uint16)(memmap.PtrOff(0x5D4594, 1084132+off))), true
		}
	}
	return "", false
}

func (sc *e2eScenario) ArmRankWindow(name string) {
	sc.add(0, name, func() {
		e2eCleanupRankWindow()
		root := legacy.RankWindow_6DE794()
		fail := func(err error) {
			e2eCleanupRankWindow()
			e2eError(err)
		}
		if root == nil {
			fail(fmt.Errorf("rank window was not initialized"))
			return
		}
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(root.C()) <= uintptr(^uint32(0)) {
			fail(fmt.Errorf("rank root unexpectedly allocated below 4 GiB: %p", root))
			return
		}
		for _, off := range []int{1090052, 1090060, 1090068, 1090076, 1090084, 1090092, 1090104} {
			win := legacy.Get_nox_rank_window(off)
			if win == nil {
				fail(fmt.Errorf("rank child at legacy offset %d is missing", off))
				return
			}
			if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(win.C()) <= uintptr(^uint32(0)) {
				fail(fmt.Errorf("rank child at legacy offset %d unexpectedly allocated below 4 GiB: %p", off, win))
				return
			}
		}
		if noxServer.Announce || legacy.InternetGameFlag_85B7B0() != 0 {
			// GAME.EXE 46E8AE measures nine account characters and parentheses.
			render := noxClient.r
			nameWidth := render.GetStringSizeWrapped(render.GetFonts().AsFont(nil), "(wwwwwwwww)", 0).X
			want := max(18, nameWidth) + 14
			if got := legacy.Get_nox_rank_window(1090068).Size().X; got != want {
				fail(fmt.Errorf("Westwood rank account column is %d pixels wide, want %d", got, want))
				return
			}
		}

		netCode := legacy.ClientPlayerNetCode()
		if netCode <= 0 {
			fail(fmt.Errorf("local player netcode is not ready: %d", netCode))
			return
		}
		page := legacy.Get_nox_rank_window(1090052)
		pos, size := page.GlobalPos(), page.Size()
		e2e.rankRoot = root
		e2e.rankBaseline = noxClient.r.CopyPixBuffer()
		e2e.rankRect = image.Rectangle{Min: pos, Max: pos.Add(size)}
		e2e.rankFrame = noxServer.Frame()
		e2e.rankHostNetCode = uint32(netCode)

		// A short tap may arrive with both transitions in the same input poll.
		e2eQueueRawInput(&seat.KeyboardEvent{Key: keybind.KeyF9, Pressed: true}, &seat.KeyboardEvent{Key: keybind.KeyF9})
		e2eLog.Printf("RANK WINDOW ARMED: root=%p player=%d frame=%d rect=%v flags=%v",
			root, e2e.rankHostNetCode, e2e.rankFrame, e2e.rankRect, root.GetFlags())
	})
}

func (sc *e2eScenario) AssertRankWindowAndCleanup(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.rankRoot != nil && noxServer.Frame() >= e2e.rankFrame+4
	}, func() {
		defer e2eCleanupRankWindow()
		root := legacy.RankWindow_6DE794()
		if root == nil || root != e2e.rankRoot || root.GetFlags().IsHidden() ||
			legacy.RankViewMode_6DE7DC() != 2 {
			e2eError(fmt.Errorf("rank root changed after rendering: got=%p want=%p mode=%d flags=%v",
				root, e2e.rankRoot, legacy.RankViewMode_6DE7DC(), func() gui.StatusFlags {
					if root == nil {
						return 0
					}
					return root.GetFlags()
				}()))
			return
		}

		playerName, ok := e2eRankPlayerName(e2e.rankHostNetCode)
		if !ok || playerName == "" {
			e2eError(fmt.Errorf("local player %d is missing from native rank table (players=%d)",
				e2e.rankHostNetCode, memmap.Uint8(0x5D4594, 1090117)))
			return
		}
		var rows uint16
		nameFound := false
		firstPage := legacy.Get_nox_rank_window(1090052)
		if firstPage == nil || !firstPage.GetFlags().IsEnabled() {
			e2eError(fmt.Errorf("first rank page did not become active"))
			return
		}
		for _, off := range []int{1090060, 1090068, 1090076, 1090084, 1090092} {
			win := legacy.Get_nox_rank_window(off)
			if win == nil || win.WidgetData == nil || win.Parent() != firstPage || win.GetFlags().IsHidden() {
				e2eError(fmt.Errorf("rank column at legacy offset %d is missing from the visible first page: win=%p", off, win))
				return
			}
			data := (*gui.ScrollListBoxData)(win.WidgetData)
			if data.Items == nil || data.InsertIndex < 2 {
				e2eError(fmt.Errorf("rank list at legacy offset %d has %d rendered rows, want at least 2",
					off, data.InsertIndex))
				return
			}
			if rows == 0 {
				rows = data.InsertIndex
			} else if data.InsertIndex != rows {
				e2eError(fmt.Errorf("rank list row counts differ: offset=%d rows=%d first=%d",
					off, data.InsertIndex, rows))
				return
			}
			if off == 1090060 {
				items := unsafe.Slice(data.Items, int(data.Capacity))
				for i := 1; i < int(data.InsertIndex); i++ {
					if alloc.GoString16S(items[i].Text[:]) == playerName {
						nameFound = true
						break
					}
				}
			}
		}
		if !nameFound {
			e2eError(fmt.Errorf("local player name %q was not rendered in the rank player column", playerName))
			return
		}
		titleWin := legacy.Get_nox_rank_window(1090104)
		if titleWin == nil || titleWin.WidgetData == nil ||
			alloc.GoString16((*gui.StaticTextData)(titleWin.WidgetData).Text) == "" {
			e2eError(fmt.Errorf("rank window title is empty after rendering"))
			return
		}

		current := noxClient.r.CopyPixBuffer()
		rect := e2e.rankRect.Intersect(e2e.rankBaseline.Rect).Intersect(current.Rect)
		colorDelta := func(a, b uint8) int {
			if a >= b {
				return int(a - b)
			}
			return int(b - a)
		}
		changed := 0
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				before := e2e.rankBaseline.NRGBAAt(x, y)
				after := current.NRGBAAt(x, y)
				if colorDelta(after.R, before.R)+colorDelta(after.G, before.G)+colorDelta(after.B, before.B) >= 24 {
					changed++
				}
			}
		}
		if changed < 20 {
			e2eError(fmt.Errorf("rank window produced no visible framebuffer change: pixels=%d rect=%v", changed, rect))
			return
		}
		e2eLog.Printf("RANK WINDOW VERIFIED: root=%p frames=%d->%d player=%d name=%q rows=%d changed-pixels=%d rect=%v",
			root, e2e.rankFrame, noxServer.Frame(), e2e.rankHostNetCode, playerName, rows, changed, rect)

		e2eCleanupRankWindow()
		if legacy.RankViewMode_6DE7DC() != 0 || !root.GetFlags().IsHidden() {
			e2eError(fmt.Errorf("rank window did not close cleanly: mode=%d flags=%v",
				legacy.RankViewMode_6DE7DC(), root.GetFlags()))
		}
	})
}

func (sc *e2eScenario) PlaceGroundItemOnLava(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		item := e2e.groundItem
		return item != nil && item.HealthData != nil && item.HealthData.Cur != 0 &&
			item.Flags().Has(object.FlagActive) && !item.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		item := e2e.groundItem
		pos, ok := e2eFindLavaTile()
		if !ok {
			e2eError(fmt.Errorf("map %q contains no tile index 6", legacy.CurrentMapName_409B40()))
			return
		}
		if item.Damage == nil {
			e2eError(fmt.Errorf("ground item %q has no damage callback", e2e.groundItemTypeID))
			return
		}
		e2e.lavaGroundItem = item
		e2e.lavaGroundOriginalPos = item.WorldPosition
		e2e.lavaGroundHealth = item.HealthData.Cur
		e2e.lavaGroundFrame = noxServer.Frame()
		queuedBefore := item.CollisionQueueFlags
		asObjectS(item).SetPos(pos)
		item.NextPosition = pos
		item.PreviousPosition = pos
		item.HorizontalVelocity = types.Pointf{}
		item.MovementForce = types.Pointf{}
		item.ExternalAccel = types.Pointf{}
		e2eLog.Printf("GROUND ITEM LAVA CONTACT ARMED: item=%s object=%p class=%#x damage=%p health=%d/%d frame=%d pos=(%.3f,%.3f) queue=%#x pending=%d tile=%d",
			e2e.groundItemTypeID, item, uint32(item.ObjClass), item.Damage, item.HealthData.Cur,
			item.HealthData.Max, e2e.lavaGroundFrame, pos.X, pos.Y, queuedBefore,
			legacy.PendingCollisionHeadWord_833EB0(), legacy.Nox_xxx_tileNFromPoint_411160(item.WorldPosition))
		// Weapons have neither Update nor Collide callbacks, so the movement
		// scheduler does not admit them to its pending-object queue. Exercise
		// the exact production hit allocator and 00548740 dispatcher directly;
		// this is the path used once any collidable health object reaches lava.
		legacy.Nox_xxx_allocHitArray_5486D0()
		legacy.Nox_xxx_collSysAddCollision_548630(item, 6, types.Pointf{})
		legacy.Nox_xxx_collide_548740()
	})
}

func (sc *e2eScenario) AssertGroundItemLavaDamage(name string) {
	sc.add(0, name, func() {
		item := e2e.lavaGroundItem
		if item == nil || item.HealthData == nil {
			e2eError(fmt.Errorf("LAVA ground-item fixture is unavailable: item=%p", item))
			return
		}
		after := item.HealthData.Cur
		frame := noxServer.Frame()
		posBeforeRestore := item.WorldPosition
		newPosBeforeRestore := item.NextPosition
		flagsBeforeRestore := item.ObjFlags
		queuedBeforeRestore := item.CollisionQueueFlags
		pendingBeforeRestore := legacy.PendingCollisionHeadWord_833EB0()
		asObjectS(item).SetPos(e2e.lavaGroundOriginalPos)
		item.NextPosition = e2e.lavaGroundOriginalPos
		item.PreviousPosition = e2e.lavaGroundOriginalPos
		item.HorizontalVelocity = types.Pointf{}
		item.MovementForce = types.Pointf{}
		item.ExternalAccel = types.Pointf{}
		if after >= e2e.lavaGroundHealth {
			e2eError(fmt.Errorf("LAVA did not reduce ground item health: item=%s before=%d after=%d frames=%d->%d pos=%v new=%v flags=%#x queue=%#x pending=%d",
				e2e.groundItemTypeID, e2e.lavaGroundHealth, after, e2e.lavaGroundFrame, frame,
				posBeforeRestore, newPosBeforeRestore, uint32(flagsBeforeRestore), queuedBeforeRestore, pendingBeforeRestore))
			return
		}
		if after == 0 || item.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			e2eError(fmt.Errorf("LAVA fixture destroyed ground item %q: health=%d flags=%#x", e2e.groundItemTypeID, after, uint32(item.Flags())))
			return
		}
		if item.DamageSource != nil || item.DamageType != uint32(object.DamageLava) || item.DamageOrigin != (types.Pointf{}) {
			e2eError(fmt.Errorf("LAVA ground-item metadata = source:%p type:%d hit-pos:%v", item.DamageSource, item.DamageType, item.DamageOrigin))
			return
		}
		e2eLog.Printf("GROUND ITEM LAVA DAMAGE: item=%s object=%p damage_callback=%p health=%d->%d damage=%d frames=%d->%d type=%d restored=(%.3f,%.3f)",
			e2e.groundItemTypeID, item, item.Damage, e2e.lavaGroundHealth, after,
			e2e.lavaGroundHealth-after, e2e.lavaGroundFrame, frame, item.DamageType,
			e2e.lavaGroundOriginalPos.X, e2e.lavaGroundOriginalPos.Y)
	})
}

func e2eNewSmokeBlastDrawables() (smokes, puffs []*client.Drawable) {
	if noxClient == nil || e2e.smokeBlastBaseline == nil {
		return nil, nil
	}
	smokeType := uint32(noxClient.Things.IndByID("Smoke"))
	puffType := uint32(noxClient.Things.IndByID("Puff"))
	for dr := noxClient.Objs.FirstDrawable_45A060(); dr != nil; dr = dr.Next() {
		if _, ok := e2e.smokeBlastBaseline[dr]; ok {
			continue
		}
		switch dr.TypeIDVal {
		case smokeType:
			smokes = append(smokes, dr)
		case puffType:
			puffs = append(puffs, dr)
		}
	}
	return smokes, puffs
}

func e2eAssertSmokeBlastDrawables() error {
	smokes, puffs := e2eNewSmokeBlastDrawables()
	if len(smokes) != 1 || len(puffs) != 6 {
		return fmt.Errorf("smoke-blast drawables = Smoke:%d Puff:%d, want 1/6", len(smokes), len(puffs))
	}
	for _, dr := range append(smokes, puffs...) {
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(^uint32(0)) {
			return fmt.Errorf("smoke-blast drawable used a low address: %p", dr)
		}
		if !dr.Flags().Has(object.FlagActive) {
			return fmt.Errorf("smoke-blast drawable is inactive: %p flags=%#x", dr, uint32(dr.Flags()))
		}
	}
	if dr := smokes[0]; dr.WorldPosition != e2e.smokeBlastPos || dr.Elevation != 20 {
		return fmt.Errorf("Smoke drawable = pos:%v Z:%d, want pos:%v Z:20", dr.WorldPosition, dr.Elevation, e2e.smokeBlastPos)
	}
	for _, dr := range puffs {
		delta := dr.WorldPosition.Sub(e2e.smokeBlastPos)
		if delta.X < -15 || delta.X > 15 || delta.Y < -15 || delta.Y > 15 || dr.Elevation < 5 || dr.Elevation > 25 {
			return fmt.Errorf("Puff drawable = pos:%v delta:%v Z:%d, want offsets -15..15 and Z 5..25", dr.WorldPosition, delta, dr.Elevation)
		}
	}
	e2eLog.Printf("SMOKE BLAST DECODED: Smoke=%p Puff=%d pos=%v Z=%d pointers=native", smokes[0], len(puffs), e2e.smokeBlastPos, smokes[0].Elevation)
	return nil
}

func (sc *e2eScenario) SmokeBlast(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return nox_client_isConnected() && noxServer.Players.HostUnit() != nil
	}, func() {
		smokeType := noxClient.Things.IndByID("Smoke")
		puffType := noxClient.Things.IndByID("Puff")
		if smokeType == 0 || puffType == 0 {
			e2eError(fmt.Errorf("smoke-blast client types are unavailable: Smoke=%d Puff=%d", smokeType, puffType))
			return
		}
		e2e.smokeBlastBaseline = make(map[*client.Drawable]struct{}, noxClient.Objs.Count)
		for dr := noxClient.Objs.FirstDrawable_45A060(); dr != nil; dr = dr.Next() {
			e2e.smokeBlastBaseline[dr] = struct{}{}
		}
		pos := noxServer.Players.HostUnit().Pos()
		e2e.smokeBlastPos = image.Pt(int(pos.X), int(pos.Y))
		if e2e.smokeBlastPos.X < math.MinInt16 || e2e.smokeBlastPos.X > math.MaxInt16 ||
			e2e.smokeBlastPos.Y < math.MinInt16 || e2e.smokeBlastPos.Y > math.MaxInt16 {
			e2eError(fmt.Errorf("smoke-blast position is outside packet range: %v", e2e.smokeBlastPos))
			return
		}
		var packet [5]byte
		packet[0] = byte(netmsg.MSG_FX_SMOKE_BLAST)
		binary.LittleEndian.PutUint16(packet[1:3], uint16(int16(e2e.smokeBlastPos.X)))
		binary.LittleEndian.PutUint16(packet[3:5], uint16(int16(e2e.smokeBlastPos.Y)))
		if got := noxClient.receiveClientDatagram_48EA70(server.HostPlayerIndex, packet[:]); got != 1 {
			e2eError(fmt.Errorf("smoke-blast production packet loop returned %d, want 1", got))
			return
		}
		if err := e2eAssertSmokeBlastDrawables(); err != nil {
			e2eError(err)
			return
		}
		e2eLog.Printf("SMOKE BLAST PACKET: opcode=%#x bytes=%x baseline=%d", packet[0], packet, len(e2e.smokeBlastBaseline))
		e2e.smokeBlastBaseline = nil
	})
}

func (sc *e2eScenario) DamagePoof(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return nox_client_isConnected() && noxServer.Players.HostUnit() != nil
	}, func() {
		typeInd := uint32(noxClient.Things.IndByID("DamagePoof"))
		if typeInd == 0 {
			e2eError(fmt.Errorf("damage-poof client type is unavailable"))
			return
		}
		baseline := make(map[*client.Drawable]struct{}, noxClient.Objs.Count)
		for dr := noxClient.Objs.FirstDrawable_45A060(); dr != nil; dr = dr.Next() {
			baseline[dr] = struct{}{}
		}
		pos := noxServer.Players.HostUnit().Pos()
		packetPos := image.Pt(int(pos.X), int(pos.Y))
		if packetPos.X < math.MinInt16 || packetPos.X > math.MaxInt16 ||
			packetPos.Y < math.MinInt16 || packetPos.Y > math.MaxInt16-2 {
			e2eError(fmt.Errorf("damage-poof position is outside packet range: %v", packetPos))
			return
		}
		var packet [5]byte
		packet[0] = byte(netmsg.MSG_FX_DAMAGE_POOF)
		binary.LittleEndian.PutUint16(packet[1:3], uint16(int16(packetPos.X)))
		binary.LittleEndian.PutUint16(packet[3:5], uint16(int16(packetPos.Y)))
		if got := noxClient.receiveClientDatagram_48EA70(server.HostPlayerIndex, packet[:]); got != 1 {
			e2eError(fmt.Errorf("damage-poof production packet loop returned %d, want 1", got))
			return
		}
		var created []*client.Drawable
		for dr := noxClient.Objs.FirstDrawable_45A060(); dr != nil; dr = dr.Next() {
			if _, ok := baseline[dr]; !ok && dr.TypeIDVal == typeInd {
				created = append(created, dr)
			}
		}
		if len(created) != 1 {
			e2eError(fmt.Errorf("new DamagePoof drawables = %d, want 1", len(created)))
			return
		}
		dr := created[0]
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(^uint32(0)) {
			e2eError(fmt.Errorf("damage-poof drawable used a low address: %p", dr))
			return
		}
		wantPos := packetPos.Add(image.Pt(0, 2))
		if dr.WorldPosition != wantPos || !dr.Flags().Has(object.FlagActive) {
			e2eError(fmt.Errorf("DamagePoof drawable = %p pos:%v flags:%#x, want pos:%v active", dr, dr.WorldPosition, uint32(dr.Flags()), wantPos))
			return
		}
		e2eLog.Printf("DAMAGE POOF DECODED: drawable=%p pos=%v opcode=%#x pointers=native", dr, dr.WorldPosition, packet[0])
	})
}

func (sc *e2eScenario) ManaBombCancel(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return nox_client_isConnected() && noxServer.Players.HostUnit() != nil
	}, func() {
		typeInd := uint32(noxClient.Things.IndByID("CyanSpark"))
		if typeInd == 0 {
			e2eError(fmt.Errorf("mana-bomb-cancel client type CyanSpark is unavailable"))
			return
		}
		radius := manaBombCancelFloatToInt48EA70(float32(noxServer.Balance.Float("ManaBombOutRadius")))
		if radius <= 0 {
			e2eError(fmt.Errorf("mana-bomb-cancel radius = %d, want positive", radius))
			return
		}
		baseline := make(map[*client.Drawable]struct{}, noxClient.Objs.Count)
		for dr := noxClient.Objs.FirstDrawable_45A060(); dr != nil; dr = dr.Next() {
			baseline[dr] = struct{}{}
		}
		pos := noxServer.Players.HostUnit().Pos()
		packetPos := image.Pt(int(pos.X), int(pos.Y))
		if packetPos.X < math.MinInt16 || packetPos.X > math.MaxInt16 ||
			packetPos.Y < math.MinInt16 || packetPos.Y > math.MaxInt16 {
			e2eError(fmt.Errorf("mana-bomb-cancel position is outside packet range: %v", packetPos))
			return
		}
		var packet [5]byte
		packet[0] = byte(netmsg.MSG_FX_MANA_BOMB_CANCEL)
		binary.LittleEndian.PutUint16(packet[1:3], uint16(int16(packetPos.X)))
		binary.LittleEndian.PutUint16(packet[3:5], uint16(int16(packetPos.Y)))
		if got := noxClient.receiveClientDatagram_48EA70(server.HostPlayerIndex, packet[:]); got != 1 {
			e2eError(fmt.Errorf("mana-bomb-cancel production packet loop returned %d, want 1", got))
			return
		}
		var created []*client.Drawable
		for dr := noxClient.Objs.FirstDrawable_45A060(); dr != nil; dr = dr.Next() {
			if _, ok := baseline[dr]; !ok && dr.TypeIDVal == typeInd {
				created = append(created, dr)
			}
		}
		if len(created) != manaBombCancelSparkCount48EA70 {
			e2eError(fmt.Errorf("new mana-bomb-cancel CyanSpark drawables = %d, want %d", len(created), manaBombCancelSparkCount48EA70))
			return
		}
		for i, dr := range created {
			if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(^uint32(0)) {
				e2eError(fmt.Errorf("mana-bomb-cancel spark %d used a low address: %p", i, dr))
				return
			}
			if !dr.Flags().Has(object.FlagActive) {
				e2eError(fmt.Errorf("mana-bomb-cancel spark %d is inactive: %p flags=%#x", i, dr, uint32(dr.Flags())))
				return
			}
			delta := dr.WorldPosition.Sub(packetPos)
			if delta.X < -int(radius) || delta.X > int(radius) || delta.Y < -int(radius) || delta.Y > int(radius) {
				e2eError(fmt.Errorf("mana-bomb-cancel spark %d position = %v delta:%v radius:%d", i, dr.WorldPosition, delta, radius))
				return
			}
			effect := dr.UnionSpark()
			if effect.PositionXFixed12 != uint32(dr.WorldPosition.X)<<12 || effect.PositionYFixed12 != uint32(dr.WorldPosition.Y)<<12 || effect.Speed != 0 {
				e2eError(fmt.Errorf("mana-bomb-cancel spark %d fixed state = (%#x, %#x, %#x)", i,
					effect.PositionXFixed12, effect.PositionYFixed12, effect.Speed))
				return
			}
			duration := effect.ExpireFrame - effect.StartFrame
			if duration < 30 || duration > 40 || dr.AngleOrIdleState != 0 || dr.Elevation != 0 || dr.VerticalSpeed < 4 || dr.VerticalSpeed > 10 {
				e2eError(fmt.Errorf("mana-bomb-cancel spark %d effect = duration:%d angle:%d Z:%d VelZ:%d", i,
					duration, dr.AngleOrIdleState, dr.Elevation, dr.VerticalSpeed))
				return
			}
		}
		e2eLog.Printf("MANA BOMB CANCEL DECODED: CyanSpark=%d first=%p pos=%v radius=%d opcode=%#x pointers=native",
			len(created), created[0], packetPos, radius, packet[0])
	})
}

func (sc *e2eScenario) TurnUndeadFX(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return nox_client_isConnected() && noxServer.Players.HostUnit() != nil
	}, func() {
		typeInd := noxClient.Things.IndByID("UndeadKiller")
		typ := noxClient.Things.TypeByInd(typeInd)
		if typeInd == 0 || typ == nil {
			e2eError(fmt.Errorf("turn-undead client type is unavailable: %d", typeInd))
			return
		}
		baseline := make(map[*client.Drawable]struct{}, noxClient.Objs.Count)
		for dr := noxClient.Objs.FirstDrawable_45A060(); dr != nil; dr = dr.Next() {
			baseline[dr] = struct{}{}
		}
		pos := noxServer.Players.HostUnit().Pos()
		packetPos := image.Pt(int(pos.X), int(pos.Y))
		if packetPos.X < math.MinInt16 || packetPos.X > math.MaxInt16 ||
			packetPos.Y < math.MinInt16 || packetPos.Y > math.MaxInt16 {
			e2eError(fmt.Errorf("turn-undead position is outside packet range: %v", packetPos))
			return
		}
		frame := noxServer.Frame()
		var packet [turnUndeadFXPacketSize48EA70]byte
		packet[0] = byte(netmsg.MSG_FX_TURN_UNDEAD)
		binary.LittleEndian.PutUint16(packet[1:3], uint16(int16(packetPos.X)))
		binary.LittleEndian.PutUint16(packet[3:5], uint16(int16(packetPos.Y)))
		if got := noxClient.receiveClientDatagram_48EA70(server.HostPlayerIndex, packet[:]); got != 1 {
			e2eError(fmt.Errorf("turn-undead production packet loop returned %d, want 1", got))
			return
		}
		var created []*client.Drawable
		for dr := noxClient.Objs.FirstDrawable_45A060(); dr != nil; dr = dr.Next() {
			if _, ok := baseline[dr]; !ok && dr.TypeIDVal == uint32(typeInd) {
				created = append(created, dr)
			}
		}
		if len(created) != turnUndeadFXDrawableCount48EA70 {
			e2eError(fmt.Errorf("new turn-undead drawables = %d, want %d", len(created), turnUndeadFXDrawableCount48EA70))
			return
		}
		seen := make(map[uint16]bool, turnUndeadFXDrawableCount48EA70)
		for i, dr := range created {
			direction := uint16(dr.EffectDirectionWord)
			if direction > 252 || direction%6 != 0 || seen[direction] {
				e2eError(fmt.Errorf("turn-undead drawable %d direction = %d, duplicate=%t", i, direction, seen[direction]))
				return
			}
			seen[direction] = true
			cosine, sine := server.SinCosDir(byte(direction))
			if dr.PredictionVelocityXBits != math.Float32bits(cosine*4) || dr.PredictionVelocityYBits != math.Float32bits(sine*4) || dr.PredictionDampingBits != 0 {
				e2eError(fmt.Errorf("turn-undead drawable %d velocity = (%g,%g) damping:%#x for direction %d",
					i, math.Float32frombits(dr.PredictionVelocityXBits), math.Float32frombits(dr.PredictionVelocityYBits), dr.PredictionDampingBits, direction))
				return
			}
			if dr.WorldPosition != packetPos || dr.EffectReferenceX != uint32(packetPos.X) || dr.EffectReferenceY != uint32(packetPos.Y) || dr.AnimationStartFrame != frame {
				e2eError(fmt.Errorf("turn-undead drawable %d state = pos:%v origin:(%d,%d) frame:%d, want pos:%v frame:%d",
					i, dr.WorldPosition, dr.EffectReferenceX, dr.EffectReferenceY, dr.AnimationStartFrame, packetPos, frame))
				return
			}
			if dr.DrawFuncPtr != typ.DrawFunc || dr.ClientUpdateFuncPtr != typ.ClientUpdate || dr.SecondaryClientUpdateFuncPtr != legacy.Get_nox_xxx_sprite_4CA540() {
				e2eError(fmt.Errorf("turn-undead drawable %d callbacks = draw:%p update:%p secondary:%p, want draw:%p update:%p secondary:%p",
					i, dr.DrawFuncPtr, dr.ClientUpdateFuncPtr, dr.SecondaryClientUpdateFuncPtr, typ.DrawFunc, typ.ClientUpdate, legacy.Get_nox_xxx_sprite_4CA540()))
				return
			}
			if dr.InClientUpdateList == 0 || uint32(dr.Flags())&0x200000 == 0 || !dr.Flags().Has(object.FlagActive) {
				e2eError(fmt.Errorf("turn-undead drawable %d list state = update:%d flags:%#x", i, dr.InClientUpdateList, uint32(dr.Flags())))
				return
			}
		}
		e2eLog.Printf("TURN UNDEAD FX DECODED: drawables=%d first=%p pos=%v frame=%d opcode=%#x callbacks=native",
			len(created), created[0], packetPos, frame, packet[0])
	})
}

func (sc *e2eScenario) ProjectileFX(name string) {
	var greenBolt *client.Drawable
	sc.addWhen(0, name, 1200, func() bool {
		return nox_client_isConnected() && noxServer.Players.HostUnit() != nil && noxClient.ClientPlayerUnit() != nil
	}, func() {
		typesByName := map[string]uint32{
			"VioletSpark": uint32(noxClient.Things.IndByID("VioletSpark")),
			"BlueSpark":   uint32(noxClient.Things.IndByID("BlueSpark")),
			"GreenZap":    uint32(noxClient.Things.IndByID("GreenZap")),
		}
		for typeName, typeID := range typesByName {
			if typeID == 0 {
				e2eError(fmt.Errorf("projectile FX client type %s is unavailable", typeName))
				return
			}
		}
		baseline := make(map[*client.Drawable]struct{}, noxClient.Objs.Count)
		for dr := noxClient.Objs.FirstDrawable_45A060(); dr != nil; dr = dr.Next() {
			baseline[dr] = struct{}{}
		}

		playerPos := noxClient.ClientPlayerUnit().WorldPosition
		from := playerPos.Add(image.Pt(16, 16))
		to := from.Add(image.Pt(40, 30))
		for _, pos := range []image.Point{from, to} {
			if pos.X < 0 || pos.X > math.MaxUint16 || pos.Y < 0 || pos.Y > math.MaxUint16 {
				e2eError(fmt.Errorf("projectile FX position is outside packet range: %v", pos))
				return
			}
		}

		var sentryPacket [9]byte
		sentryPacket[0] = byte(netmsg.MSG_FX_SENTRY_RAY)
		binary.LittleEndian.PutUint16(sentryPacket[1:3], uint16(from.X))
		binary.LittleEndian.PutUint16(sentryPacket[3:5], uint16(from.Y))
		binary.LittleEndian.PutUint16(sentryPacket[5:7], uint16(to.X))
		binary.LittleEndian.PutUint16(sentryPacket[7:9], uint16(to.Y))
		if got := noxClient.receiveClientDatagram_48EA70(server.HostPlayerIndex, sentryPacket[:]); got != 1 {
			e2eError(fmt.Errorf("sentry-ray production packet loop returned %d, want 1", got))
			return
		}
		count := legacy.SentryRayCount4C5020()
		queuedFrom, queuedTo, ok := legacy.SentryRayAt4C5020(count - 1)
		if count < 1 || !ok || queuedFrom != from || queuedTo != to {
			e2eError(fmt.Errorf("sentry-ray queue = count:%d last:%v->%v ok:%t, want %v->%v", count, queuedFrom, queuedTo, ok, from, to))
			return
		}

		var ricochetPacket [5]byte
		ricochetPacket[0] = byte(netmsg.MSG_FX_RICOCHET)
		binary.LittleEndian.PutUint16(ricochetPacket[1:3], uint16(int16(from.X)))
		binary.LittleEndian.PutUint16(ricochetPacket[3:5], uint16(int16(from.Y)))
		if got := noxClient.receiveClientDatagram_48EA70(server.HostPlayerIndex, ricochetPacket[:]); got != 1 {
			e2eError(fmt.Errorf("ricochet production packet loop returned %d, want 1", got))
			return
		}

		const greenDuration = 6
		var greenPacket [11]byte
		greenPacket[0] = byte(netmsg.MSG_FX_GREEN_BOLT)
		binary.LittleEndian.PutUint16(greenPacket[1:3], uint16(from.X))
		binary.LittleEndian.PutUint16(greenPacket[3:5], uint16(from.Y))
		binary.LittleEndian.PutUint16(greenPacket[5:7], uint16(to.X))
		binary.LittleEndian.PutUint16(greenPacket[7:9], uint16(to.Y))
		binary.LittleEndian.PutUint16(greenPacket[9:11], greenDuration)
		if got := noxClient.receiveClientDatagram_48EA70(server.HostPlayerIndex, greenPacket[:]); got != 1 {
			e2eError(fmt.Errorf("green-bolt production packet loop returned %d, want 1", got))
			return
		}

		created := make(map[uint32][]*client.Drawable, len(typesByName))
		for dr := noxClient.Objs.FirstDrawable_45A060(); dr != nil; dr = dr.Next() {
			if _, existed := baseline[dr]; !existed {
				created[dr.TypeIDVal] = append(created[dr.TypeIDVal], dr)
			}
		}
		violet := created[typesByName["VioletSpark"]]
		blue := created[typesByName["BlueSpark"]]
		green := created[typesByName["GreenZap"]]
		if len(violet) != 1 || len(blue) != 5 || len(green) != 1 {
			e2eError(fmt.Errorf("projectile FX drawables = VioletSpark:%d BlueSpark:%d GreenZap:%d, want 1/5/1",
				len(violet), len(blue), len(green)))
			return
		}
		for typeName, drawables := range map[string][]*client.Drawable{
			"VioletSpark": violet,
			"BlueSpark":   blue,
			"GreenZap":    green,
		} {
			for i, dr := range drawables {
				if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(^uint32(0)) {
					e2eError(fmt.Errorf("%s drawable %d used a low address: %p", typeName, i, dr))
					return
				}
			}
		}
		if !violet[0].Flags().Has(object.FlagActive) {
			e2eError(fmt.Errorf("sentry-ray VioletSpark is inactive: %p flags=%#x", violet[0], uint32(violet[0].Flags())))
			return
		}
		for i, dr := range blue {
			if !dr.Flags().Has(object.FlagActive) || dr.WorldPosition != from || dr.Elevation != 20 {
				e2eError(fmt.Errorf("ricochet BlueSpark %d = pos:%v Z:%d flags:%#x, want pos:%v Z:20 active",
					i, dr.WorldPosition, dr.Elevation, uint32(dr.Flags()), from))
				return
			}
		}
		greenBolt = green[0]
		if want := greenBoltFXMidpoint48EA70(greenBoltFXState48EA70{From: from, To: to}); greenBolt.WorldPosition != want {
			e2eError(fmt.Errorf("GreenZap position = %v, want %v", greenBolt.WorldPosition, want))
			return
		}
		payload := unsafe.Slice((*byte)(unsafe.Pointer(&greenBolt.Union)), 13)
		if payload[0] != 0 || binary.LittleEndian.Uint32(payload[1:5]) != greenDuration ||
			binary.LittleEndian.Uint16(payload[5:7]) != uint16(from.X) ||
			binary.LittleEndian.Uint16(payload[7:9]) != uint16(from.Y) ||
			binary.LittleEndian.Uint16(payload[9:11]) != uint16(to.X) ||
			binary.LittleEndian.Uint16(payload[11:13]) != uint16(to.Y) {
			e2eError(fmt.Errorf("GreenZap payload = %x, want duration/endpoints %d/%v/%v", payload, greenDuration, from, to))
			return
		}
		e2eLog.Printf("PROJECTILE FX DECODED: SentryRay=%p Ricochet=%d GreenZap=%p queue=%d from=%v to=%v pointers=native",
			violet[0], len(blue), greenBolt, count, from, to)
	})
	sc.add(12, name+" render and expire", func() {
		if greenBolt == nil {
			e2eError(fmt.Errorf("projectile FX GreenZap fixture was not created"))
			return
		}
		for dr := noxClient.Objs.FirstDrawable_45A060(); dr != nil; dr = dr.Next() {
			if dr == greenBolt {
				e2eError(fmt.Errorf("GreenZap did not expire after rendering: drawable=%p", greenBolt))
				return
			}
		}
		if count := legacy.SentryRayCount4C5020(); count != 0 {
			e2eError(fmt.Errorf("sentry-ray queue was not consumed by renderer: count=%d", count))
			return
		}
		e2eLog.Printf("PROJECTILE FX RENDERED: GreenZap=%p expired=true sentry_queue=0", greenBolt)
	})
}

func (sc *e2eScenario) MiscSpellFX(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return nox_client_isConnected() && noxServer.Players.HostUnit() != nil && noxClient.ClientPlayerUnit() != nil
	}, func() {
		player := noxClient.ClientPlayerUnit()
		if player.NetCode32 > math.MaxInt16 {
			e2eError(fmt.Errorf("misc spell FX player netcode is outside packet range: %#x", player.NetCode32))
			return
		}
		code := uint16(player.NetCode32)
		switch {
		case noxClient.Objs.ByNetCodeDynamic(int(code)) == player:
		case noxClient.Objs.ByNetCodeStatic(int(code)) == player:
			code |= 0x8000
		default:
			e2eError(fmt.Errorf("misc spell FX cannot resolve player drawable %p with netcode %#x", player, code))
			return
		}

		frame := noxServer.Frame()
		originalUnion := player.Union
		var deltaPacket [6]byte
		deltaPacket[0] = byte(netmsg.MSG_FX_DELTAZ_SPELL_START)
		binary.LittleEndian.PutUint16(deltaPacket[1:3], code)
		deltaPacket[3] = 42
		deltaPacket[4] = 0xf9 // -7
		deltaPacket[5] = 9
		if got := noxClient.receiveClientDatagram_48EA70(server.HostPlayerIndex, deltaPacket[:]); got != 1 {
			player.Union = originalUnion
			e2eError(fmt.Errorf("Delta-Z production packet loop returned %d, want 1", got))
			return
		}
		delta := *player.UnionVerticalMotion()
		player.Union = originalUnion
		if delta.LastUpdateFrame != frame || math.Float32frombits(delta.HeightBits) != 42 ||
			math.Float32frombits(delta.VerticalSpeedBits) != -7 || math.Float32frombits(delta.BounceScaleBits) != 9 {
			e2eError(fmt.Errorf("Delta-Z state = frame:%d height:%g velocity:%g target:%g, want %d/42/-7/9",
				delta.LastUpdateFrame, math.Float32frombits(delta.HeightBits), math.Float32frombits(delta.VerticalSpeedBits),
				math.Float32frombits(delta.BounceScaleBits), frame))
			return
		}

		typeIDs := map[string]uint32{
			"ArrowTrap1Smoke": uint32(noxClient.Things.IndByID("ArrowTrap1Smoke")),
			"ArrowTrap2Smoke": uint32(noxClient.Things.IndByID("ArrowTrap2Smoke")),
			"HealOrb":         uint32(noxClient.Things.IndByID("HealOrb")),
		}
		for typeName, typeID := range typeIDs {
			if typeID == 0 {
				e2eError(fmt.Errorf("misc spell FX client type %s is unavailable", typeName))
				return
			}
		}
		baseline := make(map[*client.Drawable]struct{}, noxClient.Objs.Count)
		for dr := noxClient.Objs.FirstDrawable_45A060(); dr != nil; dr = dr.Next() {
			baseline[dr] = struct{}{}
		}

		origin := player.WorldPosition.Add(image.Pt(24, 16))
		target := origin.Add(image.Pt(40, 24))
		if origin.X < math.MinInt16 || origin.X > math.MaxInt16 || origin.Y < math.MinInt16 || origin.Y > math.MaxInt16 ||
			target.X < 0 || target.X > math.MaxUint16 || target.Y < 0 || target.Y > math.MaxUint16 {
			e2eError(fmt.Errorf("misc spell FX positions are outside packet range: origin=%v target=%v", origin, target))
			return
		}
		for _, variant := range []byte{1, 2} {
			var packet [6]byte
			packet[0] = byte(netmsg.MSG_FX_ARROW_TRAP)
			binary.LittleEndian.PutUint16(packet[1:3], uint16(origin.X))
			binary.LittleEndian.PutUint16(packet[3:5], uint16(origin.Y))
			packet[5] = variant
			if got := noxClient.receiveClientDatagram_48EA70(server.HostPlayerIndex, packet[:]); got != 1 {
				e2eError(fmt.Errorf("Arrow Trap variant %d production packet loop returned %d, want 1", variant, got))
				return
			}
		}

		var vampirismPacket [11]byte
		vampirismPacket[0] = byte(netmsg.MSG_FX_VAMPIRISM)
		binary.LittleEndian.PutUint16(vampirismPacket[1:3], uint16(origin.X))
		binary.LittleEndian.PutUint16(vampirismPacket[3:5], uint16(origin.Y))
		binary.LittleEndian.PutUint16(vampirismPacket[5:7], uint16(target.X))
		binary.LittleEndian.PutUint16(vampirismPacket[7:9], uint16(target.Y))
		binary.LittleEndian.PutUint16(vampirismPacket[9:11], 4)
		if got := noxClient.receiveClientDatagram_48EA70(server.HostPlayerIndex, vampirismPacket[:]); got != 1 {
			e2eError(fmt.Errorf("Vampirism production packet loop returned %d, want 1", got))
			return
		}

		created := make(map[uint32][]*client.Drawable, len(typeIDs))
		for dr := noxClient.Objs.FirstDrawable_45A060(); dr != nil; dr = dr.Next() {
			if _, existed := baseline[dr]; !existed {
				created[dr.TypeIDVal] = append(created[dr.TypeIDVal], dr)
			}
		}
		first := created[typeIDs["ArrowTrap1Smoke"]]
		second := created[typeIDs["ArrowTrap2Smoke"]]
		orbs := created[typeIDs["HealOrb"]]
		if len(first) != 1 || len(second) != 1 || len(orbs) != 2 {
			e2eError(fmt.Errorf("misc spell FX drawables = ArrowTrap1Smoke:%d ArrowTrap2Smoke:%d HealOrb:%d, want 1/1/2",
				len(first), len(second), len(orbs)))
			return
		}
		if first[0].WorldPosition != origin.Add(image.Pt(15, 0)) || second[0].WorldPosition != origin.Add(image.Pt(-3, 0)) {
			e2eError(fmt.Errorf("Arrow Trap smoke positions = %v/%v, want %v/%v", first[0].WorldPosition, second[0].WorldPosition,
				origin.Add(image.Pt(15, 0)), origin.Add(image.Pt(-3, 0))))
			return
		}
		for typeName, drawables := range map[string][]*client.Drawable{
			"ArrowTrap1Smoke": first,
			"ArrowTrap2Smoke": second,
			"HealOrb":         orbs,
		} {
			for i, dr := range drawables {
				if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(^uint32(0)) {
					e2eError(fmt.Errorf("%s drawable %d used a low address: %p", typeName, i, dr))
					return
				}
				if uint32(dr.Flags())&0x400000 == 0 {
					e2eError(fmt.Errorf("%s drawable %d is not on the transient render list: %p flags=%#x", typeName, i, dr, uint32(dr.Flags())))
					return
				}
			}
		}
		for i, orb := range orbs {
			if orb.WorldPosition.X < target.X-20 || orb.WorldPosition.X > target.X+20 || orb.WorldPosition.Y < target.Y-20 || orb.WorldPosition.Y > target.Y+20 {
				e2eError(fmt.Errorf("Vampirism orb %d position = %v, outside target radius around %v", i, orb.WorldPosition, target))
				return
			}
			payload := unsafe.Slice((*byte)(unsafe.Pointer(&orb.Union)), 15)
			if binary.LittleEndian.Uint16(payload[0:2]) != uint16(origin.X) ||
				binary.LittleEndian.Uint16(payload[2:4]) != uint16(origin.Y) ||
				payload[11] < 6 || payload[11] > 12 || payload[12] < 3 || payload[12] > 10 ||
				payload[13] != 0 || payload[14] != 0 {
				e2eError(fmt.Errorf("Vampirism orb %d payload = %x, want destination %v and valid timing", i, payload, origin))
				return
			}
		}
		e2eLog.Printf("MISC SPELL FX DECODED: DeltaZ=%p ArrowTrap=%p/%p Vampirism=%d origin=%v target=%v pointers=native",
			player, first[0], second[0], len(orbs), origin, target)
	})
	sc.add(12, name+" render", func() {
		e2eLog.Printf("MISC SPELL FX RENDERED: frames=12 crash=false")
	})
}

func e2eStockObjectDeath54E010(typeID, handler string) (*server.Object, *server.CreateSpawnObjectDeathData54E010, error) {
	typ := noxServer.Types.ByID(typeID)
	if typ == nil {
		return nil, nil, fmt.Errorf("stock object-death type %q is unavailable", typeID)
	}
	death, dataSize, ok := server.ObjectDeathHandler(handler)
	if !ok || death == nil {
		return nil, nil, fmt.Errorf("stock object-death handler %q is unavailable", handler)
	}
	wantSize := unsafe.Sizeof(server.CreateSpawnObjectDeathData54E010{})
	if dataSize != wantSize {
		return nil, nil, fmt.Errorf("stock object-death handler %q data size = %d, want %d", handler, dataSize, wantSize)
	}
	if typ.Death != death || typ.DeathData == nil {
		return nil, nil, fmt.Errorf("thing.bin type %q death contract = callback:%p data:%p, want %s/%p", typeID, typ.Death, typ.DeathData, handler, death)
	}
	obj := noxServer.NewObjectByTypeID(typeID)
	if obj == nil {
		return nil, nil, fmt.Errorf("cannot create stock object-death type %q", typeID)
	}
	if obj.Death != death || obj.DeathData != typ.DeathData {
		return nil, nil, fmt.Errorf("stock object %q copied death contract = callback:%p data:%p, want %p/%p", typeID, obj.Death, obj.DeathData, death, typ.DeathData)
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(obj.CObj()) <= math.MaxUint32 {
		return nil, nil, fmt.Errorf("stock object %q used a low address: %p", typeID, obj.CObj())
	}
	return obj, (*server.CreateSpawnObjectDeathData54E010)(obj.DeathData), nil
}

func e2eObjectDeathTypeID54E010(data *server.CreateSpawnObjectDeathData54E010) string {
	end := bytes.IndexByte(data.TypeID[:], 0)
	if end < 0 {
		end = len(data.TypeID)
	}
	return string(data.TypeID[:end])
}

func (sc *e2eScenario) ObjectDeathSpawns(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return nox_client_isConnected() && noxServer.Players.HostUnit() != nil
	}, func() {
		player := noxServer.Players.HostUnit()
		chest, chestData, err := e2eStockObjectDeath54E010("Chest1", "SpawnObjectDie")
		if err != nil {
			e2eError(err)
			return
		}
		if got := e2eObjectDeathTypeID54E010(chestData); got != "NULL" || chestData.Sound == 0 {
			e2eError(fmt.Errorf("Chest1 parsed death data = type:%q sound:%d, want NULL/nonzero", got, chestData.Sound))
			return
		}
		chestPos := player.Pos().Add(types.Ptf(48, 0))
		noxServer.CreateObjectAt(chest, nil, chestPos)
		noxServer.ObjectsAddPending()
		if chest.Collide == nil || !chest.Flags().Has(object.FlagActive) || chest.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			e2eError(fmt.Errorf("Chest1 fixture is not collision-ready: object=%p collide=%p flags=%#x", chest, chest.Collide, uint32(chest.Flags())))
			return
		}
		collision := [2]float32{3.5, -8.25}
		collisionPtr := unsafe.Pointer(&collision[0])
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(collisionPtr) <= math.MaxUint32 {
			e2eError(fmt.Errorf("Chest1 collision record used a low address: %p", collisionPtr))
			return
		}
		chest.CallCollide(int(uintptr(player.CObj())), int(uintptr(collisionPtr)))
		if collision != [2]float32{3.5, -8.25} {
			e2eError(fmt.Errorf("Chest1 collision record changed to %v", collision))
			return
		}
		if !chest.Flags().Has(object.FlagDead) || chest.Flags().Has(object.FlagDestroyed) || chest.DeathData != unsafe.Pointer(chestData) {
			e2eError(fmt.Errorf("SpawnObjectDie result = flags:%#x data:%p, want DEAD without DESTROYED and data %p", uint32(chest.Flags()), chest.DeathData, chestData))
			return
		}

		crate, crateData, err := e2eStockObjectDeath54E010("Crate1", "CreateObjectDie")
		if err != nil {
			e2eError(err)
			return
		}
		spawnedType := e2eObjectDeathTypeID54E010(crateData)
		if spawnedType != "CrateBreaking1" || crateData.Sound == 0 {
			e2eError(fmt.Errorf("Crate1 parsed death data = type:%q sound:%d, want CrateBreaking1/nonzero", spawnedType, crateData.Sound))
			return
		}
		cratePos := player.Pos().Add(types.Ptf(-48, 0))
		noxServer.CreateObjectAt(crate, nil, cratePos)
		noxServer.ObjectsAddPending()
		baseline := make(map[*server.Object]struct{})
		for _, obj := range noxServer.S().Objs.AllObjects() {
			baseline[obj] = struct{}{}
		}
		server.CallObjectDeath(crate.Death, crate)
		noxServer.ObjectsAddPending()
		if !crate.Flags().Has(object.FlagDestroyed) || crate.Flags().Has(object.FlagDead) || crate.DeathData != unsafe.Pointer(crateData) {
			e2eError(fmt.Errorf("CreateObjectDie result = flags:%#x data:%p, want DESTROYED without DEAD and data %p", uint32(crate.Flags()), crate.DeathData, crateData))
			return
		}
		var spawned []*server.Object
		for _, obj := range noxServer.S().Objs.AllObjects() {
			if _, ok := baseline[obj]; ok {
				continue
			}
			typ := obj.ObjectTypeC()
			if typ != nil && typ.ID() == spawnedType && obj.Pos() == cratePos {
				spawned = append(spawned, obj)
			}
		}
		if len(spawned) != 1 || !spawned[0].Flags().Has(object.FlagActive) {
			e2eError(fmt.Errorf("CreateObjectDie spawned %q objects = %d, want one active object at %v", spawnedType, len(spawned), cratePos))
			return
		}
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(spawned[0].CObj()) <= math.MaxUint32 {
			e2eError(fmt.Errorf("CreateObjectDie spawned object used a low address: %p", spawned[0]))
			return
		}

		stockDeathObject := func(handler string) (*server.Object, string, error) {
			death, dataSize, ok := server.ObjectDeathHandler(handler)
			if !ok || death == nil || dataSize != 0 {
				return nil, "", fmt.Errorf("object-death handler %q = %p/%d/%t, want non-nil/0/true", handler, death, dataSize, ok)
			}
			for _, typ := range noxServer.Types.List() {
				if typ.Death != death {
					continue
				}
				obj := noxServer.NewObjectByTypeID(typ.ID())
				if obj == nil {
					return nil, "", fmt.Errorf("cannot create %s stock type %q", handler, typ.ID())
				}
				if obj.Death != death {
					return nil, "", fmt.Errorf("%s stock type %q copied callback %p, want %p", handler, typ.ID(), obj.Death, death)
				}
				if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(obj.CObj()) <= math.MaxUint32 {
					return nil, "", fmt.Errorf("%s stock object used a low address: %p", handler, obj)
				}
				return obj, typ.ID(), nil
			}
			return nil, "", fmt.Errorf("thing.bin has no stock type using %s", handler)
		}
		objectBaseline := func() map[*server.Object]struct{} {
			out := make(map[*server.Object]struct{})
			for _, obj := range noxServer.S().Objs.AllObjects() {
				out[obj] = struct{}{}
			}
			return out
		}
		newObjects := func(before map[*server.Object]struct{}) []*server.Object {
			var out []*server.Object
			for _, obj := range noxServer.S().Objs.AllObjects() {
				if _, ok := before[obj]; !ok {
					out = append(out, obj)
				}
			}
			return out
		}

		barrelDeath, barrelDataSize, ok := server.ObjectDeathHandler("BarrelDie")
		if !ok || barrelDeath == nil || barrelDataSize != 0 {
			e2eError(fmt.Errorf("object-death handler BarrelDie = %p/%d/%t, want non-nil/0/true", barrelDeath, barrelDataSize, ok))
			return
		}
		var barrel *server.Object
		var barrelType string
		for _, typ := range noxServer.Types.List() {
			if !strings.HasPrefix(typ.ID(), "Barrel") || typ.ID() == "BarrelBreaking" {
				continue
			}
			barrel = noxServer.NewObjectByTypeID(typ.ID())
			if barrel != nil {
				barrelType = typ.ID()
				break
			}
		}
		if barrel == nil {
			e2eError(fmt.Errorf("thing.bin has no constructible Barrel source type"))
			return
		}
		barrel.Death = barrelDeath
		barrelPos := player.Pos().Add(types.Ptf(48, 0))
		noxServer.CreateObjectAt(barrel, nil, barrelPos)
		noxServer.ObjectsAddPending()
		barrelBaseline := objectBaseline()
		server.CallObjectDeath(barrel.Death, barrel)
		noxServer.ObjectsAddPending()
		var barrelBreaking []*server.Object
		for _, obj := range newObjects(barrelBaseline) {
			if typ := obj.ObjectTypeC(); typ != nil && typ.ID() == "BarrelBreaking" && obj.Pos() == barrelPos {
				barrelBreaking = append(barrelBreaking, obj)
			}
		}
		if !barrel.Flags().Has(object.FlagDestroyed) || len(barrelBreaking) != 1 {
			e2eError(fmt.Errorf("BarrelDie result = flags:%#x breaking:%d, want DESTROYED and one BarrelBreaking", uint32(barrel.Flags()), len(barrelBreaking)))
			return
		}

		polyp, polypType, err := stockDeathObject("PolypDie")
		if err != nil {
			e2eError(err)
			return
		}
		polypPos := player.Pos().Add(types.Ptf(0, 48))
		noxServer.CreateObjectAt(polyp, nil, polypPos)
		noxServer.ObjectsAddPending()
		polypBaseline := objectBaseline()
		server.CallObjectDeath(polyp.Death, polyp)
		noxServer.ObjectsAddPending()
		var clouds []*server.Object
		for _, obj := range newObjects(polypBaseline) {
			if typ := obj.ObjectTypeC(); typ != nil && typ.ID() == "ToxicCloud" && obj.Pos() == polypPos {
				clouds = append(clouds, obj)
			}
		}
		if !polyp.Flags().Has(object.FlagDestroyed) || len(clouds) != 1 || clouds[0].UpdateData == nil ||
			(*server.ToxicCloudUpdateData)(clouds[0].UpdateData).Duration <= 0 {
			e2eError(fmt.Errorf("PolypDie result = source_flags:%#x clouds:%d update:%p", uint32(polyp.Flags()), len(clouds), func() unsafe.Pointer {
				if len(clouds) == 0 {
					return nil
				}
				return clouds[0].UpdateData
			}()))
			return
		}

		marker, markerType, err := stockDeathObject("MarkerDie")
		if err != nil {
			e2eError(err)
			return
		}
		playerUpdate := player.UpdateDataPlayer()
		markerSlot := -1
		for index, value := range playerUpdate.TeleportMarkers {
			if value == nil {
				markerSlot = index
				break
			}
		}
		if markerSlot < 0 {
			e2eError(fmt.Errorf("host player has no free marker slot: %v", playerUpdate.TeleportMarkers))
			return
		}
		marker.ObjOwner = player
		playerUpdate.TeleportMarkers[markerSlot] = marker
		markerPos := player.Pos().Add(types.Ptf(0, -48))
		noxServer.CreateObjectAt(marker, player, markerPos)
		noxServer.ObjectsAddPending()
		server.CallObjectDeath(marker.Death, marker)
		if !marker.Flags().Has(object.FlagDestroyed) || playerUpdate.TeleportMarkers[markerSlot] != nil {
			e2eError(fmt.Errorf("MarkerDie result = flags:%#x slot:%d value:%p", uint32(marker.Flags()), markerSlot, playerUpdate.TeleportMarkers[markerSlot]))
			return
		}

		boulder, boulderType, err := stockDeathObject("BoulderDie")
		if err != nil {
			e2eError(err)
			return
		}
		boulderPos := player.Pos().Add(types.Ptf(72, 48))
		noxServer.CreateObjectAt(boulder, nil, boulderPos)
		noxServer.ObjectsAddPending()
		boulderBaseline := objectBaseline()
		server.CallObjectDeath(boulder.Death, boulder)
		noxServer.ObjectsAddPending()
		debris := newObjects(boulderBaseline)
		if !boulder.Flags().Has(object.FlagDestroyed) || len(debris) < 20 || len(debris) > 30 {
			e2eError(fmt.Errorf("BoulderDie result = flags:%#x debris:%d, want DESTROYED and 20..30", uint32(boulder.Flags()), len(debris)))
			return
		}
		for index, part := range debris {
			typ := part.ObjectTypeC()
			if typ == nil || (typ.ID() != "BigRock" && typ.ID() != "MediumRock" && typ.ID() != "SmallRock") ||
				!part.Flags().Has(object.FlagBouncy) {
				e2eError(fmt.Errorf("BoulderDie debris %d = %p/%v flags:%#x", index, part, typ, uint32(part.Flags())))
				return
			}
		}

		generator, generatorType, err := stockDeathObject("MonsterGeneratorDie")
		if err != nil {
			e2eError(err)
			return
		}
		generatorPos := player.Pos().Add(types.Ptf(-72, 48))
		generator.DamageSource = player
		noxServer.CreateObjectAt(generator, nil, generatorPos)
		noxServer.ObjectsAddPending()
		if generator.UpdateData == nil {
			e2eError(fmt.Errorf("MonsterGeneratorDie stock type %q has nil update data", generatorType))
			return
		}
		generatorBaseline := objectBaseline()
		server.CallObjectDeath(generator.Death, generator)
		noxServer.ObjectsAddPending()
		var destroyedGenerators []*server.Object
		for _, obj := range newObjects(generatorBaseline) {
			if typ := obj.ObjectTypeC(); typ != nil && typ.ID() == "DestroyedGenerator" && obj.Pos() == generatorPos {
				destroyedGenerators = append(destroyedGenerators, obj)
			}
		}
		if !generator.Flags().Has(object.FlagDestroyed) || len(destroyedGenerators) != 1 {
			e2eError(fmt.Errorf("MonsterGeneratorDie result = flags:%#x destroyed_generators:%d", uint32(generator.Flags()), len(destroyedGenerators)))
			return
		}

		e2eLog.Printf("OBJECT DEATH SPAWNS: chest=%p crate=%p spawned=%p/%s barrel=%p/%s breaking=%p polyp=%p/%s cloud=%p marker=%p/%s boulder=%p/%s debris=%d generator=%p/%s destroyed=%p pointers=native",
			chest, crate, spawned[0], spawnedType, barrel, barrelType, barrelBreaking[0], polyp, polypType, clouds[0], marker, markerType, boulder, boulderType, len(debris), generator, generatorType, destroyedGenerators[0])
	})
}

func (sc *e2eScenario) SpawnMonster(typeID string, offset image.Point, name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil
	}, func() {
		if e2e.monster != nil {
			e2eError(fmt.Errorf("monster fixture is already active: %p", e2e.monster))
			return
		}
		typ := noxServer.Types.ByID(typeID)
		if typ == nil {
			e2eError(fmt.Errorf("unknown monster fixture type %q", typeID))
			return
		}
		if !typ.Class().Has(object.ClassMonster) {
			e2eError(fmt.Errorf("monster fixture type %q has class %v", typeID, typ.Class()))
			return
		}
		player := noxServer.Players.HostUnit()
		monster := noxServer.NewObjectByTypeID(typeID)
		if monster == nil {
			e2eError(fmt.Errorf("cannot create monster fixture %q", typeID))
			return
		}
		pos := player.Pos().Add(types.Ptf(float32(offset.X), float32(offset.Y)))
		noxServer.CreateObjectAt(monster, nil, pos)
		noxServer.ObjectsAddPending()
		if monster.UpdateData == nil || monster.Flags().Has(object.FlagDestroyed) {
			e2eError(fmt.Errorf("monster fixture %q was not initialized: update=%p flags=%v", typeID, monster.UpdateData, monster.Flags()))
			return
		}
		e2e.monster = monster
		e2e.monsterPlayerHP = 0
		e2e.urchinStoneSeen = false
		e2e.urchinFleeSeen = false
		e2e.urchinFleeFrame = 0
		e2e.urchinFleeOrigin = types.Pointf{}
		e2e.urchinFleeThreat = types.Pointf{}
		e2e.urchinFleeDistance = 0
		e2e.urchinRangedOffset = types.Pointf{}
		e2e.urchinMagicMissileSeen = false
		e2e.urchinMagicHealth = 0
		if player.HealthData != nil {
			e2e.monsterPlayerHP = player.HealthData.Cur
		}
		e2e.monsterShield = nil
		e2e.monsterShieldHP = 0
		e2e.monsterShieldCarry = 0
		for item := player.InvFirstItem; item != nil; item = item.InvNextItem {
			if item.Flags().Has(object.FlagEquipped) && uint32(item.ObjSubClass)&2 != 0 && item.HealthData != nil {
				e2e.monsterShield = item
				e2e.monsterShieldHP = item.HealthData.Cur
				if item.UpdateData != nil {
					e2e.monsterShieldCarry = item.UpdateDataWeaponArmor().DurabilityCarryBits
				}
				break
			}
		}
		e2e.monsterWorldTarget = nil
		e2e.monsterWorldTargetHP = 0
		if targetType := noxServer.Types.ByID("AirshipCaptain"); targetType != nil {
			bestDistance := math.MaxFloat64
			for candidate := noxServer.Objs.First(); candidate != nil; candidate = candidate.Next() {
				if int(candidate.TypeInd) != targetType.Ind() || candidate.HealthData == nil ||
					candidate.HealthData.Cur == 0 || candidate.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
					continue
				}
				delta := candidate.WorldPosition.Sub(monster.WorldPosition)
				distance := float64(delta.X*delta.X + delta.Y*delta.Y)
				if distance < bestDistance {
					bestDistance = distance
					e2e.monsterWorldTarget = candidate
					e2e.monsterWorldTargetHP = candidate.HealthData.Cur
				}
			}
		}
		update := monster.UpdateDataMonster()
		update.PreferredEnemy = player
		direction := server.DirFromVec(player.WorldPosition.Sub(monster.WorldPosition))
		monster.FacingDirection = direction
		monster.NextFacingDirection = direction
		actions := make([]string, 0, int(update.AIStackIndex)+1)
		for i := 0; i <= int(update.AIStackIndex) && i < len(update.AIStack); i++ {
			actions = append(actions, update.AIStack[i].Type().String())
		}
		var healthCur, healthMax, healthBase uint16
		if monster.HealthData != nil {
			healthCur = monster.HealthData.Cur
			healthMax = monster.HealthData.Max
			healthBase = monster.HealthData.Baseline
		}
		var defStatus object.MonsterStatus
		var meleeRange, missileRange float32
		if update.MonsterDef != nil {
			defStatus = update.MonsterDef.DefaultStatusFlags
			meleeRange = update.MonsterDef.MeleeAttackRange
			missileRange = update.MonsterDef.MissileAttackRange
		}
		e2eLog.Printf("MONSTER FIXTURE: type=%s object=%p netcode=%d player_pos=(%.3f,%.3f) monster_pos=(%.3f,%.3f)",
			typeID, monster, monster.NetCode, player.WorldPosition.X, player.WorldPosition.Y, monster.WorldPosition.X, monster.WorldPosition.Y)
		if player.UpdateData != nil && player.Class().Has(object.ClassPlayer) {
			playerUpdate := player.UpdateDataPlayer()
			playerInfo := playerUpdate.Player
			var armorEquip, weaponEquip, playerStatus uint32
			if playerInfo != nil {
				armorEquip = playerInfo.ArmorEquip
				weaponEquip = playerInfo.WeaponEquip
				playerStatus = playerInfo.StatusFlags
			}
			items := make([]string, 0)
			for item := player.InvFirstItem; item != nil; item = item.InvNextItem {
				itemType := fmt.Sprintf("#%d", item.TypeInd)
				if typ := noxServer.Types.ByInd(int(item.TypeInd)); typ != nil {
					itemType = typ.ID()
				}
				defend := 0
				if item.InitData != nil && item.Class().HasAny(object.ClassWeapon|object.ClassArmor|object.ClassWand) {
					for _, modifier := range item.InitDataModifier().Modifiers {
						if modifier != nil && modifier.Defend.Callback != nil {
							defend++
						}
					}
				}
				items = append(items, fmt.Sprintf("%s(flags=%#x,class=%#x,defend=%d)",
					itemType, uint32(item.ObjFlags), uint32(item.ObjClass), defend))
			}
			var playerHealthCur, playerHealthMax uint16
			if player.HealthData != nil {
				playerHealthCur, playerHealthMax = player.HealthData.Cur, player.HealthData.Max
			}
			e2eLog.Printf("PLAYER COMBAT STATE: object=%p flags=%#x state=%d field75=%#x field76=%#x status=%#x health=%d/%d armor_value=%g buffs=%#x weapon=%#x armor=%#x inventory=[%s]",
				player, uint32(player.ObjFlags), playerUpdate.State, playerUpdate.LastHitCode, playerUpdate.LastHitKind,
				playerStatus, playerHealthCur, playerHealthMax, math.Float32frombits(playerUpdate.ArmorAbsorptionBits), player.Buffs,
				weaponEquip, armorEquip, strings.Join(items, ","))
		}
		e2eLog.Printf("MONSTER FIXTURE STATE: frame=%d flags=%#x class=%#x subclass=%#x stack=%d[%s] field137=%d status=%#x def_status=%#x aggression=%g sight=%g flee=%g retreat=%g speed=%g health=%d/%d base=%d melee_range=%g missile_range=%g current=%p preferred=%p seen=%d buffs=%#x weapon=%#x armor=%#x",
			noxServer.Frame(), uint32(monster.ObjFlags), uint32(monster.ObjClass), uint32(monster.ObjSubClass),
			update.AIStackIndex, strings.Join(actions, ","), update.ActionResetFrame, uint32(update.StatusFlags), uint32(defStatus),
			update.Aggression, update.SightRange, update.FleeRange, update.RetreatLevel, monster.BaseMovementSpeed,
			healthCur, healthMax, healthBase, meleeRange, missileRange, update.CurrentEnemy, update.PreferredEnemy,
			update.SightTargetCount, monster.Buffs, update.WeaponEquipFlags, update.ArmorEquipFlags)
		if target := e2e.monsterWorldTarget; target != nil {
			delta := target.WorldPosition.Sub(monster.WorldPosition)
			e2eLog.Printf("MONSTER WORLD TARGET: type=AirshipCaptain object=%p health=%d/%d distance=%.3f",
				target, target.HealthData.Cur, target.HealthData.Max,
				math.Hypot(float64(delta.X), float64(delta.Y)))
		}
	})
}

// SelectPlacedMonster binds the encounter fixture to a monster loaded from the
// campaign map and moves that object next to the host player. Unlike
// SpawnMonster, this preserves the map object's original init data, AI stack,
// script links, and per-map property overrides so headless tests exercise the
// same activation state as a normal campaign approach.
func (sc *e2eScenario) SelectPlacedMonster(typeID string, offset image.Point, name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil
	}, func() {
		if e2e.monster != nil {
			e2eError(fmt.Errorf("monster fixture is already active: %p", e2e.monster))
			return
		}
		typ := noxServer.Types.ByID(typeID)
		if typ == nil {
			e2eError(fmt.Errorf("unknown placed monster type %q", typeID))
			return
		}
		if !typ.Class().Has(object.ClassMonster) {
			e2eError(fmt.Errorf("placed monster type %q has class %v", typeID, typ.Class()))
			return
		}

		player := noxServer.Players.HostUnit()
		var monster *server.Object
		bestDistance := math.MaxFloat64
		count := 0
		for candidate := noxServer.Objs.First(); candidate != nil; candidate = candidate.Next() {
			if int(candidate.TypeInd) != typ.Ind() || candidate.UpdateData == nil ||
				candidate.HealthData == nil || candidate.HealthData.Cur == 0 ||
				candidate.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
				continue
			}
			count++
			delta := candidate.WorldPosition.Sub(player.WorldPosition)
			distance := float64(delta.X*delta.X + delta.Y*delta.Y)
			if distance < bestDistance {
				bestDistance = distance
				monster = candidate
			}
		}
		if monster == nil {
			e2eError(fmt.Errorf("no live placed monster of type %q (objects=%d)", typeID, count))
			return
		}

		e2e.monster = monster
		e2e.monsterWorldTarget = nil
		e2e.monsterWorldTargetHP = 0
		originalMonsterPos := monster.WorldPosition
		pos := player.WorldPosition.Add(types.Ptf(float32(offset.X), float32(offset.Y)))
		asObjectS(monster).SetPos(pos)
		monster.NextPosition = pos
		monster.PreviousPosition = pos
		monster.HorizontalVelocity = types.Pointf{}
		monster.MovementForce = types.Pointf{}
		monster.ExternalAccel = types.Pointf{}

		update := monster.UpdateDataMonster()
		actions := make([]string, 0, int(update.AIStackIndex)+1)
		for i := 0; i <= int(update.AIStackIndex) && i < len(update.AIStack); i++ {
			actions = append(actions, update.AIStack[i].Type().String())
		}
		var healthCur, healthMax, healthBase uint16
		if monster.HealthData != nil {
			healthCur = monster.HealthData.Cur
			healthMax = monster.HealthData.Max
			healthBase = monster.HealthData.Baseline
		}
		var defStatus object.MonsterStatus
		var meleeRange, missileRange float32
		if update.MonsterDef != nil {
			defStatus = update.MonsterDef.DefaultStatusFlags
			meleeRange = update.MonsterDef.MeleeAttackRange
			missileRange = update.MonsterDef.MissileAttackRange
		}
		e2eLog.Printf("PLACED MONSTER: type=%s count=%d object=%p netcode=%d original_monster_pos=(%.3f,%.3f) player_pos=(%.3f,%.3f) monster_pos=(%.3f,%.3f) original_distance=%.3f can_see=%t",
			typeID, count, monster, monster.NetCode, originalMonsterPos.X, originalMonsterPos.Y,
			player.WorldPosition.X, player.WorldPosition.Y, monster.WorldPosition.X, monster.WorldPosition.Y, math.Sqrt(bestDistance), monster.CanSee(player))
		e2eLog.Printf("PLACED MONSTER STATE: frame=%d flags=%#x class=%#x subclass=%#x stack=%d[%s] field137=%d status=%#x def_status=%#x aggression=%g sight=%g flee=%g retreat=%g speed=%g health=%d/%d base=%d melee_range=%g missile_range=%g current=%p preferred=%p seen=%d buffs=%#x weapon=%#x armor=%#x",
			noxServer.Frame(), uint32(monster.ObjFlags), uint32(monster.ObjClass), uint32(monster.ObjSubClass),
			update.AIStackIndex, strings.Join(actions, ","), update.ActionResetFrame, uint32(update.StatusFlags), uint32(defStatus),
			update.Aggression, update.SightRange, update.FleeRange, update.RetreatLevel, monster.BaseMovementSpeed,
			healthCur, healthMax, healthBase, meleeRange, missileRange, update.CurrentEnemy, update.PreferredEnemy,
			update.SightTargetCount, monster.Buffs, update.WeaponEquipFlags, update.ArmorEquipFlags)
	})
}

func (sc *e2eScenario) AssertMonsterEncounter(name string) {
	sc.add(0, name, func() {
		player := noxServer.Players.HostUnit()
		monster := e2e.monster
		if player == nil || monster == nil {
			e2eError(fmt.Errorf("monster encounter fixture is unavailable: player=%p monster=%p", player, monster))
			return
		}
		if monster.Flags().Has(object.FlagDestroyed) {
			e2eError(fmt.Errorf("monster encounter fixture was destroyed before assertion"))
			return
		}
		update := monster.UpdateDataMonster()
		engaged := update.CurrentEnemy == player || update.PreferredEnemy == player
		for i := 0; !engaged && i < int(update.SightTargetCount) && i < len(update.SightTargets); i++ {
			engaged = update.SightTargets[i] == player
		}
		if !engaged {
			e2eError(fmt.Errorf("monster did not acquire player: current=%p preferred=%p seen=%d player=%p", update.CurrentEnemy, update.PreferredEnemy, update.SightTargetCount, player))
			return
		}
		wireCode := noxServer.GetUnitNetCode(monster)
		if wireCode <= 0 || wireCode > int(^uint16(0)) {
			e2eError(fmt.Errorf("monster wire code = %#x", wireCode))
			return
		}
		drawable := noxClient.Objs.ByNetCode(uint16(wireCode))
		if drawable == nil || !drawable.Class().Has(object.ClassMonster) {
			e2eError(fmt.Errorf("monster client drawable = %p for wire code %#x", drawable, wireCode))
			return
		}
		delta := monster.Pos().Sub(player.Pos())
		distance := math.Hypot(float64(delta.X), float64(delta.Y))
		e2eLog.Printf("MONSTER ENCOUNTER: object=%p drawable=%p netcode=%d current=%p preferred=%p seen=%d distance=%.3f",
			monster, drawable, wireCode, update.CurrentEnemy, update.PreferredEnemy, update.SightTargetCount, distance)
	})
}

func (sc *e2eScenario) WaitUrchinProjectileDamage(name string) {
	sc.addWhen(0, name, 2400, func() bool {
		player, monster := noxServer.Players.HostUnit(), e2e.monster
		if player == nil || player.HealthData == nil || monster == nil {
			return false
		}
		for _, missile := range noxServer.Objs.AllMissiles() {
			typ := missile.ObjectTypeC()
			if typ != nil && typ.ID() == "ThrowingStone" && missile.ObjOwner == monster {
				e2e.urchinStoneSeen = true
			}
		}
		if delta, ok := legacy.HealthChangeForDrawable(uint32(noxServer.GetUnitNetCode(player))); ok && delta < 0 {
			e2e.urchinPlayerDamageSeen = true
			e2e.urchinPlayerDamage = delta
		}
		return e2e.urchinStoneSeen && e2e.urchinPlayerDamageSeen && player.HealthData.Cur < e2e.monsterPlayerHP
	}, func() {
		player, monster := noxServer.Players.HostUnit(), e2e.monster
		if player == nil || player.HealthData == nil || monster == nil || !e2e.urchinStoneSeen || !e2e.urchinPlayerDamageSeen ||
			player.HealthData.Cur >= e2e.monsterPlayerHP {
			e2eError(fmt.Errorf("Urchin projectile damage missing: player=%p monster=%p stone=%t number=%t delta=%d health=%d->%d",
				player, monster, e2e.urchinStoneSeen, e2e.urchinPlayerDamageSeen, e2e.urchinPlayerDamage,
				e2e.monsterPlayerHP, func() uint16 {
					if player != nil && player.HealthData != nil {
						return player.HealthData.Cur
					}
					return 0
				}()))
			return
		}
		e2eLog.Printf("URCHIN PROJECTILE DAMAGE: monster=%p stone_seen=%t damage_number=%d player_health=%d->%d frame=%d",
			monster, e2e.urchinStoneSeen, e2e.urchinPlayerDamage, e2e.monsterPlayerHP, player.HealthData.Cur, noxServer.Frame())
	})
}

func (sc *e2eScenario) PrepareUrchinRangedAttack(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player, monster := noxServer.Players.HostUnit(), e2e.monster
		return player != nil && player.HealthData != nil && monster != nil &&
			monster.UpdateData != nil && monster.HealthData != nil && monster.HealthData.Cur != 0 &&
			!monster.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player, monster := noxServer.Players.HostUnit(), e2e.monster
		typ := monster.ObjectTypeC()
		if typ == nil || typ.ID() != "Urchin" {
			e2eError(fmt.Errorf("Urchin ranged fixture has type %v", typ))
			return
		}

		// Multiplayer test maps may have walls immediately beside their player
		// start. Find a ranged position with an actual interaction line so this
		// fixture exercises the Urchin attack rather than map-specific sight
		// acquisition.
		offsets := []types.Pointf{
			types.Ptf(96, 0), types.Ptf(-96, 0), types.Ptf(0, 96), types.Ptf(0, -96),
			types.Ptf(72, 72), types.Ptf(-72, 72), types.Ptf(72, -72), types.Ptf(-72, -72),
		}
		visible := false
		for _, offset := range offsets {
			pos := player.WorldPosition.Add(offset)
			asObjectS(monster).SetPos(pos)
			monster.NextPosition, monster.PreviousPosition = pos, pos
			monster.HorizontalVelocity, monster.MovementForce, monster.ExternalAccel = types.Pointf{}, types.Pointf{}, types.Pointf{}
			if noxServer.S().CanSee(monster, player, 0) && noxServer.S().CanInteract(monster, player, 0) {
				visible = true
				break
			}
		}
		if !visible {
			e2eError(fmt.Errorf("cannot find visible ranged position for Urchin around player at %v", player.WorldPosition))
			return
		}
		e2e.urchinRangedOffset = monster.WorldPosition.Sub(player.WorldPosition)

		update := monster.UpdateDataMonster()
		if update.FleeRange <= 0 || update.MonsterDef == nil || update.MonsterDef.MissileAttackRange <= 0 {
			e2eError(fmt.Errorf("Urchin combat definition is invalid: flee=%g def=%p", update.FleeRange, update.MonsterDef))
			return
		}
		update.ClearSightTargets_4D1F00()
		if !update.AppendSightTarget_5287B0(player) {
			e2eError(fmt.Errorf("cannot add player to Urchin sight list"))
			return
		}
		update.CurrentEnemy, update.PreferredEnemy = player, player
		direction := server.DirFromVec(player.WorldPosition.Sub(monster.WorldPosition))
		monster.FacingDirection, monster.NextFacingDirection = direction, direction
		asObjectS(player).SetHealth(int(player.HealthData.Max))
		e2e.monsterPlayerHP = player.HealthData.Cur
		noxServer.S().MonsterSetFightTarget515D30(monster, player)
		update.CurrentEnemy = player
		e2e.urchinStoneSeen = false
		e2e.urchinPlayerDamageSeen = false
		e2e.urchinPlayerDamage = 0
		if !update.HasAction(ai.ACTION_FIGHT) {
			e2eError(fmt.Errorf("Urchin fight action was not scheduled: stack=%d", update.AIStackIndex))
			return
		}
		delta := monster.WorldPosition.Sub(player.WorldPosition)
		e2eLog.Printf("URCHIN RANGED ATTACK PREPARED: monster=%p player=%p frame=%d distance=%.3f missile_range=%g flee_range=%g health=%d stack=%d",
			monster, player, noxServer.Frame(), math.Hypot(float64(delta.X), float64(delta.Y)),
			update.MonsterDef.MissileAttackRange, update.FleeRange, e2e.monsterPlayerHP, update.AIStackIndex)
	})
}

func (sc *e2eScenario) PrepareUrchinFlee(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player, monster := noxServer.Players.HostUnit(), e2e.monster
		return e2e.urchinStoneSeen && player != nil && player.HealthData != nil &&
			monster != nil && monster.UpdateData != nil && monster.HealthData != nil &&
			monster.HealthData.Cur != 0 && !monster.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player, monster := noxServer.Players.HostUnit(), e2e.monster
		update := monster.UpdateDataMonster()
		if update.FleeRange <= 0 {
			e2eError(fmt.Errorf("Urchin flee range = %g, want positive", update.FleeRange))
			return
		}
		asObjectS(player).SetHealth(int(player.HealthData.Max))
		monster.ClearActionStack()
		pos := player.WorldPosition.Add(types.Ptf(20, 0))
		asObjectS(monster).SetPos(pos)
		monster.NextPosition, monster.PreviousPosition = pos, pos
		monster.HorizontalVelocity, monster.MovementForce, monster.ExternalAccel = types.Pointf{}, types.Pointf{}, types.Pointf{}
		update.CurrentEnemy, update.PreferredEnemy = player, player
		if cooldown := 3 * noxServer.TickRate(); noxServer.Frame() >= cooldown {
			update.MoveAttemptFrame = noxServer.Frame() - cooldown
		} else {
			update.MoveAttemptFrame = 0
		}
		direction := server.DirFromVec(player.WorldPosition.Sub(monster.WorldPosition))
		monster.FacingDirection, monster.NextFacingDirection = direction, direction
		e2e.urchinFleeSeen = false
		e2e.urchinFleeFrame = 0
		e2e.urchinFleeOrigin = monster.WorldPosition
		e2e.urchinFleeThreat = player.WorldPosition
		delta := monster.WorldPosition.Sub(player.WorldPosition)
		e2e.urchinFleeDistance = math.Hypot(float64(delta.X), float64(delta.Y))
		e2eLog.Printf("URCHIN FLEE PREPARED: monster=%p player=%p frame=%d range=%g distance=%.3f stack=%d",
			monster, player, noxServer.Frame(), update.FleeRange, e2e.urchinFleeDistance, update.AIStackIndex)
	})
}

func (sc *e2eScenario) WaitUrchinFlee(name string) {
	sc.addWhen(0, name, 2400, func() bool {
		player, monster := noxServer.Players.HostUnit(), e2e.monster
		if player == nil || monster == nil || monster.UpdateData == nil {
			return false
		}
		update := monster.UpdateDataMonster()
		if update.HasAction(ai.ACTION_FLEE) {
			e2e.urchinFleeSeen = true
			if e2e.urchinFleeFrame == 0 {
				e2e.urchinFleeFrame = noxServer.Frame()
			}
		}
		delta := monster.WorldPosition.Sub(player.WorldPosition)
		distance := math.Hypot(float64(delta.X), float64(delta.Y))
		return e2e.urchinFleeSeen && distance >= e2e.urchinFleeDistance+20
	}, func() {
		player, monster := noxServer.Players.HostUnit(), e2e.monster
		if player == nil || monster == nil || !e2e.urchinFleeSeen {
			e2eError(fmt.Errorf("Urchin did not enter ACTION_FLEE: player=%p monster=%p seen=%t",
				player, monster, e2e.urchinFleeSeen))
			return
		}
		delta := monster.WorldPosition.Sub(player.WorldPosition)
		distance := math.Hypot(float64(delta.X), float64(delta.Y))
		away := monster.WorldPosition.Sub(e2e.urchinFleeOrigin)
		threatToOrigin := e2e.urchinFleeOrigin.Sub(e2e.urchinFleeThreat)
		dot := float64(away.X*threatToOrigin.X + away.Y*threatToOrigin.Y)
		if distance < e2e.urchinFleeDistance+20 {
			e2eError(fmt.Errorf("Urchin flee movement invalid: distance=%.3f->%.3f dot=%g origin=%v threat=%v current=%v",
				e2e.urchinFleeDistance, distance, dot, e2e.urchinFleeOrigin,
				e2e.urchinFleeThreat, monster.WorldPosition))
			return
		}
		e2eLog.Printf("URCHIN FLEE: monster=%p action_frame=%d frame=%d distance=%.3f->%.3f dot=%g position=%v",
			monster, e2e.urchinFleeFrame, noxServer.Frame(), e2e.urchinFleeDistance, distance, dot, monster.WorldPosition)
	})
}

func (sc *e2eScenario) PrepareUrchinPixieSwarm(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player, monster := noxServer.Players.HostUnit(), e2e.monster
		return e2e.urchinFleeSeen && player != nil && player.UpdateData != nil &&
			player.UpdateDataPlayer().Player != nil && monster != nil && monster.UpdateData != nil &&
			monster.HealthData != nil && monster.HealthData.Cur != 0 &&
			!monster.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player, monster := noxServer.Players.HostUnit(), e2e.monster
		playerUpdate := player.UpdateDataPlayer()
		playerInfo := playerUpdate.Player
		monsterUpdate := monster.UpdateDataMonster()
		pixieType := noxServer.Types.PixieID()
		desired := int(noxServer.Balance.FloatInd("PixieCount", 0))
		if pixieType == 0 || desired <= 0 {
			e2eError(fmt.Errorf("Pixie Swarm definition is invalid: type=%d level1_count=%d", pixieType, desired))
			return
		}
		for _, obj := range noxServer.Objs.AllMissiles() {
			if int(obj.TypeInd) == pixieType && obj.ObjOwner == player && !obj.Flags().Has(object.FlagDestroyed) {
				noxServer.DelayedDelete(obj)
			}
		}

		// Pixie Swarm chooses a random direction for every spawn. Find a small
		// open area where all 256 original direction-table rays are clear, then
		// place the Urchin on a clear target line so the test is deterministic
		// across the regular multiplayer maps.
		original := player.WorldPosition
		radius := player.Shape.Circle.Radius + 4
		var playerPos, monsterPos types.Pointf
		selected := false
		for y := -92; y <= 92 && !selected; y += 23 {
			for x := -92; x <= 92 && !selected; x += 23 {
				candidate := original.Add(types.Ptf(float32(x), float32(y)))
				if candidate != original && !noxServer.S().MapTraceRay(original, candidate, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows) {
					continue
				}
				clear := true
				for direction := 0; direction < 256; direction++ {
					cosine, sine := server.SinCosDir(byte(direction))
					spawn := candidate.Add(types.Ptf(radius*cosine, radius*sine))
					if !noxServer.S().MapTraceRay(candidate, spawn, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows) {
						clear = false
						break
					}
				}
				if !clear {
					continue
				}
				for _, offset := range []types.Pointf{
					types.Ptf(112, 0), types.Ptf(-112, 0), types.Ptf(0, 112), types.Ptf(0, -112),
					types.Ptf(80, 80), types.Ptf(-80, 80), types.Ptf(80, -80), types.Ptf(-80, -80),
				} {
					target := candidate.Add(offset)
					if noxServer.S().MapTraceRay(candidate, target, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows) {
						playerPos, monsterPos, selected = candidate, target, true
						break
					}
				}
			}
		}
		if !selected {
			e2eError(fmt.Errorf("cannot find an open Pixie Swarm arena around player at %v (spawn_radius=%g)", original, radius))
			return
		}

		asObjectS(player).SetPos(playerPos)
		player.HorizontalVelocity, player.MovementForce, player.ExternalAccel = types.Pointf{}, types.Pointf{}, types.Pointf{}
		asObjectS(monster).SetPos(monsterPos)
		monster.HorizontalVelocity, monster.MovementForce, monster.ExternalAccel = types.Pointf{}, types.Pointf{}, types.Pointf{}
		monster.ClearActionStack()
		monsterUpdate.FleeRange = 0
		monsterUpdate.CurrentEnemy, monsterUpdate.PreferredEnemy = player, player
		asObjectS(monster).SetHealth(int(monster.HealthData.Max))
		playerUpdate.ManaCur, playerUpdate.ManaPrev = playerUpdate.ManaMax, playerUpdate.ManaMax
		playerUpdate.CursorTarget = monster
		playerUpdate.SpellTargetX, playerUpdate.SpellTargetY = int(monster.WorldPosition.X), int(monster.WorldPosition.Y)
		playerInfo.SpellTarget = monster
		playerInfo.CursorVec = image.Pt(int(monster.WorldPosition.X), int(monster.WorldPosition.Y))
		mouse := noxClient.Viewport().ToScreenPos(image.Pt(int(monster.WorldPosition.X), int(monster.WorldPosition.Y)))
		noxClient.ChangeMousePos(mouse, true)
		e2eQueueInput(&seat.MouseMoveEvent{Pos: mouse, Relative: false})
		// Grant through the gameplay path so the local client receives
		// MSG_REPORT_SPELL_AWARD as well. Updating only the server-side level
		// leaves the client believing that Pixie Swarm is unknown, so it rejects
		// the quickbar cast before an input packet ever reaches the server.
		if got := legacy.GrantPlayerSpell_4FB550(player, spell.SPELL_PIXIE_SWARM, 0, 0, 1); got != 1 {
			e2eError(fmt.Errorf("cannot grant Pixie Swarm to E2E player: result=%d", got))
			return
		}
		if got := playerInfo.SpellLvl[spell.SPELL_PIXIE_SWARM]; got != 1 {
			e2eError(fmt.Errorf("Pixie Swarm server level = %d, want 1", got))
			return
		}
		e2e.urchinPixieSeen = false
		e2e.urchinPixieState = false
		e2e.urchinPixieHealth = monster.HealthData.Cur
		e2e.urchinPixieDamage = 0
		e2eLog.Printf("URCHIN PIXIE SWARM PREPARED: player=%p monster=%p frame=%d health=%d player_pos=%v monster_pos=%v mouse=%v pixie_type=%d count=%d spawn_radius=%g",
			player, monster, noxServer.Frame(), e2e.urchinPixieHealth, player.WorldPosition, monster.WorldPosition,
			mouse, pixieType, desired, radius)
	})
}

func (sc *e2eScenario) WaitUrchinPixieDamage(name string) {
	sc.addWhen(0, name, 2400, func() bool {
		player, monster := noxServer.Players.HostUnit(), e2e.monster
		if player == nil || monster == nil || monster.HealthData == nil {
			return false
		}
		pixieType := noxServer.Types.PixieID()
		for _, pixie := range noxServer.Objs.AllMissiles() {
			if int(pixie.TypeInd) != pixieType || pixie.UpdateData == nil {
				continue
			}
			update := pixie.UpdateDataPixie()
			if pixie.ObjOwner == player || update.Owner == player {
				e2e.urchinPixieSeen = true
				if pixie.ObjOwner == player && update.Owner == player && update.Target == monster &&
					update.SpellID == int32(spell.SPELL_PIXIE_SWARM) && update.ExpirationFrame > noxServer.Frame() &&
					update.LastOwnerVisibleFrame != 0 {
					e2e.urchinPixieState = true
				}
			}
		}
		if delta, ok := legacy.HealthChangeForDrawable(uint32(noxServer.GetUnitNetCode(monster))); ok && delta < 0 {
			e2e.urchinPixieDamage = delta
		}
		return e2e.urchinPixieSeen && e2e.urchinPixieState && e2e.urchinPixieDamage < 0 &&
			monster.HealthData.Cur < e2e.urchinPixieHealth
	}, func() {
		player, monster := noxServer.Players.HostUnit(), e2e.monster
		var current uint16
		if monster != nil && monster.HealthData != nil {
			current = monster.HealthData.Cur
		}
		if player == nil || monster == nil || monster.HealthData == nil || !e2e.urchinPixieSeen ||
			!e2e.urchinPixieState || e2e.urchinPixieDamage >= 0 || current >= e2e.urchinPixieHealth {
			e2eError(fmt.Errorf("Pixie Swarm did not damage Urchin: player=%p monster=%p pixie=%t state=%t number=%d health=%d->%d",
				player, monster, e2e.urchinPixieSeen, e2e.urchinPixieState, e2e.urchinPixieDamage,
				e2e.urchinPixieHealth, current))
			return
		}
		actualDelta := int16(int32(current) - int32(e2e.urchinPixieHealth))
		if e2e.urchinPixieDamage != actualDelta {
			e2eError(fmt.Errorf("Pixie Swarm damage number = %d, want health delta %d (%d->%d)",
				e2e.urchinPixieDamage, actualDelta, e2e.urchinPixieHealth, current))
			return
		}
		for _, pixie := range noxServer.Objs.AllMissiles() {
			if int(pixie.TypeInd) == noxServer.Types.PixieID() && !pixie.Flags().Has(object.FlagDestroyed) {
				if pixie.ObjOwner == player || (pixie.UpdateData != nil && pixie.UpdateDataPixie().Owner == player) {
					noxServer.DelayedDelete(pixie)
				}
			}
		}
		e2eLog.Printf("URCHIN PIXIE SWARM DAMAGE: monster=%p pixie_seen=%t native_state=%t damage_number=%d health=%d->%d frame=%d",
			monster, e2e.urchinPixieSeen, e2e.urchinPixieState, e2e.urchinPixieDamage,
			e2e.urchinPixieHealth, current, noxServer.Frame())
	})
}

func (sc *e2eScenario) PrepareUrchinMagicMissile(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player, monster := noxServer.Players.HostUnit(), e2e.monster
		return e2e.urchinFleeSeen && player != nil && player.UpdateData != nil &&
			player.UpdateDataPlayer().Player != nil && monster != nil && monster.HealthData != nil
	}, func() {
		player, monster := noxServer.Players.HostUnit(), e2e.monster
		if monster.HealthData.Cur == 0 || monster.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			e2eLog.Printf("URCHIN MAGIC MISSILE PREPARED: monster=%p already dead; keeping completed target", monster)
			return
		}
		if monster.UpdateData == nil {
			e2eError(fmt.Errorf("live Urchin has no update data: monster=%p", monster))
			return
		}
		playerUpdate := player.UpdateDataPlayer()
		playerInfo := playerUpdate.Player
		monsterUpdate := monster.UpdateDataMonster()
		monster.ClearActionStack()
		monsterUpdate.FleeRange = 0

		// The regular multiplayer arenas may put the host next to a wall. Magic
		// Missile silently skips every projectile whose initial spawn segment is
		// blocked, while still reporting a successful cast. Reuse the line that
		// was already proven by the Urchin's ranged attack first, then try the
		// remaining cardinal/diagonal lines. Require every spread ray to be clear
		// so this fixture observes real projectiles rather than a map-dependent
		// no-op cast.
		spl := noxServer.Spells.DefByInd(spell.SPELL_MAGIC_MISSILE)
		if spl == nil {
			e2eError(fmt.Errorf("Magic Missile spell definition is unavailable"))
			return
		}
		opts := spl.Def.Missiles.Level(3)
		missileCount := opts.Count
		if missileCount <= 0 {
			missileCount = int(noxServer.Balance.FloatInd("MagicMissileCount", 2))
		}
		if missileCount <= 0 {
			e2eError(fmt.Errorf("Magic Missile level 3 count = %d", missileCount))
			return
		}
		player.HorizontalVelocity, player.MovementForce, player.ExternalAccel = types.Pointf{}, types.Pointf{}, types.Pointf{}
		offsets := []types.Pointf{
			e2e.urchinRangedOffset,
			types.Ptf(96, 0), types.Ptf(-96, 0), types.Ptf(0, 96), types.Ptf(0, -96),
			types.Ptf(72, 72), types.Ptf(-72, 72), types.Ptf(72, -72), types.Ptf(-72, -72),
		}
		selected := false
		spawnDistance := player.Shape.Circle.Radius + opts.Offset
		for _, offset := range offsets {
			if offset == (types.Pointf{}) {
				continue
			}
			pos := player.WorldPosition.Add(offset)
			asObjectS(monster).SetPos(pos)
			monster.NextPosition, monster.PreviousPosition = pos, pos
			monster.HorizontalVelocity, monster.MovementForce, monster.ExternalAccel = types.Pointf{}, types.Pointf{}, types.Pointf{}
			if !noxServer.S().CanSee(player, monster, 0) || !noxServer.S().CanInteract(player, monster, 0) {
				continue
			}
			direction := server.DirFromVec(offset)
			clear := true
			for i := 0; i < missileCount; i++ {
				doff := int16(opts.Spread * uint16((i+1)/2))
				if i%2 == 1 {
					doff = -doff
				}
				dir := server.RoundDir(int(int16(direction) + doff))
				spawn := player.WorldPosition.Add(dir.Vec().Mul(spawnDistance))
				if !noxServer.S().MapTraceRay(player.WorldPosition, spawn, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows) {
					clear = false
					break
				}
			}
			if clear {
				player.FacingDirection, player.NextFacingDirection = direction, direction
				selected = true
				break
			}
		}
		if !selected {
			e2eError(fmt.Errorf("cannot find clear Magic Missile spawn line around player at %v (count=%d spread=%d offset=%g)",
				player.WorldPosition, missileCount, opts.Spread, opts.Offset))
			return
		}
		monsterUpdate.CurrentEnemy, monsterUpdate.PreferredEnemy = player, player
		asObjectS(player).SetHealth(int(player.HealthData.Max))
		playerUpdate.ManaCur, playerUpdate.ManaPrev = playerUpdate.ManaMax, playerUpdate.ManaMax
		playerUpdate.CursorTarget = monster
		playerUpdate.SpellTargetX, playerUpdate.SpellTargetY = int(monster.WorldPosition.X), int(monster.WorldPosition.Y)
		playerInfo.SpellTarget = monster
		playerInfo.CursorVec = image.Pt(int(monster.WorldPosition.X), int(monster.WorldPosition.Y))
		mouse := noxClient.Viewport().ToScreenPos(image.Pt(int(monster.WorldPosition.X), int(monster.WorldPosition.Y)))
		noxClient.ChangeMousePos(mouse, true)
		e2eQueueInput(&seat.MouseMoveEvent{Pos: mouse, Relative: false})
		serverSetSpell(playerInfo, spell.SPELL_MAGIC_MISSILE, 3)
		e2e.urchinMagicMissileSeen = false
		e2e.urchinMagicHealth = monster.HealthData.Cur
		e2eLog.Printf("URCHIN MAGIC MISSILE PREPARED: player=%p monster=%p frame=%d health=%d distance=%.3f mana=%d/%d direction=%d mouse=%v missiles=%d spread=%d spawn_distance=%g",
			player, monster, noxServer.Frame(), e2e.urchinMagicHealth,
			math.Hypot(float64(monster.WorldPosition.X-player.WorldPosition.X), float64(monster.WorldPosition.Y-player.WorldPosition.Y)),
			playerUpdate.ManaCur, playerUpdate.ManaMax, player.FacingDirection, mouse, missileCount, opts.Spread, spawnDistance)
	})
}

func (sc *e2eScenario) WaitUrchinMagicMissileDamage(name string) {
	sc.addWhen(0, name, 2400, func() bool {
		player, monster := noxServer.Players.HostUnit(), e2e.monster
		if player == nil || monster == nil || monster.HealthData == nil {
			return false
		}
		for _, missile := range noxServer.Objs.AllMissiles() {
			if missile.UpdateData == nil {
				continue
			}
			update := missile.UpdateDataMissile()
			if update.SpellID == int32(spell.SPELL_MAGIC_MISSILE) &&
				(update.Owner == player || missile.ObjOwner == player) {
				e2e.urchinMagicMissileSeen = true
			}
		}
		return e2e.urchinMagicMissileSeen && monster.HealthData.Cur < e2e.urchinMagicHealth
	}, func() {
		monster := e2e.monster
		if monster == nil || monster.HealthData == nil || !e2e.urchinMagicMissileSeen ||
			monster.HealthData.Cur >= e2e.urchinMagicHealth {
			e2eError(fmt.Errorf("Magic Missile did not damage Urchin: monster=%p missile=%t health=%d->%d",
				monster, e2e.urchinMagicMissileSeen, e2e.urchinMagicHealth, func() uint16 {
					if monster != nil && monster.HealthData != nil {
						return monster.HealthData.Cur
					}
					return 0
				}()))
			return
		}
		e2eLog.Printf("URCHIN MAGIC MISSILE DAMAGE: monster=%p missile_seen=%t health=%d->%d frame=%d flags=%#x",
			monster, e2e.urchinMagicMissileSeen, e2e.urchinMagicHealth, monster.HealthData.Cur,
			noxServer.Frame(), uint32(monster.Flags()))
	})
}

func (sc *e2eScenario) AssertMonsterShieldWear(name string) {
	sc.add(0, name, func() {
		shield := e2e.monsterShield
		if shield == nil || shield.HealthData == nil || shield.UpdateData == nil {
			e2eError(fmt.Errorf("monster shield-wear fixture is unavailable: shield=%p", shield))
			return
		}
		beforeHP := e2e.monsterShieldHP
		afterHP := shield.HealthData.Cur
		beforeCarry := math.Float32frombits(e2e.monsterShieldCarry)
		afterCarry := math.Float32frombits(shield.UpdateDataWeaponArmor().DurabilityCarryBits)
		player := noxServer.Players.HostUnit()
		monster := e2e.monster
		var playerHP uint16
		var playerState server.PlayerState
		var playerDir server.Dir16
		var front int
		var playerPos, monsterPos, monsterPrevPos types.Pointf
		if player != nil {
			playerPos = player.WorldPosition
			playerDir = player.FacingDirection
			if player.HealthData != nil {
				playerHP = player.HealthData.Cur
			}
			if player.UpdateData != nil {
				playerState = player.UpdateDataPlayer().State
			}
			if monster != nil {
				monsterPos = monster.WorldPosition
				monsterPrevPos = monster.PreviousPosition
				front = legacy.Nox_server_testTwoPointsAndDirection_4E6E50(
					player.WorldPosition, int16(player.FacingDirection), monster.PreviousPosition,
				)
			}
		}
		if afterHP >= beforeHP && afterCarry <= beforeCarry && !shield.Flags().Has(object.FlagDestroyed) {
			e2eError(fmt.Errorf("monster attacks did not wear equipped shield: health=%d/%d carry=%g/%g player_health=%d state=%d direction=%d front=%d player_pos=%v monster_pos=%v monster_prev=%v",
				afterHP, beforeHP, afterCarry, beforeCarry, playerHP, playerState, playerDir, front,
				playerPos, monsterPos, monsterPrevPos))
			return
		}
		if int(playerHP)+10 < int(e2e.monsterPlayerHP) {
			e2eError(fmt.Errorf("monster wore shield but dealt unblocked player damage: health=%d->%d shield=%d->%d",
				e2e.monsterPlayerHP, playerHP, beforeHP, afterHP))
			return
		}
		e2eLog.Printf("MONSTER SHIELD WEAR: shield=%p health=%d->%d carry=%g->%g flags=%#x player_health=%d->%d state=%d direction=%d front=%d",
			shield, beforeHP, afterHP, beforeCarry, afterCarry, uint32(shield.Flags()),
			e2e.monsterPlayerHP, playerHP, playerState, playerDir, front)
	})
}

func (sc *e2eScenario) WaitMonsterDead(name string) {
	sc.addWhen(0, name, 2400, func() bool {
		monster := e2e.monster
		return monster != nil && monster.HealthData != nil && monster.HealthData.Cur == 0 &&
			monster.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player, playerUpdate := e2eHostPlayerUnit()
		monster := e2e.monster
		if monster == nil || monster.HealthData == nil {
			e2eError(fmt.Errorf("dead monster fixture is unavailable"))
			return
		}
		if player == nil || playerUpdate == nil || player.HealthData == nil || player.HealthData.Cur == 0 ||
			player.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			e2eError(fmt.Errorf("player did not survive monster kill: player=%p update=%p", player, playerUpdate))
			return
		}
		wireCode := noxServer.GetUnitNetCode(monster)
		drawable := noxClient.Objs.ByNetCode(uint16(wireCode))
		e2eLog.Printf("MONSTER DEAD: object=%p drawable=%p netcode=%d frame=%d flags=%#x health=%d/%d player_health=%d/%d player_state=%d",
			monster, drawable, wireCode, noxServer.Frame(), uint32(monster.Flags()),
			monster.HealthData.Cur, monster.HealthData.Max, player.HealthData.Cur, player.HealthData.Max, playerUpdate.State)
	})
}

func (sc *e2eScenario) KillZombieForRaise(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		monster := e2e.monster
		return player != nil && monster != nil && monster.UpdateData != nil && monster.HealthData != nil &&
			monster.HealthData.Cur != 0 && !monster.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
	}, func() {
		player := noxServer.Players.HostUnit()
		monster := e2e.monster
		if !noxServer.S().IsZombie(monster) {
			e2eError(fmt.Errorf("zombie raise fixture has type %d", monster.TypeInd))
			return
		}
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(monster.CObj()) <= math.MaxUint32 {
			e2eError(fmt.Errorf("zombie raise fixture used a low address: %p", monster))
			return
		}
		before := monster.HealthData.Cur
		update := monster.UpdateDataMonster()
		update.CurrentEnemy = player
		update.PreferredEnemy = player
		legacy.ApplyDirectDamage_4EE5E0(monster, int(before))
		head := update.AIStackHead()
		if monster.HealthData.Cur != 0 || !monster.Flags().Has(object.FlagDead) ||
			head == nil || head.Type() != ai.ACTION_DYING {
			e2eError(fmt.Errorf("zombie death dispatch = health:%d flags:%#x stack:%#v",
				monster.HealthData.Cur, uint32(monster.Flags()), update.GetAIStack()))
			return
		}
		e2eLog.Printf("ZOMBIE DEATH DISPATCHED: object=%p frame=%d health=%d->%d flags=%#x action=%s pointers=native",
			monster, noxServer.Frame(), before, monster.HealthData.Cur, uint32(monster.Flags()), head.Type())
	})
}

func (sc *e2eScenario) ArmZombieRaise(name string) {
	sc.addWhen(0, name, 2400, func() bool {
		monster := e2e.monster
		if monster == nil || monster.UpdateData == nil || monster.HealthData == nil {
			return false
		}
		head := monster.UpdateDataMonster().AIStackHead()
		return head != nil && head.Type() == ai.ACTION_DEAD &&
			monster.Flags().Has(object.FlagShort) && !monster.Flags().Has(object.FlagAllowOverlap)
	}, func() {
		player := noxServer.Players.HostUnit()
		monster := e2e.monster
		update := monster.UpdateDataMonster()
		if player == nil || monster.HealthData.Cur != 0 || !monster.Flags().Has(object.FlagDead) ||
			!monster.Flags().Has(object.FlagShort) || monster.Flags().Has(object.FlagAllowOverlap) ||
			update.StatusFlags.HasAny(object.MonStatusOnFire|object.MonStatusStayDead) {
			e2eError(fmt.Errorf("zombie dead state = player:%p health:%d flags:%#x duration:%d status:%#x",
				player, monster.HealthData.Cur, uint32(monster.Flags()), update.ZombieReviveDelay, uint32(update.StatusFlags)))
			return
		}
		originalDuration := update.ZombieReviveDelay
		frame := noxServer.Frame()
		update.CurrentEnemy = player
		update.ZombieReviveDelay = 0
		update.ActionResetFrame = frame - 1
		e2eLog.Printf("ZOMBIE RAISE ARMED: object=%p frame=%d original_duration=%d dead_frame=%d enemy=%p flags=%#x",
			monster, frame, originalDuration, update.ActionResetFrame, update.CurrentEnemy, uint32(monster.Flags()))
	})
}

func (sc *e2eScenario) WaitZombieRaised(name string) {
	blocked := object.FlagAllowOverlap | object.FlagShort | object.FlagNoCollide | object.FlagDead
	sc.addWhen(0, name, 1200, func() bool {
		monster := e2e.monster
		if monster == nil || monster.UpdateData == nil || monster.HealthData == nil {
			return false
		}
		head := monster.UpdateDataMonster().AIStackHead()
		return head != nil && head.Type() == ai.ACTION_GET_UP && monster.HealthData.Cur == monster.HealthData.Max &&
			!monster.Flags().HasAny(blocked)
	}, func() {
		monster := e2e.monster
		update := monster.UpdateDataMonster()
		if !noxServer.S().IsZombie(monster) || update.AIStackIndex != 1 ||
			update.AIStack[0].Type() != ai.DEPENDENCY_UNINTERRUPTABLE ||
			update.AIStack[1].Type() != ai.ACTION_GET_UP {
			e2eError(fmt.Errorf("zombie raise stack = index:%d stack:%#v", update.AIStackIndex, update.GetAIStack()))
			return
		}
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(monster.CObj()) <= math.MaxUint32 {
			e2eError(fmt.Errorf("raised zombie used a low address: %p", monster))
			return
		}
		e2eLog.Printf("ZOMBIE RAISED: object=%p frame=%d health=%d/%d flags=%#x stack=%s,%s pointers=native",
			monster, noxServer.Frame(), monster.HealthData.Cur, monster.HealthData.Max, uint32(monster.Flags()),
			update.AIStack[0].Type(), update.AIStack[1].Type())
	})
}

func e2eHostPlayerUnit() (*server.Object, *server.PlayerUpdateData) {
	unit := noxServer.Players.HostUnit()
	if unit == nil || unit.UpdateData == nil || !unit.Class().Has(object.ClassPlayer) {
		return nil, nil
	}
	return unit, unit.UpdateDataPlayer()
}

func (sc *e2eScenario) WaitPlayerDead(name string) {
	sc.addWhen(0, name, 2400, func() bool {
		unit, update := e2eHostPlayerUnit()
		return unit != nil && update != nil && unit.HealthData != nil &&
			unit.HealthData.Cur == 0 && unit.Flags().Has(object.FlagDead) &&
			update.State == server.PlayerStateDead
	}, func() {
		unit, update := e2eHostPlayerUnit()
		if unit == nil || update == nil || unit.HealthData == nil {
			e2eError(fmt.Errorf("dead host player is unavailable"))
			return
		}
		drawable := noxClient.ClientPlayerUnit()
		wireCode := noxServer.GetUnitNetCode(unit)
		if drawable == nil || wireCode <= 0 || int(drawable.NetCode32) != wireCode {
			e2eError(fmt.Errorf("dead player client binding = drawable:%p client-code:%d server-code:%d", drawable, func() uint32 {
				if drawable == nil {
					return 0
				}
				return drawable.NetCode32
			}(), wireCode))
			return
		}
		e2e.deadPlayer = unit
		e2eLog.Printf("PLAYER DEAD: object=%p drawable=%p netcode=%d frame=%d state=%d flags=%#x health=%d/%d pos=(%.3f,%.3f)",
			unit, drawable, wireCode, noxServer.Frame(), update.State, uint32(unit.Flags()),
			unit.HealthData.Cur, unit.HealthData.Max, unit.WorldPosition.X, unit.WorldPosition.Y)
	})
}

func (sc *e2eScenario) AssertMonsterWorldDamage(name string) {
	sc.add(0, name, func() {
		attacker := e2e.monster
		target := e2e.monsterWorldTarget
		if attacker == nil || attacker.UpdateData == nil || target == nil || target.UpdateData == nil || target.HealthData == nil {
			e2eError(fmt.Errorf("monster world-damage fixture is unavailable: attacker=%p target=%p", attacker, target))
			return
		}
		before := e2e.monsterWorldTargetHP
		after := target.HealthData.Cur
		if before <= after {
			e2eError(fmt.Errorf("AirshipCaptain health did not decrease: before=%d after=%d", before, after))
			return
		}
		delta := before - after
		if delta%3 != 0 {
			e2eError(fmt.Errorf("AirshipCaptain damage = %d, want a positive multiple of Spider BITE damage 3", delta))
			return
		}
		update := target.UpdateDataMonster()
		if target.DamageSource != attacker || target.DamageType != uint32(object.DamageBite) || target.DamageFrame == 0 {
			e2eError(fmt.Errorf("AirshipCaptain attribution = source:%p type:%d frame:%d, want Spider/%d/nonzero",
				target.DamageSource, target.DamageType, target.DamageFrame, object.DamageBite))
			return
		}
		// MonStatusInjured is consumed by the target monster's AI update, so it
		// is deliberately asserted by the immediate unit test instead of here.
		// LastHitCode and LastHitKind are available after the
		// Spider has also completed the asynchronous player-kill sequence.
		if update.LastHitCode != uint32(object.DamageBite) || update.LastHitKind != 2 {
			e2eError(fmt.Errorf("AirshipCaptain hit state = status:%#x type:%d latch:%d",
				uint32(update.StatusFlags), update.LastHitCode, update.LastHitKind))
			return
		}
		// The attacker's pending hit frame is likewise cleared by the
		// AI after one second. Its exact immediate value and mutation order are
		// covered by TestDefaultDamageWorld4E0B30SpiderBitesAirshipCaptain.
		e2eLog.Printf("MONSTER WORLD DAMAGE: attacker=Spider(%p) target=AirshipCaptain(%p) health=%d->%d damage=%d hits=%d type=%d frame=%d status=%#x",
			attacker, target, before, after, delta, delta/3, target.DamageType, target.DamageFrame, uint32(update.StatusFlags))
	})
}

func (sc *e2eScenario) WaitDeathScreen(name string) {
	sc.addWhen(0, name, 2400, func() bool {
		return e2e.deadPlayer != nil && legacy.BriefingActive_450560() != 0 &&
			legacy.BriefingMode_450570() == 0 &&
			legacy.WorldDrawSuppressed_85B7C4() != 0
	}, func() {
		e2eLog.Printf("PLAYER DEATH SCREEN: briefing=%d chapter=%d map_draw_disabled=%d",
			legacy.BriefingActive_450560(), legacy.BriefingMode_450570(),
			legacy.WorldDrawSuppressed_85B7C4())
	})
}

func (sc *e2eScenario) ClickSaveLoad(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		win := campaignSaveWindow_6DCB7C
		if win == nil || win.GetFlags().IsHidden() {
			return false
		}
		load := win.ChildByID(502)
		return load != nil && !load.GetFlags().IsHidden() && load.GetFlags().IsEnabled()
	}, func() {
		win := campaignSaveWindow_6DCB7C
		if win == nil {
			e2eError(fmt.Errorf("save/load window is unavailable"))
			return
		}
		load := win.ChildByID(502)
		if load == nil || load.GetFlags().IsHidden() || !load.GetFlags().IsEnabled() {
			e2eError(fmt.Errorf("save/load load control is unavailable"))
			return
		}
		size := load.Size()
		pos := load.GlobalPos().Add(image.Pt(size.X/2, size.Y/2))
		selected := int32(-1)
		if list := campaignSaveDateColumn_6DCB84; list != nil && list.WidgetData != nil {
			selected = *(*int32)(unsafe.Add(list.WidgetData, 48))
		}
		e2eLog.Printf("SAVE/LOAD CLICK: load point=%v window=%v size=%v selected=%d", pos, win.GlobalPos(), win.Size(), selected)
		e2eQueueInput(&seat.MouseMoveEvent{Pos: pos, Relative: false})
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
}

func (sc *e2eScenario) ClickDialogYes(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		dialog := activeModalDialog_69F0A4
		if dialog != nil && !dialog.GetFlags().IsHidden() {
			yes := dialog.ChildByID(guiDialogYesID)
			if yes != nil && !yes.GetFlags().IsHidden() && yes.GetFlags().IsEnabled() {
				return true
			}
		}
		unit, update := e2eHostPlayerUnit()
		return unit != nil && update != nil && unit.HealthData != nil && unit.HealthData.Cur > 0 &&
			!unit.Flags().HasAny(object.FlagDead|object.FlagDestroyed) &&
			update.State != server.PlayerStateDying && update.State != server.PlayerStateDead
	}, func() {
		dialog := activeModalDialog_69F0A4
		if dialog == nil || dialog.GetFlags().IsHidden() {
			e2eLog.Printf("CONFIRMATION: autosave reload proceeded without a dialog")
			return
		}
		yes := dialog.ChildByID(guiDialogYesID)
		if yes == nil || yes.GetFlags().IsHidden() || !yes.GetFlags().IsEnabled() {
			e2eError(fmt.Errorf("confirmation dialog yes control is unavailable"))
			return
		}
		size := yes.Size()
		pos := yes.GlobalPos().Add(image.Pt(size.X/2, size.Y/2))
		e2eLog.Printf("CONFIRMATION CLICK: yes point=%v dialog=%v size=%v", pos, dialog.GlobalPos(), dialog.Size())
		e2eQueueInput(&seat.MouseMoveEvent{Pos: pos, Relative: false})
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
}

func (sc *e2eScenario) WaitPlayerReloaded(name string) {
	sc.addWhen(0, name, 3600, func() bool {
		unit, update := e2eHostPlayerUnit()
		return unit != nil && update != nil && unit.HealthData != nil && unit.HealthData.Cur > 0 &&
			!unit.Flags().HasAny(object.FlagDead|object.FlagDestroyed) &&
			update.State != server.PlayerStateDying && update.State != server.PlayerStateDead &&
			noxClient.ClientPlayerUnit() != nil && nox_client_isConnected()
	}, func() {
		unit, update := e2eHostPlayerUnit()
		if unit == nil || update == nil || unit.HealthData == nil {
			e2eError(fmt.Errorf("reloaded host player is unavailable"))
			return
		}
		drawable := noxClient.ClientPlayerUnit()
		wireCode := noxServer.GetUnitNetCode(unit)
		if drawable == nil || wireCode <= 0 || int(drawable.NetCode32) != wireCode {
			e2eError(fmt.Errorf("reloaded player client binding = drawable:%p server-code:%d", drawable, wireCode))
			return
		}
		e2e.reloadPlayer = unit
		e2e.reloadPos = unit.WorldPosition
		e2eLog.Printf("PLAYER RELOADED: previous=%p object=%p drawable=%p netcode=%d frame=%d state=%d flags=%#x health=%d/%d pos=(%.3f,%.3f)",
			e2e.deadPlayer, unit, drawable, wireCode, noxServer.Frame(), update.State, uint32(unit.Flags()),
			unit.HealthData.Cur, unit.HealthData.Max, unit.WorldPosition.X, unit.WorldPosition.Y)
	})
}

func (sc *e2eScenario) AssertPlayerMovedAfterReload(name string) {
	sc.add(0, name, func() {
		unit, update := e2eHostPlayerUnit()
		if unit == nil || update == nil || e2e.reloadPlayer == nil {
			e2eError(fmt.Errorf("reloaded player movement fixture is unavailable"))
			return
		}
		if unit.HealthData == nil || unit.HealthData.Cur == 0 || unit.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			e2eError(fmt.Errorf("reloaded player cannot be controlled: flags=%#x health=%v", uint32(unit.Flags()), unit.HealthData))
			return
		}
		delta := unit.WorldPosition.Sub(e2e.reloadPos)
		distance := math.Hypot(float64(delta.X), float64(delta.Y))
		if distance < 5 {
			e2eError(fmt.Errorf("reloaded player moved %.3f units, want at least 5", distance))
			return
		}
		e2eLog.Printf("PLAYER RELOAD CONTROL: object=%p state=%d from=(%.3f,%.3f) to=(%.3f,%.3f) distance=%.3f",
			unit, update.State, e2e.reloadPos.X, e2e.reloadPos.Y, unit.WorldPosition.X, unit.WorldPosition.Y, distance)
	})
}

func e2eInventoryItemCount(typeID string) (int, error) {
	typ := noxServer.Types.ByID(typeID)
	if typ == nil {
		return 0, fmt.Errorf("unknown inventory fixture type %q", typeID)
	}
	unit := noxServer.Players.HostUnit()
	if unit == nil {
		return 0, fmt.Errorf("host unit is unavailable for inventory fixture %q", typeID)
	}
	count := 0
	for item := unit.InvFirstItem; item != nil; item = item.InvNextItem {
		if int(item.TypeInd) == typ.Ind() {
			count++
		}
	}
	return count, nil
}

func e2eInventoryItem(typeID string) (*server.Object, int, error) {
	typ := noxServer.Types.ByID(typeID)
	if typ == nil {
		return nil, 0, fmt.Errorf("unknown inventory fixture type %q", typeID)
	}
	unit := noxServer.Players.HostUnit()
	if unit == nil {
		return nil, typ.Ind(), fmt.Errorf("host unit is unavailable for inventory fixture %q", typeID)
	}
	for item := unit.InvFirstItem; item != nil; item = item.InvNextItem {
		if int(item.TypeInd) == typ.Ind() {
			return item, typ.Ind(), nil
		}
	}
	return nil, typ.Ind(), fmt.Errorf("inventory item %q is unavailable", typeID)
}

func (sc *e2eScenario) GrantInventoryItems(typeID string, count int, name string) {
	sc.add(0, name, func() {
		if count <= 0 {
			e2eError(fmt.Errorf("inventory fixture count for %q must be positive, got %d", typeID, count))
			return
		}
		before, err := e2eInventoryItemCount(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		unit := noxServer.Players.HostUnit()
		for i := 0; i < count; i++ {
			if item := legacy.CreatePlayerInventoryItem_4EF750(unit, typeID, nil, 1, 0); item == nil {
				e2eError(fmt.Errorf("failed to grant inventory fixture %q at index %d", typeID, i))
				return
			}
		}
		after, err := e2eInventoryItemCount(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		if want := before + count; after != want {
			e2eError(fmt.Errorf("inventory fixture %q count = %d, want %d", typeID, after, want))
			return
		}
		e2eLog.Printf("INVENTORY FIXTURE: item=%s before=%d granted=%d after=%d", typeID, before, count, after)
	})
}

func (sc *e2eScenario) GrantEngageItem(typeID, modifierName string, mask uint32, name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil
	}, func() {
		if e2e.engageItem != nil {
			e2eError(fmt.Errorf("engage-item fixture is already active: %p", e2e.engageItem))
			return
		}
		if mask == 0 {
			e2eError(fmt.Errorf("engage-item fixture mask must be nonzero"))
			return
		}
		beforeCount, err := e2eInventoryItemCount(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		if beforeCount != 0 {
			e2eError(fmt.Errorf("engage-item fixture type %q is not unique: inventory count = %d", typeID, beforeCount))
			return
		}
		modifierID := noxServer.Modif.ModifierEffectIndexByName_413290(modifierName)
		modifier := noxServer.Modif.ModifierEffectByIndex_413330(modifierID)
		if modifier == nil || modifier.Name() != modifierName || modifier.Engage == nil {
			e2eError(fmt.Errorf("engage modifier %q is unavailable: id=%d modifier=%p callback=%p", modifierName, modifierID, modifier, func() unsafe.Pointer {
				if modifier == nil {
					return nil
				}
				return modifier.Engage
			}()))
			return
		}
		owner := noxServer.Players.HostUnit()
		beforeMask := owner.EquipmentEnchantFlags
		if beforeMask&mask != 0 {
			e2eError(fmt.Errorf("engage owner mask %#x already contains fixture mask %#x", beforeMask, mask))
			return
		}
		attrs := &server.ModifierInitData{Modifiers: [4]*server.ModifierEff{nil, nil, modifier, nil}}
		item := legacy.CreatePlayerInventoryItem_4EF750(owner, typeID, attrs, 1, 0)
		if item == nil || !owner.HasItem(item) || item.InvHolder != owner || item.Flags().Has(object.FlagEquipped) {
			e2eError(fmt.Errorf("engage item %q was not placed unequipped: item=%p holder=%p flags=%v", typeID, item, func() *server.Object {
				if item == nil {
					return nil
				}
				return item.InvHolder
			}(), func() object.Flags {
				if item == nil {
					return 0
				}
				return item.Flags()
			}()))
			return
		}
		data := item.InitDataModifier()
		if data == nil || data.Modifiers[2] != modifier || data.Modifiers[3] != nil {
			e2eError(fmt.Errorf("engage item %q modifier state = %p/%p/%p, want slot2 %p and nil slot3", typeID, data, func() *server.ModifierEff {
				if data == nil {
					return nil
				}
				return data.Modifiers[2]
			}(), func() *server.ModifierEff {
				if data == nil {
					return nil
				}
				return data.Modifiers[3]
			}(), modifier))
			return
		}
		e2e.engageItem = item
		e2e.engageItemTypeID = typeID
		e2e.engageModifier = modifier
		e2e.engageOwner = owner
		e2e.engageOwnerMask = mask
		e2e.engageOwnerMaskBefore = beforeMask
		e2eLog.Printf("ENGAGE ITEM GRANTED: item=%s object=%p modifier=%s modifier_object=%p callback=%p owner=%p mask_before=%#x mask_expected=%#x",
			typeID, item, modifierName, modifier, modifier.Engage, owner, beforeMask, beforeMask|mask)
	})
}

func (sc *e2eScenario) AssertEngageItemEquipped(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.engageItem != nil && e2e.engageItem.Flags().Has(object.FlagEquipped)
	}, func() {
		item := e2e.engageItem
		owner := e2e.engageOwner
		if item == nil || owner == nil || !owner.HasItem(item) || item.InvHolder != owner || !item.Flags().Has(object.FlagEquipped) {
			e2eError(fmt.Errorf("engage item was not equipped: item=%p owner=%p holder=%p flags=%v", item, owner, func() *server.Object {
				if item == nil {
					return nil
				}
				return item.InvHolder
			}(), func() object.Flags {
				if item == nil {
					return 0
				}
				return item.Flags()
			}()))
			return
		}
		data := item.InitDataModifier()
		if data == nil || data.Modifiers[2] != e2e.engageModifier || data.Modifiers[3] != nil {
			e2eError(fmt.Errorf("equipped engage item modifier identity changed: data=%p slot2=%p slot3=%p want=%p", data, func() *server.ModifierEff {
				if data == nil {
					return nil
				}
				return data.Modifiers[2]
			}(), func() *server.ModifierEff {
				if data == nil {
					return nil
				}
				return data.Modifiers[3]
			}(), e2e.engageModifier))
			return
		}
		update := owner.UpdateDataPlayer()
		if update == nil || update.EquippedWeapon != item {
			e2eError(fmt.Errorf("equipped weapon pointer = %p, want engage item %p", func() *server.Object {
				if update == nil {
					return nil
				}
				return update.EquippedWeapon
			}(), item))
			return
		}
		wantMask := e2e.engageOwnerMaskBefore | e2e.engageOwnerMask
		if owner.EquipmentEnchantFlags != wantMask {
			e2eError(fmt.Errorf("engage owner mask = %#x, want %#x after native callback", owner.EquipmentEnchantFlags, wantMask))
			return
		}
		e2eLog.Printf("ENGAGE ITEM EQUIPPED: item=%s object=%p modifier=%s modifier_object=%p callback=%p owner=%p equipped_weapon=%p mask=%#x",
			e2e.engageItemTypeID, item, e2e.engageModifier.Name(), e2e.engageModifier, e2e.engageModifier.Engage, owner, update.EquippedWeapon, owner.EquipmentEnchantFlags)
	})
}

func (sc *e2eScenario) AssertEngageItemDequipped(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.engageItem != nil && !e2e.engageItem.Flags().Has(object.FlagEquipped)
	}, func() {
		item := e2e.engageItem
		owner := e2e.engageOwner
		if item == nil || owner == nil || !owner.HasItem(item) || item.InvHolder != owner || item.Flags().Has(object.FlagEquipped) {
			e2eError(fmt.Errorf("engage item was not dequipped: item=%p owner=%p holder=%p flags=%v", item, owner, func() *server.Object {
				if item == nil {
					return nil
				}
				return item.InvHolder
			}(), func() object.Flags {
				if item == nil {
					return 0
				}
				return item.Flags()
			}()))
			return
		}
		data := item.InitDataModifier()
		if data == nil || data.Modifiers[2] != e2e.engageModifier || data.Modifiers[3] != nil {
			e2eError(fmt.Errorf("dequipped engage item modifier identity changed: data=%p slot2=%p slot3=%p want=%p", data, func() *server.ModifierEff {
				if data == nil {
					return nil
				}
				return data.Modifiers[2]
			}(), func() *server.ModifierEff {
				if data == nil {
					return nil
				}
				return data.Modifiers[3]
			}(), e2e.engageModifier))
			return
		}
		update := owner.UpdateDataPlayer()
		if update == nil || update.EquippedWeapon == item {
			e2eError(fmt.Errorf("equipped weapon pointer still references dequipped item %p: update=%p equipped=%p", item, update, func() *server.Object {
				if update == nil {
					return nil
				}
				return update.EquippedWeapon
			}()))
			return
		}
		if owner.EquipmentEnchantFlags != e2e.engageOwnerMaskBefore {
			e2eError(fmt.Errorf("disengage owner mask = %#x, want original %#x after native callback", owner.EquipmentEnchantFlags, e2e.engageOwnerMaskBefore))
			return
		}
		e2eLog.Printf("ENGAGE ITEM DEQUIPPED: item=%s object=%p modifier=%s modifier_object=%p callback=%p owner=%p equipped_weapon=%p mask=%#x",
			e2e.engageItemTypeID, item, e2e.engageModifier.Name(), e2e.engageModifier, e2e.engageModifier.Disengage, owner, update.EquippedWeapon, owner.EquipmentEnchantFlags)
	})
}

func (sc *e2eScenario) SpawnGroundItem(typeID, pickupHandler, expectedHandler, dropHandler string, ownedByPlayer bool, amount int, offset image.Point, name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil
	}, func() {
		if e2e.groundItem != nil {
			e2eError(fmt.Errorf("ground-item fixture is already active: %p", e2e.groundItem))
			return
		}
		typ := noxServer.Types.ByID(typeID)
		if typ == nil {
			e2eError(fmt.Errorf("unknown ground-item fixture type %q", typeID))
			return
		}
		before, err := e2eInventoryItemCount(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		player := noxServer.Players.HostUnit()
		item := noxServer.NewObjectByTypeID(typeID)
		if item == nil {
			e2eError(fmt.Errorf("cannot create ground item %q", typeID))
			return
		}
		if amount != 0 {
			if amount < 0 || uint64(amount) > uint64(^uint32(0)) {
				e2eError(fmt.Errorf("ground-item fixture amount must fit uint32, got %d", amount))
				return
			}
			switch typeID {
			case "Gold", "QuestGoldPile", "QuestGoldChest":
				data := item.InitDataGold()
				if data == nil {
					e2eError(fmt.Errorf("gold ground item %q has no init data", typeID))
					return
				}
				data.Amount = uint32(amount)
			default:
				e2eError(fmt.Errorf("ground-item fixture amount is unsupported for %q", typeID))
				return
			}
		}
		if pickupHandler != "" {
			handler, ok := server.ObjectPickupHandler(pickupHandler)
			if !ok || handler.Ptr == nil {
				e2eError(fmt.Errorf("unknown or nil pickup handler %q for ground item %q", pickupHandler, typeID))
				return
			}
			item.Pickup = handler
		}
		if item.Pickup.Ptr == nil {
			e2eError(fmt.Errorf("cannot create pickup-enabled ground item %q: item=%p", typeID, item))
			return
		}
		if expectedHandler != "" {
			handler, ok := server.ObjectPickupHandler(expectedHandler)
			if !ok || handler.Ptr == nil {
				e2eError(fmt.Errorf("unknown or nil expected pickup handler %q for ground item %q", expectedHandler, typeID))
				return
			}
			if item.Pickup.Ptr != handler.Ptr {
				e2eError(fmt.Errorf("ground item %q pickup callback = %p, want stock %s callback %p", typeID, item.Pickup.Ptr, expectedHandler, handler.Ptr))
				return
			}
		}
		if dropHandler != "" {
			handler, ok := server.ObjectDropHandler(dropHandler)
			if !ok || handler.Ptr == nil {
				e2eError(fmt.Errorf("unknown or nil drop handler %q for ground item %q", dropHandler, typeID))
				return
			}
			item.Drop = handler
		}
		pos := player.Pos().Add(types.Ptf(float32(offset.X), float32(offset.Y)))
		noxServer.CreateObjectAt(item, nil, pos)
		noxServer.ObjectsAddPending()
		if ownedByPlayer {
			noxServer.S().ObjSetOwner(player, item)
		}
		wireCode := noxServer.GetUnitNetCode(item)
		if wireCode <= 0 || wireCode > int(^uint16(0)) || item.InvHolder != nil ||
			!item.Flags().Has(object.FlagActive) || item.Flags().Has(object.FlagDestroyed) ||
			(ownedByPlayer && (item.ObjOwner != player || !item.HasOwner(player))) {
			e2eError(fmt.Errorf("ground item %q was not initialized: item=%p wire=%#x holder=%p owner=%p flags=%v", typeID, item, wireCode, item.InvHolder, item.ObjOwner, item.Flags()))
			return
		}
		e2e.groundItem = item
		e2e.groundItemTypeID = typeID
		e2e.groundItemPickupName = pickupHandler
		if expectedHandler != "" {
			e2e.groundItemPickupName = expectedHandler
		}
		e2e.groundItemPickupPtr = item.Pickup.Ptr
		e2e.groundItemDropName = dropHandler
		e2e.groundItemDropPtr = item.Drop.Ptr
		e2e.groundItemOwned = ownedByPlayer
		e2e.groundItemBefore = before
		e2e.groundItemWireCode = uint16(wireCode)
		e2e.groundItemLivesBefore = player.UpdateDataPlayer().ExtraLives
		e2e.groundItemDropped = nil
		e2e.groundItemDropChecks = 0
		e2e.lavaGroundItem = nil
		e2e.lavaGroundHealth = 0
		e2eLog.Printf("GROUND ITEM SPAWNED: item=%s pickup=%s pickup_callback=%p drop=%s drop_callback=%p object=%p owner=%p owned=%t amount=%d netcode=%d wire=%#x before=%d player_pos=(%.3f,%.3f) item_pos=(%.3f,%.3f)",
			typeID, e2e.groundItemPickupName, item.Pickup.Ptr, e2e.groundItemDropName, item.Drop.Ptr, item, item.ObjOwner, ownedByPlayer, amount, item.NetCode, wireCode, before, player.WorldPosition.X, player.WorldPosition.Y, item.WorldPosition.X, item.WorldPosition.Y)
	})
}

func (sc *e2eScenario) AssertGroundItemConsumedExtraLife(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		if player == nil || e2e.groundItem == nil || e2e.groundItemWireCode == 0 {
			return false
		}
		update := player.UpdateDataPlayer()
		if update.ExtraLives != e2e.groundItemLivesBefore+1 {
			return false
		}
		count, err := e2eInventoryItemCount(e2e.groundItemTypeID)
		if err != nil || count != e2e.groundItemBefore {
			return false
		}
		return noxServer.S().ObjectFromNetCode4ECCB0(uint32(e2e.groundItemWireCode)) == nil &&
			noxClient.Objs.ByNetCode(e2e.groundItemWireCode) == nil
	}, func() {
		player := noxServer.Players.HostUnit()
		if player == nil {
			e2eError(fmt.Errorf("host player disappeared while asserting consumed extra life"))
			return
		}
		update := player.UpdateDataPlayer()
		wantLives := e2e.groundItemLivesBefore + 1
		count, err := e2eInventoryItemCount(e2e.groundItemTypeID)
		if err != nil {
			e2eError(err)
			return
		}
		serverObject := noxServer.S().ObjectFromNetCode4ECCB0(uint32(e2e.groundItemWireCode))
		clientObject := noxClient.Objs.ByNetCode(e2e.groundItemWireCode)
		if update.ExtraLives != wantLives || count != e2e.groundItemBefore || serverObject != nil || clientObject != nil {
			e2eError(fmt.Errorf("consumed extra-life item state = lives:%d inventory:%d server:%p client:%p, want lives:%d inventory:%d and no objects",
				update.ExtraLives, count, serverObject, clientObject, wantLives, e2e.groundItemBefore))
			return
		}
		e2eLog.Printf("GROUND ITEM CONSUMED: item=%s pickup=%s callback=%p object=%p wire=%#x extra_lives=%d->%d server_inventory=%d server_object=%p client_drawable=%p",
			e2e.groundItemTypeID, e2e.groundItemPickupName, e2e.groundItemPickupPtr, e2e.groundItem,
			e2e.groundItemWireCode, e2e.groundItemLivesBefore, update.ExtraLives, count, serverObject, clientObject)
	})
}

func (sc *e2eScenario) PickupGroundItem(name string) {
	sc.addWhen(0, name+" visible", 1200, func() bool {
		item := e2e.groundItem
		if item == nil {
			return false
		}
		wireCode := noxServer.GetUnitNetCode(item)
		return wireCode > 0 && wireCode <= int(^uint16(0)) && noxClient.Objs.ByNetCode(uint16(wireCode)) != nil
	}, func() {
		item := e2e.groundItem
		wireCode := noxServer.GetUnitNetCode(item)
		drawable := noxClient.Objs.ByNetCode(uint16(wireCode))
		pos := noxClient.Viewport().ToScreenPos(drawable.Pos())
		if !pos.In(noxClient.Viewport().Screen) {
			e2eError(fmt.Errorf("ground item %q is outside the viewport: world=%v screen=%v viewport=%v", e2e.groundItemTypeID, drawable.Pos(), pos, noxClient.Viewport().Screen))
			return
		}
		e2eLog.Printf("GROUND ITEM MOUSE: item=%s object=%p drawable=%p wire=%#x world=%v screen=%v", e2e.groundItemTypeID, item, drawable, wireCode, drawable.Pos(), pos)
		// Queue a single tap before the next frame can update the hover.
		e2eQueueInput(
			&seat.MouseMoveEvent{Pos: pos},
			&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true},
			&seat.MouseButtonEvent{Button: seat.MouseButtonLeft},
		)
	})
}

func (sc *e2eScenario) AssertGroundItemPicked(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		item := e2e.groundItem
		player := noxServer.Players.HostUnit()
		if item == nil || player == nil || item.Pickup.Ptr != e2e.groundItemPickupPtr || !player.HasItem(item) || item.InvHolder != player || item.ObjOwner != player || item.Flags().Has(object.FlagActive) {
			return false
		}
		count, err := e2eInventoryItemCount(e2e.groundItemTypeID)
		if err != nil || count != e2e.groundItemBefore+1 {
			return false
		}
		typ := noxServer.Types.ByID(e2e.groundItemTypeID)
		found, clientCount, _, _ := legacy.Nox_client_inventoryItemState(uint32(typ.Ind()))
		return found && clientCount == uint32(count)
	}, func() {
		item := e2e.groundItem
		count, _ := e2eInventoryItemCount(e2e.groundItemTypeID)
		typ := noxServer.Types.ByID(e2e.groundItemTypeID)
		_, clientCount, _, _ := legacy.Nox_client_inventoryItemState(uint32(typ.Ind()))
		e2eLog.Printf("GROUND ITEM PICKED: item=%s pickup=%s callback=%p object=%p netcode=%d holder=%p owner=%p active=%t server_count=%d client_count=%d",
			e2e.groundItemTypeID, e2e.groundItemPickupName, item.Pickup.Ptr, item, item.NetCode, item.InvHolder, item.ObjOwner, item.Flags().Has(object.FlagActive), count, clientCount)
	})
}

func (sc *e2eScenario) DropGroundTrapByGameEx(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && e2e.groundItem != nil && player.HasItem(e2e.groundItem)
	}, func() {
		player := noxServer.Players.HostUnit()
		item := e2e.groundItem
		e2eLog.Printf("TRAP GAMEEX DROP: owner=%p item=%p class=%#x player_pos=%v", player, item, uint32(item.ObjClass), player.UpdateDataPlayer().Player.ViewCenter())
		legacy.DropPlayerTrap_10002030(player)
	})
}

func (sc *e2eScenario) DragInventoryItemOut(typeID string, destination image.Point, name string) {
	if destination == (image.Point{}) {
		destination = image.Pt(100, 400)
	}
	sc.addWhen(0, name+" item visible", 1200, func() bool {
		typ := noxServer.Types.ByID(typeID)
		if typ == nil {
			return false
		}
		found, column, row, _ := legacy.Nox_client_inventoryItemLocation(uint32(typ.Ind()))
		if !found {
			return false
		}
		offset := legacy.Nox_client_inventoryAnimationOffset()
		pos := image.Pt(314+50*column+25, 13+50*row-offset+25)
		return pos.X >= 314 && pos.X < 514 && pos.Y >= 13 && pos.Y < 213
	}, func() {
		typ := noxServer.Types.ByID(typeID)
		_, column, row, netCode := legacy.Nox_client_inventoryItemLocation(uint32(typ.Ind()))
		offset := legacy.Nox_client_inventoryAnimationOffset()
		pos := image.Pt(314+50*column+25, 13+50*row-offset+25)
		e2eLog.Printf("INVENTORY DROP MOUSE: item=%s column=%d row=%d netcode=%d offset=%d start=%v", typeID, column, row, netCode, offset, pos)
		e2eQueueInput(&seat.MouseMoveEvent{Pos: pos, Relative: false})
	})
	sc.Input(2, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	sc.Input(4, "", &seat.MouseMoveEvent{Pos: destination, Relative: false})
	sc.addWhen(1, name+" dragging", 600, legacy.Nox_client_inventoryHasDragged, func() {
		e2eLog.Printf("INVENTORY DROP DRAGGING: item=%s destination=%v", typeID, destination)
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
}

func (sc *e2eScenario) AssertGroundItemDropped(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		item := e2e.groundItem
		player := noxServer.Players.HostUnit()
		e2e.groundItemDropChecks++
		if e2e.groundItemDropChecks == 1 || e2e.groundItemDropChecks%300 == 0 {
			var (
				count       = -1
				clientFound bool
				clientCount uint32
				wireCode    int
				drawable    bool
				serverType  uint16
				clientType  uint32
				serverClass object.Class
				clientClass object.Class
				pickupMatch bool
				dropMatch   bool
			)
			if item != nil {
				serverType = item.TypeInd
				serverClass = item.Class()
				pickupMatch = item.Pickup.Ptr == e2e.groundItemPickupPtr
				dropMatch = item.Drop.Ptr == e2e.groundItemDropPtr
				count, _ = e2eInventoryItemCount(e2e.groundItemTypeID)
				if typ := noxServer.Types.ByID(e2e.groundItemTypeID); typ != nil {
					clientFound, clientCount, _, _ = legacy.Nox_client_inventoryItemState(uint32(typ.Ind()))
				}
				wireCode = noxServer.GetUnitNetCode(item)
				if wireCode > 0 && wireCode <= int(^uint16(0)) {
					if dr := noxClient.Objs.ByNetCode(uint16(wireCode)); dr != nil {
						drawable = true
						clientType = dr.TypeIDVal
						clientClass = dr.Class()
					}
				}
			}
			e2eLog.Printf("GROUND ITEM DROP WAIT: item=%p player=%p in_inventory=%t holder=%p owner=%p active=%t destroyed=%t pickup_match=%t drop_match=%t server_type=%d client_type=%d server_class=%v client_class=%v server_count=%d client_found=%t client_count=%d wire=%#x drawable=%t checks=%d",
				item, player, item != nil && player != nil && player.HasItem(item), func() *server.Object {
					if item == nil {
						return nil
					}
					return item.InvHolder
				}(), func() *server.Object {
					if item == nil {
						return nil
					}
					return item.ObjOwner
				}(), item != nil && item.Flags().Has(object.FlagActive), item != nil && item.Flags().Has(object.FlagDestroyed), pickupMatch, dropMatch, serverType, clientType, serverClass, clientClass, count, clientFound, clientCount, wireCode, drawable, e2e.groundItemDropChecks)
		}
		if item == nil || player == nil || player.HasItem(item) || item.InvHolder != nil ||
			item.Pickup.Ptr != e2e.groundItemPickupPtr || item.Drop.Ptr != e2e.groundItemDropPtr || !item.Flags().Has(object.FlagActive) ||
			item.Flags().Has(object.FlagDestroyed) || (e2e.groundItemOwned && item.ObjOwner != player) {
			return false
		}
		count, err := e2eInventoryItemCount(e2e.groundItemTypeID)
		if err != nil || count != e2e.groundItemBefore {
			return false
		}
		typ := noxServer.Types.ByID(e2e.groundItemTypeID)
		found, clientCount, _, _ := legacy.Nox_client_inventoryItemState(uint32(typ.Ind()))
		if clientCount != uint32(count) || found != (count != 0) {
			return false
		}
		wireCode := noxServer.GetUnitNetCode(item)
		if wireCode <= 0 || wireCode > int(^uint16(0)) {
			return false
		}
		drawable := noxClient.Objs.ByNetCode(uint16(wireCode))
		return drawable != nil && drawable.TypeIDVal == uint32(item.TypeInd)
	}, func() {
		item := e2e.groundItem
		player := noxServer.Players.HostUnit()
		wireCode := noxServer.GetUnitNetCode(item)
		drawable := noxClient.Objs.ByNetCode(uint16(wireCode))
		count, _ := e2eInventoryItemCount(e2e.groundItemTypeID)
		delta := item.WorldPosition.Sub(player.WorldPosition)
		distance := math.Hypot(float64(delta.X), float64(delta.Y))
		if distance > 200 {
			e2eError(fmt.Errorf("dropped ground item %q is %.3f units from player", e2e.groundItemTypeID, distance))
			return
		}
		e2e.groundItemDropped = item
		e2eLog.Printf("GROUND ITEM DROPPED: item=%s pickup=%s pickup_callback=%p drop=%s drop_callback=%p object=%p drawable=%p server_type=%d client_type=%d server_class=%v client_class=%v netcode=%d wire=%#x holder=%p owner=%p active=%t server_count=%d distance=%.3f pos=(%.3f,%.3f)",
			e2e.groundItemTypeID, e2e.groundItemPickupName, item.Pickup.Ptr, e2e.groundItemDropName, item.Drop.Ptr, item, drawable, item.TypeInd, drawable.TypeIDVal, item.Class(), drawable.Class(), item.NetCode, wireCode, item.InvHolder, item.ObjOwner, item.Flags().Has(object.FlagActive), count, distance, item.WorldPosition.X, item.WorldPosition.Y)
	})
}

func (sc *e2eScenario) AssertInventoryItemCount(typeID string, want int, name string) {
	sc.add(0, name, func() {
		got, err := e2eInventoryItemCount(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		if got != want {
			e2eError(fmt.Errorf("inventory %q count = %d, want %d", typeID, got, want))
			return
		}
		typ := noxServer.Types.ByID(typeID)
		found, clientCount, _, _ := legacy.Nox_client_inventoryItemState(uint32(typ.Ind()))
		if clientCount != uint32(want) || found != (want != 0) {
			e2eError(fmt.Errorf("client inventory %q = found:%t count:%d, want found:%t count:%d", typeID, found, clientCount, want != 0, want))
			return
		}
		e2eLog.Printf("INVENTORY COUNT: item=%s server=%d client=%d", typeID, got, clientCount)
	})
}

func (sc *e2eScenario) AssertServerInventoryItemCount(typeID string, want int, name string) {
	sc.add(0, name, func() {
		got, err := e2eInventoryItemCount(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		if got != want {
			e2eError(fmt.Errorf("server inventory %q count = %d, want %d", typeID, got, want))
			return
		}
		e2eLog.Printf("SERVER INVENTORY COUNT: item=%s count=%d", typeID, got)
	})
}

func (sc *e2eScenario) AssertClientInventoryItemCount(typeID string, want int, name string) {
	sc.add(0, name, func() {
		typ := noxClient.Things.TypeByID(typeID)
		if typ == nil {
			e2eError(fmt.Errorf("unknown client inventory type %q", typeID))
			return
		}
		found, got, _, _ := legacy.Nox_client_inventoryItemState(uint32(typ.Index()))
		if got != uint32(want) || found != (want != 0) {
			e2eError(fmt.Errorf("client inventory %q = found:%t count:%d, want found:%t count:%d", typeID, found, got, want != 0, want))
			return
		}
		e2eLog.Printf("CLIENT INVENTORY COUNT: item=%s count=%d", typeID, got)
	})
}

func (sc *e2eScenario) ClickInventoryItem(typeID, name string) {
	sc.add(0, name, func() {
		typ := noxClient.Things.TypeByID(typeID)
		if typ == nil {
			e2eError(fmt.Errorf("unknown client inventory type %q", typeID))
			return
		}
		found, column, row, netCode := legacy.Nox_client_inventoryItemLocation(uint32(typ.Index()))
		if !found {
			e2eError(fmt.Errorf("client inventory item %q has no visible cell", typeID))
			return
		}
		offset := legacy.Nox_client_inventoryAnimationOffset()
		pos := image.Point{
			X: 314 + 50*column + 25,
			Y: 13 + 50*row - offset + 25,
		}
		if pos.X < 314 || pos.X >= 514 || pos.Y < 13 || pos.Y >= 213 {
			e2eError(fmt.Errorf("client inventory item %q cell column:%d row:%d is outside the visible tray at offset %d (point %v)", typeID, column, row, offset, pos))
			return
		}
		e2eLog.Printf("INVENTORY CLICK: item=%s column=%d row=%d netcode=%d offset=%d point=%v cursor_mode=%d shop_mode=%d", typeID, column, row, netCode, offset, pos, legacy.InventoryInteractionMode_4675B0(), legacy.ShopInteractionMode_479590())
		e2eQueueInput(
			&seat.MouseMoveEvent{Pos: pos, Relative: false},
			&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true},
		)
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
}

func (sc *e2eScenario) ClickItemAmountAccept(offset image.Point, name string) {
	sc.add(0, name, func() {
		dialog := legacy.Get_nox_gui_itemAmount_dialog_1319228()
		if dialog == nil || dialog.GetFlags().IsHidden() {
			e2eError(fmt.Errorf("item amount dialog is not active"))
			return
		}
		accept := dialog.ChildByID(3604)
		if accept == nil {
			e2eError(fmt.Errorf("item amount accept control is unavailable"))
			return
		}
		size := accept.Size()
		pos := accept.GlobalPos().Add(image.Pt(size.X/2, size.Y/2)).Add(offset)
		e2eLog.Printf("ITEM AMOUNT CLICK: accept point=%v offset=%v dialog=%v size=%v", pos, offset, dialog.GlobalPos(), dialog.Size())
		e2eQueueInput(
			&seat.MouseMoveEvent{Pos: pos, Relative: false},
			&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true},
		)
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
}

func (sc *e2eScenario) ClickChapterBriefing(name string) {
	var briefing *gui.Window
	sc.addWhen(0, name, 1200, func() bool {
		briefing = legacy.BriefingWindow_69F498()
		return briefing != nil && !briefing.GetFlags().IsHidden() &&
			noxClient.GUI.Captured() == briefing && legacy.BriefingActive_450560() != 0 &&
			memmap.Uint32(0x5D4594, 831248) != 0
	}, func() {
		// Map entry sends MSG_CHAPTER_END even after a forced map switch.
		// Dismiss the real captured briefing through mouse input before
		// exercising in-game dialogs; releasing the autosave pause alone
		// leaves the briefing intercepting all subsequent button clicks.
		pos := briefing.GlobalPos().Add(briefing.Size().Div(2))
		e2eLog.Printf("CHAPTER BRIEFING CLICK: point=%v map=%q", pos, legacy.CurrentMapName_409B40())
		e2eQueueInput(&seat.MouseMoveEvent{Pos: pos, Relative: false})
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
	sc.addWhen(0, name+" wait for release", 1200, func() bool {
		return briefing != nil && noxClient.GUI.Captured() != briefing && legacy.BriefingActive_450560() == 0
	}, func() {
		e2eLog.Printf("CHAPTER BRIEFING CLOSED: map=%q frame=%d", legacy.CurrentMapName_409B40(), noxServer.Frame())
	})
}

func (sc *e2eScenario) ClickNPCDialogDone(name string) {
	sc.add(0, name, func() {
		dialog := legacy.NPCDialogWindow_6E6A58()
		if dialog == nil || dialog.GetFlags().IsHidden() {
			e2eError(fmt.Errorf("NPC dialog is not active"))
			return
		}
		done := dialog.ChildByID(3906)
		if done == nil || done.GetFlags().IsHidden() || !done.GetFlags().IsEnabled() {
			e2eError(fmt.Errorf("NPC dialog done control is unavailable"))
			return
		}
		size := done.Size()
		pos := done.GlobalPos().Add(image.Pt(size.X/2, size.Y/2))
		e2eLog.Printf("NPC DIALOG CLICK: done point=%v dialog=%v size=%v", pos, dialog.GlobalPos(), dialog.Size())
		e2eQueueInput(&seat.MouseMoveEvent{Pos: pos, Relative: false})
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
}

func (sc *e2eScenario) DamageInventoryItem(typeID string, health int, name string) {
	sc.add(0, name, func() {
		item, _, err := e2eInventoryItem(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		if item.HealthData == nil || item.HealthData.Max == 0 {
			e2eError(fmt.Errorf("inventory item %q has no durability", typeID))
			return
		}
		if health <= 0 || health >= int(item.HealthData.Max) || health > int(^uint16(0)) {
			e2eError(fmt.Errorf("damage health for %q must be in 1..%d, got %d", typeID, item.HealthData.Max-1, health))
			return
		}
		before := item.HealthData.Cur
		legacy.Nox_xxx_unitSetHP_4E4560(item, uint16(health))
		packet := server.BuildShopItemHealthPacket4D87A0(item)
		player := noxServer.Players.HostUnit().UpdateDataPlayer().Player
		noxServer.QueueSequencedImportantPacket_4E5390(player.Index(), packet[:], nil, 0)
		e2eLog.Printf("INVENTORY DAMAGE FIXTURE: item=%s netcode=%d before=%d after=%d max=%d worth=%d", typeID, item.NetCode, before, item.HealthData.Cur, item.HealthData.Max, item.Worth)
	})
}

func (sc *e2eScenario) AssertInventoryItemHealth(typeID string, health int, full bool, name string) {
	sc.add(0, name, func() {
		item, typeInd, err := e2eInventoryItem(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		if item.HealthData == nil || item.HealthData.Max == 0 {
			e2eError(fmt.Errorf("inventory item %q has no durability", typeID))
			return
		}
		want := uint16(health)
		if full {
			want = item.HealthData.Max
		}
		found, clientCount, clientCurrent, clientMaximum := legacy.Nox_client_inventoryItemState(uint32(typeInd))
		if item.HealthData.Cur != want || !found || clientCount == 0 || clientCurrent != want || clientMaximum != item.HealthData.Max {
			e2eError(fmt.Errorf("inventory health %q = server:%d/%d client:%d/%d found:%t count:%d, want %d/%d", typeID, item.HealthData.Cur, item.HealthData.Max, clientCurrent, clientMaximum, found, clientCount, want, item.HealthData.Max))
			return
		}
		e2eLog.Printf("INVENTORY HEALTH: item=%s server=%d/%d client=%d/%d", typeID, item.HealthData.Cur, item.HealthData.Max, clientCurrent, clientMaximum)
	})
}

func (sc *e2eScenario) SetPlayerGold(gold int, name string) {
	sc.add(0, name, func() {
		if gold < 0 || uint64(gold) > uint64(^uint32(0)) {
			e2eError(fmt.Errorf("player gold must fit uint32, got %d", gold))
			return
		}
		unit := noxServer.Players.HostUnit()
		if unit == nil {
			e2eError(fmt.Errorf("host unit is unavailable for gold fixture"))
			return
		}
		player := unit.UpdateDataPlayer().Player
		if player == nil {
			e2eError(fmt.Errorf("host player is unavailable for gold fixture"))
			return
		}
		before := player.GoldVal
		player.GoldVal = uint32(gold)
		legacy.Nox_xxx_protectGoldDelta_56F920(player.ProtPlayerGold, int32(player.GoldVal-before))
		packet := server.BuildShopGoldReportPacket4D8870(player.GoldVal)
		noxServer.QueueUnsequencedImportantPacket_4E5420(player.Index(), packet[:], nil, 1)
		e2eLog.Printf("PLAYER GOLD FIXTURE: before=%d after=%d", before, player.GoldVal)
	})
}

func (sc *e2eScenario) AssertPlayerGold(gold int, name string) {
	sc.add(0, name, func() {
		unit := noxServer.Players.HostUnit()
		if unit == nil || unit.UpdateDataPlayer().Player == nil {
			e2eError(fmt.Errorf("host player is unavailable for gold assertion"))
			return
		}
		serverGold := unit.UpdateDataPlayer().Player.GoldVal
		clientGold := legacy.Nox_client_gold_4674A0()
		if serverGold != uint32(gold) || clientGold != uint32(gold) {
			e2eError(fmt.Errorf("player gold = server:%d client:%d, want %d", serverGold, clientGold, gold))
			return
		}
		e2eLog.Printf("PLAYER GOLD: server=%d client=%d", serverGold, clientGold)
	})
}

func (sc *e2eScenario) AssertItemAmount(amount, maxAmount, price int, name string) {
	sc.add(0, name, func() {
		active, gotAmount, gotMax := legacy.Nox_gui_itemAmountState()
		if !active || gotAmount != uint32(amount) || gotMax != uint32(maxAmount) {
			e2eError(fmt.Errorf("item amount state = active:%t amount:%d max:%d, want active:true amount:%d max:%d", active, gotAmount, gotMax, amount, maxAmount))
			return
		}
		priceEnabled, gotPrice := legacy.Nox_gui_itemAmountPrice()
		if price > 0 && (!priceEnabled || gotPrice != uint32(price)) {
			e2eError(fmt.Errorf("item amount price = enabled:%t price:%d, want enabled:true price:%d", priceEnabled, gotPrice, price))
			return
		}
		e2eLog.Printf("ITEM AMOUNT: active=true amount=%d max=%d price_enabled=%t unit_price=%d", gotAmount, gotMax, priceEnabled, gotPrice)
	})
}

func (sc *e2eScenario) AssertItemAmountClosed(name string) {
	sc.add(0, name, func() {
		active, amount, maxAmount := legacy.Nox_gui_itemAmountState()
		if active {
			e2eError(fmt.Errorf("item amount state remained open: amount=%d max=%d", amount, maxAmount))
			return
		}
		e2eLog.Printf("ITEM AMOUNT: active=false")
	})
}

func (sc *e2eScenario) OpenShopFixture(typeID string, count, price int, name string) {
	sc.add(0, name, func() {
		if count <= 0 || count > 32 {
			e2eError(fmt.Errorf("shop fixture count must be in 1..32, got %d", count))
			return
		}
		if price <= 0 {
			e2eError(fmt.Errorf("shop fixture price must be positive, got %d", price))
			return
		}
		gold := uint64(count) * uint64(price)
		if gold > uint64(^uint32(0)) {
			e2eError(fmt.Errorf("shop fixture total price overflows uint32: count=%d price=%d", count, price))
			return
		}
		itemType := noxServer.Types.ByID(typeID)
		shopType := noxServer.Types.ByID("Shopkeeper")
		if itemType == nil || shopType == nil {
			e2eError(fmt.Errorf("shop fixture types are unavailable: shop=%t item=%q:%t", shopType != nil, typeID, itemType != nil))
			return
		}

		var reportGold [5]byte
		reportGold[0] = byte(netmsg.MSG_REPORT_GOLD)
		binary.LittleEndian.PutUint32(reportGold[1:], uint32(gold))
		if got := legacy.Nox_xxx_netOnPacketRecvCli_48EA70_switch(server.HostPlayerIndex, netmsg.MSG_REPORT_GOLD, reportGold[:]); got != len(reportGold) {
			e2eError(fmt.Errorf("shop fixture gold packet consumed %d bytes, want %d", got, len(reportGold)))
			return
		}

		var start [86]byte
		start[0] = 0xC9
		start[1] = 0x0D
		binary.LittleEndian.PutUint16(start[2:4], uint16(shopType.Ind()))
		for i, r := range "E2E Merchant" {
			binary.LittleEndian.PutUint16(start[4+2*i:6+2*i], uint16(r))
		}
		if got := legacy.Nox_xxx_netOnPacketRecvCli_48EA70_switch(server.HostPlayerIndex, netmsg.MSG_TRADE, start[:]); got != len(start) {
			e2eError(fmt.Errorf("shop fixture start packet consumed %d bytes, want %d", got, len(start)))
			return
		}

		for i := 0; i < count; i++ {
			var item [18]byte
			item[0] = 0xC9
			item[1] = 0x08
			binary.LittleEndian.PutUint16(item[2:4], uint16(itemType.Ind()))
			binary.LittleEndian.PutUint16(item[4:6], uint16(0x700+i))
			binary.LittleEndian.PutUint32(item[6:10], uint32(price))
			for j := 14; j < 18; j++ {
				item[j] = 0xFF
			}
			if got := legacy.Nox_xxx_netOnPacketRecvCli_48EA70_switch(server.HostPlayerIndex, netmsg.MSG_TRADE, item[:]); got != len(item) {
				e2eError(fmt.Errorf("shop fixture item packet %d consumed %d bytes, want %d", i, got, len(item)))
				return
			}
		}
		e2eLog.Printf("SHOP FIXTURE: item=%s count=%d price=%d", typeID, count, price)
	})
}

func (sc *e2eScenario) CloseShopFixture(name string) {
	sc.add(0, name, func() {
		packet := [...]byte{byte(netmsg.MSG_TRADE), 0x02}
		if got := legacy.Nox_xxx_netOnPacketRecvCli_48EA70_switch(server.HostPlayerIndex, netmsg.MSG_TRADE, packet[:]); got != len(packet) {
			e2eError(fmt.Errorf("shop fixture close packet consumed %d bytes, want %d", got, len(packet)))
			return
		}
		e2eLog.Printf("SHOP FIXTURE: closed")
	})
}

func (sc *e2eScenario) OpenServerShopFixture(typeID string, count int, name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil
	}, func() {
		if count <= 0 || count > 32 {
			e2eError(fmt.Errorf("server shop fixture count must be in 1..32, got %d", count))
			return
		}
		itemType := noxServer.Types.ByID(typeID)
		if itemType == nil {
			e2eError(fmt.Errorf("server shop fixture item type %q is unavailable", typeID))
			return
		}
		clientType := noxClient.Things.TypeByID(typeID)
		if clientType == nil {
			e2eError(fmt.Errorf("server shop fixture client item type %q is unavailable", typeID))
			return
		}
		if clientType.Index() != itemType.Ind() {
			e2eError(fmt.Errorf("server shop fixture item type index differs: server=%d client=%d", itemType.Ind(), clientType.Index()))
			return
		}
		e2eLog.Printf("SERVER SHOP ITEM TYPE: id=%s index=%d class=%v", typeID, itemType.Ind(), itemType.Class())
		player := noxServer.Players.HostUnit()
		merchant := noxServer.NewObjectByTypeID("Shopkeeper")
		if merchant == nil {
			e2eError(fmt.Errorf("server shop fixture cannot create Shopkeeper"))
			return
		}
		// This fixture verifies the trade protocol and UI, not autonomous NPC
		// behavior. Keep its synthetic merchant static like a scripted map shop.
		merchant.ObjFlags |= object.FlagNoUpdate
		idata := merchant.InitDataShopkeeper()
		idata.Count = 1
		idata.Items[0] = server.ShopkeeperItemDefinition{
			TypeInd: uint32(itemType.Ind()),
			Count:   uint8(count),
		}
		idata.BuyMultiplier = 1
		idata.SellMultiplier = 1
		pos := player.Pos()
		pos.X += 40
		noxServer.CreateObjectAt(merchant, nil, pos)
		noxServer.ObjectsAddPending()
		wireCode := noxServer.GetUnitNetCode(merchant)
		if wireCode <= 0 || wireCode > int(^uint16(0)) {
			e2eError(fmt.Errorf("server shop fixture wire code = %#x", wireCode))
			return
		}
		update := merchant.UpdateDataMonster()
		head := update.AIStackHead()
		e2eLog.Printf("SERVER SHOP MERCHANT AI: flags=%v subclass=%v stack=%d action=%v aggression=%g status=%v enemy=%p health=%d/%d",
			merchant.Flags(), merchant.SubClass().AsMonster(), update.AIStackIndex, head.Type(), update.Aggression,
			update.StatusFlags, update.CurrentEnemy, merchant.HealthData.Cur, merchant.HealthData.Max)
		e2e.shopMerchant = merchant
		e2e.shopMerchantWireCode = uint16(wireCode)
		e2e.shopSession = nil
		e2eLog.Printf("SERVER SHOP FIXTURE: merchant=%p netcode=%d wire=%#x item=%s count=%d player_pos=%v merchant_pos=%v", merchant, merchant.NetCode, wireCode, typeID, count, player.Pos(), merchant.Pos())
	})
	sc.addWhen(0, name+" visible", 1200, func() bool {
		return e2e.shopMerchant != nil && e2e.shopMerchantWireCode != 0 &&
			noxClient.Objs.ByNetCode(e2e.shopMerchantWireCode) != nil
	}, func() {
		drawable := noxClient.Objs.ByNetCode(e2e.shopMerchantWireCode)
		pos := noxClient.Viewport().ToScreenPos(drawable.Pos())
		if !pos.In(noxClient.Viewport().Screen) {
			e2eError(fmt.Errorf("server shop fixture merchant is outside the viewport: world=%v screen=%v viewport=%v", drawable.Pos(), pos, noxClient.Viewport().Screen))
			return
		}
		e2eLog.Printf("SERVER SHOP MOUSE: merchant=%p drawable=%p wire=%#x world=%v screen=%v captured=%p focused=%p",
			e2e.shopMerchant, drawable, e2e.shopMerchantWireCode, drawable.Pos(), pos, noxClient.GUI.Captured(), noxClient.GUI.Focused())
		e2eQueueInput(&seat.MouseMoveEvent{Pos: pos, Relative: false})
	})
	sc.addWhen(1, name+" cursor", 600, func() bool {
		return noxClient.Nox_client_getCursorType() == gui.CursorShop
	}, func() {
		e2eLog.Printf("SERVER SHOP CURSOR: merchant=%p wire=%#x cursor=%d captured=%p focused=%p",
			e2e.shopMerchant, e2e.shopMerchantWireCode, noxClient.Nox_client_getCursorType(), noxClient.GUI.Captured(), noxClient.GUI.Focused())
		e2eQueueInput(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
}

func (sc *e2eScenario) AssertMapShopkeeperFieldGuide(id, creature, name string, count int) {
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Objs.GetObjectByID(id) != nil
	}, func() {
		merchant := noxServer.Objs.GetObjectByID(id)
		if merchant == nil || !merchant.Class().Has(object.ClassMonster) ||
			!merchant.SubClass().AsMonster().Has(object.MonsterShopkeeper) || merchant.InitData == nil {
			e2eError(fmt.Errorf("map shopkeeper %q is invalid: object=%p", id, merchant))
			return
		}
		idata := merchant.InitDataShopkeeper()
		if count != 0 && int(idata.Count) != count {
			e2eError(fmt.Errorf("map shopkeeper %q definition count = %d, want %d", id, idata.Count, count))
			return
		}
		fieldGuide := noxServer.Types.ByID("FieldGuide")
		if fieldGuide == nil {
			e2eError(fmt.Errorf("FieldGuide object type is unavailable"))
			return
		}
		found := 0
		for i := 0; i < int(idata.Count) && i < len(idata.Items); i++ {
			def := &idata.Items[i]
			if def.TypeInd != uint32(fieldGuide.Ind()) {
				continue
			}
			param := noxServer.Types.ByInd(int(def.Param))
			if param == nil || param.ID() != creature {
				got := ""
				if param != nil {
					got = param.ID()
				}
				e2eError(fmt.Errorf("map shopkeeper %q FieldGuide parameter = %q (%d), want %q", id, got, def.Param, creature))
				return
			}
			if def.Count == 0 {
				e2eError(fmt.Errorf("map shopkeeper %q has an empty FieldGuide definition", id))
				return
			}
			found++
		}
		if found != 1 {
			e2eError(fmt.Errorf("map shopkeeper %q FieldGuide definition count = %d, want 1", id, found))
			return
		}
		e2eLog.Printf("MAP SHOPKEEPER FIELD GUIDE: id=%q merchant=%p definitions=%d creature=%q", id, merchant, idata.Count, creature)
	})
}

func (sc *e2eScenario) OpenMapShopkeeper(id, name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil && noxServer.Objs.GetObjectByID(id) != nil
	}, func() {
		player := noxServer.Players.HostUnit()
		merchant := noxServer.Objs.GetObjectByID(id)
		if merchant == nil || !merchant.Class().Has(object.ClassMonster) ||
			!merchant.SubClass().AsMonster().Has(object.MonsterShopkeeper) || merchant.InitData == nil {
			e2eError(fmt.Errorf("map shopkeeper %q is invalid: object=%p", id, merchant))
			return
		}
		wireCode := noxServer.GetUnitNetCode(merchant)
		if wireCode <= 0 || wireCode > int(^uint16(0)) {
			e2eError(fmt.Errorf("map shopkeeper %q wire code = %#x", id, wireCode))
			return
		}
		pos := merchant.Pos()
		pos.X -= 48
		asObjectS(player).SetPos(pos)
		e2e.shopMerchant = merchant
		e2e.shopMerchantWireCode = uint16(wireCode)
		e2e.shopSession = nil
		e2eLog.Printf("MAP SHOPKEEPER: id=%q merchant=%p wire=%#x player_pos=%v merchant_pos=%v inventory_state=%d inventory_offset=%d",
			id, merchant, wireCode, player.Pos(), merchant.Pos(), legacy.Nox_client_inventoryAnimationState(), legacy.Nox_client_inventoryAnimationOffset())
	})
	sc.addWhen(0, name+" visible", 1200, func() bool {
		if e2e.shopMerchant == nil || e2e.shopMerchantWireCode == 0 {
			return false
		}
		drawable := noxClient.Objs.ByNetCode(e2e.shopMerchantWireCode)
		return drawable != nil && noxClient.Viewport().ToScreenPos(drawable.Pos()).In(noxClient.Viewport().Screen)
	}, func() {
		drawable := noxClient.Objs.ByNetCode(e2e.shopMerchantWireCode)
		pos := noxClient.Viewport().ToScreenPos(drawable.Pos())
		e2eLog.Printf("MAP SHOPKEEPER TARGETING: merchant=%p drawable=%p wire=%#x world=%v screen=%v",
			e2e.shopMerchant, drawable, e2e.shopMerchantWireCode, drawable.Pos(), pos)
		e2eQueueInput(&seat.MouseMoveEvent{Pos: pos, Relative: false})
	})
	sc.addWhen(1, name+" cursor", 600, func() bool {
		drawable := noxClient.Objs.ByNetCode(e2e.shopMerchantWireCode)
		if drawable == nil {
			return false
		}
		// Repositioning the player and closing inventory can still move the
		// viewport. Follow the real drawable until cursor hit-testing agrees;
		// a cached talk/shop cursor alone does not identify the intended NPC.
		pos := noxClient.Viewport().ToScreenPos(drawable.Pos())
		if !pos.In(noxClient.Viewport().Screen) {
			return false
		}
		if pos != noxClient.Inp.GetMousePos() {
			e2eQueueInput(&seat.MouseMoveEvent{Pos: pos, Relative: false})
			return false
		}
		target := legacy.CursorInteractionTarget_476F90()
		cursor := noxClient.Nox_client_getCursorType()
		return target != nil && target.NetCode32 == uint32(e2e.shopMerchantWireCode) &&
			(cursor == gui.CursorShop || cursor == gui.CursorTalk)
	}, func() {
		target := legacy.CursorInteractionTarget_476F90()
		if target == nil {
			e2eError(fmt.Errorf("map shopkeeper %q is not the client target at mouse=%v", id, noxClient.Inp.GetMousePos()))
			return
		}
		if target.NetCode32 != uint32(e2e.shopMerchantWireCode) {
			e2eError(fmt.Errorf("map shopkeeper %q client target code = %#x, want %#x", id, target.NetCode32, e2e.shopMerchantWireCode))
			return
		}
		serverPlayer := noxServer.Players.HostUnit()
		if serverPlayer == nil {
			e2eError(fmt.Errorf("map shopkeeper %q has no host player", id))
			return
		}
		serverUpdate := serverPlayer.UpdateDataPlayer()
		resolved := noxServer.S().ObjectFromNetCode4ECCB0(uint32(e2e.shopMerchantWireCode))
		if resolved != e2e.shopMerchant {
			e2eError(fmt.Errorf("map shopkeeper %q wire code resolved to %p, want %p", id, resolved, e2e.shopMerchant))
			return
		}
		if dialogState, inventoryState := legacy.NPCDialogActive_47A260(), legacy.ShopWindowActive_478030(); dialogState != 0 || inventoryState != 0 || coopSaveRequested_4DB1B0() || serverUpdate.DialogWith != nil || serverUpdate.TradeSession != nil {
			e2eError(fmt.Errorf("map shopkeeper %q request gates are active: cursor=%d client dialog=%d inventory=%d blocked=%t server dialog=%p trade=%p",
				id, noxClient.Nox_client_getCursorType(), dialogState, inventoryState, coopSaveRequested_4DB1B0(), serverUpdate.DialogWith, serverUpdate.TradeSession))
			return
		}
		e2eLog.Printf("MAP SHOPKEEPER CLICK: id=%q target=%p wire=%#x cursor=%d class=%v subclass=%v flags70=%#x",
			id, target, target.NetCode32, noxClient.Nox_client_getCursorType(), target.Class(), target.SubClass(), target.XStatus())
		e2eQueueInput(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
}

func (sc *e2eScenario) AcquireFieldGuideFixture(creature, name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil
	}, func() {
		guide := server.RewardFieldGuideID4F0D20(creature)
		if guide <= 0 || guide >= 41 {
			e2eError(fmt.Errorf("field-guide fixture creature %q has invalid guide ID %d", creature, guide))
			return
		}
		player := noxServer.Players.HostUnit()
		update := player.UpdateDataPlayer()
		if update == nil || update.Player == nil {
			e2eError(fmt.Errorf("field-guide fixture player data is unavailable: unit=%p update=%p", player, update))
			return
		}
		// Regular multiplayer grants every guide during player setup. Clear only
		// this fixture's guide so the real collision/use/award path can run.
		initialLevel := update.Player.BeastScrollLvl[guide]
		update.Player.BeastScrollLvl[guide] = 0
		item := noxServer.NewObjectByTypeID("FieldGuide")
		if item == nil {
			e2eError(fmt.Errorf("field-guide fixture cannot create FieldGuide"))
			return
		}
		if item.Use.Ptr != legacy.Get_sub_53F930() || item.UseData.Ptr == nil {
			e2eError(fmt.Errorf("field-guide fixture callbacks are unavailable: item=%p use=%p data=%p", item, item.Use.Ptr, item.UseData.Ptr))
			return
		}
		item.UseDataFieldGuide().SetCreature(creature)
		noxServer.CreateObjectAt(item, nil, player.Pos())
		noxServer.ObjectsAddPending()
		if !item.Flags().Has(object.FlagActive) || item.Flags().Has(object.FlagDestroyed) {
			e2eError(fmt.Errorf("field-guide fixture item was not activated: item=%p flags=%v", item, item.Flags()))
			return
		}

		e2e.fieldGuideID = guide
		e2e.fieldGuideCreature = creature
		// Keep the real host reliable path intact. In particular, the guide
		// report must advance the client's important-message sequence before a
		// later shop dialog can be delivered on the same stream.
		noxServer.SignCollide4EAB40(item, player, nil)
		if level := update.Player.BeastScrollLvl[guide]; level != 1 {
			e2eError(fmt.Errorf("field-guide fixture %q server level = %d, want 1", creature, level))
			return
		}
		e2eLog.Printf("FIELD GUIDE ACQUIRED: creature=%s guide=%d item=%p player=%p initial_level=%d", creature, guide, item, player, initialLevel)
	})
}

func (sc *e2eScenario) AssertFieldGuideReward(creature, name string) {
	sc.add(0, name, func() {
		guide := server.RewardFieldGuideID4F0D20(creature)
		if guide != e2e.fieldGuideID || creature != e2e.fieldGuideCreature {
			e2eError(fmt.Errorf("field-guide reward target = %q/%d, acquired %q/%d", creature, guide, e2e.fieldGuideCreature, e2e.fieldGuideID))
			return
		}
		level, guideMode, _, page, found := legacy.Nox_client_guideRewardState45D140(guide)
		if level != 1 || !guideMode || !found {
			e2eError(fmt.Errorf("field-guide client reward = level:%d guide-mode:%t page:%d found:%t, want level 1 active sorted page", level, guideMode, page, found))
			return
		}
		e2eLog.Printf("FIELD GUIDE REWARD: creature=%s guide=%d level=%d page=%d guide_mode=%t", creature, guide, level, page, guideMode)
	})
}

func (sc *e2eScenario) AssertFieldGuideRewardOpen(creature, name string) {
	sc.add(0, name, func() {
		guide := server.RewardFieldGuideID4F0D20(creature)
		if guide != e2e.fieldGuideID || creature != e2e.fieldGuideCreature {
			e2eError(fmt.Errorf("field-guide reward target = %q/%d, acquired %q/%d", creature, guide, e2e.fieldGuideCreature, e2e.fieldGuideID))
			return
		}
		level, guideMode, bookOpen, page, found := legacy.Nox_client_guideRewardState45D140(guide)
		if level != 1 || !guideMode || !bookOpen || !found {
			e2eError(fmt.Errorf("field-guide client reward = level:%d guide-mode:%t book-open:%t page:%d found:%t, want level 1 on an open sorted guide page", level, guideMode, bookOpen, page, found))
			return
		}
		e2eLog.Printf("FIELD GUIDE REWARD OPEN: creature=%s guide=%d level=%d page=%d guide_mode=%t book_open=%t", creature, guide, level, page, guideMode, bookOpen)
	})
}

func (sc *e2eScenario) CloseFieldGuideReward(name string) {
	sc.add(0, name, func() {
		legacy.Nox_client_toggleSpellbook_45AC70()
		e2eLog.Printf("FIELD GUIDE REWARD: closed")
	})
}

func (sc *e2eScenario) AssertServerShop(active bool, typeID string, count int, name string) {
	sc.add(0, name, func() {
		player := noxServer.Players.HostUnit()
		if player == nil {
			e2eError(fmt.Errorf("server shop assertion has no host player unit"))
			return
		}
		session := player.UpdateDataPlayer().TradeSession
		if active {
			if session == nil || !noxServer.Server.IsTradeSessionNative(session) {
				e2eError(fmt.Errorf("server shop session = %p native=%t, want active native session", session, noxServer.Server.IsTradeSessionNative(session)))
				return
			}
			if session.Active != 1 || session.FirstTrader != player || session.SecondTrader != e2e.shopMerchant || session.ShopMode != 1 {
				e2eError(fmt.Errorf("server shop session fields = active:%d player:%p merchant:%p kind:%d", session.Active, session.FirstTrader, session.SecondTrader, session.ShopMode))
				return
			}
			gotCount := 0
			var cost uint32
			for item := session.ShopItems; item != nil; item = item.Next {
				if item.Item == nil {
					e2eError(fmt.Errorf("server shop item %d has nil object", gotCount))
					return
				}
				typ := item.Item.ObjectTypeC()
				if typ == nil {
					e2eError(fmt.Errorf("server shop item %d has unknown type index %d", gotCount, item.Item.TypeInd))
					return
				}
				if typeID != "" && typ.ID() != typeID {
					e2eError(fmt.Errorf("server shop item %d type = %q, want %q", gotCount, typ.ID(), typeID))
					return
				}
				if item.Cost == 0 {
					e2eError(fmt.Errorf("server shop item %d has zero cost", gotCount))
					return
				}
				cost = item.Cost
				gotCount++
			}
			if count != 0 && gotCount != count {
				e2eError(fmt.Errorf("server shop item count = %d, want %d", gotCount, count))
				return
			}
			if count != 0 && e2e.shopMerchant != nil {
				definitionCount := 0
				idata := e2e.shopMerchant.InitDataShopkeeper()
				for i := 0; i < int(idata.Count); i++ {
					if typ := noxServer.Types.ByInd(int(idata.Items[i].TypeInd)); typ != nil && (typeID == "" || typ.ID() == typeID) {
						definitionCount += int(idata.Items[i].Count)
					}
				}
				if definitionCount != count {
					e2eError(fmt.Errorf("server shop definition count = %d, want %d", definitionCount, count))
					return
				}
			}
			e2e.shopSession = session
			e2eLog.Printf("SERVER SHOP: active=true session=%p merchant=%p item=%s count=%d cost=%d", session, session.SecondTrader, typeID, gotCount, cost)
			return
		}
		if session != nil {
			e2eError(fmt.Errorf("server shop session remained active: %p", session))
			return
		}
		if e2e.shopSession != nil && noxServer.Server.IsTradeSessionNative(e2e.shopSession) {
			e2eError(fmt.Errorf("server shop session remained allocated: %p", e2e.shopSession))
			return
		}
		e2eLog.Printf("SERVER SHOP: active=false released=true")
	})
}

func (sc *e2eScenario) AssertServerShopFieldGuide(creature string, count int, name string) {
	sc.add(0, name, func() {
		player := noxServer.Players.HostUnit()
		if player == nil {
			e2eError(fmt.Errorf("server field-guide shop assertion has no host player unit"))
			return
		}
		session := player.UpdateDataPlayer().TradeSession
		if session == nil || !noxServer.Server.IsTradeSessionNative(session) {
			e2eError(fmt.Errorf("server shop session = %p native=%t, want active native session", session, noxServer.Server.IsTradeSessionNative(session)))
			return
		}
		got := 0
		for node := session.ShopItems; node != nil; node = node.Next {
			item := node.Item
			if item == nil || !item.Class().Has(object.ClassInfoBook) || !item.SubClass().AsBook().Has(object.BookFieldGuide) {
				continue
			}
			if item.UseData.Ptr != nil && item.UseDataFieldGuide().Creature() == creature {
				got++
			}
		}
		if got != count {
			e2eError(fmt.Errorf("server shop field guide %q count = %d, want %d", creature, got, count))
			return
		}
		e2eLog.Printf("SERVER SHOP FIELD GUIDE: creature=%s count=%d", creature, got)
	})
}

func (sc *e2eScenario) ClickShopFieldGuide(creature, name string) {
	sc.add(0, name, func() {
		player := noxServer.Players.HostUnit()
		if player == nil || player.UpdateDataPlayer().Player == nil {
			e2eError(fmt.Errorf("shop purchase has no host player"))
			return
		}
		session := player.UpdateDataPlayer().TradeSession
		active, mode, _ := legacy.Nox_gui_shopState()
		if session == nil || !noxServer.Server.IsTradeSessionNative(session) || !active || mode != 2 {
			e2eError(fmt.Errorf("field-guide purchase requires an active native shop in buy mode"))
			return
		}
		var selected *server.TradeItem
		for node := session.ShopItems; node != nil; node = node.Next {
			item := node.Item
			if item != nil && item.Class().Has(object.ClassInfoBook) && item.SubClass().AsBook().Has(object.BookFieldGuide) &&
				item.UseData.Ptr != nil && item.UseDataFieldGuide().Creature() == creature {
				if selected != nil {
					e2eError(fmt.Errorf("shop has multiple field guides for %q", creature))
					return
				}
				selected = node
			}
		}
		if selected == nil {
			e2eError(fmt.Errorf("shop has no field guide for %q", creature))
			return
		}
		guide := server.RewardFieldGuideID4F0D20(creature)
		if guide <= 0 || guide >= 41 {
			e2eError(fmt.Errorf("shop purchase %q has invalid guide ID %d", creature, guide))
			return
		}
		clientLevel, _, _, _, _ := legacy.Nox_client_guideRewardState45D140(guide)
		if player.UpdateDataPlayer().Player.BeastScrollLvl[guide] != 0 || clientLevel != 0 {
			e2eError(fmt.Errorf("shop purchase %q must begin with an unknown field guide", creature))
			return
		}
		item := selected.Item
		found, x, y, typeInd, count, price := legacy.Nox_client_shopItemLocation(item.NetCode)
		pos := image.Pt(x, y)
		if !found || typeInd != uint32(item.TypeInd) || count != 1 || price != selected.Cost || price == 0 ||
			!pos.In(noxClient.Viewport().Screen) || player.UpdateDataPlayer().Player.GoldVal < price {
			e2eError(fmt.Errorf("field-guide shop cell %q = found:%t type:%d count:%d price:%d point:%v; server type:%d price:%d",
				creature, found, typeInd, count, price, pos, item.TypeInd, selected.Cost))
			return
		}
		e2e.shopPurchaseItem = item
		e2e.shopPurchaseGold = player.UpdateDataPlayer().Player.GoldVal
		e2e.shopPurchasePrice = price
		e2eLog.Printf("SHOP FIELD GUIDE CLICK: creature=%s item=%p netcode=%d price=%d gold=%d point=%v",
			creature, item, item.NetCode, price, e2e.shopPurchaseGold, pos)
		e2eQueueInput(&seat.MouseMoveEvent{Pos: pos, Relative: false})
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
}

func (sc *e2eScenario) AssertShopFieldGuidePurchased(creature, name string) {
	sc.add(0, name, func() {
		player := noxServer.Players.HostUnit()
		item := e2e.shopPurchaseItem
		if player == nil || item == nil || item.UseData.Ptr == nil || item.UseDataFieldGuide().Creature() != creature ||
			!player.HasItem(item) || item.InvHolder != player || item.Flags().Has(object.FlagDestroyed) {
			e2eError(fmt.Errorf("purchased field guide %q did not move into the host inventory: item=%p player=%p", creature, item, player))
			return
		}
		wantGold := e2e.shopPurchaseGold - e2e.shopPurchasePrice
		serverGold, clientGold := player.UpdateDataPlayer().Player.GoldVal, legacy.Nox_client_gold_4674A0()
		found, _, _, _, _, _ := legacy.Nox_client_shopItemLocation(item.NetCode)
		if serverGold != wantGold || clientGold != wantGold || found {
			e2eError(fmt.Errorf("field-guide purchase %q = gold server:%d client:%d shop-cell:%t, want gold:%d removed-cell",
				creature, serverGold, clientGold, found, wantGold))
			return
		}
		e2eLog.Printf("SHOP FIELD GUIDE PURCHASED: creature=%s item=%p player=%p netcode=%d price=%d gold=%d->%d client_gold=%d",
			creature, item, player, item.NetCode, e2e.shopPurchasePrice, e2e.shopPurchaseGold, serverGold, clientGold)
	})
}

func (sc *e2eScenario) AssertFieldGuideLearned(creature, name string) {
	sc.add(0, name, func() {
		guide := server.RewardFieldGuideID4F0D20(creature)
		player := noxServer.Players.HostUnit()
		if guide <= 0 || guide >= 41 || player == nil || player.UpdateDataPlayer().Player == nil {
			e2eError(fmt.Errorf("field-guide learning assertion has no valid player/guide for %q", creature))
			return
		}
		serverLevel := player.UpdateDataPlayer().Player.BeastScrollLvl[guide]
		clientLevel, guideMode, bookOpen, page, found := legacy.Nox_client_guideRewardState45D140(guide)
		if serverLevel != 1 || clientLevel != 1 || !guideMode || !bookOpen || !found {
			e2eError(fmt.Errorf("field guide %q learned = server:%d client:%d guide-mode:%t book-open:%t page:%d found:%t",
				creature, serverLevel, clientLevel, guideMode, bookOpen, page, found))
			return
		}
		e2eLog.Printf("FIELD GUIDE LEARNED: creature=%s guide=%d server_level=%d client_level=%d page=%d book_open=%t",
			creature, guide, serverLevel, clientLevel, page, bookOpen)
	})
}

func (sc *e2eScenario) AssertShop(active bool, mode, count int, name string) {
	sc.add(0, name, func() {
		gotActive, gotMode, gotCount := legacy.Nox_gui_shopState()
		if gotActive != active || gotMode != uint32(mode) || gotCount != uint32(count) {
			e2eError(fmt.Errorf("shop state = active:%t mode:%d count:%d, want active:%t mode:%d count:%d", gotActive, gotMode, gotCount, active, mode, count))
			return
		}
		e2eLog.Printf("SHOP: active=%t mode=%d count=%d", gotActive, gotMode, gotCount)
	})
}

func imageDiff(pix1, pix2 []byte) []byte {
	out := make([]byte, len(pix1))
	for i := range out {
		if i >= len(pix2) {
			out[i] = pix1[i]
			if i%4 == 3 { // keep unmatched pixels visible
				out[i] = 0xff
			}
			continue
		}
		dp := int16(pix1[i]) - int16(pix2[i])
		if dp < 0 {
			dp = -dp
		}
		dp *= 10
		if dp > 0xff {
			dp = 0xff
		}
		if i%4 == 3 { // alpha
			dp = 0xff - dp
		}
		out[i] = byte(dp)
	}
	return out
}

type e2eCheckSave struct {
	Name   string
	Hashes map[string]string
}

func (sc *e2eScenario) Save(name string, hashes map[string]string) {
	sc.add(0, name, func() {
		e2e.checkSave = &e2eCheckSave{Name: name, Hashes: hashes}
	})
}

func (sc *e2eScenario) AssertCoopAutosaveSelected(mapName, className, name string) {
	sc.add(0, name, func() {
		if characterSelectionWindow_713A08 == nil || characterSelectionList_7139F4 == nil {
			e2eError(fmt.Errorf("coop save selection window is unavailable"))
			return
		}
		if len(characterSelectionSaves_713A18) != maxSaveSlots {
			e2eError(fmt.Errorf("coop save slots = %d, want %d", len(characterSelectionSaves_713A18), maxSaveSlots))
			return
		}
		sv := &characterSelectionSaves_713A18[0]
		path := sv.Path()
		if path == "" || datapath.SaveNameFromPath(path) != common.SaveAuto {
			e2eError(fmt.Errorf("coop autosave path = %q, want %q slot", path, common.SaveAuto))
			return
		}
		if latest := newestCampaignSaveSlot_46CDC0(characterSelectionSaves_713A18); latest != 0 {
			e2eError(fmt.Errorf("latest coop save slot = %d, want autosave slot 0", latest))
			return
		}
		if playerName := sv.Player.Name(); playerName == "" {
			e2eError(fmt.Errorf("coop autosave has an empty player name"))
			return
		}
		if ts := sv.Timestamp.Time(); ts.IsZero() || ts.Year() < 1997 {
			e2eError(fmt.Errorf("coop autosave timestamp = %v, want a valid embedded timestamp", ts))
			return
		}
		gotMap := alloc.GoStringS(sv.MapNameBuf[:])
		if want := e2eMapBaseName(mapName); want != "" && e2eMapBaseName(gotMap) != want {
			e2eError(fmt.Errorf("coop autosave map = %q, want %q", gotMap, mapName))
			return
		}
		if className != "" {
			var wantClass int
			switch strings.ToLower(strings.TrimSpace(className)) {
			case "warrior":
				wantClass = 0
			case "wizard":
				wantClass = 1
			case "conjurer":
				wantClass = 2
			default:
				e2eError(fmt.Errorf("unknown E2E player class %q", className))
				return
			}
			if got := int(sv.Player.PlayerClass()); got != wantClass {
				e2eError(fmt.Errorf("coop autosave class = %d, want %s (%d)", got, className, wantClass))
				return
			}
		}
		e2eLog.Printf("COOP AUTOSAVE SELECTED: path=%q player=%q class=%d map=%q stage=%d timestamp=%s latest=0",
			path, sv.Player.Name(), sv.Player.PlayerClass(), gotMap, sv.Stage, sv.Timestamp.Time().Format(time.RFC3339))
	})
}

func (sc *e2eScenario) Screen(name string) {
	sc.add(0, name, func() {
		var serverNetCode uint32
		var playerStatus uint32
		var playerPhase byte
		var serverPos types.Pointf
		var serverHealthCur, serverHealthMax uint16
		var dialogActive bool
		if unit := noxServer.Players.HostUnit(); unit != nil {
			serverNetCode = unit.NetCode
			serverPos = unit.WorldPosition
			if health := unit.HealthData; health != nil {
				serverHealthCur = health.Cur
				serverHealthMax = health.Max
			}
			update := unit.UpdateDataPlayer()
			dialogActive = update.DialogWith != nil
			if player := unit.ControllingPlayer(); player != nil {
				playerStatus = player.StatusFlags
				playerPhase = player.JoinPhase
			}
		}
		itemAmountActive, itemAmount, itemAmountMax := legacy.Nox_gui_itemAmountState()
		e2eLog.Printf("SCREEN: %s connected=%t player_netcode=%d server_netcode=%d player_phase=%d player_status=%#x server_pos=(%.3f,%.3f) server_health=%d/%d dialog_active=%t drawables=%d player_drawable=%t inventory_state=%d inventory_offset=%d inventory_dragged=%t item_amount_active=%t item_amount=%d item_amount_max=%d", name, nox_client_isConnected(), legacy.ClientPlayerNetCode(), serverNetCode, playerPhase, playerStatus, serverPos.X, serverPos.Y, serverHealthCur, serverHealthMax, dialogActive, noxClient.Objs.Count, noxClient.ClientPlayerUnit() != nil, legacy.Nox_client_inventoryAnimationState(), legacy.Nox_client_inventoryAnimationOffset(), legacy.Nox_client_inventoryHasDragged(), itemAmountActive, itemAmount, itemAmountMax)
		screen := strings.ReplaceAll(strings.ToLower(name), " ", "_")
		fname := filepath.Join(e2e.path, "testdata", screen)
		artifact := fname
		if dir := os.Getenv("NOX_E2E_SCREEN_ARTIFACTS"); dir != "" && !e2eOverride {
			artifact = filepath.Join(dir, screen)
		}
		if err := os.MkdirAll(filepath.Dir(artifact), 0755); err != nil {
			panic(err)
		}
		img := noxClient.r.CopyPixBuffer()
		var ibuf bytes.Buffer
		if err := png.Encode(&ibuf, img); err != nil {
			panic(err)
		}
		if e2eOverride {
			if err := os.WriteFile(fname+".png", ibuf.Bytes(), 0644); err != nil {
				panic(err)
			}
			return
		}
		gotName := artifact + "_got.png"
		diffName := artifact + "_diff.png"
		if _, err := os.Stat(gotName); err == nil {
			if err = os.Remove(gotName); err != nil {
				e2eLog.Println(err)
			}
		}
		if _, err := os.Stat(diffName); err == nil {
			if err = os.Remove(diffName); err != nil {
				e2eLog.Println(err)
			}
		}
		want, err := sc.screenReferences.expectedFrame(name, noxServer.Strings())
		if err != nil {
			if writeErr := os.WriteFile(gotName, ibuf.Bytes(), 0644); writeErr != nil {
				panic(writeErr)
			}
			e2eError(fmt.Errorf("%w (%s)", err, gotName))
			return
		}
		if want != "" {
			if got := e2eScreenDigest(img); got != want {
				if err := os.WriteFile(gotName, ibuf.Bytes(), 0644); err != nil {
					panic(err)
				}
				e2eError(fmt.Errorf("screen %q pixel SHA-256 %s differs from reference %s (map %q, frame %d, size %v, language %d, original English font %t, %s)",
					name, got, want, legacy.CurrentMapFilename_409B30(), noxServer.Frame(), img.Rect.Size(),
					noxServer.Strings().Lang(), noxClient.language.originalEnglishFontLoaded, gotName))
				return
			}
			e2eLog.Printf("SCREEN MATCH: %s", name)
			return
		}
		if data, err := os.ReadFile(fname + ".png"); err == nil {
			exp, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				panic(err)
			}
			if exp.Bounds().Size() != img.Bounds().Size() {
				if err := os.WriteFile(gotName, ibuf.Bytes(), 0644); err != nil {
					panic(err)
				}
				e2eError(fmt.Errorf("screen %q size %v differs from %v in %s (%s)", name, img.Bounds().Size(), exp.Bounds().Size(), fname+".png", gotName))
				return
			}
			var edata []byte
			switch exp := exp.(type) {
			case *image.RGBA:
				edata = exp.Pix
			case *image.NRGBA:
				edata = exp.Pix
			default:
				panic(exp)
			}
			if !bytes.Equal(img.Pix, edata) {
				if err := os.WriteFile(gotName, ibuf.Bytes(), 0644); err != nil {
					panic(err)
				}

				diff := imageDiff(img.Pix, edata)
				ibuf.Reset()
				img.Pix = diff
				if err := png.Encode(&ibuf, img); err != nil {
					panic(err)
				}
				if err := os.WriteFile(diffName, ibuf.Bytes(), 0644); err != nil {
					panic(err)
				}
				e2eError(fmt.Errorf("screen %q differs from %s", name, fname+".png"))
			}
		} else if os.IsNotExist(err) {
			if err := os.WriteFile(artifact+".png", ibuf.Bytes(), 0644); err != nil {
				panic(err)
			}
		} else {
			panic(err)
		}
	})
}

type e2eFileYML struct {
	ScreenReference  *e2eScreenReference `yaml:"screen-reference,omitempty"`
	ScreenReferences e2eScreenReferences `yaml:"screen-references,omitempty"`
	MapProfile       string              `yaml:"map-profile,omitempty"`
	Steps            []e2eStepYML        `yaml:"steps"`
}

type e2eStepYML struct {
	AwardMessageVariant *int  `yaml:"award-message-variant,omitempty"`
	CastMessageVariants []int `yaml:"cast-message-variants,omitempty"`

	Action   string        `yaml:"action"`
	Time     uint64        `yaml:"dt,omitempty"`
	Dur      time.Duration `yaml:"dur,omitempty"`
	Name     string        `yaml:"name,omitempty"`
	Role     string        `yaml:"role,omitempty"`
	Text     string        `yaml:"text,omitempty"`
	TextID   strman.ID     `yaml:"text-id,omitempty"`
	X        int           `yaml:"x,omitempty"`
	Y        int           `yaml:"y,omitempty"`
	Ang      float64       `yaml:"ang,omitempty"`
	Row      int           `yaml:"row,omitempty"`
	Slot     int           `yaml:"slot,omitempty"`
	Extent   uint32        `yaml:"extent,omitempty"`
	Spell    int           `yaml:"spell,omitempty"`
	Item     string        `yaml:"item,omitempty"`
	Creature string        `yaml:"creature,omitempty"`
	Handler  string        `yaml:"handler,omitempty"`
	Expected string        `yaml:"expect-handler,omitempty"`
	Drop     string        `yaml:"drop-handler,omitempty"`
	Owned    bool          `yaml:"owned-by-player,omitempty"`
	Modifier string        `yaml:"modifier,omitempty"`
	Mask     uint32        `yaml:"mask,omitempty"`
	Count    int           `yaml:"count,omitempty"`
	Amount   int           `yaml:"amount,omitempty"`
	Max      int           `yaml:"max,omitempty"`
	Price    int           `yaml:"price,omitempty"`
	Gold     int           `yaml:"gold,omitempty"`
	Health   int           `yaml:"health,omitempty"`
	Color    int           `yaml:"color,omitempty"`
	Map      string        `yaml:"map,omitempty"`
	GameMode string        `yaml:"game-mode,omitempty"`
	Class    string        `yaml:"class,omitempty"`
	Function string        `yaml:"function,omitempty"`
	Full     bool          `yaml:"full,omitempty"`
	Mode     int           `yaml:"mode,omitempty"`
	Active   bool          `yaml:"active,omitempty"`
	Event    *e2eStepRaw   `yaml:"ev,omitempty"`
}

func (sc *e2eScenario) Load(path string) {
	e2eLog.Printf("LOAD: %s", path)
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	var list e2eFileYML
	err = yaml.Unmarshal(data, &list)
	if err != nil {
		panic(err)
	}
	sc.screenReferences = list.ScreenReferences
	if list.ScreenReference != nil {
		sc.screenReferences = append(sc.screenReferences, list.ScreenReference)
	}
	for _, l := range list.Steps {
		dt := time.Duration(l.Time)
		if l.Dur != 0 {
			dt = l.Dur
		}
		switch l.Action {
		case "checkpoint":
			sc.Wait(dt, l.Name)
			// A blocking peer operation may advance virtual time. Queue the
			// following phase from the current clock after this one finishes.
			sc.Exec()
		case "quit":
			sc.Quit(dt)
		case "check-console-commands":
			sc.Wait(dt, "")
			sc.CheckConsoleCommands(l.Name)
		case "check-multiplayer-chat":
			sc.Wait(dt, "")
			sc.CheckMultiplayerChat(l.Role, l.Name)
		case "check-multiplayer-chat-exchange":
			sc.Wait(dt, "")
			sc.CheckMultiplayerChatExchange(l.Role, l.Name)
		case "assert-item-amount-icon":
			sc.Wait(dt, "")
			sc.AssertItemAmountIcon(l.Item, l.Name)
		case "check-trap-quickbar-icons":
			sc.Wait(dt, "")
			sc.CheckTrapQuickbarIcons(l.Name)
		case "check-book-reward-default":
			sc.Wait(dt, "")
			sc.CheckBookRewardDefault(spell.ID(l.Spell), l.Active, l.AwardMessageVariant, l.Name)
		case "check-award-frame-pacing":
			sc.Wait(dt, "")
			sc.CheckAwardFramePacing(l.Name)
		case "check-level-up-controls":
			sc.Wait(dt, "")
			sc.CheckLevelUpControls(l.Text == "ability-reward")
		case "check-ai-script-slot-reuse":
			sc.Wait(dt, "")
			sc.CheckAIScriptSlotReuse(l.Text, l.Name)
		case "check-quickbar-buff-cast":
			sc.Wait(dt, "")
			sc.CheckQuickbarBuffCast(spell.ID(l.Spell), l.AwardMessageVariant, l.CastMessageVariants, l.Name)
		case "check-npc-dialog-repeat":
			sc.Wait(dt, "")
			sc.CheckNPCDialogRepeat(l.Count, l.Name)
		case "check-wounded-apprentice":
			sc.Wait(dt, "")
			sc.CheckWoundedApprentice(l.Name)
		case "check-warrior-ability":
			sc.Wait(dt, "")
			sc.CheckWarriorAbility(server.Ability(l.Spell), l.Name, l.Text)
		case "check-manual-save-load":
			sc.Wait(dt, "")
			sc.CheckManualSaveLoad(l.Slot, l.Name)
		case "audit-client-options":
			sc.Wait(dt, "")
			sc.AuditClientOptions(l.Mode, l.Name)
		case "check-main-options-lifecycle":
			sc.Wait(dt, "")
			sc.CheckMainOptionsLifecycle4AA6B0(l.Mode, l.Name)
		case "click-main-options-back":
			sc.Wait(dt, "")
			sc.ClickMainOptionsBack4AA6B0(l.Name)
		case "select-manual-campaign-save":
			sc.Wait(dt, "")
			sc.SelectManualCampaignSave(l.Slot, l.Name)
		case "assert-manual-save-restored":
			sc.Wait(dt, "")
			sc.AssertManualSaveRestored(l.Name)
		case "check-warrior-charge-collision":
			sc.Wait(dt, "")
			sc.CheckWarriorChargeCollision(l.Text, l.Name)
		case "check-warrior-flagball-charge":
			sc.Wait(dt, "")
			sc.CheckWarriorFlagBallCharge(l.Name)
		case "slow":
			sc.Slow(dt)
		case "wait":
			sc.Wait(dt, l.Name)
		case "move":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Move(l.X, l.Y, l.Name)
		case "check-ground-item-tooltip":
			sc.Wait(dt, "")
			sc.CheckGroundItemTooltip(l.Item, l.Creature, l.Text, l.TextID, l.Amount, image.Pt(l.X, l.Y), l.Name)
		case "check-object-tooltip-cleared":
			sc.Wait(dt, "")
			sc.CheckObjectTooltipCleared(l.Name)
		case "check-object-hover-cursor":
			sc.Wait(dt, "")
			sc.CheckObjectHoverCursor(l.Item, l.Mode, l.Name)
		case "audit-npc-clothing":
			sc.Wait(dt, "")
			sc.AuditNPCClothing(l.Name)
		case "check-npc-hover-sound":
			sc.Wait(dt, "")
			sc.CheckNPCHoverSound(l.Item, l.Name)
		case "check-clothing-death":
			sc.Wait(dt, "")
			sc.CheckClothingDeath(l.Mode == 1, l.Item, l.Name)
		case "minimap":
			sc.Wait(dt, "")
			sc.Key(keybind.KeyTab, l.Name)
		case "check-minimap-clipping":
			sc.Wait(dt, "")
			sc.CheckMinimapClipping(l.Name)
		case "check-inventory-clipping":
			sc.Wait(dt, "")
			sc.CheckInventoryClipping(l.Mode, l.Name)
		case "click-inventory-scroll":
			sc.Wait(dt, "")
			sc.ClickInventoryScroll(l.Mode == 0, l.Name)
		case "click-inventory-identify":
			sc.Wait(dt, "")
			sc.ClickInventoryIdentify(l.Name)
		case "drag-inventory-alternate":
			sc.Wait(dt, "")
			sc.DragInventoryItemToAlternate(l.Item, l.Name)
		case "check-item-description-clipping":
			sc.Wait(dt, "")
			sc.CheckItemDescriptionClipping(l.Mode, l.Name)
		case "click-item-description-scroll":
			sc.Wait(dt, "")
			sc.ClickItemDescriptionScroll(l.Name)
		case "open-multiplayer":
			sc.Wait(dt, "")
			sc.ClickLeft(l.X, l.Y, l.Name)
			sc.addWhen(0, "wait for connection selector", 120, func() bool {
				st := winConnection4AA270
				return st != nil && st.top.State() == gui.AnimInDone && st.bottom.State() == gui.AnimInDone
			}, nil)
			sc.ClickSlowLeft(512, 318, "choose Westwood Online")
			sc.addWhen(0, "wait for Westwood Online login screen", 120, func() bool {
				return winWestwoodOnline != nil && winWestwoodOnline.anim.State() == gui.AnimInDone
			}, func() {
				st := winWestwoodOnline
				st.profiles.Country = 1
				gui.SetEntryFieldValue(st.name, "TestNox")
				gui.SetEntryFieldValue(st.password, "Fixture1")
				st.listServers = func(context.Context) ([]xwis.LobbyServer, error) {
					return []xwis.LobbyServer{{Name: "XWIS", Addr: xwis.DefaultAddress}}, nil
				}
				st.authenticate = func(context.Context, string, westwoodProfile, int, westwoodChatOptions) westwoodLoginResult {
					return westwoodLoginResult{}
				}
			})
			sc.ClickSlowLeft(202, 624, "log in to Westwood Online")
			sc.addWhen(0, "wait for the Westwood Online server list", 120, func() bool {
				st := winWestwoodOnline
				return st != nil && st.attempt != nil && st.attempt.serverList != nil
			}, nil)
			sc.ClickSlowLeft(381, 519, "confirm the XWIS server")
			sc.addWhen(0, "wait for Westwood Online lobby", 120, func() bool {
				return winWestwoodLobby != nil && winWestwoodLobby.anim.State() == gui.AnimInDone
			}, nil)
			sc.ClickSlowLeft(851, 699, "open the online server list")
		case "click":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickLeft(l.X, l.Y, l.Name)
		case "set-player-equipment-palette":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SetPlayerEquipmentPalette(l.Color, l.Name)
		case "click-inventory-item":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickInventoryItem(l.Item, l.Name)
		case "click-item-amount-accept":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickItemAmountAccept(image.Pt(l.X, l.Y), l.Name)
		case "click-chapter-briefing":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickChapterBriefing(l.Name)
		case "interact-named-npc":
			sc.Wait(dt, "")
			sc.InteractNamedNPC(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "use-named-object":
			sc.Wait(dt, "")
			sc.UseNamedObject(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "pickup-named-object-input":
			sc.Wait(dt, "")
			sc.PickupNamedObject(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "pickup-map-object-input":
			sc.Wait(dt, "")
			sc.PickupMapObjectInput(l.Extent, l.Item, image.Pt(l.X, l.Y), l.Name)
		case "strike-named-monster":
			sc.Wait(dt, "")
			sc.StrikeNamedMonster(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "strike-nearest-monster":
			sc.Wait(dt, "")
			sc.StrikeNearestMonster(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "cast-at-nearest-monster-input":
			sc.Wait(dt, "")
			sc.CastAtNearestMonsterInput(l.Item, image.Pt(l.X, l.Y), l.Slot, l.Count, l.Name)
		case "click-npc-dialog-done":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickNPCDialogDone(l.Name)
		case "click-npc-dialog-yes":
			sc.Wait(dt, "")
			sc.ClickNPCDialogYes(l.Name)
		case "prepare-war03b-wolf-purchase":
			sc.Wait(dt, "")
			sc.PrepareWar03bWolfPurchase(l.Name)
		case "open-henrick-dialog":
			sc.Wait(dt, "")
			sc.OpenHenrickDialog(l.Name)
		case "assert-war03b-wolf-purchase":
			sc.Wait(dt, "")
			sc.AssertWar03bWolfPurchase(l.Count, l.Name)
		case "contact-purchased-wolf-exit":
			sc.Wait(dt, "")
			sc.ContactPurchasedWolfExit(l.Map, l.Name)
		case "assert-purchased-wolf-transition":
			sc.Wait(dt, "")
			sc.AssertPurchasedWolfTransition(l.Name)
		case "assert-openal-playback":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertOpenALPlayback(l.Full, l.Name)
		case "check-gameplay-audio":
			sc.Wait(dt, "")
			sc.CheckGameplayAudio(l.Mode, l.Text, l.Name)
		case "check-ambient-audio":
			sc.Wait(dt, "")
			sc.CheckAmbientAudio(l.Mode, l.Name)
		case "check-shop-audio":
			sc.Wait(dt, "")
			sc.CheckShopAudio(l.Mode, l.Count, l.Text, l.Name)
		case "open-peer-shop":
			sc.Wait(dt, "")
			sc.OpenPeerShop(l.Item, l.Name)
		case "assert-peer-player-gold":
			sc.Wait(dt, "")
			sc.AssertPeerPlayerGold(l.Gold, l.Name)
		case "check-door-audio":
			sc.Wait(dt, "")
			sc.CheckDoorAudio(l.Name)
		case "interact":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickSlowLeft(l.X, l.Y, l.Name)
		case "walk":
			sc.WalkFor(l.Ang, dt, l.Name)
		case "walk-start":
			sc.WalkStart(l.Ang, dt, l.Name)
		case "walk-dir":
			sc.WalkDir(l.Ang, dt, l.Name)
		case "walk-stop":
			sc.WalkEnd()
		case "run":
			sc.RunFor(l.Ang, dt, l.Name)
		case "run-to-world":
			sc.Wait(dt, "")
			sc.MoveToWorld(image.Pt(l.X, l.Y), false, l.Name)
		case "walk-to-world":
			sc.Wait(dt, "")
			sc.MoveToWorld(image.Pt(l.X, l.Y), true, l.Name)
		case "wait-player-near-world":
			sc.Wait(dt, "")
			sc.WaitPlayerNearWorld(image.Pt(l.X, l.Y), l.Name)
		case "run-start":
			sc.RunStart(l.Ang, dt, l.Name)
		case "run-dir":
			sc.RunDir(l.Ang, dt, l.Name)
		case "run-stop":
			sc.RunEnd()
		case "screen":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Screen(l.Name)
		case "assert-coop-autosave-selected":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertCoopAutosaveSelected(l.Map, l.Class, l.Name)
		case "esc":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Key(keybind.KeyEsc, l.Name)
		case "inventory":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Key(keybind.KeyI, l.Name)
		case "jump":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Key(keybind.KeySpace, l.Name)
		case "melee":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Melee(l.Ang, l.Name)
		case "switch-map":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SwitchMap(l.Map, l.Name)
		case "enter-quest-exit":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.EnterQuestExit(l.Name)
		case "assert-quest-stage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertQuestStage(l.Count, l.Map, l.Name)
		case "observe-quest-map-selection":
			sc.Wait(dt, "")
			sc.ObserveQuestMapSelection(l.Name)
		case "assert-quest-selected-map":
			sc.Wait(dt, "")
			sc.AssertQuestSelectedMap(l.Count, l.Name)
		case "capture-quest-map-audit-frame":
			sc.Wait(dt, "")
			sc.CaptureQuestMapAuditFrame(l.Name)
		case "walk-quest":
			sc.WalkQuest(l.Ang, dt, l.Name)
		case "assert-quest-minion":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertQuestMinion(l.Creature, l.Count, l.Name)
		case "assert-quest-generators":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertQuestGenerators(l.Count, l.Name)
		case "check-quest-minion-combat":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckQuestMinionCombat(l.Creature, l.Name)
		case "check-quest-player-deaths":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckQuestPlayerDeaths(l.Name)
		case "check-quest-golem-pierce":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckQuestGolemPierce(l.Count, l.Name)
		case "set-objective-game-mode":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SetObjectiveGameMode(l.GameMode, l.Name)
		case "assert-objective-game-mode":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertObjectiveGameMode(l.GameMode, l.Name)
		case "reset-flagball":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ResetFlagball(l.Name)
		case "approach-flagball":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ApproachFlagball(l.Name)
		case "join-objective-team":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.JoinObjectiveTeam(l.Name)
		case "create-objective-teams":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CreateObjectiveTeams(l.Name)
		case "reset-objective-teams":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ResetObjectiveTeams(l.Name)
		case "assert-flagball-carried":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertFlagballCarried(l.Name)
		case "approach-flagball-goal":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ApproachFlagballGoal(l.Name)
		case "assert-flagball-scored":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertFlagballScored(l.Name)
		case "approach-stock-crown":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ApproachStockCrown(l.Name)
		case "assert-crown-state":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertCrownState(l.Owned, l.Name)
		case "click-observer-mode":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickObserverMode(l.Name)
		case "wait-map":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitMap(l.Map, l.Name)
		case "assert-manual-chat-spawn":
			sc.AssertManualChatSpawn(l.Name)
		case "wait-client-connected":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitClientConnected(l.Name)
		case "wait-forced-coop-autosave":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitForcedCoopAutosave(l.Name)
		case "call-noxscript-function":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CallNoxScriptFunction(l.Function, l.Name)
		case "run-con02a-necromancer-setpiece":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.RunCon02aNecromancerSetpiece(l.Name)
		case "run-con02a-charm-wolf-setpiece":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.RunCon02aCharmWolfSetpiece(l.Name)
		case "create-transition-summons":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CreateTransitionSummons(l.Name)
		case "create-transition-spell-pets":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CreateTransitionSpellPets(l.Name)
		case "create-transition-pixies":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CreateTransitionPixies(l.Name)
		case "enter-pet-transition-exit":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.EnterPetTransitionExit(l.Map, l.Name)
		case "contact-pet-transition-exit":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ContactPetTransitionExit(l.Map, l.Name)
		case "assert-transition-summons":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTransitionSummons(l.Name)
		case "capture-campaign-pet-save":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CaptureCampaignPetSave(l.Name)
		case "assert-campaign-pets-reloaded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertCampaignPetsReloaded(l.Name)
		case "assert-quest-transition-pets-removed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertQuestTransitionPetsRemoved(l.Name)
		case "run-war01a-wizard-setpiece":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.RunWar01aWizardSetpiece(l.Name)
		case "run-con01a-bear-setpiece":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.RunCon01aBearSetpiece(l.Name)
		case "capture-wizard1-urchins":
			sc.CaptureWizard1Urchins(l.Name)
		case "enter-wizard1-urchin-setup-trigger":
			sc.EnterWizard1UrchinSetupTrigger(l.Name)
		case "assert-wizard1-urchins-spawned":
			sc.AssertWizard1UrchinsSpawned(l.Name)
		case "assert-wizard1-lightning-kills":
			sc.AssertWizard1LightningKills(l.Name)
		case "wait-wizard1-multiple-lightning-hits":
			sc.WaitWizard1MultipleLightningHits(l.Name)
		case "move-wizard1-player-near-horvath":
			sc.MoveWizard1PlayerNearHorvath(l.Name)
		case "assert-door-xfer-loaded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertDoorXferLoaded(l.Name)
		case "assert-trigger-xfer-loaded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTriggerXferLoaded(l.Name)
		case "assert-hole-xfer-loaded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertHoleXferLoaded(l.Name)
		case "assert-transporter-xfer-loaded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTransporterXferLoaded(l.Name)
		case "assert-elevator-xfer-loaded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertElevatorXferLoaded(l.Name)
		case "observe-elevator-boarding":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ObserveElevatorBoarding(l.Extent, l.Name)
		case "observe-player-target":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ObservePlayerTarget(l.Name)
		case "exercise-elevator-round-trip":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ExerciseElevatorRoundTrip(l.Name)
		case "assert-npc-equipment-visible":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertNPCEquipmentVisible(l.Name)
		case "assert-equipment-colors":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckEquipmentColors(l.Mode, l.Name)
		case "place-player-on-lava":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.PlacePlayerOnLava(l.Name)
		case "assert-player-lava-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerLavaDamage(l.Name)
		case "arm-player-flame-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmPlayerFlameDamage(l.Name)
		case "assert-player-flame-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerFlameDamage(l.Name)
		case "arm-monster-food-consumption":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmMonsterFoodConsumption(l.Creature, l.Item, l.Name)
		case "assert-monster-food-consumed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertMonsterFoodConsumed(l.Name)
		case "arm-player-hud-bars":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmPlayerHUDBars(l.Name)
		case "assert-player-hud-bars":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerHUDBars(l.Name)
		case "arm-player-poison":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmPlayerPoison(l.Name)
		case "check-player-status-animation":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerStatusAnimation(l.Text, l.Name)
		case "check-player-status-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerStatusSpell(l.Text, l.Name)
		case "check-mutual-status-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckMutualStatusSpell(l.Text, l.Name)
		case "check-fist-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckFistSpell(l.Count, l.Name)
		case "check-meteor-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckMeteorSpell(l.Count, l.Text, l.Name)
		case "check-restore-spell":
			sc.Wait(dt, "")
			sc.CheckRestoreSpell(l.Count, l.Text, l.Name)
		case "check-toxic-cloud-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckToxicCloudSpell(l.Count, l.Text, l.Name)
		case "check-trigger-glyph-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckTriggerGlyphSpell(l.Count, l.Text, l.Name)
		case "check-telekinesis-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckTelekinesisSpell(l.Count, l.Text, l.Name)
		case "check-lock-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckLockSpell(l.Count, l.Name)
		case "check-mark-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckMarkSpell(l.Count, l.Name)
		case "check-mark-slots-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckMarkSlotsSpell(l.Count, l.Name)
		case "check-earthquake-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckEarthquakeSpell(l.Count, l.Text, l.Name)
		case "check-npc-earthquake-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckNPCEarthquakeSpell(l.Count, l.Name)
		case "check-cleansing-flame-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckCleansingFlameSpell(l.Count, l.Text, l.Name)
		case "check-meteor-player-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckMeteorPlayerDamage(l.Count, l.Text, l.Name)
		case "check-meteor-shower-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckMeteorShowerSpell(l.Count, l.Text, l.Name)
		case "check-fist-unit-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckFistUnitDamage(l.Count, l.Text, l.Name)
		case "check-sentry-globe":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckSentryGlobe(l.Text, l.Name)
		case "check-player-spike-collision":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerSpikeCollision(l.Item, l.Name)
		case "check-spike-switch-visual":
			sc.Wait(dt, "")
			sc.CheckSpikeSwitchVisual(l.Name)
		case "check-ai-first-attack":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAIFirstAttack(l.Text, l.Name)
		case "check-ai-sustained-attack":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAISustainedAttack(l.Text, l.Name)
		case "check-npc-attack-animation":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckNPCAttackAnimation(l.Item, l.Name)
		case "check-npc-incoming-attack":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckNPCIncomingAttack(l.Item, l.Name)
		case "check-player-bow":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerBow(l.Item, l.Name)
		case "check-player-plasma":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerPlasma(l.Name)
		case "check-charm-effect":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckCharmEffect(l.Name)
		case "check-shop-movement":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckShopMovement(false, true, l.Name)
		case "check-arena-shop-movement":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckShopMovement(false, false, l.Name)
		case "check-dialog-movement":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckShopMovement(true, true, l.Name)
		case "check-raw-regeneration-native":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckRawRegenerationNative(l.Name)
		case "check-modifier-native":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckModifierPredicatesNative(l.Text, l.Name)
		case "check-ai-inversion":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAIInversion(l.Text, l.Name)
		case "check-ai-fear":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAIFear(l.Text, l.Name)
		case "check-ai-blink":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAIBlink(l.Text, l.Name)
		case "check-ai-retreat":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAIRetreat(l.Text, l.Name)
		case "check-ai-retreat-food":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAIRetreatFood(l.Text, l.Name)
		case "check-ai-retreat-periodic-food":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAIRetreatPeriodicFood(l.Text, l.Name)
		case "check-fireball-unit-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckFireballUnitDamage(l.Count, l.Text, l.Name)
		case "check-powder-barrel-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPowderBarrelDamage(l.Item, l.Name)
		case "check-environment-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckEnvironmentDamage(l.Item, l.Name)
		case "check-spell-unit-matrix":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckSpellUnitMatrix(l.Text, l.Name)
		case "check-trap-projectile-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckTrapProjectileDamage(l.Item, l.Name)
		case "check-greatsword-missile-defense":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckGreatSwordMissileDefense(l.Count, l.Text, l.Name)
		case "check-magic-missile-unit-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckMagicMissileUnitDamage(l.Count, l.Text, l.Name)
		case "check-push-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPushSpell(l.Count, l.Text, l.Name)
		case "check-pull-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPullSpell(l.Count, l.Text, l.Name)
		case "check-fumble-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckFumbleSpell(l.Count, l.Text, l.Name)
		case "check-poison-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPoisonSpell(l.Count, l.Text, l.Name)
		case "check-shock-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckShockSpell(l.Count, l.Text, l.Name)
		case "check-shock-retaliation":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckShockRetaliation(l.Text, l.Name)
		case "check-player-thrown-weapon":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerThrownWeapon(l.Item, l.Name)
		case "check-player-hammer":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerHammer(l.Name)
		case "check-player-armor-report":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerArmorReport(l.Item, l.Name)
		case "check-player-quest-keys-report":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerQuestKeysReport(l.Count, l.Amount, l.Name)
		case "check-secret-wall-touch":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckSecretWallTouch(l.Name)
		case "check-wall-switch-minimap":
			sc.Wait(dt, "")
			sc.CheckWallSwitchMinimap(l.Mode, l.Name)
		case "check-player-item-enchantment-report":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerItemEnchantmentReport(l.Item, l.Name)
		case "assert-player-hud-poisoned":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerHUDPoisoned(l.Name)
		case "assert-player-poison-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerPoisonDamage(l.Name)
		case "cure-player-poison":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CurePlayerPoison(l.Item, l.Name)
		case "assert-player-hud-poison-cleared":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerHUDPoisonCleared(l.Name)
		case "arm-oval-shield":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmOvalShield(l.Name)
		case "assert-oval-shield-update":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertOvalShieldUpdate(l.Name)
		case "assert-shield-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertShieldDamage(l.Name)
		case "arm-channel-life":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmChannelLife(l.Name)
		case "assert-channel-life-update":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertChannelLifeUpdate(l.Name)
		case "arm-firewalk":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmFirewalk(l.Name)
		case "assert-firewalk-update":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertFirewalkUpdate(l.Name)
		case "arm-greater-heal":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmGreaterHeal(l.Name)
		case "assert-greater-heal-update":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertGreaterHealUpdate(l.Name)
		case "arm-force-of-nature":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmForceOfNature(l.Name)
		case "assert-force-of-nature-charge-removed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertForceOfNatureChargeRemoved(l.Name)
		case "assert-force-of-nature-launched":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertForceOfNatureLaunched(l.Name)
		case "assert-force-of-nature-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertForceOfNatureCompleted(l.Name)
		case "arm-death-ball-fragment":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmDeathBallFragment(l.Name)
		case "assert-death-ball-fragment-lifetime-boundary":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertDeathBallFragmentLifetimeBoundary(l.Name)
		case "assert-death-ball-fragment-expired":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertDeathBallFragmentExpired(l.Name)
		case "arm-mana-bomb":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmManaBomb(l.Name)
		case "assert-mana-bomb-update-and-cancel":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertManaBombUpdateAndCancel(l.Name)
		case "assert-mana-bomb-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertManaBombCompleted(l.Name)
		case "arm-chain-lightning":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmChainLightning(l.Name)
		case "arm-duration-ray-draws":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmDurationRayDraws(l.Name)
		case "assert-duration-ray-draws-and-cleanup":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertDurationRayDrawsAndCleanup(l.Name)
		case "assert-chain-lightning-update-and-cancel":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertChainLightningUpdateAndCancel(l.Name)
		case "assert-chain-lightning-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertChainLightningCompleted(l.Name)
		case "arm-energy-bolt":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmEnergyBolt(l.Name)
		case "assert-energy-bolt-update-and-cancel":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertEnergyBoltUpdateAndCancel(l.Name)
		case "assert-energy-bolt-stem":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertEnergyBoltStem(l.Name)
		case "assert-energy-bolt-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertEnergyBoltCompleted(l.Name)
		case "arm-drain-mana":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmDrainMana(l.Name)
		case "assert-drain-mana-update-and-cancel":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertDrainManaUpdateAndCancel(l.Name)
		case "assert-drain-mana-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertDrainManaCompleted(l.Name)
		case "arm-turn-undead":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmTurnUndead(l.Name)
		case "assert-turn-undead-active-and-cancel":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTurnUndeadActiveAndCancel(l.Name)
		case "assert-turn-undead-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTurnUndeadCompleted(l.Name)
		case "arm-blink":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmBlink(l.Name)
		case "assert-blink-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertBlinkCompleted(l.Name)
		case "arm-swap":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmSwap(l.Name)
		case "assert-swap-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertSwapCompleted(l.Name)
		case "arm-teleport-to-target":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmTeleportToTarget(l.Name)
		case "assert-teleport-to-target-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTeleportToTargetCompleted(l.Name)
		case "arm-teleport-pop":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmTeleportPop(l.Name)
		case "assert-teleport-pop-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTeleportPopCompleted(l.Name)
		case "arm-teleport-to-mark":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmTeleportToMark(l.Name)
		case "assert-teleport-to-mark-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTeleportToMarkCompleted(l.Name)
		case "arm-moonglow":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmMoonglow(l.Name)
		case "assert-moonglow-and-cancel":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertMoonglowAndCancel(l.Name)
		case "assert-moonglow-destroyed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertMoonglowDestroyed(l.Name)
		case "arm-color-light":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmColorLight(l.Name)
		case "assert-color-light-rendered-and-cleanup":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertColorLightRenderedAndCleanup(l.Name)
		case "assert-polygons":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPolygons(l.Name)
		case "assert-host-server-name":
			sc.add(dt, l.Name, func() {
				text := gui.EntryFieldValue(noxClient.GUI.ChildByID(10101))
				name := noxServer.getServerName()
				if text != l.Text || name != l.Text {
					e2eError(fmt.Errorf("host server name: entry=%q live=%q, want %q", text, name, l.Text))
				}
			})
		case "arm-advanced-server-options":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmAdvancedServerOptions(l.Name)
		case "assert-advanced-server-options-and-cleanup":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertAdvancedServerOptionsAndCleanup(l.Name)
		case "arm-rank-window":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmRankWindow(l.Name)
		case "assert-rank-window-and-cleanup":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertRankWindowAndCleanup(l.Name)
		case "place-ground-item-on-lava":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.PlaceGroundItemOnLava(l.Name)
		case "assert-ground-item-lava-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertGroundItemLavaDamage(l.Name)
		case "smoke-blast":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SmokeBlast(l.Name)
		case "damage-poof":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.DamagePoof(l.Name)
		case "mana-bomb-cancel":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ManaBombCancel(l.Name)
		case "turn-undead-fx":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.TurnUndeadFX(l.Name)
		case "projectile-fx":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ProjectileFX(l.Name)
		case "misc-spell-fx":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.MiscSpellFX(l.Name)
		case "object-death-spawns":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ObjectDeathSpawns(l.Name)
		case "spawn-monster":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SpawnMonster(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "select-placed-monster":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SelectPlacedMonster(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "assert-monster-encounter":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertMonsterEncounter(l.Name)
		case "prepare-urchin-ranged-attack":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.PrepareUrchinRangedAttack(l.Name)
		case "wait-urchin-projectile-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitUrchinProjectileDamage(l.Name)
		case "prepare-urchin-flee":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.PrepareUrchinFlee(l.Name)
		case "wait-urchin-flee":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitUrchinFlee(l.Name)
		case "prepare-urchin-pixie-swarm":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.PrepareUrchinPixieSwarm(l.Name)
		case "wait-urchin-pixie-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitUrchinPixieDamage(l.Name)
		case "prepare-urchin-magic-missile":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.PrepareUrchinMagicMissile(l.Name)
		case "wait-urchin-magic-missile-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitUrchinMagicMissileDamage(l.Name)
		case "assert-monster-shield-wear":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertMonsterShieldWear(l.Name)
		case "wait-monster-dead":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitMonsterDead(l.Name)
		case "kill-zombie-for-raise":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.KillZombieForRaise(l.Name)
		case "arm-zombie-raise":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmZombieRaise(l.Name)
		case "wait-zombie-raised":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitZombieRaised(l.Name)
		case "wait-player-dead":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitPlayerDead(l.Name)
		case "assert-monster-world-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertMonsterWorldDamage(l.Name)
		case "wait-death-screen":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitDeathScreen(l.Name)
		case "click-save-load":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickSaveLoad(l.Name)
		case "click-dialog-yes":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickDialogYes(l.Name)
		case "wait-player-reloaded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitPlayerReloaded(l.Name)
		case "assert-player-moved-after-reload":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerMovedAfterReload(l.Name)
		case "grant-item":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.GrantInventoryItems(l.Item, l.Count, l.Name)
		case "grant-engage-item":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.GrantEngageItem(l.Item, l.Modifier, l.Mask, l.Name)
		case "assert-engage-item-equipped":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertEngageItemEquipped(l.Name)
		case "check-player-regeneration":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerRegeneration(l.Name)
		case "assert-engage-item-dequipped":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertEngageItemDequipped(l.Name)
		case "spawn-ground-item":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SpawnGroundItem(l.Item, l.Handler, l.Expected, l.Drop, l.Owned, l.Amount, image.Pt(l.X, l.Y), l.Name)
		case "pickup-ground-item":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.PickupGroundItem(l.Name)
		case "assert-ground-item-picked":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertGroundItemPicked(l.Name)
		case "drop-ground-trap-by-gameex":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.DropGroundTrapByGameEx(l.Name)
		case "assert-ground-item-consumed-extra-life":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertGroundItemConsumedExtraLife(l.Name)
		case "drag-inventory-item-out":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.DragInventoryItemOut(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "assert-ground-item-dropped":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertGroundItemDropped(l.Name)
		case "assert-inventory-count":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertInventoryItemCount(l.Item, l.Count, l.Name)
		case "assert-server-inventory-count":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertServerInventoryItemCount(l.Item, l.Count, l.Name)
		case "assert-client-inventory-count":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertClientInventoryItemCount(l.Item, l.Count, l.Name)
		case "damage-inventory-item":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.DamageInventoryItem(l.Item, l.Health, l.Name)
		case "set-inventory-charges":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SetInventoryItemCharges(l.Item, l.Amount, l.Name)
		case "assert-inventory-charges":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertInventoryItemCharges(l.Item, l.Amount, l.Full, l.Name)
		case "assert-inventory-health":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertInventoryItemHealth(l.Item, l.Health, l.Full, l.Name)
		case "set-player-gold":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SetPlayerGold(l.Gold, l.Name)
		case "assert-player-gold":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerGold(l.Gold, l.Name)
		case "assert-item-amount":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertItemAmount(l.Amount, l.Max, l.Price, l.Name)
		case "assert-item-amount-closed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertItemAmountClosed(l.Name)
		case "assert-shop-sale-rejection":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertShopSaleRejection(l.Text, l.Name)
		case "check-p2p-trade-preview":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckP2PTradePreview(l.Name)
		case "open-shop-fixture":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.OpenShopFixture(l.Item, l.Count, l.Price, l.Name)
		case "close-shop-fixture":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CloseShopFixture(l.Name)
		case "open-server-shop-fixture":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.OpenServerShopFixture(l.Item, l.Count, l.Name)
		case "assert-map-shopkeeper-field-guide":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertMapShopkeeperFieldGuide(l.Item, l.Creature, l.Name, l.Count)
		case "open-map-shopkeeper":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.OpenMapShopkeeper(l.Item, l.Name)
		case "acquire-field-guide-fixture":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AcquireFieldGuideFixture(l.Item, l.Name)
		case "assert-field-guide-reward":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertFieldGuideReward(l.Item, l.Name)
		case "assert-field-guide-reward-open":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertFieldGuideRewardOpen(l.Item, l.Name)
		case "close-field-guide-reward":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CloseFieldGuideReward(l.Name)
		case "assert-server-shop":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertServerShop(l.Active, l.Item, l.Count, l.Name)
		case "assert-server-shop-field-guide":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertServerShopFieldGuide(l.Creature, l.Count, l.Name)
		case "click-shop-field-guide":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickShopFieldGuide(l.Creature, l.Name)
		case "assert-shop-field-guide-purchased":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertShopFieldGuidePurchased(l.Creature, l.Name)
		case "assert-field-guide-learned":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertFieldGuideLearned(l.Creature, l.Name)
		case "assert-shop":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertShop(l.Active, l.Mode, l.Count, l.Name)
		case "cast":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			switch l.Slot {
			default:
				fallthrough
			case 1:
				sc.Key(keybind.KeyA, l.Name)
			case 2:
				sc.Key(keybind.KeyS, l.Name)
			case 3:
				sc.Key(keybind.KeyD, l.Name)
			case 4:
				sc.Key(keybind.KeyF, l.Name)
			case 5:
				sc.Key(keybind.KeyG, l.Name)
			}
		case "spell-set-next":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Key(keybind.KeyE, l.Name)
		case "spell-set-prev":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Key(keybind.KeyW, l.Name)
		case "spell-set-select":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Key(keybind.KeyR, l.Name)
		case "assert-spell-set-row":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertSpellSetRow(l.Row, l.Name)
		case "assert-quickbar-expanded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertQuickbarExpanded(l.Active, l.Name)
		case "assert-escape-menu":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertEscapeMenu(l.Active, l.Name)
		case "toggle-expanded-quickbar":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.add(0, l.Name, legacy.Nox_xxx_quickBarToggle_460920)
		case "set-quickbar-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SetQuickbarSpell(l.Spell, l.Slot, l.Name)
		case "assert-quickbar-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertQuickbarSpell(l.Spell, l.Slot, l.Name)
		case "assert-native-exit-save-location":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertNativeExitSaveLocation(l.Name)
		case "assert-native-exit-coop-save":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertNativeExitCoopSave(l.Name)
		case "assert-last-spell-slot":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertLastSpellSlot(l.Slot, l.Name)
		case "raw":
			ev := l.Event
			switch ev.Type {
			case "save":
				sc.Save(ev.SaveName, ev.Hashes)
			case "move":
				sc.RawInput(dt, &seat.MouseMoveEvent{
					Relative: ev.Relative, Pos: ev.Pos, Rel: ev.Rel,
				})
			case "button":
				sc.RawInput(dt, &seat.MouseButtonEvent{
					Pressed: ev.Pressed, Button: ev.Button,
				})
			case "wheel":
				sc.RawInput(dt, &seat.MouseWheelEvent{
					Wheel: ev.Wheel, PreciseY: ev.PreciseY,
				})
			case "key":
				sc.RawInput(dt, &seat.KeyboardEvent{
					Pressed: ev.Pressed, Key: ev.Key,
				})
			case "text_edit":
				sc.RawInput(dt, &seat.TextEditEvent{
					Text: ev.Text,
				})
			case "text_input":
				sc.RawInput(dt, &seat.TextInputEvent{
					Text: ev.Text,
				})
			case "closed":
				sc.RawInput(dt, seat.WindowClosed)
			default:
				panic("unsupported type: " + ev.Type)
			}
		default:
			panic("unsupported type: " + l.Action)
		}
	}
}

var (
	e2eJobs = make(chan *e2eScenario)
)

func e2eAbsPath(s string) string {
	if filepath.IsAbs(s) {
		return s
	}
	if _, err := os.Stat(s); err != nil {
		s = filepath.Join(filepath.Dir(os.Args[0]), s)
	}
	p, err := filepath.Abs(s)
	if err != nil {
		panic(err)
	}
	return p
}

func e2eInit() {
	opennoxDir := filepath.Dir(os.Args[0])
	e2e.path = filepath.Join(opennoxDir, "e2e")
	fname := filepath.Join(e2e.path, "e2e.yaml")
	if s := e2eRecord; s != "" {
		if filepath.Ext(s) == "" {
			s = filepath.Join(s, "e2e.yaml")
		}
		s = e2eAbsPath(s)
		e2e.recording = true
		fname = s
		e2e.path = s
	} else if s = e2ePlay; s != "" && s != "true" {
		s = e2eAbsPath(s)
		fname = s
		e2e.path = filepath.Dir(s)
	}
	if s := e2eSlow; s != "" {
		dt, err := time.ParseDuration(s)
		if err != nil {
			panic(err)
		}
		e2e.slow = dt
	}

	e2eLog.Println("WARNING: starting in e2e test mode")
	e2e.p = newPlayformE2E()
	if err := setE2EGameClock(e2e.p, os.Getenv("NOX_E2E_CLOCK")); err != nil {
		panic(err)
	}
	if os.Getenv("NOX_E2E_CLOCK") == "ordinary" {
		e2eLog.Println("using ordinary game clock and random source; scenario steps count input iterations")
	} else if e2e.p.realSleep != nil {
		e2eLog.Println("using virtual ticks with real Sleep (NOX_E2E_REAL_SLEEP=true)")
	}
	if e2e.recording {
		e2eLog.Printf("RECORD: %s", fname)
		if e2e.slow == 0 {
			e2e.slow = e2eDefaultDelay
		}
		return
	}

	go testInit(fname)
	sc, ok := <-e2eJobs
	if !ok {
		panic("cannot init e2e")
	}
	e2eQueue(sc)
}

type e2eStepRaw struct {
	Type string `yaml:"type"`

	Relative bool         `yaml:"rel,omitempty"`
	Pos      image.Point  `yaml:"pos,omitempty"`
	Rel      types.Pointf `yaml:"pos_rel,omitempty"`

	Button  seat.MouseButton `yaml:"button,omitempty"`
	Pressed bool             `yaml:"pressed,omitempty"`
	Key     keybind.Key      `yaml:"key,omitempty"`

	Wheel    int     `yaml:"wheel,omitempty"`
	PreciseY float64 `yaml:"precise_y,omitempty"`

	Text string `yaml:"text,omitempty"`

	SaveName string            `yaml:"savename,omitempty"`
	Hashes   map[string]string `yaml:"hashes,omitempty"`
}

func e2eSaveRecording() {
	var list e2eFileYML
	var last time.Duration
	for _, r := range e2e.recorded {
		dt := r.Time - last
		last = r.Time
		if r.Save != nil {
			list.Steps = append(list.Steps, e2eStepYML{
				Action: "raw",
				Time:   uint64(dt),
				Event: &e2eStepRaw{
					Type:     "save",
					SaveName: r.Save.Name,
					Hashes:   r.Save.Hash,
				},
			})
		} else if r.Input != nil {
			s := e2eStepYML{Action: "raw", Time: uint64(dt)}
			switch ev := r.Input.(type) {
			case *seat.MouseMoveEvent:
				s.Event = &e2eStepRaw{
					Type:     "move",
					Relative: ev.Relative,
					Pos:      ev.Pos,
					Rel:      ev.Rel,
				}
			case *seat.MouseButtonEvent:
				s.Event = &e2eStepRaw{
					Type:    "button",
					Pressed: ev.Pressed,
					Button:  ev.Button,
				}
			case *seat.MouseWheelEvent:
				s.Event = &e2eStepRaw{
					Type:     "wheel",
					Wheel:    ev.Wheel,
					PreciseY: ev.PreciseY,
				}
			case *seat.KeyboardEvent:
				s.Event = &e2eStepRaw{
					Type:    "key",
					Pressed: ev.Pressed,
					Key:     ev.Key,
				}
			case *seat.TextEditEvent:
				s.Event = &e2eStepRaw{
					Type: "text_edit",
					Text: ev.Text,
				}
			case *seat.TextInputEvent:
				s.Event = &e2eStepRaw{
					Type: "text_input",
					Text: ev.Text,
				}
			case seat.WindowEvent:
				switch ev {
				case seat.WindowClosed:
					s.Event = &e2eStepRaw{
						Type: "closed",
					}
				default:
					e2eLog.Printf("SKIPPED: %T", ev)
				}
			default:
				e2eLog.Printf("SKIPPED: %T", ev)
			}
			if s.Event != nil {
				list.Steps = append(list.Steps, s)
			}
		}
	}
	f, err := os.Create(e2e.path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	enc := yaml.NewEncoder(f)
	if err = enc.Encode(list); err != nil {
		panic(err)
	}
	if err = f.Close(); err != nil {
		panic(err)
	}
	e2eLog.Printf("RECORDED: %d events", len(list.Steps))
}

func e2eStop() {
	panicking := recover()
	if e2e.recording {
		e2eSaveRecording()
	}
	// runArgs defers this hook, so it still runs when the first close event
	// ends the loop before another scenario tick can report collected errors.
	// Keep an existing failure; only a successful exit may become a test error.
	if panicking != nil {
		if code, ok := panicking.(ErrExit); !ok || code != 0 {
			panic(panicking)
		}
	}
	if e2e.err != nil {
		panic(e2e.err)
	}
	if panicking != nil {
		panic(panicking)
	}
}

func e2eDone() {
	close(e2eJobs)
}

func testInit(fname string) {
	defer e2eDone()
	var sc e2eScenario
	sc.Load(fname)
	sc.Exec()
}

func e2eQueue(sc *e2eScenario) {
	var last time.Duration
	if n := len(e2e.steps); n == 0 {
		last = e2e.p.ticks()
	} else {
		last = e2e.steps[n-1].time
	}
	for _, st := range sc.steps {
		st.time += last
		e2e.steps = append(e2e.steps, st)
	}
	sc.steps = nil
	e2e.done = sc.done
	e2e.highObjectAddresses = sc.highObjectAddresses
}

func e2eQueueInput(evs ...seat.InputEvent) {
	for _, ev := range evs {
		e2e.input = append(e2e.input, e2eQueuedInput{event: ev, space: e2eCanvasInputSpace})
	}
}

func e2eQueueRawInput(evs ...seat.InputEvent) {
	for _, ev := range evs {
		e2e.input = append(e2e.input, e2eQueuedInput{event: ev})
	}
}

func e2eRun() {
	defer e2e.p.tick(1)
	if e2e.slow != 0 {
		time.Sleep(e2e.slow)
	}
	if e2e.recording {
		return
	}
	e2eCombatTraceTick()
	if len(e2e.steps) == 0 {
		if e2e.done != nil {
			close(e2e.done)
			e2e.done = nil
			e2eLog.Println("DONE")
			if sc, ok := <-e2eJobs; ok {
				e2eQueue(sc)
			} else {
				e2e.realEnable = true
				if e2e.slow == 0 {
					e2e.slow = e2eDefaultDelay
				}
				e2eLog.Println("SCRIPT COMPLETE")
			}
		}
		return
	}
	t := e2e.p.Ticks()
	n := 0
	for i := range e2e.steps {
		s := &e2e.steps[i]
		if t < s.time {
			break
		}
		if s.ready != nil && !s.ready() {
			s.waited++
			if s.waited >= s.waitTimeout {
				e2eError(fmt.Errorf("timed out after %d ticks waiting for %s", s.waitTimeout, s.name))
				n++
				continue
			}
			for j := i; j < len(e2e.steps); j++ {
				e2e.steps[j].time++
			}
			break
		}
		n++
		if s.name != "" {
			e2eLog.Println("STATE:", s.name)
		}
		if s.fnc != nil {
			s.fnc()
		}
	}
	e2e.steps = e2e.steps[n:]
}

type e2eRecordedEvent struct {
	Time  time.Duration
	Input seat.InputEvent
	Save  *e2eSave
}

type e2eSave struct {
	Name string            `json:"name"`
	Hash map[string]string `json:"hash"`
}

func e2eOnSave(name string) {
	if e2e.recording {
		t := platform.Ticks()
		path := datapath.Save(name)
		hash := e2eHashDir(path)
		e2e.recorded = append(e2e.recorded, e2eRecordedEvent{
			Time: t - 1, Save: &e2eSave{Name: name, Hash: hash},
		})
	} else if s := e2e.checkSave; s != nil {
		defer func() {
			e2e.checkSave = nil
		}()
		path := datapath.Save(name)
		got := e2eHashDir(path)
		if !maps.Equal(got, s.Hashes) {
			err := fmt.Errorf("unexpected save data:\ngot: %+v\nvs\nexp: %+v", got, s.Hashes)
			e2eError(err)
		}
	}
}

func e2eRealInput(ev seat.InputEvent) {
	t := platform.Ticks()
	if e2e.recording {
		if ev == seat.WindowClosed {
			e2eSaveRecording()
		}
		e2e.recorded = append(e2e.recorded, e2eRecordedEvent{
			Time: t - 1, Input: ev,
		})
		e2eQueueRawInput(ev)
		return
	}
	switch ev := ev.(type) {
	case *seat.MouseMoveEvent:
		if !ev.Relative {
			e2e.realMouse = ev.Pos
		}
	case *seat.MouseButtonEvent:
		e2eLog.Printf("input(%v,%d): %#v @ %v", t, uint64(t), ev, e2e.realMouse)
	}
	if e2e.realEnable {
		e2eQueueRawInput(ev)
		return
	}
	switch ev := ev.(type) {
	case seat.WindowEvent:
		switch ev {
		case seat.WindowClosed:
			e2eQueueRawInput(ev)
			e2e.realEnable = true
			e2e.steps = nil
		}
	}
}

func e2eInputTick() {
	for _, queued := range e2e.input {
		ev := e2ePlaybackInput(queued.event, queued.space, e2e.inputToWindow, e2e.scenarioToWindow)
		for _, fnc := range e2e.onInput {
			fnc(ev)
		}
	}
	e2e.input = e2e.input[:0]
}

const e2eInputConf = `
ConnectionType = 1
---
MousePickup = Left
MOUSE_BUTTON_RIGHT = MoveForward
MOUSE_BUTTON_LEFT = Action
SPACE = Jump
MOUSE_BUTTON_MID = Jump
I = ToggleInventory
Q = ToggleInventory
B = ToggleBook
TAB = ToggleMap
1 = MapZoomOut
2 = MapZoomIn
A = InvokeSlot1
S = InvokeSlot2
D = InvokeSlot3
F = InvokeSlot4
G = InvokeSlot5
MOUSE_WHEEL_UP = PreviousSpellSet
W = PreviousSpellSet
MOUSE_WHEEL_DOWN = NextSpellSet
E = NextSpellSet
R = SelectSpellSet
LEFT_SHIFT = InvertSpellTarget
RIGHT_SHIFT = InvertSpellTarget
T = PlaceTrapBomber
V = SwapWeapons
X = QuickHealth
C = QuickMana
Z = QuickCurePoison
ENTER = Chat
BACKSPACE = TeamChat
F1 = ToggleConsole
ESC = ToggleQuitMenu
HOME = ToggleServerMenu
F9 = ToggleRank
F10 = ToggleNetstat
F11 = ToggleGUI
F2 = AutoSave
F4 = AutoLoad
J = Taunt
K = Point
L = Laugh
PAGEUP = IncreaseWindowSize
PAGEDOWN = DecreaseWindowSize
INS = IncreaseGamma
DEL = DecreaseGamma
F12 = ScreenShot
---
`

func e2eHash() hash.Hash {
	h, err := blake2b.New256(nil)
	if err != nil {
		panic(err)
	}
	return h
}

func e2eHashDir(dir string) map[string]string {
	hashes := make(map[string]string)
	err := ifs.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		h := e2eHash()
		f, err := ifs.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(h, f)
		if err != nil {
			return err
		}
		name := strings.TrimPrefix(path, dir)
		name = strings.TrimPrefix(name, string(filepath.Separator))
		name = strings.ReplaceAll(name, string(filepath.Separator), "/")
		hashes[name] = hex.EncodeToString(h.Sum(nil))
		return nil
	})
	if err != nil {
		panic(err)
	}
	return hashes
}
