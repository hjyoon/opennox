package opennox

import (
	"github.com/opennox/libs/strman"
	"github.com/opennox/noxscript/ns/v4"
	"github.com/opennox/noxscript/ns/v4/audio"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// configureScriptObjectDialog_514D90 reads the original case-sensitive
// dialog type and forwards both callback DWORDs. The setter at 00548C80
// rejects the sentinel -1. GAME.EXE PE32 file offset 0x114D90.
func configureScriptObjectDialog_514D90(vm noxscript.VM) int {
	script := vm.(*noxScript)
	endCallback := script.PopI32()
	startCallback := script.PopI32()
	dialogTypeSlot := script.PopU32()
	monsterHandle := script.PopI32()
	flags := server.ParseClassicDialogFlags_548F70(script.GetString(dialogTypeSlot))
	if monster := script.ScriptToObject(int(monsterHandle)); monster != nil {
		monster.ScriptSetDialog(flags, int(startCallback), int(endCallback))
	}
	return 0
}

// setScriptShopkeeperText_516BE0 resolves the merchant before reading the
// string slot. The setter at 00548FE0 accepts C strings shorter than the shop
// text field. GAME.EXE PE32 file offset 0x116BE0.
func setScriptShopkeeperText_516BE0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	textSlot := script.PopU32()
	merchant := script.PopObject()
	if merchant == nil {
		return 0
	}
	text, present := script.LookupString(textSlot)
	if present && len(text) < len(server.ShopkeeperInitData{}.ShopText) {
		merchant.SetShopText(strman.ID(text))
	}
	return 0
}

func (s noxScriptNS) SetShopkeeperText(obj ns.Obj, text ns.StringID) {
	if obj == nil {
		return
	}
	obj.SetShopText(text)
}

func (s noxScriptNS) SetShopkeeperTextStr(obj ns.Obj, text string) {
	//TODO implement me
	panic("implement me")
}

func (s noxScriptNS) TellStory(aud audio.Name, story ns.StringID) {
	caller := s.s.noxScript.Caller()
	trigger := s.s.noxScript.Trigger()
	snd := sound.ByName(string(aud))
	nox_xxx_startShopDialog_548DE0(caller, trigger, snd, strman.ID(story))
}

func (s noxScriptNS) TellStoryStr(audio audio.Name, story string) {
	//TODO implement me
	panic("implement me")
}

func (s noxScriptNS) StartDialog(cobj ns.Obj, cother ns.Obj) {
	if cobj == nil || cother == nil {
		return
	}
	obj := s.asObj(cobj)
	other := s.asObj(cother)
	nox_xxx_script_forcedialog_548CD0(other, obj)
}
