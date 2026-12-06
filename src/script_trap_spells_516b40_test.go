package opennox

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicTrapSpellsReplacesFirstGlyphAndPreservesSlots(t *testing.T) {
	fixture := newClassicScriptOwnershipFixtureWithSpareObjects(t, 4)
	engine := fixture.engine
	engine.FreeObjectTypes()
	t.Cleanup(engine.FreeObjectTypes)
	if err := engine.Types.ReadObjectType(&things.Thing{Name: "Glyph", OnInit: &things.ProcFunc{Name: "GlyphInit"}}); err != nil {
		t.Fatal(err)
	}
	bomber := fixture.objects["parent_b"]
	bomber.ObjClass, bomber.ObjSubClass = object.ClassMonster, object.SubClass(object.MonsterBomber)
	bomber.WorldPosition = types.Ptf(1210.5, 1280.75)
	glyphType := engine.Types.ByID("Glyph")
	oldGlyph := engine.Objs.NewObject(glyphType)
	laterGlyph := engine.Objs.NewObject(glyphType)
	carriedItem := engine.Objs.NewObject(&server.ObjectType{})
	if oldGlyph == nil || laterGlyph == nil || carriedItem == nil {
		t.Fatal("allocate original inventory")
	}
	for _, item := range []*server.Object{laterGlyph, oldGlyph, carriedItem} {
		legacy.PutInventoryItem_4F3070(bomber, item, 1)
	}
	template := (*server.GlyphInitData)(glyphType.InitData)
	template.Spells, template.SpellsCnt = [5]uint32{17, 18, 19, 20, 21}, 0xaabbcc05
	template.SpellArg = server.SpellAcceptArg{Obj: carriedItem, Pos: types.Ptf(404, 505)}

	program := classicBuiltinTestProgramWithStrings("TrapProbe", []string{"SPELL_ANCHOR", "", "SPELL_BURN"}, asm.BuiltinTrapSpells, 0, 62, 0, 1, 2)
	vm := &engine.Server.NoxScriptVM
	if err := vm.ReadScript(bytes.NewReader(program)); err != nil {
		t.Fatal(err)
	}
	if err := vm.CallByIndex(0, nil, nil); err != nil {
		t.Fatal(err)
	}
	if depth := vm.OperandStackDepth(); depth != 0 {
		t.Errorf("TrapSpells left %d stack words", depth)
	}
	if engine.Objs.PendingDeletionList != oldGlyph || !oldGlyph.Flags().Has(object.FlagDestroyed) || oldGlyph.InvHolder != nil {
		t.Errorf("first Glyph was not detached and marked for deletion")
	}
	newGlyph := bomber.FirstItem()
	if newGlyph == nil || newGlyph == oldGlyph || newGlyph == laterGlyph || newGlyph == carriedItem || newGlyph.TypeInd != oldGlyph.TypeInd || newGlyph.InvHolder != bomber {
		t.Fatalf("replacement Glyph was not placed in the bomber inventory: %p", newGlyph)
	}
	if newGlyph.NextItem() != carriedItem || carriedItem.NextItem() != laterGlyph || laterGlyph.NextItem() != nil {
		t.Errorf("replacement changed the other inventory entries")
	}
	want := server.GlyphInitData{
		Spells:    [5]uint32{uint32(spell.SPELL_ANCHOR), 0, uint32(spell.SPELL_BURN), 20, 21},
		SpellsCnt: 0xaabbcc02,
		SpellArg:  server.SpellAcceptArg{Pos: bomber.WorldPosition},
	}
	if got := *newGlyph.InitDataGlyph(); got != want {
		t.Errorf("new Glyph data = %+v, want %+v", got, want)
	}
}
