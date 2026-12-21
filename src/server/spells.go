package server

import (
	"fmt"
	"io"
	"os"
	"sort"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	SpellsMax = 137
)

type SpellAcceptArg struct {
	Obj *Object      // PE32 +0x00. Target object read at 004FDD71.
	Pos types.Pointf // PE32 +0x04. Destination X and Y at 00514F94 and 00514F9E.
}

func SpellIDs() []string {
	out := make([]string, 0, SpellsMax)
	for i := 1; i < SpellsMax; i++ {
		out = append(out, spell.ID(i).String())
	}
	return out
}

type SpellDef struct {
	Def         things.Spell
	ID          spell.ID // the ID of the spell itself, used to index it
	Effect      spell.ID // the ID of the spell effect function
	Enabled     bool
	Valid       bool
	Title       string
	Desc        string
	Icon        unsafe.Pointer // *noxrender.Image
	IconEnabled unsafe.Pointer // *noxrender.Image
	CastSound   sound.ID
	OnSound     sound.ID
	OffSound    sound.ID
}

func (s *SpellDef) IsValid() bool {
	return s != nil && s.Valid
}

func (s *SpellDef) IsEnabled() bool {
	return s != nil && s.Enabled
}

func (s *SpellDef) GetCastSound() sound.ID { // nox_xxx_spellGetAud44_424800(..., 0)
	if s == nil {
		return 0
	}
	return s.CastSound
}

func (s *SpellDef) GetOnSound() sound.ID { // nox_xxx_spellGetAud44_424800(..., 1)
	if s == nil {
		return 0
	}
	return s.OnSound
}

func (s *SpellDef) GetOffSound() sound.ID { // nox_xxx_spellGetAud44_424800(..., 2)
	if s == nil {
		return 0
	}
	return s.OffSound
}

func (s *SpellDef) GetAudio(snd int) sound.ID { // nox_xxx_spellGetAud44_424800
	if s == nil {
		return 0
	}
	switch snd {
	case 0:
		return s.CastSound
	case 1:
		return s.OnSound
	case 2:
		return s.OffSound
	}
	return 0
}

type PhonemeLeaf struct {
	SpellID  int32                       // PE32 +0x00. Compared at GAME.EXE 0049BC73.
	Children [spell.PhonMax]*PhonemeLeaf // PE32 +0x04. Indexed by phoneme at GAME.EXE 00424845.
}

func (p *PhonemeLeaf) C() unsafe.Pointer {
	return unsafe.Pointer(p)
}

func (p *PhonemeLeaf) Next(phoneme spell.Phoneme) *PhonemeLeaf { // nox_xxx_updateSpellRelated_424830
	if p == nil || !phoneme.Valid() {
		return nil
	}
	return p.Children[phoneme]
}

// MagicEntityClass is the native-width representation of the spell-gesture
// queue record used by GAME.EXE 004FCAC0..004FE680. Spell IDs remain exact
// dwords while every process-local reference expands with the host pointer
// width. The original PE32 record is 60 bytes; its native 64-bit form is 80.
type MagicEntityClass struct {
	ReservedHeaderWord      uint32            // PE32 +0x00. The original queue initializer starts at Caster, 004FE585.
	Caster                  *Object           // PE32 offset 4
	SpellIDs                [5]int32          // PE32 offset 8
	SpellIndex              uint8             // PE32 offset 28
	GlyphMode               uint8             // PE32 offset 29
	SpellIndexPadding       uint16            // PE32 +0x1E. Upper word of the packed slot read by 004FCC28/004FCC38.
	PhonemeNode             *PhonemeLeaf      // PE32 offset 32
	PhonemeIndex            uint8             // PE32 offset 36
	PhonemeIndexPaddingByte uint8             // PE32 +0x25. Alignment after the byte reset at 004FE58B.
	PhonemeIndexPaddingWord uint16            // PE32 +0x26. Alignment before NextGestureFrame.
	NextGestureFrame        uint32            // PE32 offset 40
	GestureDelay            uint32            // PE32 offset 44
	TargetMode              uint32            // PE32 offset 48
	Next                    *MagicEntityClass // PE32 offset 52
	Prev                    *MagicEntityClass // PE32 offset 56
}

const magicEntityClassNativeSize = 60 + 5*(unsafe.Sizeof(uintptr(0))-4)

var _ = [1]struct{}{}[magicEntityClassNativeSize-unsafe.Sizeof(MagicEntityClass{})]
var _ = [1]struct{}{}[unsafe.Sizeof(MagicEntityClass{})-magicEntityClassNativeSize]

type serverSpells struct {
	s                  *Server
	byID               map[spell.ID]*SpellDef
	phonemeRoot_597248 *PhonemeLeaf // GAME.EXE 00424820 returns the root pointer.
	Dur                SpellsDuration
	AllowAll           bool // a cheat to allow all spells
}

func (sp *serverSpells) init(s *Server) {
	sp.s = s
	sp.Dur.init(s)
}

func (sp *serverSpells) Init() bool {
	return sp.Dur.Init()
}

func (sp *serverSpells) Free() {
	sp.Dur.Free()
}

func (sp *serverSpells) DefByInd(i spell.ID) *SpellDef {
	if i <= 0 {
		return nil
	}
	return sp.byID[i]
}

func (sp *serverSpells) ByTitle(title string) spell.ID {
	for i := spell.ID(1); i < SpellsMax; i++ {
		if spl := sp.DefByInd(i); spl != nil && spl.Title == title {
			return i
		}
	}
	return 0
}

func (sp *serverSpells) Defs() []*SpellDef {
	out := make([]*SpellDef, 0, SpellsMax)
	for _, sp := range sp.byID {
		if sp != nil {
			out = append(out, sp)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out
}

func (sp *serverSpells) Flags(ind spell.ID) things.SpellFlags {
	spl := sp.DefByInd(ind)
	if spl == nil {
		return 0
	}
	flags := spl.Def.Flags
	if sp.AllowAll {
		flags |= things.SpellClassAny
	}
	return flags
}

func (sp *serverSpells) HasFlags(ind spell.ID, flag things.SpellFlags) bool {
	return sp.Flags(ind).Has(flag)
}

func (sp *serverSpells) Enable(ind spell.ID, enable bool) bool {
	spl := sp.DefByInd(ind)
	if spl == nil {
		return false
	}
	spl.Enabled = enable
	return true
}

// ApplyAllowanceMask visits the original spell IDs 1 through 136 in order.
// GAME.EXE 004540E0, PE32 file offset 0x0540E0.
func (sp *serverSpells) ApplyAllowanceMask(mask *SpellAllowanceMask) {
	for id := spell.ID(1); id < SpellsMax; id++ {
		sp.Enable(id, mask.Allows(id))
	}
}

func (sp *serverSpells) EnableAll() {
	for _, spl := range sp.byID {
		spl.Enabled = true
	}
}

func (sp *serverSpells) FirstValid() spell.ID {
	for i := spell.ID(1); i < SpellsMax; i++ {
		spl := sp.DefByInd(i)
		if spl.IsValid() {
			return i
		}
	}
	return 0
}

func (sp *serverSpells) NextValid(ind spell.ID) spell.ID {
	ind++
	if ind <= 0 || ind >= SpellsMax {
		return 0
	}
	for i := ind; i < SpellsMax; i++ {
		spl := sp.DefByInd(i)
		if spl.IsValid() {
			return i
		}
	}
	return 0
}

func (sp *serverSpells) PhonemeTree() *PhonemeLeaf {
	if sp.phonemeRoot_597248 == nil {
		sp.phonemeRoot_597248, _ = alloc.New(PhonemeLeaf{})
	}
	return sp.phonemeRoot_597248
}

func (sp *serverSpells) ManaCost(id spell.ID, costType int) int {
	if !id.Valid() {
		return 0
	}
	if costType == 2 {
		switch id {
		case spell.SPELL_LIGHTNING:
			return int(sp.s.Balance.Int32("EnergyBoltTrapCost"))
		case spell.SPELL_CHAIN_LIGHTNING:
			return int(sp.s.Balance.Int32("LightningTrapCost"))
		case spell.SPELL_MANA_BOMB:
			return int(sp.s.Balance.Int32("ManaBombTrapCost"))
		}
	}
	spl := sp.s.Spells.DefByInd(id)
	return spl.Def.ManaCost
}

// Phoneme selects an entry from the spell sequence read by GAME.EXE 00424A20.
func (sp *serverSpells) Phoneme(spellID spell.ID, phonemeIndex int) spell.Phoneme {
	spl := sp.DefByInd(spellID)
	if spl == nil {
		return 0
	}
	sequence := spl.Def.Phonemes
	if phonemeIndex < 0 || phonemeIndex >= len(sequence) {
		return 0
	}
	return sequence[phonemeIndex]
}

// CanUseInTraps follows the spell-number bounds and flag check at GAME.EXE 00424BF0.
func (sp *serverSpells) CanUseInTraps(ind spell.ID) bool {
	if sp == nil || ind <= 0 || ind >= SpellsMax {
		return false
	}
	if noxflags.HasGame(noxflags.GameModeQuest) && ind == spell.SPELL_BLINK {
		return false
	}
	return !sp.HasFlags(ind, things.SpellNoTrap)
}

func (sp *serverSpells) Price(ind spell.ID) int {
	spl := sp.DefByInd(ind)
	if spl == nil {
		return 0
	}
	if !noxflags.HasGame(noxflags.GameModeQuest) {
		return spl.Def.Price
	}
	// GAME.EXE 00424C40 stores the scaled worth as binary32 before
	// truncating it to the integer that the merchant price uses.
	base := experienceSpill32TowardZero(float64(spl.Def.Price))
	multiplier := sp.s.Balance.Float32("QuestSpellWorthMultiplier")
	scaled := experienceMul53TowardZero(float64(base), float64(multiplier))
	return int(X87TruncateSignedDWORD419A70(experienceSpill32TowardZero(scaled)))
}

type ImageLoaderFunc func(ref *things.ImageRef) unsafe.Pointer

func (sp *serverSpells) Read(f *binfile.MemFile, loadImage ImageLoaderFunc, dump bool) error {
	const yamlFile = "spells.yml"
	spells, err := things.ReadSpellsYAML(datapath.Data(yamlFile))
	resolveSound := sound.ByName
	if os.IsNotExist(err) {
		// no new file - read bag instead
		resolveSound = sound.ByLegacyName_40AF50
		rd := things.NewReader(f)
		spells, err = rd.ReadSpellsSect()
		if n := rd.Buffered(); n != 0 {
			f.Seek(-int64(n), io.SeekCurrent)
		}
		if err != nil {
			return err
		}
	} else if err == nil {
		// ok, need to skip bag section
		rd := things.NewReader(f)
		err = rd.SkipSpellsSect()
		if n := rd.Buffered(); n != 0 {
			f.Seek(-int64(n), io.SeekCurrent)
		}
		if err != nil {
			return err
		}
	} else {
		return err
	}
	if dump {
		// generate default configs for OpenNox spell extensions
		for i := range spells {
			spl := &spells[i]
			switch spl.ID {
			case "SPELL_MAGIC_MISSILE":
				if spl.Missiles == nil {
					spl.Missiles = new(things.MissilesSpellConf)
					spl.Missiles.SetDefaults()
				}
			}
		}
		if err := things.WriteSpellsYAML(yamlFile, spells); err != nil {
			return err
		}
	}
	for _, spl := range spells {
		if err := sp.createSpellFrom(&spl, loadImage, resolveSound); err != nil {
			return err
		}
	}
	return nil
}

func (sp *serverSpells) createSpellFrom(def *things.Spell, loadImage ImageLoaderFunc, resolveSound func(string) sound.ID) error {
	ind := spell.ParseID(def.ID)
	if ind <= 0 {
		return fmt.Errorf("unsupported spell: %q", def.ID)
	}
	spl := &SpellDef{
		Def:       *def,
		ID:        ind,
		Effect:    ind,
		Enabled:   true,
		Valid:     true,
		CastSound: resolveSound(def.CastSound),
		OnSound:   resolveSound(def.OnSound),
		OffSound:  resolveSound(def.OffSound),
	}
	sp.localizeSpell(spl)
	if def.Effect != "" {
		if eff := spell.ParseID(def.Effect); eff > 0 {
			spl.Effect = eff
		}
	}
	if sp.byID == nil {
		sp.byID = make(map[spell.ID]*SpellDef)
	}
	sp.byID[ind] = spl
	// GAME.EXE 00424588 writes the spell ID even when the path ends at the root.
	node := sp.PhonemeTree()
	for _, phoneme := range def.Phonemes {
		child := node.Children[phoneme]
		if child == nil {
			child, _ = alloc.New(PhonemeLeaf{})
			node.Children[phoneme] = child
		}
		node = child
	}
	node.SpellID = int32(ind)
	// 004247C4 copies the gestures to the spell row, then 004247E3 writes the terminator.
	spl.Def.Phonemes = make([]spell.Phoneme, len(def.Phonemes)+1)
	end := copy(spl.Def.Phonemes, def.Phonemes)
	spl.Def.Phonemes[end] = spell.PhonEnd
	if loadImage != nil {
		spl.Icon = loadImage(spl.Def.Icon)
		spl.IconEnabled = loadImage(spl.Def.IconEnabled)
	}
	return nil
}

func (sp *serverSpells) localizeSpell(spl *SpellDef) {
	sm := sp.s.Strings()
	spl.Title = sm.GetStringInFile(spl.Def.Title, "speltree.c")
	spl.Desc = sm.GetStringInFile(spl.Def.Desc, "speltree.c")
}

func (sp *serverSpells) RefreshLocalizedText() {
	for _, spl := range sp.byID {
		sp.localizeSpell(spl)
	}
}

// FindSpellProjectileTarget_540610 follows the cursor and area search in GAME.EXE 00540610.
// The cursor gate checks includeSource against both 0 and 1. The area scan accepts any nonzero value.
func (s *Server) FindSpellProjectileTarget_540610(aimPos *types.Pointf, source Obj, spellFlags things.SpellFlags, radius float32, includeSource int, cursorOwner *Object) *Object {
	sourceObject := ToObject(source)
	if cursorOwner != nil && cursorOwner.Class().Has(object.ClassPlayer) && spellFlags.Has(things.SpellOffensive) {
		if cursorTarget := cursorOwner.UpdateDataPlayer().CursorTarget; cursorTarget != nil {
			if s.IsEnemyTo(cursorOwner, cursorTarget) && ((includeSource == 1) || (includeSource == 0) && sourceObject != cursorTarget) {
				return cursorTarget
			}
		}
	}
	var center types.Pointf
	if aimPos == nil {
		if sourceObject == nil {
			return nil
		}
		center = sourceObject.Pos()
	} else if sourceObject != nil {
		sourcePos := sourceObject.Pos()
		if s.MapTraceRay(sourcePos, *aimPos, MapTraceIncludeDoors|MapTraceIgnoreWindows) {
			center = *aimPos
		} else {
			center = sourcePos
		}
	} else {
		center = *aimPos
	}
	radiusSquared := radius * radius
	sourceOwner := sourceObject.FindOwnerChainPlayer()
	searchBounds := types.Rectf{
		Min: center.Sub(types.Ptf(radius, radius)),
		Max: center.Add(types.Ptf(radius, radius)),
	}
	var (
		nearestDistanceSquared float32 = 1e+08
		nearestTarget          *Object
	)
	s.Map.EachObjInRect(searchBounds, func(candidate *Object) bool {
		if !(includeSource != 0 || sourceObject != candidate) {
			return true
		}
		if !candidate.Class().HasAny(object.MaskTargets) {
			return true
		}
		if candidate.Class().Has(object.ClassMonster) && (candidate.SubClass()&0x8000 != 0) {
			return true
		}
		if candidate.Class().Has(object.ClassPlayer) && candidate.ControllingPlayer().StatusFlags&0x1 != 0 {
			return true
		}
		if candidate.Flags().HasAny(object.FlagDestroyed | object.FlagDead) {
			return true
		}
		if candidate.Class().Has(object.ClassMonster) && (candidate.SubClass()&0x4000 != 0) {
			return true
		}
		candidate.FindOwnerChainPlayer() // FIXME: result unused!
		if spellFlags.Has(things.SpellOffensive) && !s.IsEnemyTo(sourceObject, candidate) {
			return true
		}
		candidatePos := candidate.Pos()
		dx := center.X - candidatePos.X
		dy := center.Y - candidatePos.Y
		distanceSquared := dy*dy + dx*dx
		if distanceSquared > radiusSquared {
			return true
		}
		if sourceObject != nil && !s.CanInteract(sourceObject, candidate, 0) {
			return true
		}
		if sourceOwner != nil && !s.CanInteract(sourceOwner, candidate, 0) {
			return true
		}
		if distanceSquared < nearestDistanceSquared {
			nearestTarget = candidate
			nearestDistanceSquared = distanceSquared
		}
		return true
	})
	return nearestTarget
}

func SummonAllowedForSpell_57AEE0(spellID spell.ID, owner *Object) bool {
	return spellID < spell.SPELL_SUMMON_BAT || spellID > spell.SPELL_SUMMON_URCHIN_SHAMAN || owner.Nox_xxx_countControlledCreatures_500D10() <= 4
}

func SpellIsSummon(sp spell.ID) bool {
	return sp >= spell.SPELL_SUMMON_BAT && sp <= spell.SPELL_SUMMON_URCHIN_SHAMAN
}
