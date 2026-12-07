package server

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/noxscript/ns/v4"
)

// StartNPCDialog_548CD0 invokes the NPC's configured start callback with
// the player as caller and the NPC as trigger. GAME.EXE PE32 offset 0x148CD0.
func (s *NoxScriptVM) StartNPCDialog_548CD0(player, npc *Object) {
	if !player.Class().Has(object.ClassPlayer) || !npc.Class().Has(object.ClassMonster) ||
		player.Flags().HasAny(object.FlagDestroyed|object.FlagDead) ||
		npc.XStatusFlags&objectXStatusScriptDialog_548CC0 == 0 {
		return
	}
	update := npc.UpdateDataMonster()
	if update == nil || update.DialogStartFunc == -1 || update.DialogEndFunc == -1 {
		return
	}
	if err := s.CallByIndex(int(update.DialogStartFunc), player, npc); err != nil {
		ScriptLog.Println(err)
	}
}

func (s NoxScriptNS) SetDialog(cobj ns.Obj, typ ns.DialogType, start, end ns.Func) {
	if cobj == nil {
		return
	}
	flags := ParseDialogFlags(string(typ))
	starti := s.s.NoxScriptVM.AsFuncIndex("DialogStart", start)
	endi := s.s.NoxScriptVM.AsFuncIndex("DialogEnd", end)
	nsToObj(cobj).ScriptSetDialog(flags, starti, endi)
}

func (s NoxScriptNS) CancelDialog(cobj ns.Obj) {
	if cobj == nil {
		return
	}
	nsToObj(cobj).ScriptCancelDialog()
}

func (s NoxScriptNS) StoryPic(cobj ns.Obj, name string) {
	if cobj == nil {
		return
	}
	nsToObj(cobj).SetDialogPortrait(name)
}

func (s NoxScriptNS) GetAnswer(cobj ns.Obj) ns.DialogAnswer {
	if cobj == nil {
		return 0
	}
	return ns.DialogAnswer(nsToObj(cobj).ScriptDialogResult())
}
