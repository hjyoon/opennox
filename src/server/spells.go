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
	Obj *Object
	Pos types.Pointf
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
	Ind int32
	Pho [spell.PhonMax]*PhonemeLeaf
}

func (p *PhonemeLeaf) C() unsafe.Pointer {
	return unsafe.Pointer(p)
}

func (p *PhonemeLeaf) Next(ph spell.Phoneme) *PhonemeLeaf { // nox_xxx_updateSpellRelated_424830
	if p == nil || !ph.Valid() {
		return nil
	}
	return p.Pho[ph]
}

// MagicEntityClass is the native-width representation of the spell-gesture
// queue record used by GAME.EXE 004FCAC0..004FE680. Spell IDs remain exact
// dwords while every process-local reference expands with the host pointer
// width. The original PE32 record is 60 bytes; its native 64-bit form is 80.
type MagicEntityClass struct {
	Field0           uint32            // PE32 offset 0
	Caster           *Object           // PE32 offset 4
	SpellIDs         [5]int32          // PE32 offset 8
	SpellIndex       uint8             // PE32 offset 28
	GlyphMode        uint8             // PE32 offset 29
	Field30          uint16            // PE32 offset 30
	PhonemeNode      *PhonemeLeaf      // PE32 offset 32
	PhonemeIndex     uint8             // PE32 offset 36
	Field37          uint8             // PE32 offset 37
	Field38          uint16            // PE32 offset 38
	NextGestureFrame uint32            // PE32 offset 40
	GestureDelay     uint32            // PE32 offset 44
	TargetMode       uint32            // PE32 offset 48
	Next             *MagicEntityClass // PE32 offset 52
	Prev             *MagicEntityClass // PE32 offset 56
}

const magicEntityClassNativeSize = 60 + 5*(unsafe.Sizeof(uintptr(0))-4)

var _ = [1]struct{}{}[magicEntityClassNativeSize-unsafe.Sizeof(MagicEntityClass{})]
var _ = [1]struct{}{}[unsafe.Sizeof(MagicEntityClass{})-magicEntityClassNativeSize]

type serverSpells struct {
	s        *Server
	byID     map[spell.ID]*SpellDef
	tree     *PhonemeLeaf
	Dur      SpellsDuration
	AllowAll bool // a cheat to allow all spells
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
	if sp.tree == nil {
		sp.tree, _ = alloc.New(PhonemeLeaf{})
	}
	return sp.tree
}

func (sp *serverSpells) ManaCost(id spell.ID, costType int) int {
	if !id.Valid() {
		return 0
	}
	if costType == 2 {
		switch id {
		case spell.SPELL_LIGHTNING:
			return int(sp.s.Balance.Float("EnergyBoltTrapCost"))
		case spell.SPELL_CHAIN_LIGHTNING:
			return int(sp.s.Balance.Float("LightningTrapCost"))
		case spell.SPELL_MANA_BOMB:
			return int(sp.s.Balance.Float("ManaBombTrapCost"))
		}
	}
	spl := sp.s.Spells.DefByInd(id)
	return spl.Def.ManaCost
}

func (sp *serverSpells) Phoneme(ind spell.ID, ind2 int) spell.Phoneme {
	spl := sp.DefByInd(ind)
	if spl == nil {
		return 0
	}
	list := spl.Def.Phonemes
	if ind2 < 0 || ind2 >= len(list) {
		return 0
	}
	return list[ind2]
}

func (sp *serverSpells) CanUseInTraps(ind spell.ID) bool {
	spl := sp.DefByInd(ind)
	if sp == nil {
		return false
	}
	if noxflags.HasGame(noxflags.GameModeQuest) && ind == spell.SPELL_BLINK {
		return false
	}
	return !spl.Def.Flags.Has(things.SpellNoTrap)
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
	multiplier := float32(sp.s.Balance.Float("QuestSpellWorthMultiplier"))
	scaled := experienceMul53TowardZero(float64(base), float64(multiplier))
	return int(netFXTruncateSignedDWORD419A70(experienceSpill32TowardZero(scaled)))
}

type ImageLoaderFunc func(ref *things.ImageRef) unsafe.Pointer

func (sp *serverSpells) Read(f *binfile.MemFile, loadImage ImageLoaderFunc, dump bool) error {
	const yamlFile = "spells.yml"
	spells, err := things.ReadSpellsYAML(datapath.Data(yamlFile))
	if os.IsNotExist(err) {
		// no new file - read bag instead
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
		if err := sp.createSpellFrom(&spl, loadImage); err != nil {
			return err
		}
	}
	return nil
}

func (sp *serverSpells) createSpellFrom(def *things.Spell, loadImage ImageLoaderFunc) error {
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
		CastSound: sound.ByName(def.CastSound),
		OnSound:   sound.ByName(def.OnSound),
		OffSound:  sound.ByName(def.OffSound),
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
	if len(spl.Def.Phonemes) != 0 {
		leaf := sp.PhonemeTree()
		for _, ph := range spl.Def.Phonemes {
			next := leaf.Pho[ph]
			if next == nil {
				next, _ = alloc.New(PhonemeLeaf{})
				leaf.Pho[ph] = next
			}
			leaf = next
		}
		leaf.Ind = int32(ind)
		spl.Def.Phonemes = append(spl.Def.Phonemes, spell.PhonEnd)
	}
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

func (s *Server) Nox_xxx_spellFlySearchTarget(pos *types.Pointf, mslo Obj, sflags things.SpellFlags, dist float32, a5 int, self *Object) *Object {
	msl := ToObject(mslo)
	if self != nil && self.Class().Has(object.ClassPlayer) && sflags.Has(things.SpellOffensive) {
		if curTarg := self.UpdateDataPlayer().CursorTarget; curTarg != nil {
			if s.IsEnemyTo(self, curTarg) && ((a5 == 1) || (a5 == 0) && msl != curTarg) {
				return curTarg
			}
		}
	}
	var center types.Pointf
	if pos == nil {
		if msl == nil {
			return nil
		}
		center = msl.Pos()
	} else if msl != nil {
		pos1 := msl.Pos()
		if s.MapTraceRay(pos1, *pos, MapTraceFlag1|MapTraceFlag3) {
			center = *pos
		} else {
			center = pos1
		}
	} else {
		center = *pos
	}
	dist2 := dist * dist
	owner := msl.FindOwnerChainPlayer()
	rect := types.Rectf{
		Min: center.Sub(types.Ptf(dist, dist)),
		Max: center.Add(types.Ptf(dist, dist)),
	}
	var (
		minDist float32 = 1e+08
		found   *Object
	)
	s.Map.EachObjInRect(rect, func(it *Object) bool {
		if !(a5 != 0 || msl != it) {
			return true
		}
		if !it.Class().HasAny(object.MaskTargets) {
			return true
		}
		if it.Class().Has(object.ClassMonster) && (it.SubClass()&0x8000 != 0) {
			return true
		}
		if it.Class().Has(object.ClassPlayer) && it.ControllingPlayer().StatusFlags&0x1 != 0 {
			return true
		}
		if it.Flags().HasAny(object.FlagDestroyed | object.FlagDead) {
			return true
		}
		if it.Class().Has(object.ClassMonster) && (it.SubClass()&0x4000 != 0) {
			return true
		}
		it.FindOwnerChainPlayer() // FIXME: result unused!
		if sflags.Has(things.SpellOffensive) && !s.IsEnemyTo(msl, it) {
			return true
		}
		opos := it.Pos()
		dx := center.X - opos.X
		dy := center.Y - opos.Y
		odist := dy*dy + dx*dx
		if odist > dist2 {
			return true
		}
		if msl != nil && !s.CanInteract(msl, it, 0) {
			return true
		}
		if owner != nil && !s.CanInteract(owner, it, 0) {
			return true
		}
		if odist < minDist {
			found = it
			minDist = odist
		}
		return true
	})
	return found
}

func Sub_57AEE0(sp spell.ID, u *Object) bool {
	return sp < spell.SPELL_SUMMON_BAT || sp > spell.SPELL_SUMMON_URCHIN_SHAMAN || u.Nox_xxx_countControlledCreatures_500D10() <= 4
}

func SpellIsSummon(sp spell.ID) bool {
	return sp >= spell.SPELL_SUMMON_BAT && sp <= spell.SPELL_SUMMON_URCHIN_SHAMAN
}
