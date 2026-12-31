package opennox

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type consoleCommandCapture struct {
	lines  []string
	colors []console.Color
}

func (p *consoleCommandCapture) Print(color console.Color, text string) {
	p.lines = append(p.lines, text)
	p.colors = append(p.colors, color)
}
func (p *consoleCommandCapture) Printf(cl console.Color, format string, args ...interface{}) {
	p.Print(cl, fmt.Sprintf(format, args...))
}

func cloneConsoleCommand(cmd *console.Command) *console.Command {
	out := *cmd
	out.Sub = nil
	for _, sub := range cmd.Sub {
		out.Sub = append(out.Sub, cloneConsoleCommand(sub))
	}
	return &out
}

func consoleCommandTestConsole(t *testing.T) (*console.Console, *consoleCommandCapture) {
	t.Helper()
	p := new(consoleCommandCapture)
	c := console.New(p)
	for _, cmd := range noxConsole.Commands() {
		if existing := consoleCommandAt(c, cmd.Token); existing != nil {
			*existing = *cloneConsoleCommand(cmd)
		} else {
			c.Register(cloneConsoleCommand(cmd))
		}
	}
	restoreConsoleCommands(c)
	c.Localize(strman.New(), "on", "off", "respawn", "all")
	c.SetCheats(true)
	return c, p
}

func consoleCommandTestFlags(t *testing.T) {
	t.Helper()
	game, engine := noxflags.GetGame(), noxflags.GetEngine()
	noxflags.UnsetGame(game)
	noxflags.UnsetEngine(engine)
	t.Cleanup(func() {
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.UnsetEngine(noxflags.GetEngine())
		noxflags.SetGame(game)
		noxflags.SetEngine(engine)
	})
}

func consoleCommandTestExec(c *console.Console, input string) bool {
	return c.Exec(console.AsServer(context.Background()), normalizeConsoleInput(c, input))
}

func TestConsoleEquipmentListsMatchOriginal(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	noxflags.SetGame(noxflags.GameHost)
	c, output := consoleCommandTestConsole(t)
	sm := strman.New()
	fixture := filepath.Join(t.TempDir(), "equipment.json")
	loadCatalog := func(data string) {
		t.Helper()
		if err := os.WriteFile(fixture, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if err := sm.ReadJSON(fixture); err != nil {
			t.Fatal(err)
		}
	}
	loadCatalog(`{"entries":[
		{"id":"ParseCmd.c:allowed","vals":[{"str":"허용"}]},
		{"id":"ParseCmd.c:disallowed","vals":[{"str":"제한"}]},
		{"id":"ParseCmd.c:ItemDisplay","vals":[{"str":"%s\t\tis %s"}]},
		{"id":"Modifier.db:BowDesc","vals":[{"str":"name:Modifier.db:BowDesc"}]},
		{"id":"modifier.db:LongswordDesc","vals":[{"str":"name:modifier.db:LongswordDesc"}]},
		{"id":"modifier.db:LeatherArmorDesc","vals":[{"str":"name:modifier.db:LeatherArmorDesc"}]},
		{"id":"modifier.db:SteelShieldDesc","vals":[{"str":"name:modifier.db:SteelShieldDesc"}]},
		{"id":"modifier.db:StaffWoodenDesc","vals":[{"str":"name:modifier.db:StaffWoodenDesc"}]},
		{"id":"modifier.db:FireStormWandDesc","vals":[{"str":"name:modifier.db:FireStormWandDesc"}]}
	]}`)
	c.Localize(sm, "on", "off", "respawn", "all")
	world := &Server{Server: server.New(nil, c, sm)}
	world.Types.Free()
	oldServer := noxServer
	noxServer = world
	t.Cleanup(func() {
		noxServer = oldServer
		world.Types.Free()
		world.Server.Close()
	})
	for _, offset := range []uintptr{371248, 371256} {
		ready := memmap.PtrUint32(0x5D4594, offset)
		previous := *ready
		*ready = 0
		t.Cleanup(func() { *ready = previous })
	}
	for _, gear := range []struct {
		id      string
		class   things.Class
		allowed bool
	}{
		{"Bow", "WEAPON", true}, {"StaffWooden", "WAND", true},
		{"OtherWand", "WAND", true}, {"FireStormWand", "WAND", false},
		{"Longsword", "WEAPON", false}, {"Quiver", "IMMOBILE", false},
		{"OtherWeapon", "WEAPON", true}, {"LeatherArmor", "ARMOR", true},
		{"OtherArmor", "ARMOR", true}, {"SteelShield", "ARMOR", false},
	} {
		if err := world.Types.ReadObjectType(&things.Thing{Name: gear.id, Class: []things.Class{gear.class}}); err != nil {
			t.Fatal(err)
		}
		world.Types.ByID(gear.id).SetAllowed(gear.allowed)
	}
	world.InitializeWeaponTypeTable_4157C0()
	world.InitializeArmorTypeTable_415AB0()
	legacy.Nox_xxx_loadModifyers_4158C0()
	legacy.Nox_xxx_loadLook_415D50()

	// The rows are from original x86 with the same type insertion order and catalog.
	for _, test := range []struct {
		command string
		lines   []string
	}{
		{"list weapons", []string{"name:modifier.db:LongswordDesc\t\tis 제한", "name:Modifier.db:BowDesc\t\tis 허용"}},
		{"list armor", []string{"name:modifier.db:SteelShieldDesc\t\tis 제한", "name:modifier.db:LeatherArmorDesc\t\tis 허용"}},
		{"list staffs", []string{"name:modifier.db:FireStormWandDesc\t\tis 제한", "name:modifier.db:StaffWoodenDesc\t\tis 허용"}},
	} {
		output.lines, output.colors = nil, nil
		if !consoleCommandTestExec(c, test.command) {
			t.Fatalf("%q rejected", test.command)
		}
		if !slices.Equal(output.lines, test.lines) || !slices.Equal(output.colors, []console.Color{console.ColorRed, console.ColorRed}) {
			t.Errorf("%q printed %q in %v, want %q in red", test.command, output.lines, output.colors, test.lines)
		}
	}
	loadCatalog(`{"entries":[]}`)
	output.lines = nil
	if !consoleCommandTestExec(c, "list weapons") || !slices.Equal(output.lines, []string{"itemdisplay", "itemdisplay"}) {
		t.Errorf("missing row format printed %q", output.lines)
	}
}

func TestConsoleRestoredLeavesKeepPermissions(t *testing.T) {
	c, _ := consoleCommandTestConsole(t)
	for _, path := range []string{"set name", "set monsters", "set spell", "set mode", "mute", "unmute", "list users", "list maps", "list spells", "bind", "log file", "log stop"} {
		before, after := consoleCommandAt(noxConsole, path), consoleCommandAt(c, path)
		if before == nil || after == nil || after.Func == nil || after.LegacyFunc != nil {
			t.Fatalf("missing native handler for %s", path)
		}
		flags := before.Flags
		if path == "set mode" {
			flags &^= console.FlagDedicated // enforced by the runtime wrapper
		}
		if flags != after.Flags || before.HelpID != after.HelpID {
			t.Fatalf("metadata changed for %s", path)
		}
	}
	if cmd := consoleCommandAt(c, "show mmx"); cmd == nil || cmd.Flags != console.ClientServer || cmd.Func == nil {
		t.Fatal("missing original show mmx")
	}
}

func TestConsoleWeaponRespawnPreservesAcknowledgedArgument(t *testing.T) {
	consoleCommandTestFlags(t)
	c, output := consoleCommandTestConsole(t)
	sm := strman.New()
	fixture := filepath.Join(t.TempDir(), "strings.json")
	const stringsJSON = `{"entries":[{"id":"parsecmd.c:weaponsrespawn","vals":[{"str":"Weapon respawn %s"}]},{"id":"cmd_token:off","vals":[{"str":"끄기"}]}]}`
	if err := os.WriteFile(fixture, []byte(stringsJSON), 0600); err != nil {
		t.Fatal(err)
	}
	if err := sm.ReadJSON(fixture); err != nil {
		t.Fatal(err)
	}
	c.Localize(sm, "on", "off", "respawn")
	hadRespawn := legacy.ServerRuleFlags_409E60()&legacy.ServerRuleItemRespawn != 0
	hadDirty := legacy.ServerSettingsDirty_40A680() != 0
	t.Cleanup(func() {
		if hadRespawn {
			legacy.EnableServerRuleFlags_409E70(legacy.ServerRuleItemRespawn)
		} else {
			legacy.DisableServerRuleFlags_409EC0(legacy.ServerRuleItemRespawn)
		}
		if !hadDirty {
			legacy.ClearServerSettingsDirty_40A690()
		}
	})
	for _, token := range []string{"On", "oFF", "끄기"} {
		t.Run(token, func(t *testing.T) {
			legacy.DisableServerRuleFlags_409EC0(legacy.ServerRuleItemRespawn)
			legacy.ClearServerSettingsDirty_40A690()
			output.lines = nil
			if !consoleCommandTestExec(c, "SET WEAPON RESPAWN "+token) {
				t.Fatal("respawn command was rejected")
			}
			if legacy.ServerRuleFlags_409E60()&legacy.ServerRuleItemRespawn == 0 || legacy.ServerSettingsDirty_40A680() != 1 {
				t.Fatal("respawn command should set the original flag and mark the settings dirty")
			}
			if got, want := strings.Join(output.lines, "\n"), "Weapon respawn "+token; got != want {
				t.Fatalf("response = %q, want %q", got, want)
			}
		})
	}
}

func TestConsoleDedicatedModeRuntimeGate(t *testing.T) {
	consoleCommandTestFlags(t)
	c, _ := consoleCommandTestConsole(t)
	settings := gameSettingsRecord_416590(1)
	old := settings.GameFlags
	t.Cleanup(func() { settings.GameFlags = old })
	settings.GameFlags = 0x1234
	noxflags.SetGame(noxflags.GameModeChat)
	consoleCommandTestExec(c, "SET MODE Arena")
	if settings.GameFlags != 0x1234 {
		t.Fatal("dedicated-only command ran in a graphical host")
	}
	noxflags.SetEngine(noxflags.EngineNoRendering)
	c.Exec(console.AsClient(context.Background()), normalizeConsoleInput(c, "SET MODE Arena"))
	if settings.GameFlags != 0x1234 {
		t.Fatal("dedicated-only command ran for a client")
	}
	consoleCommandTestExec(c, "SET MODE Arena")
	if settings.GameFlags != 0x1234&0xE80F|0x100 {
		t.Fatalf("dedicated mode was silently ignored: %#x", settings.GameFlags)
	}
	team := consoleCommandAt(c, "set team")
	if team == nil || team.LegacyFunc == nil || team.Flags.Has(console.FlagDedicated) || !team.Flags.Has(console.Server|console.Cheat) {
		t.Fatal("dedicated team lost its server/cheat runtime gate")
	}
}

func TestConsoleBindSingleCommand440A50(t *testing.T) {
	c, _ := consoleCommandTestConsole(t)
	var got string
	c.SetExec(func(_ context.Context, cmd string) bool { got = cmd; return true })
	for _, command := range []string{"show info", "clear"} {
		if !consoleCommandTestExec(c, `bind F2 "`+command+`"`) ||
			!c.ExecMacros(context.Background(), keybind.KeyByName("F2")) || got != command {
			t.Fatalf("bound %q, want %q", got, command)
		}
	}
}

func TestConsoleGamma4422D0(t *testing.T) {
	oldClient, oldGamma := noxClient, noxVideoGamma
	t.Cleanup(func() { noxClient, noxVideoGamma = oldClient, oldGamma })
	noxClient = new(Client)
	c, out := consoleCommandTestConsole(t)
	setGammaSlider(50)
	for _, tc := range []struct {
		input string
		want  int
	}{{"-2", 48}, {"+2", 50}, {"20", 20}, {"-30", 0}, {"200", 100}} {
		if !consoleCommandTestExec(c, "gamma "+tc.input) || getGammaSlider() != tc.want {
			t.Fatalf("input %s: got %d, want %d", tc.input, getGammaSlider(), tc.want)
		}
	}
	if !consoleCommandTestExec(c, "gamma") || !slices.Contains(out.lines, "gamma = 100") {
		t.Fatalf("missing gamma report: %q", out.lines)
	}
}

func TestGammaSliderRange(t *testing.T) {
	oldClient, oldGamma := noxClient, noxVideoGamma
	t.Cleanup(func() { noxClient, noxVideoGamma = oldClient, oldGamma })
	noxClient = new(Client)
	for i := -1; i <= 101; i++ {
		setGammaSlider(i)
		if got, want := getGammaSlider(), min(100, max(0, i)); got != want {
			t.Fatalf("slider %d returned %d, want %d", i, got, want)
		}
		if (i <= 0 && getGamma() != 0.1) || (i >= 100 && getGamma() != 3) {
			t.Fatalf("slider %d gamma %v", i, getGamma())
		}
	}
}

func TestConsoleSetNameAndQuotedMacro(t *testing.T) {
	c, _ := consoleCommandTestConsole(t)
	oldName := legacy.ServerName_40A4C0()
	t.Cleanup(func() { legacy.SetServerName_40A440(oldName) })
	for _, tc := range []struct{ name, want string }{
		{"Red Dragon", "Red Dragon"},
		{"한글 서버", "한글 서버"},
		{strings.Repeat("한", 10), strings.Repeat("한", 5)},
		{"abcdefghijklmnop", "abcdefghijklmno"},
		{"abcdefghijkl한", "abcdefghijkl한"},
		{"abcdefghijklm한", "abcdefghijklm"},
		{"abcdefghijklmn한", "abcdefghijklmn"},
	} {
		name := tc.name
		if !consoleCommandTestExec(c, `SET NAME "`+name+`"`) {
			t.Fatal("name command was rejected")
		}
		got := legacy.ServerName_40A4C0()
		if !utf8.ValidString(got) || got != tc.want {
			t.Fatalf("server name from %q: %q, want %q", name, got, tc.want)
		}
	}
	c.SetExec(func(_ context.Context, input string) bool { return consoleCommandTestExec(c, input) })
	if !consoleCommandTestExec(c, `BIND f2 SET NAME "Red Dragon"`) || !c.ExecMacros(context.Background(), keybind.KeyByName("F2")) {
		t.Fatal("quoted macro failed")
	}
	if got := legacy.ServerName_40A4C0(); got != "Red Dragon" {
		t.Fatalf("macro lost name quoting: %q", got)
	}
	if !consoleCommandTestExec(c, "UNBIND f2") || c.ExecMacros(context.Background(), keybind.KeyByName("F2")) {
		t.Fatal("macro was not removed")
	}
}

func TestConsoleSetMonstersAndOriginalModeFlags(t *testing.T) {
	consoleCommandTestFlags(t)
	c, _ := consoleCommandTestConsole(t)
	oldSub := legacy.ServerRuleFlags_409E60()
	t.Cleanup(func() {
		legacy.DisableServerRuleFlags_409EC0(4 | 8)
		legacy.EnableServerRuleFlags_409E70(int(oldSub & (4 | 8)))
	})
	for _, tt := range []struct {
		input string
		mask  uint32
		on    bool
	}{
		{"SET MONSTERS ON", 4, true}, {"set monsters off", 4, false},
		{"set monsters respawn on", 8, true}, {"set monsters respawn off", 8, true},
	} {
		if !consoleCommandTestExec(c, tt.input) || (legacy.ServerRuleFlags_409E60()&tt.mask != 0) != tt.on {
			t.Fatalf("%s: flags %#x", tt.input, legacy.ServerRuleFlags_409E60())
		}
	}
	if consoleSetMonsters_442950(context.Background(), c, []string{"respawn"}) || consoleSetMonsters_442950(context.Background(), c, []string{"invalid"}) {
		t.Fatal("invalid monsters arguments accepted")
	}
	settings := gameSettingsRecord_416590(1)
	oldMode := settings.GameFlags
	t.Cleanup(func() { settings.GameFlags = oldMode })
	const initialMode = 0x37F7
	settings.GameFlags = initialMode
	if consoleSetMode_440CE0(context.Background(), c, []string{"Arena"}) || settings.GameFlags != initialMode {
		t.Fatal("set mode changed the selection outside Chat")
	}
	noxflags.SetGame(noxflags.GameModeChat)
	for name, mode := range map[string]uint16{"Arena": 0x100, "Elimination": 0x400, "CTF": 0x20, "KOTR": 0x10, "Flagball": 0x40, "Individual": 0x4000, "Clan": 0x8000} {
		settings.GameFlags = initialMode
		if !consoleSetMode_440CE0(context.Background(), c, []string{strings.ToUpper(name)}) || settings.GameFlags != initialMode&0xE80F|mode {
			t.Fatalf("mode %s: %#x", name, settings.GameFlags)
		}
	}
	settings.GameFlags = initialMode
	for _, unknown := range []string{"Chat", "Coop"} {
		if !consoleSetMode_440CE0(context.Background(), c, []string{unknown}) || settings.GameFlags != initialMode {
			t.Errorf("unexpected mode change for %q: %#x", unknown, settings.GameFlags)
		}
	}
}

func TestConsoleMuteUsesNativePlayersAndBothMasks(t *testing.T) {
	consoleCommandTestFlags(t)
	noxflags.SetGame(noxflags.GameClient)
	c, output := consoleCommandTestConsole(t)
	s := NewServer(nil, nil, strman.New())
	oldServer := noxServer
	noxServer = s
	t.Cleanup(func() { s.Close(); noxServer = oldServer })
	p := s.Players.ByIndRaw(1)
	p.Active, p.PlayerInd = 1, 1
	p.SetName("Red Dragon")
	p.StatusFlags = 0x100
	for _, tt := range []struct {
		input string
		want  uint32
	}{
		{`MUTE "red dragon"`, 0x108}, {`MUTE ALL "Red Dragon"`, 0x10C},
		{`UNMUTE "Red Dragon"`, 0x104}, {`UNMUTE ALL "Red Dragon"`, 0x100},
	} {
		if !consoleCommandTestExec(c, tt.input) || p.StatusFlags != tt.want {
			t.Fatalf("%s: status %#x want %#x", tt.input, p.StatusFlags, tt.want)
		}
	}
	host := s.Players.ByIndRaw(server.HostPlayerIndex)
	host.Active, host.PlayerInd = 1, server.HostPlayerIndex
	host.SetName("Host")
	consoleCommandTestExec(c, "mute Host")
	if host.StatusFlags&8 != 0 {
		t.Fatal("host muted itself locally")
	}
	consoleCommandTestExec(c, "mute all Host")
	if host.StatusFlags&4 == 0 {
		t.Fatal("global mute did not include host")
	}
	accented := s.Players.ByIndRaw(2)
	accented.Active, accented.PlayerInd = 1, 2
	accented.SetName("Étoile")
	if !consoleCommandTestExec(c, "MUTE étoile") || accented.StatusFlags != 0 {
		t.Fatalf("different accented spelling changed status to %#x", accented.StatusFlags)
	}
	if !consoleCommandTestExec(c, "MUTE Étoile") || accented.StatusFlags != server.PlayerStatusClientMuted {
		t.Fatalf("exact accented spelling gave status %#x", accented.StatusFlags)
	}
	korean := s.Players.ByIndRaw(3)
	korean.Active, korean.PlayerInd = 1, 3
	korean.SetName("보라")
	if !consoleCommandTestExec(c, "MUTE 보라") || korean.StatusFlags != server.PlayerStatusClientMuted {
		t.Fatalf("exact Korean spelling gave status %#x", korean.StatusFlags)
	}
	consoleCommandTestExec(c, "list users")
	if got := strings.Join(output.lines, "\n"); !strings.Contains(got, "Red Dragon") || !strings.Contains(got, "Host") {
		t.Fatalf("native users missing: %q", got)
	}
}

func consoleCommandTestReadSpells(t *testing.T, s *Server, defs ...things.Spell) {
	t.Helper()
	dir, oldData := t.TempDir(), datapath.Data()
	datapath.SetData(dir)
	t.Cleanup(func() { datapath.SetData(oldData) })
	if err := things.WriteSpellsYAML(filepath.Join(dir, "spells.yml"), defs); err != nil {
		t.Fatal(err)
	}
	data, _ := alloc.MakeHigh([]byte{}, 4) // An empty original SPEL section, skipped in favour of YAML.
	f := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
	t.Cleanup(f.Free)
	if err := s.Spells.Read(f, nil, false); err != nil {
		t.Fatal(err)
	}
}

func TestConsoleListSpells441210OriginalRows(t *testing.T) {
	consoleCommandTestFlags(t)
	c, output := consoleCommandTestConsole(t)
	sm := strman.New()
	s := NewServer(nil, nil, sm)
	oldServer := noxServer
	noxServer = s
	t.Cleanup(func() { s.Close(); noxServer = oldServer })

	// The spell IDs, names, costs and availability match the original x86 run.
	entries := []strman.Entry{}
	var definitions []things.Spell
	for _, input := range []struct {
		id    spell.ID
		cost  int
		title string
	}{
		{136, 255, "Final"},
		{1, 0, "Bolt"},
		{2, 97, "Invalid"},
		{9, 5, "가나다라마바사아자차카타파하가나다라⚔️ remainder"},
		{23, 12, "AAAAAAAAAAAAAAAAAA🙂 truncated"},
		{43, 9, "Field"},
		{56, 102, "Empty\x00Tail"},
	} {
		key := strman.ID(fmt.Sprintf("SpellName%d", input.id))
		entries = append(entries, strman.Entry{ID: "speltree.c:" + key, Vals: []strman.Variant{{Str: input.title}}})
		definitions = append(definitions, things.Spell{ID: input.id.String(), Title: key, ManaCost: input.cost})
	}
	consoleCommandTestReadSpells(t, s, definitions...)
	s.Spells.DefByInd(2).Valid = false
	s.Spells.Enable(9, false)
	s.Spells.Enable(43, false)

	for _, test := range []struct {
		name, format, allowed, disallowed string
		rows                              []string
	}{
		{
			"English", "%-20.20s\t\tCost:%3.3d, Spell is %s.", "allowed", "not allowed",
			[]string{
				"Bolt                \t\tCost:000, Spell is allowed.",
				"가나다라마바사아자차카타파하가나다라⚔️\t\tCost:005, Spell is not allowed.",
				"AAAAAAAAAAAAAAAAAA🙂\t\tCost:012, Spell is allowed.",
				"Field               \t\tCost:009, Spell is not allowed.",
				"Empty               \t\tCost:102, Spell is allowed.",
				"Final               \t\tCost:255, Spell is allowed.",
			},
		},
		{
			"한국어", "%-20.20s\t\t비용:%3.3d, 마법은 %s.", "허용", "허용안됨",
			[]string{
				"Bolt                \t\t비용:000, 마법은 허용.",
				"가나다라마바사아자차카타파하가나다라⚔️\t\t비용:005, 마법은 허용안됨.",
				"AAAAAAAAAAAAAAAAAA🙂\t\t비용:012, 마법은 허용.",
				"Field               \t\t비용:009, 마법은 허용안됨.",
				"Empty               \t\t비용:102, 마법은 허용.",
				"Final               \t\t비용:255, 마법은 허용.",
			},
		},
		{"missing format", "", "", "", []string{"SpellFmt", "SpellFmt", "SpellFmt", "SpellFmt", "SpellFmt", "SpellFmt"}},
		{"literal percent", "%%", "", "", []string{"%", "%", "%", "%", "%", "%"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			catalog := append(slices.Clone(entries),
				strman.Entry{ID: "ParseCmd.c:allowed", Vals: []strman.Variant{{Str: test.allowed}}},
				strman.Entry{ID: "ParseCmd.c:disallowed", Vals: []strman.Variant{{Str: test.disallowed}}},
			)
			if test.format != "" {
				catalog = append(catalog, strman.Entry{ID: "ParseCmd.c:SpellFmt", Vals: []strman.Variant{{Str: test.format}}})
			}
			data, err := json.Marshal(struct {
				Entries []strman.Entry `json:"entries"`
			}{catalog})
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "spell-list.json")
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			if err := sm.ReadJSON(path); err != nil {
				t.Fatal(err)
			}
			s.Spells.RefreshLocalizedText()
			output.lines, output.colors = nil, nil
			if !consoleCommandTestExec(c, "LIST SPELLS") || !slices.Equal(output.lines, test.rows) {
				t.Fatalf("output = %q, want %q", output.lines, test.rows)
			}
			for _, color := range output.colors {
				if color != console.ColorRed {
					t.Fatalf("color = %v, want red", color)
				}
			}
		})
	}
}

func TestConsoleSetSpell442B00MatchesOriginal(t *testing.T) {
	consoleCommandTestFlags(t)
	c, output := consoleCommandTestConsole(t)
	sm := c.Strings()
	catalog := filepath.Join(t.TempDir(), "spell-console.json")
	if err := os.WriteFile(catalog, []byte(`{"entries":[
		{"id":"speltree.c:TestFireBall","vals":[{"str":"Fire Ball"}]},
		{"id":"speltree.c:TestWall","vals":[{"str":"Wall"}]},
		{"id":"ParseCmd.c:spellenabled","vals":[{"str":"enable %s"}]},
		{"id":"ParseCmd.c:spelldisabled","vals":[{"str":"disable %s"}]},
		{"id":"ParseCmd.c:invalidspell","vals":[{"str":"invalid %s"}]},
		{"id":"ParseCmd.c:NotInChat","vals":[{"str":"chat %s"}]},
		{"id":"ParseCmd.c:setspellhelp","vals":[{"str":"spell help"}]}
	]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := sm.ReadJSON(catalog); err != nil {
		t.Fatal(err)
	}
	s := NewServer(nil, nil, sm)
	oldServer := noxServer
	noxServer = s
	t.Cleanup(func() { s.Close(); noxServer = oldServer })
	defer noxflags.BindGameFlagState(&s.GameFlags, &s.ServerRuleWords().Dirty_5D5360)()
	consoleCommandTestReadSpells(t, s,
		things.Spell{ID: "SPELL_FIREBALL", ManaCost: 5, Title: "TestFireBall"},
		things.Spell{ID: "SPELL_WALL", ManaCost: 9, Title: "TestWall"},
	)
	const fireball, wall, unloaded = spell.SPELL_FIREBALL, spell.SPELL_WALL, spell.SPELL_ARACHNAPHOBIA
	activeRules := legacy.ActiveGameSettingsRecordInWorld_4165B0(s.Server)
	for _, test := range []struct {
		name, arguments string
		id              spell.ID
		live, rules     noxflags.GameFlag
		initial, want   bool
		messages        []string
	}{
		{"canonical", "SPELL_FIREBALL ON", fireball, 0, 0, false, true, []string{"enable SPELL_FIREBALL"}},
		{"lowercase symbol", "spell_fireball ON", fireball, 0, 0, false, false, []string{"invalid spell_fireball", "spell help"}},
		{"exact title", `"Fire Ball" off`, fireball, 0, 0, true, false, []string{"disable Fire Ball"}},
		{"lowercase title", `"fire ball" off`, fireball, 0, 0, true, true, []string{"invalid fire ball", "spell help"}},
		{"unknown spell", "SPELL_NOT_PRESENT on", fireball, 0, 0, false, false, []string{"invalid SPELL_NOT_PRESENT", "spell help"}},
		{"unknown state", "SPELL_FIREBALL invalid", fireball, 0, 0, false, false, []string{"spell help"}},
		{"no change", "SPELL_FIREBALL On", fireball, 0, 0, true, true, nil},
		{"unloaded enable", "SPELL_ARACHNAPHOBIA on", unloaded, 0, 0, false, true, []string{"enable SPELL_ARACHNAPHOBIA"}},
		{"unloaded already enabled", "SPELL_ARACHNAPHOBIA on", unloaded, 0, 0, true, true, nil},
		{"unloaded disable", "SPELL_ARACHNAPHOBIA Off", unloaded, 0, 0, true, false, []string{"disable SPELL_ARACHNAPHOBIA"}},
		{"chat", "SPELL_FIREBALL on", fireball, noxflags.GameModeChat, 0, false, false, []string{"chat SPELL_FIREBALL"}},
		{"live FlagBall", "SPELL_WALL on", wall, noxflags.GameModeFlagBall, 0, false, false, nil},
		{"rules FlagBall", "SPELL_WALL on", wall, 0, noxflags.GameModeFlagBall, false, false, nil},
		{"disable in FlagBall", "SPELL_WALL off", wall, noxflags.GameModeFlagBall, 0, true, false, []string{"disable SPELL_WALL"}},
		{"missing switch", "SPELL_FIREBALL", fireball, 0, 0, false, false, []string{"spell help"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			s.GameFlags.Flags_5D53A4 = noxflags.GameHost | test.live
			activeRules.GameFlags = uint16(test.rules)
			s.Spells.Enable(test.id, test.initial)
			legacy.ClearServerSettingsDirtyInWorld_40A690(s.Server)
			output.lines, output.colors = nil, nil
			if !consoleCommandTestExec(c, "SET SPELL "+test.arguments) {
				t.Fatal("recognized SET SPELL command was not handled")
			}
			if got := s.Spells.IsEnabled_424B70(test.id); got != test.want {
				t.Errorf("enabled = %v, want %v", got, test.want)
			}
			if got := s.ServerRuleWords().Dirty_5D5360 != 0; got != (test.initial != test.want) {
				t.Errorf("dirty = %v, want %v", got, test.initial != test.want)
			}
			if !slices.Equal(output.lines, test.messages) {
				t.Errorf("messages = %q, want %q", output.lines, test.messages)
			}
			for _, color := range output.colors {
				if color != console.ColorRed {
					t.Errorf("color = %v, want red", color)
				}
			}
		})
	}
	var mask server.SpellAllowanceMask
	mask.SetAllowed(unloaded, true)
	s.Spells.ApplyAllowanceMask(&mask)
	if !s.Spells.IsEnabled_424B70(unloaded) || s.Spells.IsEnabled_424B70(fireball) {
		t.Fatal("applying the allowance mask did not update both registered slots")
	}
	mask.SetAllowed(unloaded, false)
	s.Spells.ApplyAllowanceMask(&mask)
	if s.Spells.IsEnabled_424B70(unloaded) {
		t.Fatal("applying the allowance mask did not clear the unloaded slot")
	}
	s.Spells.EnableAll()
	if !s.Spells.IsEnabled_424B70(unloaded) || !s.Spells.IsEnabled_424B70(fireball) {
		t.Fatal("enable-all skipped a registered slot")
	}
	if s.Spells.DefByInd(unloaded) != nil {
		t.Fatal("changing allowance created a spell definition")
	}
	output.lines = nil
	consoleCommandTestExec(c, "LIST SPELLS IDS")
	if got := strings.Join(output.lines, "\n"); !strings.Contains(got, "132\tSPELL_WALL") || strings.Contains(got, "SPELL_ARACHNAPHOBIA") {
		t.Fatalf("sparse diagnostic list = %q, want the wall's ID and only loaded definitions", got)
	}
}

func TestMapRuleSpellCommandsUseTheOwningWorld(t *testing.T) {
	consoleCommandTestFlags(t)
	c, output := consoleCommandTestConsole(t)
	sm := c.Strings()
	dir := t.TempDir()
	catalog := filepath.Join(dir, "spell-list.json")
	if err := os.WriteFile(catalog, []byte(`{"entries":[
		{"id":"speltree.c:TestActiveFire","vals":[{"str":"Active Fire"}]},
		{"id":"speltree.c:TestOwnerFire","vals":[{"str":"Owner Fire"}]},
		{"id":"ParseCmd.c:SpellFmt","vals":[{"str":"%-20.20s\t\tCost:%3.3d, %s"}]},
		{"id":"ParseCmd.c:allowed","vals":[{"str":"allowed"}]},
		{"id":"ParseCmd.c:disallowed","vals":[{"str":"disabled"}]},
		{"id":"ParseCmd.c:spelldisabled","vals":[{"str":"disable %s"}]}
	]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := sm.ReadJSON(catalog); err != nil {
		t.Fatal(err)
	}
	oldServer, oldConsole, oldExec := noxServer, noxConsole, legacy.ExecConsoleCmd
	t.Cleanup(func() { noxServer, noxConsole, legacy.ExecConsoleCmd = oldServer, oldConsole, oldExec })
	active, owner := NewServer(nil, nil, sm), NewServer(nil, nil, sm)
	t.Cleanup(active.Close)
	t.Cleanup(owner.Close)
	for _, s := range []*Server{active, owner} {
		s.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	}
	consoleCommandTestReadSpells(t, active, things.Spell{ID: "SPELL_FIREBALL", Title: "TestActiveFire", ManaCost: 4})
	consoleCommandTestReadSpells(t, owner, things.Spell{ID: "SPELL_FIREBALL", Title: "TestOwnerFire", ManaCost: 8})
	noxServer, noxConsole, legacy.ExecConsoleCmd = active, c, execConsoleCmd
	if err := os.WriteFile(filepath.Join(dir, "owner.rul"), []byte("SET SPELL SPELL_FIREBALL off\nLIST SPELLS\nLIST SPELLS IDS\n"), 0600); err != nil {
		t.Fatal(err)
	}
	legacy.LoadMapRulesInWorld_4D0550(owner, filepath.Join(dir, "owner.map"))
	if !active.Spells.IsEnabled_424B70(spell.SPELL_FIREBALL) || owner.Spells.IsEnabled_424B70(spell.SPELL_FIREBALL) {
		t.Fatal("rule command changed the wrong world's allowance")
	}
	if got := strings.Join(output.lines, "\n"); strings.Count(got, "Owner Fire") != 2 ||
		!strings.Contains(got, "Cost:008, disabled") || strings.Contains(got, "Active Fire") {
		t.Fatalf("rule output = %q, want both listings from the owning world", got)
	}
}

func TestMapRuleConsoleRosterUsesTheOwningWorld(t *testing.T) {
	consoleCommandTestFlags(t)
	noxflags.SetGame(noxflags.GameHost)
	c, output := consoleCommandTestConsole(t)
	sm := c.Strings()
	dir := t.TempDir()
	catalog := filepath.Join(dir, "roster.json")
	if err := os.WriteFile(catalog, []byte(`{"entries":[
		{"id":"ParseCmd.c:userslist","vals":[{"str":"Users"}]},
		{"id":"ParseCmd.c:SysMuted","vals":[{"str":"server muted"}]},
		{"id":"ParseCmd.c:ClientMuted","vals":[{"str":"local muted"}]},
		{"id":"ParseCmd.c:Muted","vals":[{"str":"Muted %s"}]}
	]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := sm.ReadJSON(catalog); err != nil {
		t.Fatal(err)
	}
	oldServer, oldConsole, oldExec := noxServer, noxConsole, legacy.ExecConsoleCmd
	t.Cleanup(func() { noxServer, noxConsole, legacy.ExecConsoleCmd = oldServer, oldConsole, oldExec })
	active, owner := NewServer(nil, nil, sm), NewServer(nil, nil, sm)
	t.Cleanup(active.Close)
	t.Cleanup(owner.Close)
	owner.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameClient | noxflags.GameModeArena
	for _, s := range []*Server{active, owner} {
		peer := s.Players.ByIndRaw(1)
		peer.Active, peer.PlayerInd = 1, 1
		peer.SetName("Peer")
		other := s.Players.ByIndRaw(2)
		other.Active, other.PlayerInd = 1, 2
		other.SetName("ActiveOnly")
	}
	owner.Players.ByIndRaw(2).SetName("OwnerOnly")
	noxServer, noxConsole, legacy.ExecConsoleCmd = active, c, execConsoleCmd
	if err := os.WriteFile(filepath.Join(dir, "owner.rul"), []byte("MUTE peer\nMUTE ALL OwnerOnly\nLIST USERS\n"), 0600); err != nil {
		t.Fatal(err)
	}
	legacy.LoadMapRulesInWorld_4D0550(owner, filepath.Join(dir, "owner.map"))
	if got := owner.Players.ByIndRaw(1).StatusFlags; got != server.PlayerStatusClientMuted {
		t.Errorf("owning world's local mute status = %#x", got)
	}
	if got := owner.Players.ByIndRaw(2).StatusFlags; got != server.PlayerStatusServerMuted {
		t.Errorf("owning world's server mute status = %#x", got)
	}
	if active.Players.ByIndRaw(1).StatusFlags != 0 || active.Players.ByIndRaw(2).StatusFlags != 0 {
		t.Error("rule commands changed the active world's roster")
	}
	wantRows := []string{"Muted peer", "Muted OwnerOnly", "Users", "Peer, local muted", "OwnerOnly, server muted"}
	if !slices.Equal(output.lines, wantRows) {
		t.Errorf("rule output = %q, want %q", output.lines, wantRows)
	}
}

func TestConsoleLogFileStopAndMMX(t *testing.T) {
	consoleCommandTestFlags(t)
	c, output := consoleCommandTestConsole(t)
	if logFile != nil {
		t.Fatal("test requires an unconfigured log file")
	}
	t.Cleanup(closeLog)
	path := filepath.Join(t.TempDir(), "console log.txt")
	if err := os.WriteFile(path, []byte("old log\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if !consoleCommandTestExec(c, `LOG FILE "`+path+`"`) || !noxflags.HasEngine(noxflags.EngineLogToFile) {
		t.Fatal("file logging not enabled")
	}
	_, _ = (fileLogWriter{}).Write([]byte("new log\n"))
	previous := logFile
	lines := len(output.lines)
	// A directory cannot be opened for writing, even by a privileged user.
	if !consoleCommandTestExec(c, `LOG FILE "`+filepath.Dir(path)+`"`) || len(output.lines) == lines ||
		logFile != previous || !noxflags.HasEngine(noxflags.EngineLogToFile) {
		t.Fatal("failed replacement lost the stream, logging flag or error message")
	}
	if _, err := (fileLogWriter{}).Write([]byte("continued\n")); err != nil {
		t.Fatal(err)
	}
	noxflags.SetEngine(noxflags.EngineLogToConsole)
	if !consoleCommandTestExec(c, "LOG STOP") || logFile != nil || noxflags.HasEngine(noxflags.EngineLogToFile|noxflags.EngineLogToConsole) {
		t.Fatal("log stop failed")
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "old log\nnew log\ncontinued\n" {
		t.Fatalf("log lost content: %q %v", got, err)
	}
	if consoleLogFile_441870(context.Background(), c, nil) || consoleLogStop_4418F0(context.Background(), c, []string{"invalid"}) {
		t.Fatal("log arity")
	}
	mmx := &mmxRenderingEnabled_699160
	oldMMX := *mmx
	t.Cleanup(func() { *mmx = oldMMX })
	for _, enabled := range []uint32{0, 1} {
		*mmx = enabled
		if !consoleCommandTestExec(c, "SHOW MMX") {
			t.Fatal("mmx command missing")
		}
		id := strman.ID("MMXNotEnabled")
		if enabled != 0 {
			id = "MMXEnabled"
		}
		if got := output.lines[len(output.lines)-1]; got != c.Strings().GetStringInFile(id, "parsecmd.c") {
			t.Fatalf("MMX status = %q", got)
		}
	}
}
