package opennox

import (
	"context"
	"strings"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func playerCommandMatch(t *testing.T) (*console.Console, *consoleCommandCapture, *chatTeamWorldFixture) {
	t.Helper()
	prepareChatTeamWorldTest(t)
	c, out := consoleCommandTestConsole(t)
	match := newChatTeamWorldFixture(t)
	noxServer = match.Server
	match.GameFlags.Flags_5D53A4 = noxflags.GameHost
	t.Cleanup(noxflags.BindGameFlagState(&match.GameFlags, &match.ServerRuleWords().Dirty_5D5360))
	old := legacy.ClientPlayerNetCode()
	t.Cleanup(func() { legacy.ClientSetPlayerNetCode(old) })
	legacy.ClientSetPlayerNetCode(int(match.newcomer.NetCode))
	match.Players.SetHost(match.mover.ControllingPlayer(), match.mover)
	for _, unit := range match.Players.ListUnits() {
		unit.HealthData = &server.HealthData{Cur: 8, Max: 80}
		ud := unit.UpdateDataPlayer()
		ud.ManaCur, ud.ManaMax = 20, 3000
		ud.Player.GoldVal = 100
	}
	match.Players.ResetInd(6) // Active player without a unit.
	return c, out, match
}

func TestConsolePlayerResources441EB0(t *testing.T) {
	c, _, match := playerCommandMatch(t)
	for _, cmd := range []string{"cheat health", "cheat mana"} {
		if !consoleCommandTestExec(c, cmd) {
			t.Fatal(cmd)
		}
	}
	for _, u := range []*server.Object{match.mover, match.newcomer} {
		ud := u.UpdateDataPlayer()
		if u.HealthData.Cur != 80 || ud.ManaPrev != 20 || ud.ManaCur != 2020 {
			t.Fatalf("unit %d: HP %d, mana %d -> %d", u.NetCode, u.HealthData.Cur, ud.ManaPrev, ud.ManaCur)
		}
	}
	if !consoleCommandTestExec(c, "cheat mana") || match.newcomer.UpdateDataPlayer().ManaCur != 3000 {
		t.Fatal("second addition did not cap at maximum")
	}
	if !consoleCommandTestExec(c, "cheat mana 2 73") || match.newcomer.UpdateDataPlayer().ManaMax != 73 || match.mover.UpdateDataPlayer().ManaMax != 3000 {
		t.Fatal("targeted maximum changed the wrong player")
	}
}

func TestConsolePlayerGoto441D80(t *testing.T) {
	c, _, match := playerCommandMatch(t)
	before := match.mover.WorldPosition
	want := types.Ptf(15.625, -11.75)
	if !consoleCommandTestExec(c, "cheat goto 15.625 -11.75") ||
		match.mover.WorldPosition != before || match.newcomer.WorldPosition != want {
		t.Fatalf("coordinate move: %v, %v", match.mover.WorldPosition, match.newcomer.WorldPosition)
	}
	for _, invalid := range []string{"NaN 0", "1 Inf", "2 invalid", "3 1e39", "Absent"} {
		consoleCommandTestExec(c, "cheat goto "+invalid)
		if match.mover.WorldPosition != before || match.newcomer.WorldPosition != want {
			t.Fatalf("moved for %q", invalid)
		}
	}
	legacy.ClientSetPlayerNetCode(777)
	if consoleCheatGoto_441D80(context.Background(), c, []string{"1", "2"}) {
		t.Fatal("accepted absent local player")
	}
	dest := types.Ptf(10.5, 20.25)
	wp := &server.Waypoint{WorldPosition: dest}
	wp.SetID("Portal")
	match.WPs.List = wp
	defer func() { match.WPs.List = nil }()
	if !consoleCommandTestExec(c, "cheat goto Portal") || match.mover.WorldPosition != dest || match.newcomer.WorldPosition != dest {
		t.Fatalf("waypoint move: %v, %v", match.mover.WorldPosition, match.newcomer.WorldPosition)
	}
}

func TestConsolePlayerSpellLevels441FC0(t *testing.T) {
	c, _, match := playerCommandMatch(t)
	inactive := match.Players.ResetInd(10)
	inactive.Active = 0
	inactive.SpellLvl[0] = 37
	for _, tc := range []struct {
		text string
		want uint32
	}{{"-2", 1}, {"0", 1}, {"3", 3}, {"5", 5}, {"9", 5}, {"2147483648", 5}} {
		if !consoleCommandTestExec(c, "cheat spells "+tc.text) {
			t.Fatal(tc.text)
		}
		for _, p := range match.Players.List() {
			for i, level := range p.SpellLvl {
				if level != tc.want {
					t.Fatalf("input %s: slot %d spell %d got %d", tc.text, p.Index(), i, level)
				}
			}
		}
		if inactive.SpellLvl[0] != 37 {
			t.Fatal("inactive player changed")
		}
	}
}

func TestConsolePlayerNumber(t *testing.T) {
	for _, tc := range []struct {
		text  string
		want  int
		valid bool
	}{
		{"-2147483649", -2147483648, true}, {"+2147483648", 2147483647, true},
		{"999999999999999999999x", 0, false}, {"+", 0, false}, {"", 0, false},
	} {
		if got, valid := consolePlayerNumber(tc.text); valid != tc.valid || valid && got != tc.want {
			t.Fatalf("%q: %d, valid %v", tc.text, got, valid)
		}
	}
}

func TestConsolePlayerGold442070(t *testing.T) {
	c, out, match := playerCommandMatch(t)
	for _, tc := range []struct {
		text string
		want uint32
	}{{"-9", 91}, {"9", 100}, {"0", 100}, {"invalid", 100}, {"-200", 0}, {"2147483648", 0x7fffffff}} {
		if !consoleCommandTestExec(c, "cheat gold "+tc.text) {
			t.Fatal(tc.text)
		}
		for _, u := range match.Players.ListUnits() {
			if v := u.ControllingPlayer().GoldVal; v != tc.want {
				t.Fatalf("input %s: got %d, want %d", tc.text, v, tc.want)
			}
		}
	}
	if !strings.Contains(strings.Join(out.lines, "\n"), "failed to parse") {
		t.Fatal("missing invalid amount warning")
	}
}

func TestConsolePlayerCommandsOnline(t *testing.T) {
	c, _, match := playerCommandMatch(t)
	noxflags.SetGame(noxflags.GameOnline)
	before := match.newcomer.WorldPosition
	for _, cmd := range []string{"health", "mana", "goto 15 16", "spells 3", "gold 9"} {
		if !consoleCommandTestExec(c, "cheat "+cmd) {
			t.Fatal(cmd)
		}
	}
	u := match.newcomer
	p := u.ControllingPlayer()
	if u.WorldPosition != before || u.HealthData.Cur != 8 || u.UpdateDataPlayer().ManaCur != 20 || p.GoldVal != 100 || p.SpellLvl[0] != 0 {
		t.Fatal("online player state changed")
	}
}
