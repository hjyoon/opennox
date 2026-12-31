package opennox

import (
	"context"
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func init() {
	noxCmdCheat.Register(&console.Command{
		Token:  "health",
		HelpID: "cheathealthhelp",
		Help:   "sets health for the player",
		Flags:  console.Server | console.Cheat,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			return noxCmdSetPlayerUnitParam(c, tokens, "health", func(u *server.Object, v int) {
				asObjectS(u).SetMaxHealth(v)
			}, func(u *server.Object) {
				legacy.Nox_xxx_unitHPsetOnMax_4EE6F0(u)
			})
		},
	})
	noxCmdCheat.Register(&console.Command{
		Token:  "mana",
		HelpID: "cheatmanahelp",
		Help:   "sets mana for the player",
		Flags:  console.Server | console.Cheat,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			return noxCmdSetPlayerUnitParam(c, tokens, "mana", func(u *server.Object, v int) {
				asObjectS(u).SetMaxMana(v)
			}, func(u *server.Object) {
				legacy.Nox_xxx_playerManaAdd_4EEB80(u, 2000)
			})
		},
	})
	noxCmdCheat.Register(&console.Command{
		Token:  "equip.all",
		HelpID: "cheatequipall",
		Help:   "allows to equip all items by all classes",
		Flags:  console.Server | console.Cheat,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			return noxCmdSetBool(c, tokens, func(allow bool) {
				legacy.CheatEquipAll(allow)
				cheatAllowAll = allow
				if allow {
					c.Print(console.ColorLightYellow, "all players are allowed to equip all items")
				} else {
					c.Print(console.ColorLightYellow, "equip restrictions with work as usual")
				}
			})
		},
	})
	noxCmdCheat.Register(&console.Command{
		Token:  "charm.all",
		HelpID: "cheatcharmall",
		Help:   "allows to charm all creatures",
		Flags:  console.Server | console.Cheat,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			return noxCmdSetBool(c, tokens, func(allow bool) {
				if allow {
					c.Print(console.ColorLightYellow, "players can charm any creature")
				} else {
					c.Print(console.ColorLightYellow, "charming will work as it should")
				}
			})
		},
	})
	noxCmdCheat.Register(&console.Command{
		Token:  "summon.nolimit",
		HelpID: "cheatsummonnolimit",
		Help:   "allows to summon any number of creatures (UNSTABLE)",
		Flags:  console.Server | console.Cheat,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			return noxCmdSetBool(c, tokens, func(allow bool) {
				cheatSummonNoLimit = allow
				if allow {
					c.Print(console.ColorLightYellow, "players can summon any number of creatures")
					c.Print(console.ColorLightRed, "the game may be unstable with this enabled")
				} else {
					c.Print(console.ColorLightYellow, "summoning will work as it should")
				}
			})
		},
	})
	noxCmdCheat.Register(&console.Command{
		Token:  "gold",
		HelpID: "cheatgoldhelp",
		Flags:  console.Server | console.Cheat,
		Func:   consoleCheatGold_442070,
	})
	noxCmdCheat.Register(&console.Command{
		Token:  "god",
		HelpID: "setgodhelp",
		Flags:  console.Server | console.Cheat,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			return noxCmdSetBool(c, tokens, func(enable bool) {
				serverCheatInvincible(enable)
				if enable {
					str := strMan.GetStringInFile("godset", "parsecmd.c")
					c.Print(console.ColorLightYellow, str)
				} else {
					str := strMan.GetStringInFile("godunset", "parsecmd.c")
					c.Print(console.ColorLightYellow, str)
				}
			})
		},
	})
	noxCmdCheat.Register(&console.Command{
		Token:  "sage",
		HelpID: "setsagehelp",
		Flags:  console.Server | console.Cheat,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			return noxCmdSetBool(c, tokens, func(enable bool) {
				serverCheatSage(enable, 0)
				if enable {
					str := strMan.GetStringInFile("sageset", "parsecmd.c")
					c.Print(console.ColorLightYellow, str)
				} else {
					str := strMan.GetStringInFile("sageunset", "parsecmd.c")
					c.Print(console.ColorLightYellow, str)
				}
			})
		},
	})
	noxCmdCheat.Register(&console.Command{
		Token:  "spells",
		HelpID: "cheatspellshelp",
		Flags:  console.Server | console.Cheat,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			if len(tokens) == 1 {
				if level, ok := consolePlayerNumber(tokens[0]); ok {
					consoleSetSpellLevels_441FC0(level)
					return true
				}
			}
			all := false
			spl := spell.SPELL_INVALID
			if len(tokens) > 0 {
				if tokens[0] == "all" {
					all = true
					tokens = tokens[1:]
				} else if sp := spell.ParseID(tokens[0]); sp != spell.SPELL_INVALID {
					spl = sp
					tokens = tokens[1:]
				} else if sp = spell.ParseID("SPELL_" + tokens[0]); sp != spell.SPELL_INVALID {
					spl = sp
					tokens = tokens[1:]
				}
			}
			lvl := 0
			if len(tokens) == 0 {
				lvl = 1 // compatibility
			}
			if len(tokens) > 0 {
				if v, err := strconv.Atoi(tokens[0]); err == nil && v > 0 {
					lvl = v
					tokens = tokens[1:]
				}
			}
			return noxCmdSetBool(c, tokens, func(enable bool) {
				if spl != spell.SPELL_INVALID {
					if !enable {
						lvl = 0
					}
					serverCheatSpell(spl, lvl)
				} else if all {
					serverCheatAllSpells(enable, lvl)
				} else {
					serverCheatSpells(enable, lvl)
				}
				if enable {
					str := strMan.GetStringInFile("sageset", "parsecmd.c")
					c.Print(console.ColorLightYellow, str)
				} else {
					str := strMan.GetStringInFile("sageunset", "parsecmd.c")
					c.Print(console.ColorLightYellow, str)
				}
			})
		},
	})
	noxCmdCheat.Register(&console.Command{
		Token:  "scrolls",
		HelpID: "setsagehelp",
		Flags:  console.Server | console.Cheat,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			return noxCmdSetBool(c, tokens, func(enable bool) {
				serverCheatScrolls(enable)
				if enable {
					str := strMan.GetStringInFile("sageset", "parsecmd.c")
					c.Print(console.ColorLightYellow, str)
				} else {
					str := strMan.GetStringInFile("sageunset", "parsecmd.c")
					c.Print(console.ColorLightYellow, str)
				}
			})
		},
	})
	noxCmdCheat.Register(&console.Command{
		Token:  "goto",
		HelpID: "cheatgotohelp",
		Help:   "teleports player to a given location",
		Flags:  console.Server | console.Cheat,
		Func:   consoleCheatGoto_441D80,
	})
	noxCmdCheat.Register(&console.Command{
		Token:  "spawn",
		HelpID: "spawnhelp",
		Help:   "spawns an item or creature with a given name",
		Flags:  console.Server | console.Cheat,
		Func:   noxCheatSpawn,
	})

	// legacy cheats from set and unset categories
	noxCmdSet.Register(&console.Command{
		Token:  "god",
		HelpID: "setgodhelp",
		Flags:  console.Server | console.Cheat,
		Func:   consoleSetGodMode_442410,
	})
	noxCmdUnSet.Register(&console.Command{
		Token:  "god",
		HelpID: "unsetgodhelp",
		Flags:  console.Server,
		Func:   noxCheatUnsetGod,
	})
	noxCmdSet.Register(&console.Command{
		Token:  "sage",
		HelpID: "setsagehelp",
		Flags:  console.Server | console.Cheat,
		Func:   consoleSetSageMode_442480,
	})
	noxCmdUnSet.Register(&console.Command{
		Token:  "sage",
		HelpID: "unsetsagehelp",
		Flags:  console.Server,
		Func:   noxCheatUnsetSage4EF4F0,
	})

	noxConsole.Register(&console.Command{
		Token:  "tp",
		HelpID: "cheattphelp",
		Help:   "teleports another player to you",
		Flags:  console.Server | console.Cheat,
		Func:   noxCheatTp,
	})
	noxConsole.Register(&console.Command{
		Token:  "tpto",
		HelpID: "cheattptohelp",
		Help:   "teleports you to another player",
		Flags:  console.Server | console.Cheat,
		Func:   noxCheatTpTo,
	})
	noxConsole.Register(&console.Command{
		Token:  "unstuck",
		HelpID: "cheatunstuckhelp",
		Help:   "unstuck all players",
		Flags:  console.Server | console.Cheat,
		Func:   noxCheatUnstuck,
	})
}

// The original decimal arguments use a 32-bit Windows long. Keep the
// signed saturation on overflow and report malformed input separately.
func consolePlayerNumber(input string) (int, bool) {
	value, err := strconv.ParseInt(input, 10, 32)
	if errors.Is(err, strconv.ErrRange) {
		// ParseInt can report overflow before it encounters a trailing typo.
		if input[0] == '+' || input[0] == '-' {
			input = input[1:]
		}
		return int(value), strings.TrimLeft(input, "0123456789") == ""
	}
	return int(value), err == nil
}

func consoleForEachPlayerUnit(apply func(*server.Object)) {
	for p := noxServer.Players.First(); p != nil; p = noxServer.Players.Next(p) {
		if p.PlayerUnit != nil {
			apply(p.PlayerUnit)
		}
	}
}

func consoleSetSpellLevels_441FC0(level int) {
	if noxflags.HasGame(noxflags.GameOnline) {
		return
	}
	level = min(5, max(1, level))
	for p := noxServer.Players.First(); p != nil; p = noxServer.Players.Next(p) {
		for i := range p.SpellLvl {
			// 00442023 and 00442033 each write the slot and notify the player record.
			for range 2 {
				p.SpellLvl[i] = uint32(level)
				legacy.Nox_xxx_playerAwardSpellProtectionCRC_56FCE0(p.ProtSpellLevels, i, level)
			}
		}
	}
}

func consoleCheatGold_442070(ctx context.Context, c *console.Console, tokens []string) bool {
	if noxflags.HasGame(noxflags.GameOnline) {
		return true
	}
	if len(tokens) != 1 {
		return false
	}
	v, ok := consolePlayerNumber(tokens[0])
	if !ok {
		c.Print(console.ColorLightRed, "failed to parse the value")
		return true
	}
	// AddGold passes the magnitude to subtraction. 004420C7 passes a
	// negative amount as an unsigned DWORD, usually emptying the wallet.
	consoleForEachPlayerUnit(func(u *server.Object) { asObjectS(u).AddGold(v) })
	c.Printf(console.ColorLightYellow, "added %d gold to all players", v)
	return true
}

func serverCheatInvincible(enable bool) {
	if noxflags.HasGame(noxflags.GameModeCoop | noxflags.GameModeQuest) {
		if enable {
			noxflags.SetEngine(noxflags.EngineAdmin | noxflags.EngineGodMode)
		} else {
			noxflags.UnsetEngine(noxflags.EngineAdmin | noxflags.EngineGodMode)
		}
	}
}

func serverCheatSage(enable bool, max int) {
	if noxflags.HasGame(noxflags.GameModeCoop | noxflags.GameModeQuest) {
		for _, p := range noxServer.Players.List() {
			serverSetAllBeastScrolls(p, enable)
			serverSetAllSpells(p, enable, max)
			serverSetAllWarriorAbilities(p, enable, max)
		}
	}
}

func serverCheatScrolls(enable bool) {
	if noxflags.HasGame(noxflags.GameModeCoop | noxflags.GameModeQuest) {
		for _, p := range noxServer.Players.List() {
			serverSetAllBeastScrolls(p, enable)
		}
	}
}

func serverCheatSpells(enable bool, max int) {
	if noxflags.HasGame(noxflags.GameModeCoop | noxflags.GameModeQuest) {
		for _, p := range noxServer.Players.List() {
			serverSetAllSpells(p, enable, max)
			serverSetAllWarriorAbilities(p, enable, max)
		}
	}
}

func serverCheatSpell(sp spell.ID, lvl int) {
	if sp == spell.SPELL_INVALID {
		return
	}
	if noxflags.HasGame(noxflags.GameModeCoop | noxflags.GameModeQuest) {
		for _, p := range noxServer.Players.List() {
			serverSetSpell(p, sp, lvl)
		}
	}
}

func serverCheatAllSpells(enable bool, max int) {
	serverCheatSage(enable, max)
	if noxflags.HasGame(noxflags.GameModeCoop | noxflags.GameModeQuest) {
		noxServer.Spells.AllowAll = enable
	}
}

func godModeCommandRuntime4EF500(c *console.Console) server.GodModeCommandRuntime4EF500 {
	return server.GodModeCommandRuntime4EF500{
		QuestMode: func() bool {
			return noxflags.HasGame(noxflags.GameModeQuest)
		},
		SetGod: serverSetGod4EF500,
		LoadString: func(key string) string {
			return strMan.GetStringInFile(strman.ID(key), "parsecmd.c")
		},
		Print: func(message string) {
			c.Print(console.ColorRed, message)
		},
	}
}

func serverSetGod4EF500(value uint32) {
	noxServer.GodModeController4EF500(value, server.GodModeControllerRuntime4EF500{
		AwardScrolls:   awardAllBeastGuides_4EFD80,
		AwardSpells:    awardAllSpells_4EFC80,
		AwardAbilities: awardAllWarriorAbilities_4EFE10,
	})
}

func consoleSetGodMode_442410(_ context.Context, c *console.Console, _ []string) bool {
	server.GodModeCommand4EF500(true, godModeCommandRuntime4EF500(c))
	return true
}

func noxCheatUnsetGod(_ context.Context, c *console.Console, _ []string) bool {
	server.GodModeCommand4EF500(false, godModeCommandRuntime4EF500(c))
	return true
}

func sageCommandRuntime4EF4F0(c *console.Console) server.SageCommandRuntime4EF4F0 {
	return server.SageCommandRuntime4EF4F0{
		QuestMode: func() bool {
			return noxflags.HasGame(noxflags.GameModeQuest)
		},
		SetSage: server.SageNoop4EF4F0,
		LoadString: func(key string) string {
			return strMan.GetStringInFile(strman.ID(key), "parsecmd.c")
		},
		Print: func(message string) {
			c.Print(console.ColorRed, message)
		},
	}
}

func consoleSetSageMode_442480(_ context.Context, c *console.Console, _ []string) bool {
	server.SageCommand4EF4F0(true, sageCommandRuntime4EF4F0(c))
	return true
}

func noxCheatUnsetSage4EF4F0(_ context.Context, c *console.Console, _ []string) bool {
	server.SageCommand4EF4F0(false, sageCommandRuntime4EF4F0(c))
	return true
}

func noxCmdSetBool(c *console.Console, tokens []string, fnc func(v bool)) bool {
	if len(tokens) > 1 {
		return false
	}
	allow := true
	if len(tokens) == 1 {
		v, err := strconv.ParseBool(tokens[0])
		if err != nil {
			c.Print(console.ColorLightRed, "failed to parse the value")
			return true
		}
		allow = v
	}
	fnc(allow)
	return true
}

func noxCmdSetPlayerUnitParam(c *console.Console, tokens []string, param string, fnc func(u *server.Object, v int), def func(u *server.Object)) bool {
	s := noxServer
	if len(tokens) > 2 {
		return false
	}
	if len(tokens) == 0 {
		// 00441EB0 and 00441F00 use the active roster, including non-hosts.
		if noxflags.HasGame(noxflags.GameOnline) {
			return true
		}
		consoleForEachPlayerUnit(def)
		return true
	}
	var p *Player
	if len(tokens) == 1 {
		p = s.Players.Host()
	} else {
		p = noxCmdPlayerByIndex(c, tokens[0])
		if p == nil {
			return true
		}
		tokens = tokens[1:]
	}
	u := p.PlayerUnit
	if u == nil {
		c.Printf(console.ColorLightRed, "player %q doesn't have a unit", p.Name())
		return true
	}
	v, err := strconv.Atoi(tokens[0])
	if err != nil {
		c.Printf(console.ColorLightRed, "%s must be an integer", param)
		return true
	}
	fnc(u, v)
	c.Printf(console.ColorLightYellow, "set %q player %s to %d", p.Name(), param, v)
	return true
}

func noxCmdPlayerByIndex(c *console.Console, sind string) *Player {
	ind, err := strconv.Atoi(sind)
	if err != nil {
		c.Print(console.ColorLightRed, "player index must be an integer")
		return nil
	}
	list := noxServer.Players.List()
	if ind < 0 || ind >= len(list) {
		c.Printf(console.ColorLightRed, "player index out of range [0-%d]", len(list)-1)
		return nil
	}
	return list[ind]
}

func consoleCheatGoto_441D80(_ context.Context, c *console.Console, tokens []string) bool {
	if noxflags.HasGame(noxflags.GameOnline) {
		return true
	}
	s := noxServer
	switch len(tokens) {
	case 1:
		wp := s.WPs.ByID(tokens[0])
		if wp == nil {
			c.Printf(console.ColorLightRed, "cannot find waypoint %q", tokens[0])
			return true
		}
		consoleForEachPlayerUnit(func(u *server.Object) { asObjectS(u).SetPos(wp.Pos()) })
	case 2:
		p := clientPlayer()
		if p == nil || p.PlayerUnit == nil {
			return false
		}
		// 00441E5F and 00441E80 return doubles before the two x87 stores.
		var coords [2]float32
		for i, text := range tokens {
			value, err := strconv.ParseFloat(text, 64)
			if err != nil || math.IsNaN(value) || math.Abs(value) > math.MaxFloat32 {
				c.Printf(console.ColorLightRed, "%q is not a valid coordinate", text)
				return true
			}
			coords[i] = legacycrt.Float32TowardZero(value)
		}
		asObjectS(p.PlayerUnit).SetPos(types.Ptf(coords[0], coords[1]))
	default:
		c.Print(console.ColorLightRed, "expected two coordinates or a waypoint name")
		return false
	}
	return true
}

func noxCmdGetOtherPlayer(c *console.Console, tokens []string) *server.Player {
	s := noxServer
	host := s.Players.Host()
	if host == nil {
		c.Printf(console.ColorLightRed, "game has no host player")
		return nil
	}
	players := s.Players.List()
	if len(players) < 2 {
		c.Printf(console.ColorLightRed, "no other players in the game")
		return nil
	}

	listPlayers := func() {
		for i, p := range players {
			c.Printf(console.ColorLightYellow, "%d: %s", i, p.Name())
		}
	}

	targ := strings.Join(tokens, " ")
	if targ == "" {
		if len(players) > 2 {
			c.Printf(console.ColorLightRed, "please specify the player name or index:")
			listPlayers()
			return nil
		}
		p2 := players[0]
		if p2 == host {
			p2 = players[1]
		}
		return p2
	}
	if ind, err := strconv.Atoi(targ); err == nil {
		if ind < 0 || ind >= len(players) {
			c.Printf(console.ColorLightRed, "invalid player index; valid indexes are:")
			listPlayers()
			return nil
		}
		return players[ind]
	}
	for _, p := range players {
		if targ == p.Name() {
			return p
		}
	}
	c.Printf(console.ColorLightRed, "cannot find specified player; pick the one below:")
	listPlayers()
	return nil
}

func noxCheatTp(ctx context.Context, c *console.Console, tokens []string) bool {
	s := noxServer
	host := s.Players.Host()
	p2 := noxCmdGetOtherPlayer(c, tokens)
	if p2 == nil {
		return true // message already printed
	}
	if host == p2 {
		c.Printf(console.ColorLightRed, "can't teleport to yourself")
		return true
	}
	if host.PlayerUnit == nil || p2.PlayerUnit == nil {
		c.Printf(console.ColorLightRed, "no player unit")
		return true
	}
	asObjectS(p2.PlayerUnit).SetPos(host.PlayerUnit.Pos())
	c.Printf(console.ColorLightYellow, "teleported player %q to %q", p2.Name(), host.Name())
	return true
}

func noxCheatTpTo(ctx context.Context, c *console.Console, tokens []string) bool {
	s := noxServer
	host := s.Players.Host()
	p2 := noxCmdGetOtherPlayer(c, tokens)
	if p2 == nil {
		return true // message already printed
	}
	if host == p2 {
		c.Printf(console.ColorLightRed, "can't teleport to yourself")
		return true
	}
	if host.PlayerUnit == nil || p2.PlayerUnit == nil {
		c.Printf(console.ColorLightRed, "no player unit")
		return true
	}
	asObjectS(host.PlayerUnit).SetPos(p2.PlayerUnit.Pos())
	c.Printf(console.ColorLightYellow, "teleported player %q to %q", host.Name(), p2.Name())
	return true
}

func noxCheatSpawn(ctx context.Context, c *console.Console, tokens []string) bool {
	s := noxServer
	cnt := 1
	switch len(tokens) {
	default:
		c.Print(console.ColorLightRed, "expected an object name")
		return false
	case 2:
		var err error
		cnt, err = strconv.Atoi(tokens[1])
		if err != nil {
			c.Printf(console.ColorLightRed, "%s must be an integer", tokens[1])
			return true
		}
	case 1:
	}
	typ := s.Types.ByID(tokens[0])
	if typ == nil {
		c.Printf(console.ColorLightRed, "unknown object: %q", tokens[0])
		return true
	}
	pos := s.Players.Host().Pos()
	for i := 0; i < cnt; i++ {
		s.createObject(typ, pos)
	}
	c.Printf(console.ColorLightYellow, "created %q at (%d, %d)", typ.ID(), int(pos.X), int(pos.Y))
	return true
}

func noxCheatUnstuck(ctx context.Context, c *console.Console, tokens []string) bool {
	s := noxServer
	s.CinemaPlayers(false)
	for _, p := range s.Players.List() {
		u := p.PlayerUnit
		if u == nil {
			continue
		}
		asObjectS(u).Freeze(false)
	}
	c.Printf(console.ColorLightYellow, "unstuck complete")
	return true
}
