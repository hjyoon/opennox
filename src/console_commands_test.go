package opennox

import (
	"context"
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

func TestConsoleSetNameAndQuotedMacro(t *testing.T) {
	c, _ := consoleCommandTestConsole(t)
	oldName := legacy.ServerName_40A4C0()
	t.Cleanup(func() { legacy.SetServerName_40A440(oldName) })
	for _, name := range []string{"Red Dragon", "한글 서버", strings.Repeat("한", 10), "abcdefghijklmnop"} {
		if !consoleCommandTestExec(c, `SET NAME "`+name+`"`) {
			t.Fatal("name command was rejected")
		}
		got := legacy.ServerName_40A4C0()
		if !utf8.ValidString(got) || len(got) > 15 || !strings.HasPrefix(name, got) {
			t.Fatalf("unsafe server name: %q from %q", got, name)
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
	consoleCommandTestExec(c, "list users")
	if got := strings.Join(output.lines, "\n"); !strings.Contains(got, "Red Dragon") || !strings.Contains(got, "Host") {
		t.Fatalf("native users missing: %q", got)
	}
}

func TestConsoleSetSpellAndSparseList(t *testing.T) {
	consoleCommandTestFlags(t)
	c, output := consoleCommandTestConsole(t)
	s := NewServer(nil, nil, strman.New())
	oldServer := noxServer
	noxServer = s
	t.Cleanup(func() { s.Close(); noxServer = oldServer })
	dir, oldData := t.TempDir(), datapath.Data()
	datapath.SetData(dir)
	t.Cleanup(func() { datapath.SetData(oldData) })
	defs := []things.Spell{{ID: "SPELL_MAGIC_MISSILE", ManaCost: 5, Title: "MagicTitle"}, {ID: spell.ID(132).String(), ManaCost: 9, Title: "BallTitle"}}
	if err := things.WriteSpellsYAML(filepath.Join(dir, "spells.yml"), defs); err != nil {
		t.Fatal(err)
	}
	data, _ := alloc.MakeHigh([]byte{}, 4) // An empty original SPEL section, skipped in favour of YAML.
	f := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
	t.Cleanup(f.Free)
	if err := s.Spells.Read(f, nil, false); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{`set spell SPELL_MAGIC_MISSILE OFF`, `set spell MagicTitle ON`, `set spell spell_magic_missile off`} {
		if !consoleCommandTestExec(c, input) {
			t.Fatalf("rejected %q", input)
		}
	}
	if s.Spells.DefByInd(spell.SPELL_MAGIC_MISSILE).Enabled {
		t.Fatal("spell disable did not apply")
	}
	noxflags.SetGame(noxflags.GameModeChat)
	consoleCommandTestExec(c, "set spell SPELL_MAGIC_MISSILE on")
	if s.Spells.DefByInd(spell.SPELL_MAGIC_MISSILE).Enabled {
		t.Fatal("chat-only gate bypassed")
	}
	noxflags.UnsetGame(noxflags.GameModeChat)
	s.Spells.Enable(132, false)
	noxflags.SetGame(noxflags.GameModeFlagBall)
	consoleCommandTestExec(c, "set spell "+spell.ID(132).String()+" on")
	if s.Spells.DefByInd(132).Enabled {
		t.Fatal("flagball forbidden spell enabled")
	}
	consoleCommandTestExec(c, "list spells")
	if got := strings.Join(output.lines, "\n"); !strings.Contains(got, "132\t"+spell.ID(132).String()) {
		t.Fatalf("sparse list used enumeration instead of spell ID: %q", got)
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
	noxflags.SetEngine(noxflags.EngineLogToConsole)
	if !consoleCommandTestExec(c, "LOG STOP") || logFile != nil || noxflags.HasEngine(noxflags.EngineLogToFile|noxflags.EngineLogToConsole) {
		t.Fatal("log stop failed")
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "old log\nnew log\n" {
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
