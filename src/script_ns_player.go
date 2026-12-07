package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/v4"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

func (s noxScriptNS) toPlayer(pl *server.Player) ns.Player {
	if pl == nil {
		return nil
	}
	return nsPlayer{s.s, pl}
}

func (s noxScriptNS) asPlayer(pl ns.Player) *server.Player {
	if pl == nil {
		return nil
	}
	p, _ := pl.(nsPlayer)
	return p.p
}

func (s noxScriptNS) GetHost() ns.Obj {
	u := s.s.Players.HostUnit()
	return s.toObj(u)
}

func (s noxScriptNS) HostPlayer() ns.Player {
	pl := s.s.Players.Host()
	return s.toPlayer(pl)
}

func (s noxScriptNS) Players() []ns.Player {
	list := s.s.Players.List()
	out := make([]ns.Player, 0, len(list))
	for _, p := range list {
		out = append(out, s.toPlayer(p))
	}
	return out
}

func (s noxScriptNS) GetCharacterData(field int) int {
	profile := legacy.ClientHostProfile_431770()
	if field == 5 {
		return bool2int(profile.IsFemale())
	}
	return int(readCharacterProfileWord_513FB2(profile, field))
}

// readScriptCharacterData_513FA0 reads the selected field of the profile
// returned by 00431770. GAME.EXE PE32 file offset 0x113FA0.
func readScriptCharacterData_513FA0(vm noxscript.VM) int {
	field := int(vm.PopI32())
	profile := legacy.ClientHostProfile_431770()
	vm.PushU32(readCharacterProfileWord_513FB2(profile, field))
	return 0
}

// readCharacterProfileWord_513FB2 selects one of the four DWORDs or two
// zero-extended bytes at packed PlayerInfo offsets +0x32 through +0x43.
func readCharacterProfileWord_513FB2(profile *server.PlayerInfo, field int) uint32 {
	switch field {
	case 0:
		return profile.SpeedStat()
	case 1:
		return profile.Strength()
	case 2:
		return profile.MaxMana()
	case 3:
		return profile.MaxHealth()
	case 4:
		return uint32(profile.PlayerClass())
	case 5:
		return uint32(profile.FemaleFlag())
	default:
		return 0
	}
}

func (s noxScriptNS) Print(message ns.StringID) {
	c := s.GetCaller()
	if c == nil {
		return
	}
	obj := server.ToObject(c.(server.Obj))
	if !c.Class().Has(object.ClassPlayer) {
		return
	}
	str := s.s.Strings().GetStringInFile(strman.ID(message), "CScrFunc.c")
	legacy.Nox_xxx_netSendLineMessage_4D9EB0(obj, str)
}

func (s noxScriptNS) PrintToAll(message ns.StringID) {
	str := s.s.Strings().GetStringInFile(strman.ID(message), "CScrFunc.c")
	legacy.PrintToPlayers(str)
}

func (s noxScriptNS) PrintStr(message string) {
	c := s.GetCaller()
	if c == nil {
		return
	}
	pl := c.Player()
	if pl == nil {
		return
	}
	pl.PrintStr(message)
}

func (s noxScriptNS) PrintStrToAll(message string) {
	legacy.PrintToPlayers(message)
}

func (s noxScriptNS) UnBlind() {
	legacy.SetWorldDrawSuppressed_85B7C4(0)
	noxClient.r.FadeOutScreen(25, false, nil)
}

func (s noxScriptNS) Blind() {
	noxClient.r.FadeInScreen(25, false, suppressWorldDrawAfterFade_44E000)
}

func (s noxScriptNS) WideScreen(enable bool) {
	s.s.CinemaPlayers(enable)
}

func (s noxScriptNS) IsTalking() bool {
	return legacy.NoxScriptIsTalkingNative5166A0(s.s.S())
}

func (s noxScriptNS) IsTrading() bool {
	return legacy.NoxScriptPlayerIsTradingNative5166E0(s.s.S())
}

func (s noxScriptNS) SetHalberd(upgrade ns.HalberdLevel) {
	s.s.replaceHostHalberd(s.s.Players.HostUnit(), int(upgrade))
}

// replaceScriptHostHalberd_516890 reads the active host slot and its unit
// (PE32 player +0x808) before popping the upgrade. PE32 file offset 0x116890.
func replaceScriptHostHalberd_516890(vm noxscript.VM) int {
	script := vm.(*noxScript)
	var holder *server.Object
	if host := script.s.Players.ByInd(server.HostPlayerIndex); host != nil {
		holder = host.PlayerUnit
	}
	level := int(script.PopI32())
	script.s.replaceHostHalberd(holder, level)
	return 0
}

func (s *Server) replaceHostHalberd(holder *server.Object, level int) {
	server.ScriptSetHalberd516890(holder, level, server.ScriptSetHalberdRuntime516890{
		DelayedDelete: s.DelayedDelete,
		Respawn: func(owner *server.Object, typeID string) *server.Object {
			return legacy.CreatePlayerInventoryItem_4EF750(owner, typeID, nil, 1, 1)
		},
		TryEquip: func(owner, item *server.Object) {
			legacy.Nox_xxx_playerTryEquip_4F2F70(owner, item)
		},
	})
}

func (s noxScriptNS) ImmediateBlind() {
	noxClient.showBlackScreen_44E0B0(true)
}

func (s noxScriptNS) EndGame(class player.Class) {
	endCampaign_578C90(int32(class))
}

func (s noxScriptNS) StartupScreen(which int) {
	legacy.PrepareScriptStartupScreen_516600()
	queueScriptChapterFade_5165D0(uint32(which))
}

func (s noxScriptNS) DeathScreen(which int) {
	*memmap.PtrUint32(0x5D4594, legacy.ChapterEndTransitionFlagOffset_81B124) = 0
	queueScriptChapterFade_5165D0(uint32(which))
}

func (s noxScriptNS) OnPlayerJoin(fnc ns.PlayerJoinFunc) {
	s.s.OnPlayerJoin(func(p *server.Player) bool {
		return fnc(s.toPlayer(p))
	})
}

func (s noxScriptNS) OnPlayerLeave(fnc ns.PlayerLeaveFunc) {
	s.s.OnPlayerLeave(func(p *server.Player) {
		fnc(s.toPlayer(p))
	})
}

func (s noxScriptNS) OnPlayerDeath(fnc ns.PlayerDeathFunc) {
	s.s.OnPlayerDeath(func(p *server.Player, killer *server.Object) {
		fnc(s.toPlayer(p), s.toObj(killer))
	})
}

type nsPlayer struct {
	s *Server
	p *Player
}

func (p nsPlayer) CameraTarget() ns.Obj {
	return p.s.noxScriptP().toObj(p.p.CameraTarget())
}

func (p nsPlayer) SetCameraTarget(obj ns.Obj) {
	p.p.CameraFollow(p.s.noxScriptP().asObj(obj))
}

func (p nsPlayer) Name() string {
	return p.p.Name()
}

func (p nsPlayer) Pos() types.Pointf {
	return p.p.Pos()
}

func (p nsPlayer) CursorPos() types.Pointf {
	return p.p.CursorPos()
}

func (p nsPlayer) Unit() ns.Obj {
	u := p.p.PlayerUnit
	if u == nil {
		return nil
	}
	return p.s.noxScriptP().toObj(u)
}

func (p nsPlayer) Team() ns.Team {
	// TODO: any other way?
	u := p.Unit()
	if u == nil {
		return nil
	}
	return u.Team()
}

func (p nsPlayer) HasTeam(t ns.Team) bool {
	// TODO: any other way?
	u := p.Unit()
	if u == nil {
		return false
	}
	return u.HasTeam(t)
}

func (p nsPlayer) GetScore() int {
	return int(p.p.Score)
}

func (p nsPlayer) ChangeScore(score int) {
	u := p.p.PlayerUnit
	if u == nil {
		return
	}
	p.p.Score += int32(score)
	if tm := u.Team(); tm != nil {
		p.s.SetTeamScore_419090(tm, score+int(tm.Score))
	}
	p.s.ReportPlayerScore_4D8EF0(u)
}

func (p nsPlayer) Print(message ns.StringID) {
	u := p.p.PlayerUnit
	if u == nil {
		return
	}
	str := p.s.Strings().GetStringInFile(strman.ID(message), "CScrFunc.c")
	legacy.Nox_xxx_netSendLineMessage_4D9EB0(u, str)
}

func (p nsPlayer) PrintStr(message string) {
	u := p.p.PlayerUnit
	if u == nil {
		return
	}
	legacy.Nox_xxx_netSendLineMessage_4D9EB0(u, message)
}

func (p nsPlayer) Blind(blind bool) {
	p.s.PlayerBlind(p.p, blind)
}
