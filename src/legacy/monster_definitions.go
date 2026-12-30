package legacy

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type monsterBinMode struct {
	solo  bool
	arena bool
}

func currentMonsterBinMode() monsterBinMode {
	return monsterBinMode{
		solo:  noxflags.HasGame(noxflags.GameModeCoop) || noxflags.HasGame(noxflags.GameMapEditor),
		arena: noxflags.HasGame(noxflags.GameOnline),
	}
}

type monsterBinTokens interface {
	next() (string, error)
	skipLine() error
}

type monsterDefinitionStore struct {
	head                *server.MonsterDef
	releaseByDefinition map[*server.MonsterDef]func()
	allocate            func() (*server.MonsterDef, func())
}

func newMonsterDefinitionStore(allocate func() (*server.MonsterDef, func())) *monsterDefinitionStore {
	return &monsterDefinitionStore{
		releaseByDefinition: make(map[*server.MonsterDef]func()),
		allocate:            allocate,
	}
}

// GAME.EXE 005174B3 (PE32 file offset 0x1174B3) publishes the head at 0081B180.
var loadedMonsterDefinitions_81B180 = newMonsterDefinitionStore(func() (*server.MonsterDef, func()) {
	return alloc.New(server.MonsterDef{})
})

func (store *monsterDefinitionStore) clear() {
	for definition := store.head; definition != nil; {
		next := definition.Next
		if release := store.releaseByDefinition[definition]; release != nil {
			release()
		}
		definition = next
	}
	store.head = nil
	clear(store.releaseByDefinition)
}

func (store *monsterDefinitionStore) prepend(definition *server.MonsterDef, release func()) {
	definition.Next = store.head
	store.head = definition
	store.releaseByDefinition[definition] = release
}

func (store *monsterDefinitionStore) findByType(thingTypeIndex uint32) *server.MonsterDef {
	for definition := store.head; definition != nil; definition = definition.Next {
		if definition.ThingTypeIndex == thingTypeIndex {
			return definition
		}
	}
	return nil
}

func (store *monsterDefinitionStore) load(input io.Reader, mode monsterBinMode) error {
	store.clear()
	tokens := &monsterTokenReader{input: bufio.NewReader(input)}
	for {
		thingName, err := tokens.next()
		if errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			store.clear()
			return err
		}
		if err := store.readDefinition(tokens, thingName, mode); err != nil {
			store.clear()
			return err
		}
	}
}

// readDefinition follows GAME.EXE 00517170 (PE32 file offset 0x117170).
func (store *monsterDefinitionStore) readDefinition(tokens monsterBinTokens, thingName string, mode monsterBinMode) (readErr error) {
	definition, release := store.allocate()
	if definition == nil {
		return errors.New("monster definition allocation failed")
	}
	defer func() {
		if readErr != nil {
			release()
		}
	}()
	if err := copyMonsterName(definition.ThingName[:], thingName); err != nil {
		return fmt.Errorf("monster %q: %w", thingName, err)
	}
	for {
		fieldName, err := tokens.next()
		if errors.Is(err, io.EOF) || strings.EqualFold(fieldName, "END") {
			store.prepend(definition, release)
			return nil
		} else if err != nil {
			return fmt.Errorf("monster %q: %w", thingName, err)
		}
		if mode.solo {
			switch {
			case strings.EqualFold(fieldName, "ARENA"):
				if err := tokens.skipLine(); err != nil && !errors.Is(err, io.EOF) {
					return fmt.Errorf("monster %q: %w", thingName, err)
				}
				continue
			case strings.EqualFold(fieldName, "SOLO"):
				continue
			}
		} else if mode.arena {
			switch {
			case strings.EqualFold(fieldName, "SOLO"):
				if err := tokens.skipLine(); err != nil && !errors.Is(err, io.EOF) {
					return fmt.Errorf("monster %q: %w", thingName, err)
				}
				continue
			case strings.EqualFold(fieldName, "ARENA"):
				continue
			}
		}
		if fileTokens, ok := tokens.(monsterBinFileTokens); ok && strings.EqualFold(fieldName, "MISSILE_NAME") {
			if err := fileTokens.readMissileName(definition.MissileThingName[:]); err != nil {
				return fmt.Errorf("monster %q field %q: %w", thingName, fieldName, err)
			}
			continue
		}
		valueToken, err := tokens.next()
		if err != nil {
			return fmt.Errorf("monster %q field %q: missing value: %w", thingName, fieldName, err)
		}
		if err := applyMonsterDefinitionField(definition, fieldName, valueToken); err != nil {
			return fmt.Errorf("monster %q field %q: %w", thingName, fieldName, err)
		}
	}
}

type monsterTokenReader struct {
	input *bufio.Reader
}

// next reads a token consumed by GAME.EXE 00517090 (PE32 file offset 0x117090).
func (tokens *monsterTokenReader) next() (string, error) {
	var token []byte
	for {
		character, err := tokens.input.ReadByte()
		if err != nil {
			if errors.Is(err, io.EOF) && len(token) != 0 {
				return string(token), nil
			}
			return "", err
		}
		// Encrypted Nox text files are block-padded with NUL bytes. GAME.EXE's
		// 00517090 reader reaches physical EOF without returning that partial
		// token, so the padding terminates the logical token stream.
		if character == 0 {
			return "", io.EOF
		}
		if character == '/' {
			following, err := tokens.input.Peek(1)
			if err == nil && following[0] == '/' {
				_, _ = tokens.input.ReadByte()
				if err := tokens.skipLine(); err != nil && !errors.Is(err, io.EOF) {
					return "", err
				}
				token = token[:0]
				continue
			}
		}
		if isLegacyTokenSpace(character) {
			if len(token) == 0 {
				continue
			}
			return string(token), nil
		}
		if len(token) == 255 {
			return "", errors.New("monster.bin token exceeds 255 bytes")
		}
		token = append(token, character)
	}
}

func (tokens *monsterTokenReader) skipLine() error {
	return skipMonsterBinLine_517140(tokens.input.ReadByte)
}

// GAME.EXE 00517140 (PE32 file offset 0x117140) consumes through the next LF.
func skipMonsterBinLine_517140(readByte func() (byte, error)) error {
	for {
		character, err := readByte()
		if err != nil {
			return err
		}
		if character == '\n' {
			return nil
		}
	}
}

func copyMonsterString(dst []byte, value string) error {
	if strings.EqualFold(value, "NULL") {
		value = ""
	}
	return copyMonsterName(dst, value)
}

func copyMonsterName(dst []byte, value string) error {
	if len(value) >= len(dst) {
		return fmt.Errorf("value exceeds %d bytes", len(dst)-1)
	}
	clear(dst)
	copy(dst, value)
	return nil
}

// GAME.EXE 00517306 (PE32 file offset 0x117306) stores the parsed signed integer in 32 bits.
func parseMonsterIntegerField(valueToken string) (uint32, error) {
	integer, err := strconv.ParseInt(valueToken, 10, 32)
	if err != nil {
		return 0, err
	}
	return uint32(int32(integer)), nil
}

func parseMonsterFloat32(valueToken string) (float32, error) {
	// Keep existing syntax and range errors, then reproduce the original
	// atof/binary32 store at GAME.EXE 00517322 under startup rounding toward zero.
	parsed, err := strconv.ParseFloat(valueToken, 32)
	if err != nil {
		return float32(parsed), err
	}
	wideValue, _ := strconv.ParseFloat(valueToken, 64)
	rounded := float32(wideValue)
	if (wideValue > 0 && float64(rounded) > wideValue) || (wideValue < 0 && float64(rounded) < wideValue) {
		rounded = math.Nextafter32(rounded, 0)
	}
	return rounded, nil
}

// applyMonsterDefinitionField uses the keys in the GAME.EXE 005C3980 descriptor table
// (PE32 file offset 0x1C3980).
func applyMonsterDefinitionField(definition *server.MonsterDef, fieldName, valueToken string) error {
	storeInteger := func(destination *uint32) error {
		parsed, err := parseMonsterIntegerField(valueToken)
		if err == nil {
			*destination = parsed
		}
		return err
	}
	storeFloat := func(destination *float32) error {
		parsed, err := parseMonsterFloat32(valueToken)
		if err == nil {
			*destination = parsed
		}
		return err
	}
	switch strings.ToUpper(fieldName) {
	case "EXPERIENCE":
		return storeInteger(&definition.ExperienceAward)
	case "HEALTH":
		return storeInteger(&definition.BaseHealth)
	case "QUESTHEALTH":
		return storeInteger(&definition.QuestHealth)
	case "SPEED":
		return storeInteger(&definition.SpeedSetting)
	case "RETREAT_RATIO":
		return storeFloat(&definition.RetreatHealthRatio)
	case "RESUME_RATIO":
		return storeFloat(&definition.ResumeHealthRatio)
	case "FLEE_RANGE":
		return storeFloat(&definition.FleeRange)
	case "STATUS":
		status, _ := object.ParseMonsterStatusSet(valueToken)
		definition.DefaultStatusFlags = status
		return nil
	case "RUN_MULTIPLIER":
		return storeFloat(&definition.RunSpeedMultiplier)
	case "MOVE_SOUND_FRAME_A":
		return storeInteger(&definition.MoveSoundFrameA)
	case "MOVE_SOUND_FRAME_B":
		return storeInteger(&definition.MoveSoundFrameB)
	case "MELEE_ATTACK_FRAME":
		return storeInteger(&definition.MeleeAttackFrame)
	case "MELEE_ATTACK_RANGE":
		return storeFloat(&definition.MeleeAttackRange)
	case "MELEE_ATTACK_DAMAGE":
		return storeInteger(&definition.MeleeAttackDamage)
	case "MELEE_ATTACK_IMPACT":
		return storeFloat(&definition.MeleeAttackImpact)
	case "MELEE_ATTACK_DAMAGE_TYPE":
		damageType, err := object.ParseDamageType(valueToken)
		if err != nil {
			return err
		}
		definition.MeleeAttackDamageType = uint32(damageType)
		return nil
	case "MELEE_ATTACK_MIN_DELAY":
		return storeInteger(&definition.MeleeAttackMinDelay)
	case "MELEE_ATTACK_MAX_DELAY":
		return storeInteger(&definition.MeleeAttackMaxDelay)
	case "MELEE_ATTACK_POISON_CHANCE":
		return storeInteger(&definition.MeleeAttackPoisonChance)
	case "MELEE_ATTACK_POISON_STRENGTH":
		return storeInteger(&definition.MeleeAttackPoisonStrength)
	case "MELEE_ATTACK_POISON_MAX":
		return storeInteger(&definition.MeleeAttackPoisonMax)
	case "MISSILE_NAME":
		return copyMonsterString(definition.MissileThingName[:], valueToken)
	case "MISSILE_ATTACK_RANGE":
		return storeFloat(&definition.MissileAttackRange)
	case "MISSILE_ATTACK_FRAME":
		return storeInteger(&definition.MissileAttackFrame)
	case "MISSILE_ATTACK_MIN_DELAY":
		return storeInteger(&definition.MissileAttackMinDelay)
	case "MISSILE_ATTACK_MAX_DELAY":
		return storeInteger(&definition.MissileAttackMaxDelay)
	case "MELEE_STRIKE_FUNCTION":
		callback, ok := monsterMeleeStrikeCallbacks[strings.ToUpper(valueToken)]
		if !ok {
			return fmt.Errorf("unknown strike function %q", valueToken)
		}
		definition.MeleeStrikeCallback = callback
		return nil
	case "DIE_FUNCTION":
		callback, ok := monsterDieCallbacks[strings.ToUpper(valueToken)]
		if !ok {
			return fmt.Errorf("unknown die function %q", valueToken)
		}
		definition.DieCallback = callback
		return nil
	case "DEAD_FUNCTION":
		callback, ok := monsterDeadCallbacks[strings.ToUpper(valueToken)]
		if !ok {
			return fmt.Errorf("unknown dead function %q", valueToken)
		}
		definition.DeadCallback = callback
		return nil
	default:
		return fmt.Errorf("unknown field")
	}
}

// GAME.EXE 00549040 reads the melee strike table at 005CD178.
var monsterMeleeStrikeCallbacks = map[string]unsafe.Pointer{
	"NULL":                 nil,
	"OGRESTRIKE":           monsterCallbackIDs.strikeOgre,
	"SCORPIONSTRIKE":       monsterCallbackIDs.strikeScorpion,
	"VILEZOMBIESTRIKE":     monsterCallbackIDs.strikeVileZombie,
	"STONEGOLEMSTRIKE":     monsterCallbackIDs.strikeStoneGolem,
	"MECHGOLEMSTRIKE":      monsterCallbackIDs.strikeMechGolem,
	"WASPSTRIKE":           monsterCallbackIDs.strikeWasp,
	"SPIDERSTRIKE":         monsterCallbackIDs.strikeSpider,
	"SPITTINGSPIDERSTRIKE": monsterCallbackIDs.strikeSpittingSpider,
	"GHOSTSTRIKE":          monsterCallbackIDs.strikeGhost,
	"BOMBERSTRIKE":         monsterCallbackIDs.strikeBomber,
	"MONSTERSTRIKE":        monsterCallbackIDs.strikeDefault,
}

// GAME.EXE 00549180 reads the dead-update table at 005CD1D8.
var monsterDeadCallbacks = map[string]unsafe.Pointer{
	"NULL":             nil,
	"EMBERDEMONDEAD":   monsterCallbackIDs.deadEmberDemon,
	"DEMONDEAD":        monsterCallbackIDs.deadDemon,
	"IMPDEAD":          monsterCallbackIDs.deadImp,
	"MECHGOLEMDEAD":    monsterCallbackIDs.deadMechGolem,
	"GOLEMDEAD":        monsterCallbackIDs.deadGolem,
	"BOMBERDEAD":       monsterCallbackIDs.deadBomber,
	"SPIDERDEAD":       monsterCallbackIDs.deadSpider,
	"SKELETONDEAD":     monsterCallbackIDs.deadSkeleton,
	"SKELETONLORDDEAD": monsterCallbackIDs.deadSkeletonLord,
	"TROLLDEAD":        monsterCallbackIDs.deadTroll,
}

// GAME.EXE 005490E0 reads the death table at 005CD230.
var monsterDieCallbacks = map[string]unsafe.Pointer{
	"NULL":            nil,
	"ARCHERDIE":       monsterCallbackIDs.dieArcher,
	"OGREDIE":         monsterCallbackIDs.dieOgre,
	"SWORDSMANDIE":    monsterCallbackIDs.dieSwordsman,
	"URCHINSHAMANDIE": monsterCallbackIDs.dieUrchinShaman,
	"OGREWARLORDDIE":  monsterCallbackIDs.dieOgreWarlord,
}

// LoadMonsterDefinitions_517010 opens and parses monster.bin, as in GAME.EXE
// 00517010 (PE32 file offset 0x117010).
func LoadMonsterDefinitions_517010() int {
	loadedMonsterDefinitions_81B180.clear()
	file, err := binfile.BinfileOpen("monster.bin", binfile.ReadOnly)
	if err != nil {
		gameLog.Printf("cannot open monster.bin: %v", err)
		return 0
	}
	defer file.Close()
	if err := file.SetKey(crypt.MonsterBin); err != nil {
		gameLog.Printf("cannot decrypt monster.bin: %v", err)
		return 0
	}
	if err := loadedMonsterDefinitions_81B180.load(file, currentMonsterBinMode()); err != nil {
		gameLog.Printf("cannot parse monster.bin: %v", err)
		return 0
	}
	return 1
}

// FreeMonsterDefinitions_5174F0 releases the loaded list in link order, as in
// GAME.EXE 005174F0 (PE32 file offset 0x1174F0).
func FreeMonsterDefinitions_5174F0() {
	loadedMonsterDefinitions_81B180.clear()
}

// ResolveMonsterDefinitionTypes_517520 resolves each ThingName after the object
// types load. GAME.EXE 00517520 (PE32 file offset 0x117520) frees the list if a
// name is missing.
func ResolveMonsterDefinitionTypes_517520() int {
	for definition := loadedMonsterDefinitions_81B180.head; definition != nil; definition = definition.Next {
		thingName := GoStringS(definition.ThingName[:])
		definition.ThingTypeIndex = uint32(GetServer().S().Types.IndByID(thingName))
		if definition.ThingTypeIndex == 0 {
			gameLog.Printf("cannot resolve monster object type %q", thingName)
			loadedMonsterDefinitions_81B180.clear()
			return 0
		}
	}
	return 1
}

// MonsterDefinitionByType_517560 finds the definition for a Thing type index,
// as in GAME.EXE 00517560 (PE32 file offset 0x117560).
func MonsterDefinitionByType_517560(thingTypeIndex int) *server.MonsterDef {
	return loadedMonsterDefinitions_81B180.findByType(uint32(thingTypeIndex))
}

// Deprecated: Use LoadMonsterDefinitions_517010.
func Nox_xxx_loadMonsterBin_517010() int {
	return LoadMonsterDefinitions_517010()
}

// Deprecated: Use FreeMonsterDefinitions_5174F0.
func Nox_xxx_monsterListFree_5174F0() {
	FreeMonsterDefinitions_5174F0()
}

// Deprecated: Use ResolveMonsterDefinitionTypes_517520.
func Nox_xxx_monsterList_517520() int {
	return ResolveMonsterDefinitionTypes_517520()
}

// Deprecated: Use MonsterDefinitionByType_517560.
func Nox_xxx_monsterDefByTT_517560(thingTypeIndex int) *server.MonsterDef {
	return MonsterDefinitionByType_517560(thingTypeIndex)
}

func Nox_xxx_monsterAutoSpells_54C0C0(monster *server.Object) {
	GetServer().S().MonsterAutoSpells54C0C0(monster)
}
