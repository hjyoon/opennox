package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"unsafe"

	"github.com/opennox/libs/log"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	logObjTs = log.New("objtypes")
	clsSeen  = make(map[string]bool)
)

func logUnknownHandler(name string) {
	if !clsSeen[name] {
		logObjTs.Printf("an unknown object handler was requested: %s", name)
		clsSeen[name] = true
	}
}

type serverObjTypes struct {
	highAddresses bool
	log           *slog.Logger
	first         *ObjectType
	byInd         []*ObjectType
	byID          map[string]*ObjectType
	crc           uint32

	playerAnimFrames [][2]int // GAME.EXE 00753430. 004F9F90 reads the frame count and delay.
	dropSoundTable   audEventDropSoundTable536AC0
	pickupSoundTable audEventPickupSoundTable5367B0

	fast struct {
		frog                           int
		rat                            int
		fishSmall                      int
		fishBig                        int
		plant                          int
		polyp                          int
		wisp                           int
		mimic                          int
		ball                           int
		crown                          int
		observerGameBallType_752944    uint32 // 004E6166, 004E6246 and 004E68F8 initialize this shared observer cache.
		observerCrownType_752948       uint32 // 004E68DD initializes the crown cache for entering observer mode.
		spawnedGlyphType_752934        uint32 // 004E5F56 initializes the wizard cleanup cache. 004E5F7A reads it for each owned object.
		npc                            int
		bomber                         int
		glyph                          int
		silverKey                      int
		goldTypeIndex_750714           int
		questGoldPileTypeIndex_750718  int
		questGoldChestTypeIndex_75071C int
		pixie                          int
		throwingStone                  uint32
		impShot                        uint32
		arrowBolt                      uint32
		moonglow                       int
		hecubah                        int
		necrom                         int
		zombie                         int
		zombieVile                     int
		magic                          int
		deathBall                      int
		flag                           int

		// GAME.EXE 00534A10/00534A40 own independent DWORD caches. The
		// Zombie slot alone gates initialization of both zombie identities.
		// General ZombieID/VileZombieID lookups must not warm this pair.
		unitIsPlant534A10      uint32
		unitIsZombie534A40     uint32
		unitIsVileZombie534A40 uint32

		// GAME.EXE 004EF6F0 owns a separate fixed-width Glyph cache at
		// 0x7533A0; do not merge it with the general GlyphID cache above.
		playerRespawnGlyph uint32

		// GAME.EXE 004F0040 owns a separate fixed-width CarnivorousPlant
		// cache at 0x7533A4; do not merge it with the general plant cache.
		monsterInitPlant uint32

		// GAME.EXE 005017F0 owns a separate fixed-width Glyph cache at
		// 0x753B7C; do not merge it with the duration-spell Glyph cache above.
		banishGlyph5017F0 uint32

		// GAME.EXE 004F0720 owns a separate fixed-width RewardMarkerPlus
		// cache at 0x7533A8. Its entry load and post-InitData lazy lookup are
		// observable and must not merge with reward-container caches.
		rewardMarkerPlus uint32

		// GAME.EXE 004F2110 owns two fixed-width caches at 0x7533AC and
		// 0x7533B0. Both traversals reload these live values per object; they
		// are distinct from activation and outer reward-container caches.
		rewardAnkhMarker     uint32
		rewardAnkhMarkerPlus uint32

		// GAME.EXE 004F2210 owns three consecutive fixed-width caches at
		// 0x7533B4, 0x7533B8, and 0x7533BC. A zero marker cache alone gates
		// initialization of all three, so they must remain independently
		// observable from the Ankh and outer reward-container caches.
		rewardReplenishMarker     uint32
		rewardReplenishMarkerPlus uint32
		rewardReplenishRedPotion  uint32

		// GAME.EXE 004F7AB0 owns the fixed-width PlayerStart type cache at
		// 0x7535F8. Every traversal reloads it for each object comparison.
		playerStart4F7AB0 uint32

		// GAME.EXE 004F7DF0 owns the next fixed-width GameBall type cache at
		// 0x7535FC. Keep it separate from unitIsGameBall_4E7C30 and every
		// collision-local GameBall cache below.
		gameBallReleaseType_7535FC uint32

		// GAME.EXE 004FF380 owns two fixed-width type caches at 0x753960 and
		// 0x753964. A zero Hecubah cache gates initialization of both values;
		// keep them distinct from the general HecubahID/NecromancerID caches.
		buffApplyHecubah4FF380     uint32
		buffApplyNecromancer4FF380 uint32

		// GAME.EXE 004F1F20 owns two additional fixed-width caches at
		// 0x7533C0 and 0x7533C4. They are reloaded for every world object and
		// chest item because reward callbacks may mutate the cache storage.
		rewardContainerMarker     uint32
		rewardContainerMarkerPlus uint32

		// GAME.EXE keeps these collision-local caches separate from the
		// general GameBallID cache used by unitIsGameBall_4E7C30.
		flagCollideGameBall            uint32
		flagGoalGameBallType_75328C    uint32 // GAME.EXE 004EA800 reads this cache and 004EA819 fills it.
		flagGoalStartMarkerType_753288 uint32 // GAME.EXE 004EA994 reads this cache and 004EA9A9 fills it.

		// GAME.EXE 00537770 owns three consecutive fixed-width fist caches
		// at 0x5D4594+2488624. Only a zero SmallFist cache initializes all
		// three, in Small/Medium/Large order.
		projectileSmallFist537770  uint32
		projectileMediumFist537770 uint32
		projectileLargeFist537770  uint32

		scorch scorchTypeCache537BD0
	}

	ClientTypeByID func(id string) int
}

func (s *serverObjTypes) init(log *slog.Logger) {
	s.log = log
	s.playerAnimFrames = make([][2]int, len(playerAnimTypes))
}

func (s *serverObjTypes) cacheObjectTypeID(vr *int, id string) int {
	if *vr == 0 {
		*vr = s.IndByID(id)
	}
	return *vr
}

func (s *serverObjTypes) NPCID() int {
	return s.cacheObjectTypeID(&s.fast.npc, "NPC")
}

func (s *serverObjTypes) MimicID() int {
	return s.cacheObjectTypeID(&s.fast.mimic, "Mimic")
}

func (s *serverObjTypes) CarnivorousPlantID() int {
	return s.cacheObjectTypeID(&s.fast.plant, "CarnivorousPlant")
}

func (s *serverObjTypes) PolypID() int {
	return s.cacheObjectTypeID(&s.fast.polyp, "Polyp")
}

func (s *serverObjTypes) WillOWispID() int {
	return s.cacheObjectTypeID(&s.fast.wisp, "WillOWisp")
}

func (s *serverObjTypes) FishSmallID() int {
	return s.cacheObjectTypeID(&s.fast.fishSmall, "FishSmall")
}

func (s *serverObjTypes) FishBigID() int {
	return s.cacheObjectTypeID(&s.fast.fishBig, "FishBig")
}

func (s *serverObjTypes) RatID() int {
	return s.cacheObjectTypeID(&s.fast.rat, "Rat")
}

func (s *serverObjTypes) GreenFrogID() int {
	return s.cacheObjectTypeID(&s.fast.frog, "GreenFrog")
}

func (s *serverObjTypes) GameBallID() int {
	return s.cacheObjectTypeID(&s.fast.ball, "GameBall")
}

// GameBallIDCached returns the current cache value without populating it.
func (s *serverObjTypes) GameBallIDCached() int {
	return s.fast.ball
}

func (s *serverObjTypes) CrownID() int {
	return s.cacheObjectTypeID(&s.fast.crown, "Crown")
}

// CrownIDCached returns the current cache value without populating it.
func (s *serverObjTypes) CrownIDCached() int {
	return s.fast.crown
}

// InitObserverGameBallType_752944 resolves the GameBall type used by observers.
func (s *serverObjTypes) InitObserverGameBallType_752944() {
	if s.fast.observerGameBallType_752944 == 0 {
		s.fast.observerGameBallType_752944 = uint32(s.IndByID("GameBall"))
	}
}

// ObserverGameBallType_752944 reads the observer's cached GameBall index.
func (s *serverObjTypes) ObserverGameBallType_752944() uint32 {
	return s.fast.observerGameBallType_752944
}

// InitObserverCrownType_752948 resolves the crown type dropped on observer entry.
func (s *serverObjTypes) InitObserverCrownType_752948() {
	if s.fast.observerCrownType_752948 == 0 {
		s.fast.observerCrownType_752948 = uint32(s.IndByID("Crown"))
	}
}

// ObserverCrownType_752948 reads the observer's cached crown index.
func (s *serverObjTypes) ObserverCrownType_752948() uint32 {
	return s.fast.observerCrownType_752948
}

func (s *serverObjTypes) BomberID() int {
	return s.cacheObjectTypeID(&s.fast.bomber, "Bomber")
}

func (s *serverObjTypes) GlyphID() int {
	return s.cacheObjectTypeID(&s.fast.glyph, "Glyph")
}

// InitSpawnedGlyphType_752934 resolves the type used to clean up wizard glyphs.
func (s *serverObjTypes) InitSpawnedGlyphType_752934() {
	if s.fast.spawnedGlyphType_752934 == 0 {
		s.fast.spawnedGlyphType_752934 = uint32(s.IndByID("Glyph"))
	}
}

// SpawnedGlyphType_752934 reads the current wizard cleanup type index.
func (s *serverObjTypes) SpawnedGlyphType_752934() uint32 {
	return s.fast.spawnedGlyphType_752934
}

func (s *serverObjTypes) banishGlyphIDCached5017F0() uint32 {
	return s.fast.banishGlyph5017F0
}

func (s *serverObjTypes) storeBanishGlyphID5017F0(value uint32) {
	s.fast.banishGlyph5017F0 = value
}

func (s *serverObjTypes) playerRespawnGlyphIDCached4EF6F0() uint32 {
	return s.fast.playerRespawnGlyph
}

func (s *serverObjTypes) storePlayerRespawnGlyphID4EF6F0(value uint32) {
	s.fast.playerRespawnGlyph = value
}

func (s *serverObjTypes) monsterInitPlantID4F0040() uint32 {
	if s.fast.monsterInitPlant == 0 {
		s.fast.monsterInitPlant = uint32(s.IndByID("CarnivorousPlant"))
	}
	return s.fast.monsterInitPlant
}

// monsterInitIsFish4F0040 preserves sub_534B10's asymmetric cache gate. The
// original tests FishSmall's cache and, only while it is zero, resolves both
// FishBig and FishSmall in that order. It then compares the live TypeInd with
// FishSmall first and FishBig second.
func (s *serverObjTypes) monsterInitIsFish4F0040(unit *Object) bool {
	if s.fast.fishSmall == 0 {
		s.fast.fishBig = s.IndByID("FishBig")
		s.fast.fishSmall = s.IndByID("FishSmall")
	}
	typeIndex := uint32(unit.TypeInd)
	return typeIndex == uint32(s.fast.fishSmall) || typeIndex == uint32(s.fast.fishBig)
}

func (s *serverObjTypes) SilverKeyID() int {
	return s.cacheObjectTypeID(&s.fast.silverKey, "SilverKey")
}

// GoldID uses the three type indices cached at GAME.EXE 004DAA50.
// A zero Gold index triggers all three lookups, even if a Quest type is cached.
func (s *serverObjTypes) GoldID() int {
	if s.fast.goldTypeIndex_750714 == 0 {
		s.fast.goldTypeIndex_750714 = s.IndByID("Gold")
		s.fast.questGoldPileTypeIndex_750718 = s.IndByID("QuestGoldPile")
		s.fast.questGoldChestTypeIndex_75071C = s.IndByID("QuestGoldChest")
	}
	return s.fast.goldTypeIndex_750714
}

func (s *serverObjTypes) GoldPileID() int {
	return s.cacheObjectTypeID(&s.fast.questGoldPileTypeIndex_750718, "QuestGoldPile")
}

func (s *serverObjTypes) GoldChestID() int {
	return s.cacheObjectTypeID(&s.fast.questGoldChestTypeIndex_75071C, "QuestGoldChest")
}

func (s *serverObjTypes) PixieID() int {
	return s.cacheObjectTypeID(&s.fast.pixie, "Pixie")
}

func (s *serverObjTypes) MoonglowID() int {
	return s.cacheObjectTypeID(&s.fast.moonglow, "Moonglow")
}

func (s *serverObjTypes) HecubahID() int {
	return s.cacheObjectTypeID(&s.fast.hecubah, "Hecubah")
}

func (s *serverObjTypes) NecromancerID() int {
	return s.cacheObjectTypeID(&s.fast.necrom, "Necromancer")
}

func (s *serverObjTypes) buffApplyHecubahIDCached4FF380() uint32 {
	return s.fast.buffApplyHecubah4FF380
}

func (s *serverObjTypes) storeBuffApplyHecubahID4FF380(value uint32) {
	s.fast.buffApplyHecubah4FF380 = value
}

func (s *serverObjTypes) buffApplyNecromancerIDCached4FF380() uint32 {
	return s.fast.buffApplyNecromancer4FF380
}

func (s *serverObjTypes) storeBuffApplyNecromancerID4FF380(value uint32) {
	s.fast.buffApplyNecromancer4FF380 = value
}

func (s *serverObjTypes) ZombieID() int {
	return s.cacheObjectTypeID(&s.fast.zombie, "Zombie")
}

func (s *serverObjTypes) VileZombieID() int {
	return s.cacheObjectTypeID(&s.fast.zombieVile, "VileZombie")
}

func (s *serverObjTypes) DeathBallID() int {
	return s.cacheObjectTypeID(&s.fast.deathBall, "DeathBall")
}

func (s *serverObjTypes) MagicID() int {
	return s.cacheObjectTypeID(&s.fast.magic, "Magic")
}

func (s *serverObjTypes) FlagID() int {
	return s.cacheObjectTypeID(&s.fast.flag, "Flag")
}

func (s *serverObjTypes) ReadObjectType(thg *things.Thing) error {
	typ := &ObjectType{
		s:                  s,
		id:                 thg.Name,
		Icon:               -1,
		material:           object.MaterialNone,
		Mass:               1,
		CollisionHeightMin: 0, CollisionHeightMax: 30,
		Damage:      DefaultDamage,
		DamageSound: DefaultDamageSound,
		Xfer:        DefaultXfer,
		Weight:      255,
		CarryCap:    thg.CarryCap,
	}
	typ.ind = uint16(len(s.byInd))
	s.byInd = append(s.byInd, typ)
	log := s.log.With("type", typ.ID(), "id", typ.Ind())

	if thg.Mass != 0 {
		typ.Mass = float32(thg.Mass)
	}
	if thg.Weight != 0 {
		typ.Weight = byte(thg.Weight)
	}
	if thg.Price != nil {
		typ.Worth = *thg.Price
	}
	if thg.Experience != 0 {
		typ.Experience = float32(thg.Experience)
	}
	if thg.ZSize != nil {
		bottom, top := thg.ZSize.Bottom, thg.ZSize.Top
		if top < bottom {
			top = bottom
		}
		typ.CollisionHeightMin = float32(bottom)
		typ.CollisionHeightMax = float32(top)
	}
	if thg.Speed != nil {
		// GAME.EXE 00535A20 (PE32 file offset 0x135A20) scales SPEED by 1/32 and stores it toward zero.
		speed := experienceSpill32TowardZero(float64(*thg.Speed) / 32)
		typ.MovementSpeedBonus = 0
		typ.InitialMovementSpeed = speed
		typ.BaseMovementSpeed = speed
	}
	for _, c := range thg.Class {
		v, err := object.ParseClass(string(c))
		if err != nil {
			log.Warn("cannot parse", "class", c, "err", err)
		}
		typ.class |= v
	}
	for _, c := range thg.SubClass {
		v, err := object.ParseSubClass(string(c))
		if err != nil {
			log.Warn("cannot parse", "subclass", c, "err", err)
		}
		typ.subclass |= v
	}
	for _, c := range thg.Flags {
		v, err := object.ParseFlag(string(c))
		if err != nil {
			log.Warn("cannot parse", "flag", c, "err", err)
		}
		typ.flags |= v
	}
	if len(thg.Material) != 0 {
		typ.material = 0
		for _, c := range thg.Material {
			v, err := object.ParseMaterial(string(c))
			if err != nil {
				log.Warn("cannot parse", "material", c, "err", err)
			}
			typ.material |= v
		}
	}
	if thg.Health != nil {
		if typ.health != nil {
			alloc.Free(typ.health)
		}
		data, _ := serverNativeNew(s.highAddresses, HealthData{})
		typ.health = data
		data.Cur = uint16(*thg.Health)
		data.Max = uint16(*thg.Health)
	}
	if thg.Menu != nil {
		typ.Icon = thg.Menu.Ind
	}
	switch extent := thg.Extent.(type) {
	case nil:
		typ.Shape.Kind = ShapeKindNone
	case things.Center:
		typ.Shape.Kind = ShapeKindCenter
	case things.Circle:
		typ.Shape.Kind = ShapeKindCircle
		typ.Shape.SetCircleRadius(extent.R)
	case things.Box:
		typ.Shape.Kind = ShapeKindBox
		typ.Shape.Box.Width = extent.W
		typ.Shape.Box.Height = extent.H
		typ.Shape.Box.Calc()
	default:
		return fmt.Errorf("unsupported shape type: %T", extent)
	}
	if err := typ.parseCreate(thg.OnCreate); err != nil {
		return err
	}
	if err := typ.parseInit(thg.OnInit); err != nil {
		return err
	}
	if err := typ.parseUpdate(thg.OnUpdate); err != nil {
		return err
	}
	if err := typ.parseCollide(thg.OnCollide); err != nil {
		return err
	}
	if err := typ.parseUse(thg.OnUse); err != nil {
		return err
	}
	if err := typ.parseDamage(thg.OnDamage); err != nil {
		return err
	}
	if err := typ.parseDamageSound(thg.DamageSound); err != nil {
		return err
	}
	if err := typ.parseDeath(thg.OnDie); err != nil {
		return err
	}
	if err := typ.parseDrop(thg.OnDrop); err != nil {
		return err
	}
	if err := typ.parsePickup(thg.OnPickup); err != nil {
		return err
	}
	if err := typ.parseXfer(thg.OnXfer); err != nil {
		return err
	}
	if err := typ.parseDraw(thg.Draw); err != nil {
		return err
	}
	if typ.Collide == nil {
		typ.flags |= object.FlagNoCollide
	}
	typ.ind2 = typ.ind
	typ.flags |= object.FlagEnabled
	if typ.Class().Has(object.ClassImmobile) {
		typ.Mass = 1e10
	}
	if typ.Class().Has(object.ClassMissile) {
		typ.DefaultLinearDrag = 1.0
		typ.InitialMovementSpeed *= 2
		typ.BaseMovementSpeed *= 2
	} else {
		typ.DefaultLinearDrag = 0.5
	}
	switch thg.Name {
	case "Boulder", "RollingBoulder", "BoulderIndestructible":
		typ.DefaultLinearDrag = 0.01
		typ.Mass = 100.0
	case "Rock7":
		typ.Mass = 0.25
	}
	if typ.Class().Has(object.ClassMonster) {
		ud := typ.UpdateDataMonster()
		ud.ScriptEnemySighted.Func = -1
		ud.ScriptLookingForEnemy.Func = -1
		ud.ScriptDeath.Func = -1
	} else if typ.Class().Has(object.ClassTrigger) {
		ud := typ.UpdateDataTrigger()
		ud.ScriptCollide.Func = -1
		ud.ScriptActivate.Func = -1
		ud.ScriptDeactivate.Func = -1
	} else if typ.Class().Has(object.ClassHole) {
		*(*int32)(unsafe.Add(typ.CollideData, 4)) = -1
	}
	if typ.Class().HasAny(object.ClassWeapon | object.ClassArmor | object.ClassPlayer | object.ClassMonster) {
		if typ.health == nil {
			typ.health, _ = serverNativeNew(s.highAddresses, HealthData{})
		}
	}
	typ.allowed = true
	typ.Mass *= 10.0
	s.crc ^= s.protectType(typ)
	typ.next = s.first
	s.first = typ
	s.byID[strings.ToLower(thg.Name)] = typ
	return nil
}

func (s *Server) FreeObjectTypes() {
	s.Types.Free()
}

func (s *serverObjTypes) Free() {
	s.fast.scorch = scorchTypeCache537BD0{}
	if s.first == nil && s.byID != nil {
		return
	}
	var next *ObjectType
	for typ := s.first; typ != nil; typ = next {
		next = typ.next
		typ.id = ""
		if typ.health != nil {
			alloc.Free(typ.health)
			typ.health = nil
		}
		if typ.CollideData != nil {
			alloc.FreePtr(typ.CollideData)
			typ.CollideData = nil
		}
		if typ.DeathData != nil {
			alloc.FreePtr(typ.DeathData)
			typ.DeathData = nil
		}
		if typ.InitData != nil {
			alloc.FreePtr(typ.InitData)
			typ.InitData = nil
		}
		if typ.UpdateData != nil {
			if typ.Class().Has(object.ClassMonster) {
				ud := typ.UpdateDataMonster()
				if ud.AnimationTable != nil {
					alloc.Free(ud.AnimationTable)
				}
			}
			alloc.FreePtr(typ.UpdateData)
			typ.UpdateData = nil
		}
		typ.UseData.Free()
		*typ = ObjectType{}
	}
	s.first = nil
	s.byInd = []*ObjectType{nil}
	s.byID = make(map[string]*ObjectType)
	s.crc = 0
}

func (s *serverObjTypes) ByInd(ind int) *ObjectType {
	if ind == math.MaxUint16 {
		return nil
	}
	if ind < 0 || ind >= len(s.byInd) {
		return nil
	}
	return s.byInd[ind]
}

func (s *serverObjTypes) ByID(id string) *ObjectType {
	id = strings.ToLower(id)
	return s.byID[id]
}

func (s *serverObjTypes) IndByID(id string) int {

	typ := s.ByID(id)
	if typ == nil {
		return 0
	}
	return typ.Ind()
}

func (s *serverObjTypes) List() (out []*ObjectType) {
	for _, typ := range s.byInd {
		if typ == nil {
			continue
		}
		out = append(out, typ)
	}
	return
}

func (s *serverObjTypes) Count() int {
	return len(s.byInd)
}

func (s *serverObjTypes) disableObject(typ *ObjectType) {
	if typ.allowed {
		s.crc ^= 1
	} else {
		s.crc ^= 0
	}
	typ.allowed = false
}

func (s *serverObjTypes) enableObject(typ *ObjectType) {
	if typ.allowed {
		s.crc ^= 1
	} else {
		s.crc ^= 0
	}
	typ.allowed = true
	s.crc ^= 1
}

func (s *serverObjTypes) protectTypeFields(typ *ObjectType) uint32 {
	val := uint32(typ.ind2) ^
		uint32(typ.flags) ^
		typ.DefaultXStatusFlags ^
		math.Float32bits(typ.Mass)
	if h := typ.health; h != nil {
		val ^= uint32(h.Cur ^ h.Max)
	}
	return val
}

func (s *serverObjTypes) protectType(typ *ObjectType) uint32 {
	if typ == nil {
		return 0
	}
	val := uint32(typ.ind)
	if typ.allowed {
		val ^= 1
	} else {
		val ^= 0
	}
	val ^= s.protectTypeFields(typ)
	val ^= protectBytes([]byte(typ.ID()))
	return val
}

func (s *Server) ProtectTypeCheck() {
	s.Types.protectTypeCheck()
}

func (s *serverObjTypes) protectTypeCheck() {
	val := uint32(0)
	for typ := s.first; typ != nil; typ = typ.next {
		val ^= s.protectType(typ)
	}
	if val != s.crc {
		// TODO: there was a nop function here; what was it for?
	}
}

func (s *serverObjTypes) checkObjSizes() error {
	const maxSize = 85
	for typ := s.first; typ != nil; typ = typ.next {
		if typ.Flags().Has(object.FlagNoCollide) {
			continue
		}
		shape := &typ.Shape
		if shape.Kind == ShapeKindCircle {
			if sz := 2 * shape.Circle.Radius; sz >= maxSize {
				return fmt.Errorf("object %q is too large: %v >= %v", typ.ID(), sz, maxSize)
			}
		} else if shape.Kind == ShapeKindBox {
			shape.Box.Calc()
			if sz := shape.Box.EastX - shape.Box.WestX; sz >= 85.0 {
				return fmt.Errorf("object %q is too large: %v >= %v", typ.ID(), sz, maxSize)
			} else if sz = shape.Box.SouthY - shape.Box.NorthY; sz >= 85.0 {
				return fmt.Errorf("object %q is too large: %v >= %v", typ.ID(), sz, maxSize)
			}
		}
	}
	return nil
}

func (s *serverObjTypes) checkTypes() error {
	if err := s.checkObjSizes(); err != nil {
		return err
	}
	s.protectTypeCheck()
	return nil
}

func (s *Server) CheckTypes() error {
	return s.Types.checkTypes()
}

type ShapeKind uint32

const (
	ShapeKindNone   = ShapeKind(0)
	ShapeKindCenter = ShapeKind(1)
	ShapeKindCircle = ShapeKind(2)
	ShapeKindBox    = ShapeKind(3)
)

var (
	_ = ([1]struct{}{})[52-unsafe.Sizeof(Shape{})]
	_ = ([1]struct{}{})[0-unsafe.Offsetof(Shape{}.Kind)]
	_ = ([1]struct{}{})[4-unsafe.Offsetof(Shape{}.Circle)]
	_ = ([1]struct{}{})[8-unsafe.Sizeof(Shape{}.Circle)]
	_ = ([1]struct{}{})[0-unsafe.Offsetof(Shape{}.Circle.Radius)]
	_ = ([1]struct{}{})[4-unsafe.Offsetof(Shape{}.Circle.RadiusSquared)]
	_ = ([1]struct{}{})[12-unsafe.Offsetof(Shape{}.Box)]
	_ = ([1]struct{}{})[40-unsafe.Sizeof(ShapeBox{})]
	_ = ([1]struct{}{})[0-unsafe.Offsetof(ShapeBox{}.Width)]
	_ = ([1]struct{}{})[4-unsafe.Offsetof(ShapeBox{}.Height)]
	_ = ([1]struct{}{})[8-unsafe.Offsetof(ShapeBox{}.NorthX)]
	_ = ([1]struct{}{})[12-unsafe.Offsetof(ShapeBox{}.NorthY)]
	_ = ([1]struct{}{})[16-unsafe.Offsetof(ShapeBox{}.WestX)]
	_ = ([1]struct{}{})[20-unsafe.Offsetof(ShapeBox{}.WestY)]
	_ = ([1]struct{}{})[24-unsafe.Offsetof(ShapeBox{}.EastX)]
	_ = ([1]struct{}{})[28-unsafe.Offsetof(ShapeBox{}.EastY)]
	_ = ([1]struct{}{})[32-unsafe.Offsetof(ShapeBox{}.SouthX)]
	_ = ([1]struct{}{})[36-unsafe.Offsetof(ShapeBox{}.SouthY)]
)

type Shape struct {
	Kind   ShapeKind // PE32 +0x00. GAME.EXE reads the object shape kind at 004E7294.
	Circle struct {
		Radius        float32 `json:"R"`  // PE32 Shape+0x04. GAME.EXE file offset 0x0E72EB subtracts it from the center.
		RadiusSquared float32 `json:"R2"` // PE32 Shape+0x08. GAME.EXE file offset 0x10B6A2 compares squared distances.
	}
	Box ShapeBox // PE32 +0x0C.
}

// SetCircleRadius stores the radius and the x87 square used by the native
// EXTENT parser and drawable link at PE32 file offsets 0x023B5F and 0x04D1BB.
func (shape *Shape) SetCircleRadius(radius float32) {
	shape.Circle.Radius = radius
	radiusWide := float64(radius)
	shape.Circle.RadiusSquared = shapeBoxSpill428270(radiusWide * radiusWide)
}

// ShapeBox stores dimensions and four center-relative corner offsets.
// GAME.EXE operates on the enclosing Shape at PE32 +0x0C through +0x30.
// With positive dimensions and Y increasing downward, the stored corners
// point north, west, east, and south in that order.
// The JSON keys match the existing geometry diagnostics.
type ShapeBox struct {
	Width  float32 `json:"W"`            // PE32 +0x00.
	Height float32 `json:"H"`            // PE32 +0x04.
	NorthX float32 `json:"LeftTop"`      // PE32 +0x08.
	NorthY float32 `json:"LeftBottom"`   // PE32 +0x0C.
	WestX  float32 `json:"LeftBottom2"`  // PE32 +0x10.
	WestY  float32 `json:"LeftTop2"`     // PE32 +0x14.
	EastX  float32 `json:"RightTop"`     // PE32 +0x18.
	EastY  float32 `json:"RightBottom"`  // PE32 +0x1C.
	SouthX float32 `json:"RightBottom2"` // PE32 +0x20.
	SouthY float32 `json:"RightTop2"`    // PE32 +0x24.
}

// Calc initializes the packed corner offsets from the dimensions.
// GAME.EXE PE32 file offset 0x028270.
func (box *ShapeBox) Calc() {
	const diagonalScale = float64(float32(0.35354999)) // GAME.EXE PE32 file offset 0x1834CC.
	scaledWidth := shapeBoxSpill428270(float64(box.Width) * diagonalScale)
	scaledHeightInRegister := float64(box.Height) * diagonalScale
	scaledHeight := shapeBoxSpill428270(scaledHeightInRegister)

	// At file offset 0x02828B the height store leaves the original
	// product on the x87 stack for NorthX and WestY.
	northX := shapeBoxSpill428270(shapeBoxAdd53_428270(scaledHeightInRegister, -float64(scaledWidth)))
	box.NorthX = northX
	northY := shapeBoxSpill428270(shapeBoxAdd53_428270(-float64(scaledWidth), -float64(scaledHeight)))
	box.NorthY = northY
	box.WestX = northY
	box.WestY = northX
	eastX := shapeBoxSpill428270(shapeBoxAdd53_428270(float64(scaledHeight), float64(scaledWidth)))
	box.EastX = eastX
	eastY := shapeBoxSpill428270(shapeBoxAdd53_428270(float64(scaledWidth), -float64(scaledHeight)))
	box.EastY = eastY
	box.SouthX = eastY
	box.SouthY = eastX
}

// Binary32 inputs make each product exact in binary64. Recover the add's
// residual to reproduce startup 53-bit precision toward zero locally.
//
//go:noinline
func shapeBoxAdd53_428270(left, right float64) float64 {
	sum := float64(left + right)
	roundedRight := float64(sum - left)
	residual := float64(float64(left-float64(sum-roundedRight)) + float64(right-roundedRight))
	if sum > 0 && residual < 0 || sum < 0 && residual > 0 {
		return math.Nextafter(sum, 0)
	}
	return sum
}

func shapeBoxSpill428270(value float64) float32 {
	narrow := float32(value)
	if math.Abs(float64(narrow)) > math.Abs(value) {
		return math.Nextafter32(narrow, 0)
	}
	return narrow
}

type HealthData struct {
	Cur                uint16 // PE32 +0x00.
	Baseline           uint16 // PE32 +0x02. Health snapshot copied from Cur at 004EE71A.
	Max                uint16 // PE32 +0x04.
	maxHealthPadding   uint16 // PE32 +0x06. Padding before the list links.
	listNextPE32       uint32 // PE32 +0x08. Original successor relinked at 004EE41B.
	listPrevPE32       uint32 // PE32 +0x0C. Original predecessor relinked at 004EE402.
	PoisonAppliedFrame uint32 // PE32 +0x10. Poison application frame set at 004EE8E4 and 004EEAC1.
}

var (
	_ = [1]struct{}{}[20-unsafe.Sizeof(HealthData{})]
	_ = [1]struct{}{}[0-unsafe.Offsetof(HealthData{}.Cur)]
	_ = [1]struct{}{}[2-unsafe.Offsetof(HealthData{}.Baseline)]
	_ = [1]struct{}{}[4-unsafe.Offsetof(HealthData{}.Max)]
)

func (h *HealthData) C() unsafe.Pointer {
	return unsafe.Pointer(h)
}

type ObjectType struct {
	s                    *serverObjTypes
	ind                  uint16
	id                   string
	Icon                 int
	allowed              bool
	ind2                 uint16
	class                object.Class
	subclass             object.SubClass
	flags                object.Flags
	DefaultXStatusFlags  uint32 // PE32 offset 36. Initial status flags compared at 004F4106 for map serialization.
	material             object.Material
	Experience           float32
	Worth                int
	DefaultLinearDrag    float32 // PE32 +0x34. 004E34DC loads the default for Object.LinearDrag.
	Mass                 float32
	Shape                Shape
	CollisionHeightMin   float32 `json:"ZSize1"` // Original type +0x70. PE32 file offset 0x0E34F8 copies it to Object+0xE0.
	CollisionHeightMax   float32 `json:"ZSize2"` // Original type +0x74. PE32 file offset 0x0E34F8 copies it to Object+0xE4.
	Weight               byte
	CarryCap             int
	InitialMovementSpeed float32 `json:"Speed"`      // Original type +0x7C. Copied to the object at 004E351C.
	BaseMovementSpeed    float32 `json:"SpeedBase"`  // Original type +0x80. Copied to the object at 004E3528.
	MovementSpeedBonus   float32 `json:"SpeedBonus"` // Original type +0x84. Copied to the object at 004E3534.
	health               *HealthData
	Collide              unsafe.Pointer
	CollideData          unsafe.Pointer
	CollideDataSize      uintptr
	Damage               unsafe.Pointer
	DamageSound          unsafe.Pointer
	Death                unsafe.Pointer
	DeathData            unsafe.Pointer
	Drop                 DropFuncPtr
	Init                 unsafe.Pointer
	InitData             unsafe.Pointer
	InitDataSize         uintptr
	Pickup               PickupFuncPtr
	Update               unsafe.Pointer
	UpdateData           unsafe.Pointer
	UpdateDataSize       uintptr
	Use                  UseFuncPtr
	UseData              UseDataPtr
	UseDataSize          uintptr
	Xfer                 unsafe.Pointer
	Create               unsafe.Pointer
	next                 *ObjectType
}

func (t *ObjectType) ID() string {
	return t.id
}

func (t *ObjectType) Ind() int {
	if t == nil {
		return 0
	}
	return int(t.ind)
}

func (t *ObjectType) Ind2() int {
	return int(t.ind2)
}

func (t *ObjectType) Class() object.Class {
	return t.class
}

func (t *ObjectType) SubClass() object.SubClass {
	return t.subclass
}

// XferFunc returns the transfer callback registered on this object type.
// Map placement resolves the type callback, rather than trusting an instance
// callback that may have been changed after construction.
func (t *ObjectType) XferFunc() unsafe.Pointer {
	if t == nil {
		return nil
	}
	return t.Xfer
}

func (t *ObjectType) MonsterClass() object.MonsterClass {
	if !t.Class().Has(object.ClassMonster) {
		return 0
	}
	return t.SubClass().AsMonster()
}

func (t *ObjectType) ArmorClass() object.ArmorClass {
	if !t.Class().Has(object.ClassArmor) {
		return 0
	}
	return t.SubClass().AsArmor()
}

func (t *ObjectType) WeaponClass() object.WeaponClass {
	if !t.Class().Has(object.ClassWeapon) {
		return 0
	}
	return t.SubClass().AsWeapon()
}

func (t *ObjectType) OtherClass() object.OtherClass {
	if !t.Class().HasAny(object.ClassMonster | object.ClassArmor | object.ClassWeapon) {
		return 0
	}
	return t.SubClass().AsOther()
}

func (t *ObjectType) Flags() object.Flags {
	return t.flags
}

func (t *ObjectType) Material() object.Material {
	return t.material
}

func (t *ObjectType) Allowed() bool {
	return t.allowed
}

func (t *ObjectType) SetAllowed(allow bool) {
	if allow {
		t.s.enableObject(t)
	} else {
		t.s.disableObject(t)
	}
}

func (t *ObjectType) String() string {
	return fmt.Sprintf("ObjectType(%d,%q)", t.Ind(), t.ID())
}

func (t *ObjectType) Health() *HealthData {
	return t.health
}

func (t *ObjectType) UpdateDataMonster() *MonsterUpdateData {
	if !t.Class().Has(object.ClassMonster) {
		panic(t.Class().String())
	}
	return (*MonsterUpdateData)(t.UpdateData)
}

func (t *ObjectType) parseCreate(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	fnc, ok := createFuncs[d.Name]
	if !ok {
		return fmt.Errorf("unsupported create func: %q", d.Name)
	}
	t.Create = fnc
	return nil
}

func (t *ObjectType) parseInit(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	def, ok := initFuncs[d.Name]
	if !ok {
		logUnknownHandler(d.Name)
		// TODO: add "unknown" init as a nop init types (similar to NoInit)
		return nil
	}
	t.Init = def.Func
	t.InitData = nil
	t.InitDataSize = def.DataSize
	if def.DataSize != 0 {
		data, _ := serverNativeMalloc(t.s != nil && t.s.highAddresses, def.DataSize)
		t.InitData = data
	}
	if parse, ok := initParseFuncs[d.Name]; ok {
		if err := parse(t, d.Args); err != nil {
			return err
		}
	}
	return nil
}

func objectDirectionInitParse(objt *ObjectType, args []string) error {
	p := (*DirectionInitData)(objt.InitData)
	if len(args) == 0 {
		return errors.New("expected two values")
	}
	// The original parser stores the first atoi result before requesting the
	// second token. Preserve that partial-store prefix for malformed input.
	p.X = objectDirectionAtoi5368C0(args[0])
	if len(args) == 1 {
		return errors.New("expected two values")
	}
	p.Y = objectDirectionAtoi5368C0(args[1])
	return nil
}

func objectDirectionAtoi5368C0(value string) int32 {
	parsed, _ := ParseCRTDecimal32(value)
	return parsed
}

// ParseCRTDecimal32 reads a signed decimal prefix after ASCII whitespace.
// Its value wraps at 32 bits and the boolean reports whether it read a digit.
func ParseCRTDecimal32(value string) (int32, bool) {
	index := 0
	for index < len(value) {
		switch value[index] {
		case ' ', '\t', '\n', '\v', '\f', '\r':
			index++
			continue
		}
		break
	}
	negative := false
	if index < len(value) {
		switch value[index] {
		case '-':
			negative = true
			index++
		case '+':
			index++
		}
	}
	start := index
	var result uint32
	for index < len(value) && value[index] >= '0' && value[index] <= '9' {
		result = result*10 + uint32(value[index]-'0')
		index++
	}
	if negative {
		result = -result
	}
	return int32(result), index > start
}

func (t *ObjectType) parseUpdate(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	def, ok := updateFuncs[d.Name]
	if !ok {
		logUnknownHandler(d.Name)
		// TODO: add "unknown" updates as a nop update types (similar to NoUpdate)
		return nil
	}
	t.Update = def.Func
	t.UpdateData = nil
	t.UpdateDataSize = def.DataSize
	if def.DataSize == 0 {
		return nil
	}
	data, _ := serverNativeMalloc(t.s != nil && t.s.highAddresses, def.DataSize)
	t.UpdateData = data
	if parse, ok := updateParseFuncs[d.Name]; ok {
		if err := parse(t, d.Args); err != nil {
			return err
		}
	}
	return nil
}

func (t *ObjectType) parseCollide(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	def, ok := collideFuncs[d.Name]
	if !ok {
		logUnknownHandler(d.Name)
		// TODO: add "unknown" collide as a nop types (similar to NoCollide)
		return nil
	}
	t.Collide = def.Func
	t.CollideData = nil
	t.CollideDataSize = def.DataSize
	if def.DataSize == 0 {
		return nil
	}
	data, _ := serverNativeMalloc(t.s != nil && t.s.highAddresses, def.DataSize)
	t.CollideData = data
	if parse, ok := collideParseFuncs[d.Name]; ok {
		if err := parse(t, d.Args); err != nil {
			return err
		}
	}
	return nil
}

func (t *ObjectType) parseUse(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	def, ok := useFuncs[d.Name]
	if !ok {
		logUnknownHandler(d.Name)
		// TODO: add "unknown" use as a nop types
		return nil
	}
	t.Use.Ptr = def.Func
	t.UseData.Ptr = nil
	t.UseDataSize = def.DataSize
	if def.DataSize == 0 {
		return nil
	}
	data, _ := serverNativeMalloc(t.s != nil && t.s.highAddresses, def.DataSize)
	t.UseData.SetPtr(data)
	if parse, ok := useParseFuncs[d.Name]; ok {
		if err := parse(t, d.Args); err != nil {
			return err
		}
	}
	return nil
}

func (t *ObjectType) parseDamage(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	t.Damage = damageFuncs[d.Name]
	return nil
}

func (t *ObjectType) parseDamageSound(name string) error {
	if name == "" {
		return nil
	}
	t.DamageSound = damageSoundFuncs[name]
	return nil
}

func (t *ObjectType) parseDeath(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	def, ok := deathFuncs[d.Name]
	if !ok {
		logUnknownHandler(d.Name)
		// TODO: add "unknown" death as a nop types
		return nil
	}
	t.Death = def.Func
	t.DeathData = nil
	if def.DataSize == 0 {
		return nil
	}
	data, _ := serverNativeMalloc(t.s != nil && t.s.highAddresses, def.DataSize)
	t.DeathData = data
	if parse, ok := deathParseFuncs[d.Name]; ok {
		if err := parse(t, d.Args); err != nil {
			return err
		}
	}
	return nil
}

func (t *ObjectType) parseDrop(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	fnc, ok := dropFuncs[d.Name]
	if !ok {
		logUnknownHandler(d.Name)
		// TODO: add "unknown" drop as a nop types
		return nil
	}
	t.Drop.Ptr = fnc
	if parse, ok := dropParseFuncs[d.Name]; ok {
		if err := parse(t, d.Args); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) DropSound(ind uint16) sound.ID {
	v, _ := s.Types.dropSoundTable.first(ind)
	return sound.ID(v)
}

func (t *ObjectType) parsePickup(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	fnc, ok := pickupFuncs[d.Name]
	if !ok {
		logUnknownHandler(d.Name)
		// TODO: add "unknown" pickup as a nop types
		return nil
	}
	t.Pickup.Ptr = fnc
	if parse, ok := pickupParseFuncs[d.Name]; ok {
		if err := parse(t, d.Args); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) PickupSound(ind uint16) sound.ID {
	v, _ := s.Types.pickupSoundTable.first(ind)
	return sound.ID(v)
}

func (t *ObjectType) parseXfer(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	xfer := xferFuncs[d.Name]
	if xfer == nil {
		return fmt.Errorf("unsupported xfer: %q", d.Name)
	}
	t.Xfer = xfer
	return nil
}

// MonsterAnim is a 16-byte server animation record allocated by GAME.EXE 00535CD0.
type MonsterAnim struct {
	soundID             uint32  // PE32 +0x00. 00535DC2 stores the resolved sound ID.
	auxiliaryText       [4]byte // PE32 +0x04. 00535DEB copies the second string in the animation entry.
	auxiliaryTextLength byte    // PE32 +0x08. 00535DF4 stores its byte count.
	frameCount          byte    // PE32 +0x09. 00535E01 stores the count per direction.
	frameDelay          byte    // PE32 +0x0A. 0050A8BE reads the extra ticks per frame.
	loopFlagPadding     byte    // PE32 +0x0B. Aligns the loop flag at +0x0C.
	loopFlag            uint32  // PE32 +0x0C. 00535E68 sets this for Loop and LoopAndFade.
}

var (
	_ = [1]struct{}{}[16-unsafe.Sizeof(MonsterAnim{})]
	_ = [1]struct{}{}[0x00-unsafe.Offsetof(MonsterAnim{}.soundID)]
	_ = [1]struct{}{}[0x04-unsafe.Offsetof(MonsterAnim{}.auxiliaryText)]
	_ = [1]struct{}{}[0x08-unsafe.Offsetof(MonsterAnim{}.auxiliaryTextLength)]
	_ = [1]struct{}{}[0x09-unsafe.Offsetof(MonsterAnim{}.frameCount)]
	_ = [1]struct{}{}[0x0A-unsafe.Offsetof(MonsterAnim{}.frameDelay)]
	_ = [1]struct{}{}[0x0B-unsafe.Offsetof(MonsterAnim{}.loopFlagPadding)]
	_ = [1]struct{}{}[0x0C-unsafe.Offsetof(MonsterAnim{}.loopFlag)]
)

func (t *ObjectType) parseDraw(d things.Draw) error {
	switch d := d.(type) {
	case things.MonsterDraw:
		update := t.UpdateDataMonster()
		if update == nil {
			return errors.New("no monster update data")
		}
		animationTable, _ := serverNativeMake(t.s != nil && t.s.highAddresses, []MonsterAnim{}, 16)
		update.AnimationTable = (*[16]MonsterAnim)(animationTable)
		for _, animation := range d.Anims {
			if int(animation.Type) >= len(animationTable) {
				return errors.New("unexpected animation index")
			}
			record := MonsterAnim{
				soundID:    uint32(sound.ByName(animation.Sound)),
				frameCount: animation.FramesPerDir,
				frameDelay: animation.Field10,
			}
			switch animation.Kind {
			case things.AnimationLoop, things.AnimationLoopAndFade:
				record.loopFlag = 1
			}
			animationTable[animation.Type] = record
		}
	case things.PlayerDraw:
		for name, st := range d.Anims {
			ind := -1
			for i, s := range playerAnimTypes {
				if name == s {
					ind = i
					break
				}
			}
			if ind >= 0 {
				t.s.playerAnimFrames[ind] = [2]int{
					int(st.FramesPerDir),
					int(st.Field8),
				}
			}
		}
	}
	return nil
}

func (s *Server) PlayerAnimFrames(animationIndex int) (frameCount, frameDelay int) {
	if animationIndex < 0 || animationIndex >= len(s.Types.playerAnimFrames) {
		return 0, 0
	}
	timing := s.Types.playerAnimFrames[animationIndex]
	return timing[0], timing[1]
}

var playerAnimTypes = []player.AnimType{
	player.AnimIdle,
	player.AnimDie,
	player.AnimDead,
	player.AnimJump,
	player.AnimWalk,
	player.AnimWalkAndDrag,
	player.AnimRun,
	player.AnimRunningJump,
	player.AnimPickup,
	player.AnimDodgeLeft,
	player.AnimDodgeRight,
	player.AnimElectrocuted,
	player.AnimFall,
	player.AnimTrip,
	player.AnimGetUp,
	player.AnimLaugh,
	player.AnimPoint,
	player.AnimSit,
	player.AnimSleep,
	player.AnimTalk,
	player.AnimTaunt,
	player.AnimCastSpell,
	player.AnimConcentrate,
	player.AnimPunchLeft,
	player.AnimPunchRight,
	player.AnimPunchRightHook,
	player.AnimMaceStrike,
	player.AnimSwordStrike,
	player.AnimLongSwordStrike,
	player.AnimStaffStrike,
	player.AnimStaffBlock,
	player.AnimStaffSpellBlast,
	player.AnimStaffThrust,
	player.AnimShootBow,
	player.AnimShootCrossbow,
	player.AnimAxeStrike,
	player.AnimGreatSwordParry,
	player.AnimGreatSwordStrike,
	player.AnimGreatSwordIdle,
	player.AnimHammerStrike,
	player.AnimRaiseShield,
	player.AnimRecoilForward,
	player.AnimRecoilBackward,
	player.AnimRecoilShield,
	player.AnimChakramStrike,
	player.AnimBerserkerCharge,
	player.AnimWarcry,
	player.AnimGreatSwordBlockLeft,
	player.AnimGreatSwordBlockRight,
	player.AnimGreatSwordBlockDown,
	player.AnimElectricZap,
	player.AnimDust,
	player.AnimRecoil,
	player.AnimSneak,
	player.AnimHarpoonThrow,
}

type debugObjectType struct {
	Ind          int                 `json:"ind"`
	ID           string              `json:"id"`
	Class        object.Class        `json:"class"`
	MonsterClass object.MonsterClass `json:"monster_class,omitempty"`
	ArmorClass   object.ArmorClass   `json:"armor_class,omitempty"`
	WeaponClass  object.WeaponClass  `json:"weapon_class,omitempty"`
	OtherClass   object.OtherClass   `json:"other_class,omitempty"`
}

func (t *ObjectType) dump() *debugObjectType {
	if t == nil {
		return nil
	}
	return &debugObjectType{
		Ind:          t.Ind(),
		ID:           t.ID(),
		Class:        t.Class(),
		MonsterClass: t.MonsterClass(),
		ArmorClass:   t.ArmorClass(),
		WeaponClass:  t.WeaponClass(),
		OtherClass:   t.OtherClass(),
	}
}

func (t *ObjectType) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.dump())
}
