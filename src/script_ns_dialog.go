package opennox

import (
	"encoding/binary"
	"unicode/utf16"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/noxscript/ns/v4"
	"github.com/opennox/noxscript/ns/v4/audio"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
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

// tellScriptStory_514E90 pops both string slots, looks up the voice sound
// at 0040AF50, and uses the live script caller and trigger for the dialog.
// GAME.EXE PE32 file offset 0x114E90.
func tellScriptStory_514E90(vm noxscript.VM) int {
	script := vm.(*noxScript)
	storySlot := script.PopU32()
	soundSlot := script.PopU32()
	story, present := script.LookupString(storySlot)
	voice := sound.ByLegacyName_40AF50(script.GetString(soundSlot))
	if present {
		script.s.sendScriptStoryDialog_548DE0(script.Caller(), script.Trigger(), voice, strman.ID(story))
	}
	return 0
}

// startScriptObjectDialog_514ED0 removes both operands before resolving the
// player handle, then the NPC handle. GAME.EXE PE32 file offset 0x114ED0.
func startScriptObjectDialog_514ED0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	playerHandle := script.PopI32()
	npcHandle := script.PopI32()
	player := script.ScriptToObject(int(playerHandle))
	npc := script.ScriptToObject(int(npcHandle))
	script.StartNPCDialog_548CD0(player, npc)
	return 0
}

// sendScriptStoryDialog_548DE0 publishes the active dialog before queuing
// D0/03, then freezes the player. GAME.EXE PE32 file offset 0x148DE0.
func (s *Server) sendScriptStoryDialog_548DE0(player, npc *server.Object, voice sound.ID, story strman.ID) {
	if !player.Class().Has(object.ClassPlayer) || !npc.Class().Has(object.ClassMonster) {
		return
	}
	playerUpdate, npcUpdate := player.UpdateDataPlayer(), npc.UpdateDataMonster()
	if playerUpdate == nil || playerUpdate.Player == nil || npcUpdate == nil {
		return
	}
	playerUpdate.DialogWith = npc

	var packet [135]byte
	packet[0] = byte(netmsg.MSG_DIALOG)
	packet[1] = 3
	copy(packet[2:34], story)
	titleWords := utf16.Encode([]rune(s.LocalizedObjectDisplayName_4E39F0(npc)))
	for i, word := range titleWords[:min(len(titleWords), 31)] {
		binary.LittleEndian.PutUint16(packet[34+2*i:], word)
	}
	binary.LittleEndian.PutUint32(packet[98:], uint32(voice))
	portrait := npcUpdate.DialogPortrait()
	if portrait == "" {
		portrait = "ShopKeeperPic"
	}
	copy(packet[102:134], portrait)
	packet[134] = npcUpdate.DialogFlags
	s.QueueUnsequencedImportantPacket_4E5420(playerUpdate.Player.Index(), packet[:], nil, 1)
	legacy.Nox_xxx_unitFreeze_4E79C0(player, 0)
}

func (s noxScriptNS) TellStory(voice audio.Name, story ns.StringID) {
	if story == "" {
		return
	}
	script := s.s.noxScript
	s.s.sendScriptStoryDialog_548DE0(script.Caller(), script.Trigger(), sound.ByName(string(voice)), strman.ID(story))
}

func (s noxScriptNS) TellStoryStr(audio audio.Name, story string) {
	//TODO implement me
	panic("implement me")
}

func (s noxScriptNS) StartDialog(npcRef ns.Obj, playerRef ns.Obj) {
	if npcRef == nil || playerRef == nil {
		return
	}
	s.s.noxScript.StartNPCDialog_548CD0(s.asObj(playerRef), s.asObj(npcRef))
}
