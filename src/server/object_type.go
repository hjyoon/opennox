package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"unsafe"

	"github.com/opennox/libs/log"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/internal/thingbin"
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
	highAddresses  bool
	log            *slog.Logger
	first          *ObjectType
	byInd          []*ObjectType
	byID           map[string]*ObjectType
	duplicateNames thingbin.DuplicateTypeNames[ObjectType]
	crc            uint32

	playerAnimTimings_753430 []playerAnimTiming // GAME.EXE 004F9F90 reads the frame count and delay.
	dropSoundTable           audEventDropSoundTable536AC0
	pickupSoundTable         audEventPickupSoundTable5367B0

	fast struct {
		frogTypeIndex_833E7C           int // GAME.EXE 00534B90 reads the GreenFrog type index.
		ratTypeIndex_833E78            int // GAME.EXE 00534B60 reads the Rat type index.
		fishSmallTypeIndex_833E74      int // GAME.EXE 00534B10 tests this index before loading both fish types.
		fishBigTypeIndex_833E70        int // GAME.EXE 00534B48 compares this index when FishSmall differs.
		plant                          int
		polyp                          int
		wisp                           int
		enemyPlantType_833E54          uint32 // GAME.EXE 005330C0 tests this CarnivorousPlant index.
		enemyPolypType_833E58          uint32 // GAME.EXE 0053314D reads this Polyp index.
		enemyWispType_833E5C           uint32 // GAME.EXE 005332DD reads this WillOWisp index.
		mimic                          int
		ball                           int
		crown                          int
		modifierTeamBaseType_7526B4    uint32 // GAME.EXE 004E4990 caches TeamBase for item modifiers.
		observerGameBallType_752944    uint32 // 004E6166, 004E6246 and 004E68F8 initialize this shared observer cache.
		observerCrownType_752948       uint32 // 004E68DD initializes the crown cache for entering observer mode.
		spawnedGlyphType_752934        uint32 // 004E5F56 initializes the wizard cleanup cache. 004E5F7A reads it for each owned object.
		sightTypeIDs_833EA4            sightObjectTypeIDs_536FB0
		npc                            int
		bomber                         int
		glyph                          int
		scriptBomberGlyphType_81B16C   uint32 // 00516A96 stores the type used to find the bomber's existing glyph.
		monsterMapGlyphType_833B20     uint32 // 00528DE9 stores the inventory Glyph type before checking the map version.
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
		velocityFlameTypes_81B028  [10]uint32 // GAME.EXE 005118A0.
		prefabExitMarkers_833AFC   [4]uint32  // GAME.EXE 00525D20.

		// 00548360 uses Trigger as its sentinel. 00551BF0 has its own ready word.
		collisionFilterTypes_834620        CollisionFilterTypes548360
		elevatorCollisionTypes_834B24      [4]int
		elevatorCollisionTypesReady_834B34 bool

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
		wallCollisionGameBall_834B20   uint32 // GAME.EXE 00550480 and 00550496.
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
	s.playerAnimTimings_753430 = make([]playerAnimTiming, player.AnimationTimingCount)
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
	return s.cacheObjectTypeID(&s.fast.fishSmallTypeIndex_833E74, "FishSmall")
}

func (s *serverObjTypes) FishBigID() int {
	return s.cacheObjectTypeID(&s.fast.fishBigTypeIndex_833E70, "FishBig")
}

func (s *serverObjTypes) RatID() int {
	return s.cacheObjectTypeID(&s.fast.ratTypeIndex_833E78, "Rat")
}

func (s *serverObjTypes) GreenFrogID() int {
	return s.cacheObjectTypeID(&s.fast.frogTypeIndex_833E7C, "GreenFrog")
}

func (s *serverObjTypes) GameBallID() int {
	return s.cacheObjectTypeID(&s.fast.ball, "GameBall")
}

// GameBallIDCached returns the current cache value without populating it.
func (s *serverObjTypes) GameBallIDCached() int {
	return s.fast.ball
}

// IsWallCollisionGameBall_550480 uses the wall collision pass's lazy type ID.
func (s *serverObjTypes) IsWallCollisionGameBall_550480(obj *Object) bool {
	if s.fast.wallCollisionGameBall_834B20 == 0 {
		s.fast.wallCollisionGameBall_834B20 = uint32(s.IndByID("GameBall"))
	}
	return uint32(obj.TypeInd) == s.fast.wallCollisionGameBall_834B20
}

func (s *serverObjTypes) VelocityFlameTypes_81B028() *[10]uint32 {
	return &s.fast.velocityFlameTypes_81B028
}

func (s *serverObjTypes) PrefabExitMarkerTypes_833AFC() *[4]uint32 {
	return &s.fast.prefabExitMarkers_833AFC
}

type CollisionFilterTypes548360 struct {
	Trigger, BlackPowder, TelekinesisHand uint32
}

func (s *serverObjTypes) CollisionFilterTypes_548360() CollisionFilterTypes548360 {
	ids := &s.fast.collisionFilterTypes_834620
	// In GAME.EXE the Trigger word gates all three lookups.
	if ids.Trigger == 0 {
		ids.Trigger = uint32(s.IndByID("Trigger"))
		ids.BlackPowder = uint32(s.IndByID("BlackPowder"))
		ids.TelekinesisHand = uint32(s.IndByID("TelekinesisHand"))
	}
	return *ids
}

func (s *serverObjTypes) ElevatorCollisionType_551BF0(name string) int {
	ids := &s.fast.elevatorCollisionTypes_834B24
	if !s.fast.elevatorCollisionTypesReady_834B34 {
		*ids = elevatorCollisionTypes551BF0(s.IndByID)
		s.fast.elevatorCollisionTypesReady_834B34 = true
	}
	switch name {
	case "SmallFist":
		return ids[0]
	case "MediumFist":
		return ids[1]
	case "LargeFist":
		return ids[2]
	case "Meteor":
		return ids[3]
	default:
		panic("unknown elevator collision type")
	}
}

func (s *serverObjTypes) CrownID() int {
	return s.cacheObjectTypeID(&s.fast.crown, "Crown")
}

// CrownIDCached returns the current cache value without populating it.
func (s *serverObjTypes) CrownIDCached() int {
	return s.fast.crown
}

// ModifierTeamBaseType_7526B4 resolves the type excluded by item modifier application.
func (s *serverObjTypes) ModifierTeamBaseType_7526B4() uint32 {
	if s.fast.modifierTeamBaseType_7526B4 == 0 {
		s.fast.modifierTeamBaseType_7526B4 = uint32(s.IndByID("TeamBase"))
	}
	return s.fast.modifierTeamBaseType_7526B4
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

// InitMonsterMapGlyphType_833B20 runs before the monster reads or writes its map version.
func (s *serverObjTypes) InitMonsterMapGlyphType_833B20() {
	if s.fast.monsterMapGlyphType_833B20 == 0 {
		s.fast.monsterMapGlyphType_833B20 = uint32(s.IndByID("Glyph"))
	}
}

func (s *serverObjTypes) MonsterMapGlyphType_833B20() uint32 {
	return s.fast.monsterMapGlyphType_833B20
}

// ScriptBomberGlyphType_81B16C resolves the Glyph inventory type at 00516A80.
// The original cache is a zero-initialized DWORD at 0081B16C.
func (s *serverObjTypes) ScriptBomberGlyphType_81B16C() uint32 {
	if s.fast.scriptBomberGlyphType_81B16C == 0 {
		s.fast.scriptBomberGlyphType_81B16C = uint32(s.IndByID("Glyph"))
	}
	return s.fast.scriptBomberGlyphType_81B16C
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

// isFish_534B10 uses the FishSmall index to decide when to look up both fish
// types. GAME.EXE PE32 file offset 0x134B10.
func (s *serverObjTypes) isFish_534B10(unit *Object) bool {
	if s.fast.fishSmallTypeIndex_833E74 == 0 {
		s.fast.fishBigTypeIndex_833E70 = s.IndByID("FishBig")
		s.fast.fishSmallTypeIndex_833E74 = s.IndByID("FishSmall")
	}
	typeIndex := int(unit.TypeInd)
	return typeIndex == s.fast.fishSmallTypeIndex_833E74 || typeIndex == s.fast.fishBigTypeIndex_833E70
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

// newObjectType_4E2CB9 sets the defaults from the native THNG branch in
// GAME.EXE, PE32 file offsets 0x0E2CB9 through 0x0E2D57.
func (s *serverObjTypes) newObjectType_4E2CB9(name string) *ObjectType {
	return &ObjectType{
		s:                  s,
		ind:                uint16(len(s.byInd)),
		id:                 name,
		Icon:               -1,
		material:           object.MaterialNone,
		Mass:               1,
		CollisionHeightMin: 0, CollisionHeightMax: 30,
		Damage:      DefaultDamage,
		DamageSound: DefaultDamageSound,
		Xfer:        DefaultXfer,
		Weight:      255,
	}
}

// ReadObjectType installs a definition assembled by Go callers.
func (s *serverObjTypes) ReadObjectType(definition *things.Thing) error {
	return s.addObjectType(definition.Name, func(typ *ObjectType) error {
		return typ.applyObjectTypeDefinition(definition)
	})
}

func (s *serverObjTypes) addObjectType(name string, decode func(*ObjectType) error) (err error) {
	typ := s.newObjectType_4E2CB9(name)
	// The sound and player timing parsers write shared tables immediately.
	// Restore the previous values if this definition cannot be published.
	dropSounds, pickupSounds := s.dropSoundTable, s.pickupSoundTable
	var playerTiming [player.AnimationTimingCount]playerAnimTiming
	copy(playerTiming[:], s.playerAnimTimings_753430)
	defer func() {
		if err != nil {
			s.dropSoundTable, s.pickupSoundTable = dropSounds, pickupSounds
			copy(s.playerAnimTimings_753430, playerTiming[:])
			typ.freeDefinitionData()
		}
	}()
	if err = decode(typ); err != nil {
		return err
	}
	return s.finishObjectType_4E2D68(typ)
}

func (typ *ObjectType) applyObjectTypeDefinition(thg *things.Thing) error {
	log := typ.s.log.With("type", typ.ID(), "id", typ.Ind())
	typ.CarryCap = thg.CarryCap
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
		typ.setMovementSpeed_535A20(*thg.Speed)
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
		typ.setHealth_535A60(uint16(*thg.Health))
	}
	if thg.Menu != nil {
		typ.Icon = thg.Menu.BagIndex
	}
	if err := typ.setExtent_535990(thg.Extent); err != nil {
		return err
	}
	if thg.OnCreate != nil {
		typ.parseCreateCallback_536830(thg.OnCreate.Name)
	}
	if err := typ.parseInitCallback_536930(thg.OnInit); err != nil {
		return err
	}
	if err := typ.parseUpdateCallback_536620(thg.OnUpdate); err != nil {
		return err
	}
	if err := typ.parseCollisionCallback_536EC0(thg.OnCollide); err != nil {
		return err
	}
	if err := typ.parseUseCallback_5363F0(thg.OnUse); err != nil {
		return err
	}
	if thg.OnDamage != nil {
		if err := typ.parseDamage_536C60(thg.OnDamage.Name); err != nil {
			return err
		}
	}
	if err := typ.parseDamageSound_536CF0(thg.DamageSound); err != nil {
		return err
	}
	if err := typ.parseDeathCallback_536B80(thg.OnDie); err != nil {
		return err
	}
	if err := typ.parseDropCallback_536A20(thg.OnDrop); err != nil {
		return err
	}
	if err := typ.parsePickupCallback_536710(thg.OnPickup); err != nil {
		return err
	}
	if thg.OnXfer != nil {
		if err := typ.parseTransferCallback_5360A0(thg.OnXfer.Name); err != nil {
			return err
		}
	}
	if err := typ.parseDraw_535CD0(thg.Draw); err != nil {
		return err
	}
	return nil
}

// finishObjectType_4E2D68 applies the class defaults and publishes the
// finished type. GAME.EXE PE32 file offsets 0x0E2D68 through 0x0E2EE5.
func (s *serverObjTypes) finishObjectType_4E2D68(typ *ObjectType) error {
	if typ.Collide == nil {
		typ.flags |= object.FlagNoCollide
	}
	typ.initialTypeIndex = typ.ind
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
	switch typ.id {
	case "Boulder", "RollingBoulder", "BoulderIndestructible":
		typ.DefaultLinearDrag = 0.01
		typ.Mass = 100.0
	case "Rock7":
		typ.Mass = 0.25
	}
	if typ.Class().Has(object.ClassMonster) {
		if typ.UpdateData == nil || typ.UpdateDataSize < unsafe.Sizeof(MonsterUpdateData{}) {
			return fmt.Errorf("%q: missing monster update data", typ.id)
		}
		ud := typ.UpdateDataMonster()
		ud.ScriptEnemySighted.Func = -1
		ud.ScriptLookingForEnemy.Func = -1
		ud.ScriptDeath.Func = -1
	} else if typ.Class().Has(object.ClassTrigger) {
		if typ.UpdateData == nil || typ.UpdateDataSize < unsafe.Sizeof(TriggerUpdateData{}) {
			return fmt.Errorf("%q: missing trigger update data", typ.id)
		}
		ud := typ.UpdateDataTrigger()
		ud.ScriptCollide.Func = -1
		ud.ScriptActivate.Func = -1
		ud.ScriptDeactivate.Func = -1
	} else if typ.Class().Has(object.ClassHole) {
		if typ.CollideData == nil || typ.CollideDataSize < 8 {
			return fmt.Errorf("%q: missing hole collision data", typ.id)
		}
		*(*int32)(unsafe.Add(typ.CollideData, 4)) = -1
	}
	if typ.Class().HasAny(object.ClassWeapon | object.ClassArmor | object.ClassPlayer | object.ClassMonster) {
		if typ.health == nil {
			typ.health, _ = serverNativeNew(s.highAddresses, HealthData{})
		}
	}
	typ.allowed = true
	// 004E2EB4 stores MASS scaled by ten with the startup x87 control word.
	typ.Mass = legacycrt.Float32TowardZero(float64(typ.Mass) * 10)
	s.crc ^= s.objectTypeChecksum_4E31A0(typ)
	typ.next = s.first
	s.first = typ
	s.byInd = append(s.byInd, typ)
	key := thingbin.TypeNameKey(typ.id)
	s.duplicateNames.RecordInsertion(key, s.byID[key] != nil)
	s.byID[key] = typ
	return nil
}

func (s *Server) FreeObjectTypes() {
	s.Types.Free()
	s.Map.ObjectTypeCodes = nil
}

func (s *serverObjTypes) Free() {
	s.fast.scorch = scorchTypeCache537BD0{}
	s.fast.wallCollisionGameBall_834B20 = 0
	s.fast.velocityFlameTypes_81B028 = [10]uint32{}
	s.fast.prefabExitMarkers_833AFC = [4]uint32{}
	s.fast.collisionFilterTypes_834620 = CollisionFilterTypes548360{}
	s.fast.elevatorCollisionTypes_834B24 = [4]int{}
	s.fast.elevatorCollisionTypesReady_834B34 = false
	if s.first == nil && s.byID != nil {
		return
	}
	var next *ObjectType
	for typ := s.first; typ != nil; typ = next {
		next = typ.next
		typ.freeDefinitionData()
		*typ = ObjectType{}
	}
	s.first = nil
	s.byInd = []*ObjectType{nil}
	s.byID = make(map[string]*ObjectType)
	s.duplicateNames.Reset()
	s.crc = 0
}

func (t *ObjectType) freeDefinitionData() {
	if t.health != nil {
		alloc.Free(t.health)
	}
	for _, data := range [...]unsafe.Pointer{t.CollideData, t.DeathData, t.InitData} {
		if data != nil {
			alloc.FreePtr(data)
		}
	}
	t.freeUpdateData()
	t.UseData.Free()
}

func (t *ObjectType) freeUpdateData() {
	t.freeMonsterAnimationTable()
	if t.UpdateData != nil {
		alloc.FreePtr(t.UpdateData)
		t.UpdateData = nil
	}
}

func (t *ObjectType) freeMonsterAnimationTable() {
	if t.monsterAnimations != nil {
		alloc.Free(t.monsterAnimations)
		t.monsterAnimations = nil
	}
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

// HasMapIcon_4E3B80 reads the type's icon index. GAME.EXE PE32 offset 0xE3B80.
func (s *serverObjTypes) HasMapIcon_4E3B80(typeIndex int) bool {
	return s.ByInd(typeIndex).Icon != -1
}

// ByID uses the server name match at GAME.EXE 004E3830, PE32 file offset
// 0x0E3830. Duplicate names use the native bucket and search order.
func (s *serverObjTypes) ByID(id string) *ObjectType {
	key := thingbin.TypeNameKey(id)
	if s.duplicateNames.Has(key) {
		return s.duplicateNames.Match(key, s.eachTypeName)
	}
	return s.byID[key]
}

func (s *serverObjTypes) eachTypeName(yield func(name string, typ *ObjectType)) {
	// GAME.EXE 004E2FA0 through 004E2FD8 populate each bucket from the
	// linked list beginning at the most recently loaded definition.
	for typ := s.first; typ != nil; typ = typ.next {
		yield(typ.id, typ)
	}
}

// IndByID reads the selected record's archive index, as GAME.EXE 004E3AA0
// does at PE32 file offset 0x0E3AA0.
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

// objectTypeFieldChecksum_4E31E0 hashes fields beginning at type +0x14.
// GAME.EXE PE32 file offset 0x0E31E0.
func (s *serverObjTypes) objectTypeFieldChecksum_4E31E0(typ *ObjectType) uint32 {
	val := uint32(typ.initialTypeIndex) ^
		uint32(typ.flags) ^
		typ.DefaultXStatusFlags ^
		math.Float32bits(typ.Mass)
	if h := typ.health; h != nil {
		val ^= uint32(h.Cur ^ h.Max)
	}
	return val
}

// objectTypeChecksum_4E31A0 adds the archive index, allowed state and name.
// GAME.EXE PE32 file offset 0x0E31A0.
func (s *serverObjTypes) objectTypeChecksum_4E31A0(typ *ObjectType) uint32 {
	if typ == nil {
		return 0
	}
	val := uint32(typ.ind)
	if typ.allowed {
		val ^= 1
	} else {
		val ^= 0
	}
	val ^= s.objectTypeFieldChecksum_4E31E0(typ)
	val ^= protectBytes([]byte(typ.ID()))
	return val
}

func (s *Server) ProtectTypeCheck() {
	s.Types.protectTypeCheck()
}

func (s *serverObjTypes) protectTypeCheck() {
	val := uint32(0)
	for typ := s.first; typ != nil; typ = typ.next {
		val ^= s.objectTypeChecksum_4E31A0(typ)
	}
	if val != s.crc {
		// TODO: there was a nop function here; what was it for?
	}
}

// checkObjectTypeCollisionSizes_4E3110 compares each active shape's span
// with the size limit without an intermediate binary32 store.
// GAME.EXE PE32 file offset 0x0E3110.
func (s *serverObjTypes) checkObjectTypeCollisionSizes_4E3110() error {
	const maxSize = 85
	for typ := s.first; typ != nil; typ = typ.next {
		if typ.Flags().Has(object.FlagNoCollide) {
			continue
		}
		shape := &typ.Shape
		if shape.Kind == ShapeKindCircle {
			if sz := 2 * float64(shape.Circle.Radius); sz >= maxSize {
				return fmt.Errorf("object %q is too large: %v >= %v", typ.ID(), sz, maxSize)
			}
		} else if shape.Kind == ShapeKindBox {
			shape.Box.Calc()
			if sz := float64(shape.Box.EastX) - float64(shape.Box.WestX); sz >= maxSize {
				return fmt.Errorf("object %q is too large: %v >= %v", typ.ID(), sz, maxSize)
			} else if sz = float64(shape.Box.SouthY) - float64(shape.Box.NorthY); sz >= maxSize {
				return fmt.Errorf("object %q is too large: %v >= %v", typ.ID(), sz, maxSize)
			}
		}
	}
	return nil
}

func (s *serverObjTypes) checkTypes() error {
	if err := s.checkObjectTypeCollisionSizes_4E3110(); err != nil {
		return err
	}
	for typ := s.first; typ != nil; typ = typ.next {
		if err := validateObjectUpdateBinding(typ.Update); err != nil {
			return fmt.Errorf("object type %q: %w", typ.ID(), err)
		}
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
	Cur                uint16 // PE32 +0x00. The classic script reads it at 00513D8E.
	Baseline           uint16 // PE32 +0x02. Health snapshot copied from Cur at 004EE71A.
	Max                uint16 // PE32 +0x04. The classic script reads it at 00513DCE.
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
	ind                  uint16          // PE32 +0x00. Sequential archive index assigned at 004E2D04.
	id                   string          // PE32 +0x04. The interned archive identifier in GAME.EXE.
	Icon                 int             // PE32 +0x0C. Menu icon bag index or -1, stored at 00535C3E.
	allowed              bool            // PE32 +0x10. Original DWORD initially set at 004E2EAD.
	initialTypeIndex     uint16          // PE32 +0x14. Initial instance type index copied at 004E34AC.
	class                object.Class    // PE32 +0x18. CLASS parser 00535B00.
	subclass             object.SubClass // PE32 +0x1C. SUBCLASS parser 00535B30.
	flags                object.Flags    // PE32 +0x20. FLAGS parser 00535AD0.
	DefaultXStatusFlags  uint32          // PE32 +0x24. Compared at 004F4106 for map serialization.
	material             object.Material // PE32 +0x28. The low word written at 00535C06.
	Experience           float32         // PE32 +0x2C. EXPERIENCE parser 00535970.
	Worth                int             // PE32 +0x30. WORTH parser 00535A00.
	DefaultLinearDrag    float32         // PE32 +0x34. 004E34DC loads the default for Object.LinearDrag.
	Mass                 float32         // PE32 +0x38. Archive mass scaled by ten at 004E2EB4.
	Shape                Shape           // PE32 +0x3C. Embedded collision geometry.
	CollisionHeightMin   float32         `json:"ZSize1"` // Original type +0x70. PE32 file offset 0x0E34F8 copies it to Object+0xE0.
	CollisionHeightMax   float32         `json:"ZSize2"` // Original type +0x74. PE32 file offset 0x0E34F8 copies it to Object+0xE4.
	Weight               byte            // PE32 +0x78. WEIGHT parser 00535BB0 stores the low byte.
	CarryCap             int             // PE32 +0x7A. CARRYCAPACITY parser 00535B80 stores the low word.
	InitialMovementSpeed float32         `json:"Speed"`      // Original type +0x7C. Copied to the object at 004E351C.
	BaseMovementSpeed    float32         `json:"SpeedBase"`  // Original type +0x80. Copied to the object at 004E3528.
	MovementSpeedBonus   float32         `json:"SpeedBonus"` // Original type +0x84. Copied to the object at 004E3534.
	health               *HealthData     // PE32 +0x88. Template health allocated at 00535A8F.
	Collide              unsafe.Pointer  // PE32 +0x8C. COLLIDE parser 00536EC0.
	CollideData          unsafe.Pointer  // PE32 +0x90.
	CollideDataSize      uintptr         // PE32 +0x94.
	Damage               unsafe.Pointer  // PE32 +0x98. DAMAGE parser 00536C60.
	DamageSound          unsafe.Pointer  // PE32 +0x9C. DAMAGESOUND parser 00536CF0.
	Death                unsafe.Pointer  // PE32 +0xA0. DIE parser 00536B80.
	DeathData            unsafe.Pointer  // PE32 +0xA4.
	Drop                 DropFuncPtr     // PE32 +0xA8. DROP parser 00536A20.
	Init                 unsafe.Pointer  // PE32 +0xAC. INIT parser 00536930.
	InitData             unsafe.Pointer  // PE32 +0xB0.
	InitDataSize         uintptr         // PE32 +0xB4.
	Pickup               PickupFuncPtr   // PE32 +0xB8. PICKUP parser 00536710.
	Update               unsafe.Pointer  // PE32 +0xBC. UPDATE parser 00536620.
	UpdateData           unsafe.Pointer  // PE32 +0xC0.
	UpdateDataSize       uintptr         // PE32 +0xC4.
	Use                  UseFuncPtr      // PE32 +0xC8. USE parser 005363F0.
	UseData              UseDataPtr      // PE32 +0xCC.
	UseDataSize          uintptr         // PE32 +0xD0.
	Xfer                 unsafe.Pointer  // PE32 +0xD4. XFER parser 005360A0.
	Create               unsafe.Pointer  // PE32 +0xD8. CREATE parser 00536830.
	next                 *ObjectType     // PE32 +0xDC. Previous definition linked at 004E2ED0.

	monsterAnimations *[16]MonsterAnim // Owned by the definition even when UPDATE disables the record.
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
	return int(t.initialTypeIndex)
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

func (t *ObjectType) parseCreateCallback_536830(name string) {
	if callback, ok := createFuncs[name]; ok {
		t.Create = callback
	}
}

func (t *ObjectType) parseInitCallback_536930(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	def, ok := initFuncs[d.Name]
	if !ok {
		logUnknownHandler(d.Name)
		// 005369AF keeps the prior handler and data.
		return nil
	}
	t.Init = def.callback
	t.InitDataSize = def.dataSize()
	if t.InitDataSize == 0 {
		// 005369D5 skips the data pointer store and parameter parser.
		return nil
	}
	if t.InitData != nil {
		alloc.FreePtr(t.InitData)
	}
	t.InitData, _ = serverNativeMalloc(t.s != nil && t.s.highAddresses, t.InitDataSize)
	if parse, ok := initParseFuncs[d.Name]; ok {
		if err := parse(t, d.Args); err != nil {
			return err
		}
	}
	return nil
}

func objectDirectionInitParse(objt *ObjectType, args []string) error {
	p := (*DirectionInitData)(objt.InitData)
	first, remaining := nextSpaceDelimitedArgument(args)
	if first == "" {
		return errors.New("expected two values")
	}
	// The original parser stores the first atoi result before requesting the
	// second token. Preserve that partial-store prefix for malformed input.
	p.X = objectDirectionAtoi5368C0(first)
	second, _ := nextSpaceDelimitedArgument(remaining)
	if second == "" {
		return errors.New("expected two values")
	}
	p.Y = objectDirectionAtoi5368C0(second)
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

func (t *ObjectType) parseUpdateCallback_536620(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	def, ok := updateFuncs[d.Name]
	if !ok {
		logUnknownHandler(d.Name)
		// 0053669F keeps the prior handler and data.
		return nil
	}
	if def.DataSize != 0 {
		t.freeUpdateData()
	}
	t.Update = def.Func
	t.UpdateDataSize = def.DataSize
	if def.DataSize == 0 {
		// 005366C5 skips the data pointer store and parameter parser.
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

func (t *ObjectType) parseCollisionCallback_536EC0(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	def, ok := collideFuncs[d.Name]
	if !ok {
		return fmt.Errorf("unknown collision callback %q", d.Name)
	}
	t.Collide = def.Func
	t.CollideDataSize = def.DataSize
	if def.DataSize == 0 {
		// 00536F6C skips the data pointer store for this registration.
		return nil
	}
	if t.CollideData != nil {
		alloc.FreePtr(t.CollideData)
	}
	t.CollideData, _ = serverNativeMalloc(t.s != nil && t.s.highAddresses, def.DataSize)
	if parse, ok := collideParseFuncs[d.Name]; ok {
		if err := parse(t, d.Args); err != nil {
			return err
		}
	}
	return nil
}

func (t *ObjectType) parseUseCallback_5363F0(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	def, ok := useFuncs[d.Name]
	if !ok {
		logUnknownHandler(d.Name)
		// The end-of-table branch returns success with the previous binding.
		return nil
	}
	t.Use.Ptr = def.Func
	t.UseDataSize = def.DataSize
	if def.DataSize == 0 {
		// 00536495 skips the data pointer store for this registration.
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

func (t *ObjectType) parseDamage_536C60(name string) error {
	callback, ok := damageFuncs[name]
	if !ok {
		return fmt.Errorf("unknown damage callback %q", name)
	}
	t.Damage = callback
	return nil
}

func (t *ObjectType) parseDamageSound_536CF0(name string) error {
	if name == "" {
		return nil
	}
	callback, ok := damageSoundFuncs[name]
	if !ok {
		return fmt.Errorf("unknown damage sound callback %q", name)
	}
	t.DamageSound = callback
	return nil
}

func (t *ObjectType) parseDeathCallback_536B80(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	def, ok := deathFuncs[d.Name]
	if !ok {
		return fmt.Errorf("unknown death callback %q", d.Name)
	}
	t.Death = def.Func
	if def.DataSize == 0 {
		// 00536C20 leaves the previously parsed data pointer in place.
		return nil
	}
	if t.DeathData != nil {
		alloc.FreePtr(t.DeathData)
	}
	t.DeathData, _ = serverNativeMalloc(t.s != nil && t.s.highAddresses, def.DataSize)
	if parse, ok := deathParseFuncs[d.Name]; ok {
		if err := parse(t, d.Args); err != nil {
			return err
		}
	}
	return nil
}

func (t *ObjectType) parseDropCallback_536A20(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	fnc, ok := dropFuncs[d.Name]
	if !ok {
		logUnknownHandler(d.Name)
		// 00536A94 returns success with the previous callback.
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

func (t *ObjectType) parsePickupCallback_536710(d *things.ProcFunc) error {
	if d == nil {
		return nil
	}
	fnc, ok := pickupFuncs[d.Name]
	if !ok {
		logUnknownHandler(d.Name)
		// 00536784 returns success with the previous callback.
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

func (t *ObjectType) parseTransferCallback_5360A0(name string) error {
	xfer := xferFuncs[name]
	if xfer == nil {
		return fmt.Errorf("unsupported xfer: %q", name)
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

func (t *ObjectType) parseDraw_535CD0(d things.Draw) error {
	switch d := d.(type) {
	case things.MonsterDraw:
		if !t.Class().Has(object.ClassMonster) || t.UpdateData == nil ||
			t.UpdateDataSize < unsafe.Sizeof(MonsterUpdateData{}) {
			return errors.New("no monster update data")
		}
		update := t.UpdateDataMonster()
		t.freeMonsterAnimationTable()
		animationTable, _ := serverNativeMake(t.s != nil && t.s.highAddresses, []MonsterAnim{}, 16)
		t.monsterAnimations = (*[16]MonsterAnim)(animationTable)
		update.AnimationTable = t.monsterAnimations
		for _, animation := range d.Anims {
			if int(animation.Type) >= len(animationTable) {
				return errors.New("unexpected animation index")
			}
			record := MonsterAnim{
				soundID:    uint32(sound.ByLegacyName_40AF50(animation.Sound)),
				frameCount: animation.FramesPerDir,
				frameDelay: animation.FrameDelay,
			}
			record.auxiliaryTextLength = byte(copy(record.auxiliaryText[:], animation.AuxiliaryText))
			switch animation.Kind {
			case things.AnimationLoop, things.AnimationLoopAndFade:
				record.loopFlag = 1
			}
			animationTable[animation.Type] = record
		}
	case things.PlayerDraw:
		for name, timing := range d.Anims {
			if index := name.TimingIndex_535F51(); index >= 0 {
				t.s.playerAnimTimings_753430[index] = playerAnimTiming{
					frameCount: int(timing.FramesPerDir),
					frameDelay: int(timing.FrameDelay),
				}
			}
		}
	}
	return nil
}

type playerAnimTiming struct {
	frameCount int // PE32 +0x00. GAME.EXE 004F9FBC stores the frame count.
	frameDelay int // PE32 +0x04. GAME.EXE 004F9FC3 stores the delay.
}

func (s *Server) PlayerAnimFrames(animationIndex int) (frameCount, frameDelay int) {
	if animationIndex < 0 || animationIndex >= len(s.Types.playerAnimTimings_753430) {
		return 0, 0
	}
	timing := s.Types.playerAnimTimings_753430[animationIndex]
	return timing.frameCount, timing.frameDelay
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
