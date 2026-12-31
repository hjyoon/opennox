package opennox

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/noxnet/netmsg"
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

func TestLoadedMapConsoleRulesUseTheLoadingWorld(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	oldServer, oldConsole, oldData := noxServer, noxConsole, datapath.Data()
	oldMode, oldInternet := legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	oldPasswordPrompt := consoleWaitSysOpPass
	t.Cleanup(func() {
		noxServer, noxConsole = oldServer, oldConsole
		consoleWaitSysOpPass = oldPasswordPrompt
		datapath.SetData(oldData)
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
	})
	noxConsole, _ = consoleCommandTestConsole(t)
	consoleWaitSysOpPass = false
	dir := t.TempDir()
	t.Chdir(dir)
	datapath.SetData(dir)
	const mapName = "rularena"
	writeCatalogTestMap(t, mapName, &maps.MapInfo{Format: 3, Flags: uint32(mapModeArena)})
	mapDir := datapath.Maps(mapName)
	writeRules := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeRules(filepath.Join(mapDir, "user.rul"), "[FLAGBALL]\nset weapon WarHammer off\n"+
		"[DEATHMATCH]\nset spell SPELL_MAGIC_MISSILE off\nset weapon WarHammer off\n"+
		"set spell SPELL_WALL on\nset armor SteelShield off\nset weapon respawn OFF\n")
	writeRules(filepath.Join(mapDir, mapName+".rul"), "[DEATHMATCH]\nset weapon WarHammer on\n")
	writeRules("internet.rul", "[DEATHMATCH]\nset weapon WarHammer on\n")
	if err := things.WriteSpellsYAML(datapath.Data("spells.yml"), []things.Spell{
		{ID: spell.SPELL_MAGIC_MISSILE.String(), Flags: things.SpellClassWizard},
		{ID: spell.SPELL_WALL.String(), Flags: things.SpellClassWizard},
	}); err != nil {
		t.Fatal(err)
	}

	active, loading := server.New(nil, nil, strman.New()), server.New(nil, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(loading.Close)
	noxServer = &Server{Server: active}
	legacy.SetConnectionMode_43AF50(1)
	active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeFlagBall
	loading.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	for _, world := range []*server.Server{active, loading} {
		world.FreeObjectTypes()
		t.Cleanup(world.FreeObjectTypes)
		for _, name := range []string{"WarHammer", "SteelShield"} {
			if err := world.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
				t.Fatal(err)
			}
			world.Types.ByID(name).SetAllowed(true)
		}
		world.InitializeWeaponTypeTable_4157C0()
		world.InitializeArmorTypeTable_415AB0()
		data, _ := alloc.MakeHigh([]byte{}, 4) // Empty SPEL data is skipped when spells.yml exists.
		file := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
		err := world.Spells.Read(file, nil, false)
		file.Free()
		if err != nil {
			t.Fatal(err)
		}
		world.Spells.Enable(spell.SPELL_WALL, false)
	}
	legacy.SelectMapFilenameInWorld_409D70(loading, mapName+maps.Ext)
	legacy.ClearServerSettingsDirty_40A690()
	s := &Server{Server: loading}
	mapPath := filepath.Join(mapDir, mapName+maps.Ext)
	s.applyLoadedServerMapRules_4CF8E0(mapPath)

	if loading.Spells.DefByInd(spell.SPELL_MAGIC_MISSILE).Enabled ||
		!loading.Spells.DefByInd(spell.SPELL_WALL).Enabled ||
		loading.Types.ByID("WarHammer").Allowed() || loading.Types.ByID("SteelShield").Allowed() {
		t.Error("the loading world did not apply its spell, weapon, and armor rules")
	}
	if legacy.ServerRuleFlagsInWorld_409E60(loading)&legacy.ServerRuleItemRespawn == 0 {
		t.Error("weapon respawn OFF must set the original respawn bit")
	}
	live := legacy.GameSettingsRecordInWorld_416590(loading, server.GameSettingsLiveRecordIndex)
	options := legacy.GameSettingsRecordInWorld_416590(loading, server.GameSettingsOptionsRecordIndex)
	weaponBit := loading.Weapons.WeaponEquipBitForThingID_415910("WarHammer")
	armorBit := loading.Armor.ArmorEquipBitForThingID_415DF0("SteelShield")
	if live.AllowedSpellMask.Allows(spell.SPELL_MAGIC_MISSILE) ||
		live.AllowedWeaponMask.Allows(weaponBit) || live.AllowedArmorMask&armorBit != 0 ||
		live.PE32Bytes() != options.PE32Bytes() {
		t.Error("the loading world's packed records do not contain the new rules")
	}
	if !active.Spells.DefByInd(spell.SPELL_MAGIC_MISSILE).Enabled ||
		active.Spells.DefByInd(spell.SPELL_WALL).Enabled ||
		!active.Types.ByID("WarHammer").Allowed() || !active.Types.ByID("SteelShield").Allowed() ||
		legacy.ServerRuleFlagsInWorld_409E60(active) != 0 || legacy.ServerSettingsDirty_40A680() != 0 {
		t.Error("the map rules changed the active world")
	}

	// The other world now hosts a Westwood game while the active app is in the editor.
	legacy.SetConnectionMode_43AF50(0)
	active.GameFlags.Flags_5D53A4 = noxflags.GameMapEditor
	loading.ConnectionMode_59C56C = 1
	loading.Spells.Enable(spell.SPELL_MAGIC_MISSILE, true)
	loading.Types.ByID("WarHammer").SetAllowed(true)
	loading.Types.ByID("SteelShield").SetAllowed(true)
	consoleWaitSysOpPass = true
	activePublished := *active.PublishedSettings_62F0D0().PublishedMapRules_62F13F()
	s.applyLoadedServerMapRules_4CF8E0(mapPath)

	published := loading.PublishedSettings_62F0D0().GameSettingsRecord()
	if !published.AllowedSpellMask.Allows(spell.SPELL_MAGIC_MISSILE) ||
		!published.AllowedWeaponMask.Allows(weaponBit) || published.AllowedArmorMask&armorBit == 0 ||
		live.AllowedSpellMask.Allows(spell.SPELL_MAGIC_MISSILE) ||
		!live.AllowedWeaponMask.Allows(weaponBit) || live.AllowedArmorMask&armorBit != 0 ||
		live.PE32Bytes() != options.PE32Bytes() {
		t.Error("Westwood publication did not precede the local and Internet rule changes")
	}
	if !consoleWaitSysOpPass || *active.PublishedSettings_62F0D0().PublishedMapRules_62F13F() != activePublished {
		t.Error("the other world's rules changed the active app's prompt or published settings")
	}

	active.GameFlags.Flags_5D53A4 = noxflags.GameHost
	loading.GameFlags.Flags_5D53A4 |= noxflags.GameMapEditor
	loading.Spells.Enable(spell.SPELL_MAGIC_MISSILE, true)
	loadingPublished := *loading.PublishedSettings_62F0D0().PublishedMapRules_62F13F()
	s.applyLoadedServerMapRules_4CF8E0(mapPath)
	if !loading.Spells.DefByInd(spell.SPELL_MAGIC_MISSILE).Enabled ||
		*loading.PublishedSettings_62F0D0().PublishedMapRules_62F13F() != loadingPublished {
		t.Error("the loading world's editor flag did not skip map rules")
	}
}

func TestLoadedMapRefreshesAndCopiesTheOwnersSettings(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previousServer, previousData := noxServer, datapath.Data()
	previousMode, previousInternet := legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	t.Cleanup(func() {
		noxServer = previousServer
		datapath.SetData(previousData)
		legacy.SetConnectionMode_43AF50(int(previousMode))
		legacy.SetInternetGameFlag_85B7B0(previousInternet)
	})
	dir := t.TempDir()
	datapath.SetData(dir)
	writeCatalogTestMap(t, "chamber", &maps.MapInfo{Format: 3, Flags: uint32(mapModeElimination)})
	active, loading := server.New(nil, nil, strman.New()), server.New(nil, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(loading.Close)
	noxServer = &Server{Server: active}
	legacy.SetConnectionMode_43AF50(0)
	active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena | noxflags.GameSuddenDeath
	active.GameFlags.CountdownOverride_5D539C = true
	loading.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeElimination | noxflags.GameSuddenDeath
	loading.GameFlags.CountdownOverride_5D539C = true
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	legacy.SelectMapFilenameInWorld_409D70(loading, "chamber.map")
	*loading.GameSettingsIndexWord_62F17C() = server.GameSettingsOptionsRecordIndex
	const mode = uint16(noxflags.GameModeElimination)
	live := legacy.GameSettingsRecordInWorld_416590(loading, server.GameSettingsLiveRecordIndex)
	options := legacy.GameSettingsRecordInWorld_416590(loading, server.GameSettingsOptionsRecordIndex)
	options.GameFlags = mode
	legacy.GameSettingsRecordInWorld_416590(loading, 2).MapAndServerName[0] = 0x7a
	copy(loading.ServerNameBuffer_5D4AC0()[:], "Second Host")
	legacy.SetGameModeScoreLimitInWorld_409FB0(loading, mode, 31)
	*legacy.GameModeTimeLimitCellInWorld_5D5340(loading, int16(mode)) = 4
	loading.PublishedSettings_62F0D0().DisplayModeAndFlags = server.ServerLimitMaxRes | 3
	active.PublishedSettings_62F0D0().CurrentPlayerCount = 9
	*active.GameSettingsDirtyWord_62F180() = 0x87654321
	activeSettings := bytes.Clone(active.PackedGameSettings_62F048())
	activeFlags := active.GameFlags

	s := &Server{Server: loading}
	s.applyLoadedServerMapRules_4CF8E0(filepath.Join(dir, "maps", "chamber", "chamber.map"))

	if live.MapName() != "chamber" || live.ScoreLimit != 31 || live.TimeLimitMinutes != 4 ||
		string(bytes.TrimRight(live.MapAndServerName[server.SettingsMapNameSize:], "\x00")) != "Second Host" ||
		live.GameFlags&uint16(noxflags.GameModeMask) != mode {
		t.Errorf("loaded settings = map %q, name %q, score %d, time %d, mode %#x",
			live.MapName(), live.MapAndServerName[server.SettingsMapNameSize:], live.ScoreLimit, live.TimeLimitMinutes, live.GameFlags)
	}
	if live.PE32Bytes() != options.PE32Bytes() || legacy.GameSettingsRecordInWorld_416590(loading, 2).MapAndServerName[0] != 0x7a {
		t.Error("settings copy must write one packed record in the loading world")
	}
	if loading.GameFlags.Flags_5D53A4.Has(noxflags.GameSuddenDeath) || loading.GameFlags.CountdownOverride_5D539C ||
		*loading.GameSettingsDirtyWord_62F180() != 1 || loading.PublishedSettings_62F0D0().DisplayModeAndFlags != server.ServerLimitMaxRes|3 {
		t.Error("loading world retained sudden death, missed the settings update, or changed display metadata")
	}
	if !bytes.Equal(active.PackedGameSettings_62F048(), activeSettings) || active.GameFlags != activeFlags ||
		*active.GameSettingsDirtyWord_62F180() != 0x87654321 {
		t.Error("loading another map changed the active world's flags or settings")
	}
}

func TestLoadedMapConsoleMatchSettingsBelongToTheLoadingWorld(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	oldClient, oldGamma := noxClient, noxVideoGamma
	t.Cleanup(func() { noxClient, noxVideoGamma = oldClient, oldGamma })
	noxClient = new(Client)
	setGammaSlider(50)
	oldServer, oldConsole, oldData := noxServer, noxConsole, datapath.Data()
	oldMode, oldInternet := legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	t.Cleanup(func() {
		noxServer, noxConsole = oldServer, oldConsole
		datapath.SetData(oldData)
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
	})
	noxConsole, _ = consoleCommandTestConsole(t)
	datapath.SetData(t.TempDir())
	const name = "rulecfg"
	writeCatalogTestMap(t, name, &maps.MapInfo{Format: 3, Flags: uint32(mapModeElimination)})
	mapDir := datapath.Maps(name)
	const rules = `[ELIMINATION]
GAMMA 77
set savedebugcmd
set time 260
set lessons 65560
set players 30
set cycle off
`
	nested := filepath.Join(mapDir, "nested rules.rul")
	if err := os.WriteFile(nested, []byte("gamma 95\nset name \"Second Host\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mapDir, "user.rul"), []byte(rules+"execrul \""+nested+"\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	active, loading := server.New(nil, nil, strman.New()), server.New(nil, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(loading.Close)
	noxServer = &Server{Server: active}
	legacy.SetConnectionMode_43AF50(2)
	active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	loading.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeElimination
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	const arena, elimination = uint16(noxflags.GameModeArena), uint16(noxflags.GameModeElimination)
	legacy.ActiveGameSettingsRecordInWorld_4165B0(active).GameFlags = arena
	legacy.ActiveGameSettingsRecordInWorld_4165B0(loading).GameFlags = elimination
	legacy.SelectMapFilenameInWorld_409D70(loading, name+maps.Ext)
	legacy.SetServerName_40A440("First Host")
	legacy.SetServerPlayerLimit_409F80(16)
	legacy.SetMapCycleEnabledInWorld_4D0D90(active, 1)
	legacy.SetMapCycleEnabledInWorld_4D0D90(loading, 1)
	legacy.ClearServerSettingsDirty_40A690()

	s := &Server{Server: loading}
	s.applyLoadedServerMapRules_4CF8E0(filepath.Join(mapDir, name+maps.Ext))

	if got := getGammaSlider(); got != 50 {
		t.Errorf("loading another world changed the active display gamma from 50 to %d", got)
	}
	if noxflags.HasEngine(noxflags.EngineSaveDebug) {
		t.Error("loading another world enabled the application's save debugging")
	}
	timeLimit := legacy.GameModeTimeLimitCellInWorld_5D5340(loading, int16(elimination))
	scoreLimit := legacy.GameModeScoreLimitInWorld_40A020(loading, elimination)
	if *timeLimit != 4 || scoreLimit != 24 || legacy.ServerPlayerLimitInWorld_409FA0(loading) != 30 ||
		legacy.ServerNameInWorld_40A4C0(loading) != "Second Host" || legacy.MapCycleEnabledInWorld_4D0D70(loading) != 0 ||
		loading.MatchTimer.DeadlineMillis() == 0 {
		t.Errorf("loading world: time %d, score %d, limit %d, name %q, cycle %d, deadline %d",
			*timeLimit, scoreLimit, legacy.ServerPlayerLimitInWorld_409FA0(loading), legacy.ServerNameInWorld_40A4C0(loading),
			legacy.MapCycleEnabledInWorld_4D0D70(loading), loading.MatchTimer.DeadlineMillis())
	}
	if *legacy.GameModeTimeLimitCellInWorld_5D5340(active, int16(arena)) != 0 || legacy.GameModeScoreLimitInWorld_40A020(active, arena) != 0 ||
		legacy.ServerPlayerLimit_409FA0() != 16 || legacy.ServerName_40A4C0() != "First Host" ||
		legacy.MapCycleEnabled_4D0D70() != 1 || legacy.ServerSettingsDirty_40A680() != 0 || active.MatchTimer.DeadlineMillis() != 0 {
		t.Error("user.rul updated settings in the active world")
	}
	live := legacy.GameSettingsRecordInWorld_416590(loading, server.GameSettingsLiveRecordIndex)
	if live.TimeLimitMinutes != 4 || live.ScoreLimit != 24 || loading.PublishedSettings_62F0D0().MaxPlayerCount != 30 {
		t.Error("the loading world's updated match limits were not reflected in its settings")
	}

	const extremeLimits = "[ELIMINATION]\nset time 2147483648\nset lessons -2147483649\nset players 2147483648\n"
	if err := os.WriteFile(filepath.Join(mapDir, "user.rul"), []byte(extremeLimits), 0o600); err != nil {
		t.Fatal(err)
	}
	s.applyLoadedServerMapRules_4CF8E0(filepath.Join(mapDir, name+maps.Ext))
	if *timeLimit != 255 || live.ScoreLimit != 0 || legacy.ServerPlayerLimitInWorld_409FA0(loading) != 999 {
		t.Errorf("Win32 decimal saturation: time %d, score %d, players %d", *timeLimit, live.ScoreLimit,
			legacy.ServerPlayerLimitInWorld_409FA0(loading))
	}

	activeRules := filepath.Join(t.TempDir(), "active")
	if err := os.WriteFile(activeRules+".rul", []byte("gamma 77\nset savedebugcmd\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	legacy.LoadMapRulesInWorld_4D0550(&Server{Server: active}, activeRules+maps.Ext)
	if getGammaSlider() != 77 || !noxflags.HasEngine(noxflags.EngineSaveDebug) {
		t.Error("the active world's rules could not run display and application commands")
	}
}

func TestLoadedMapConsoleRuleFlagsBelongToTheLoadingWorld(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	oldServer, oldConsole, oldData := noxServer, noxConsole, datapath.Data()
	oldExec := legacy.ExecConsoleCmd
	oldMode, oldInternet := legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	t.Cleanup(func() {
		noxServer, noxConsole, legacy.ExecConsoleCmd = oldServer, oldConsole, oldExec
		datapath.SetData(oldData)
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
	})
	noxConsole, _ = consoleCommandTestConsole(t)
	noxflags.SetEngine(noxflags.EngineNoRendering)
	datapath.SetData(t.TempDir())
	const name = "rulebits"
	writeCatalogTestMap(t, name, &maps.MapInfo{Format: 3, Flags: uint32(mapModeChat)})
	mapDir := datapath.Maps(name)
	const rules = `[COMMON]
set monsters off
set monsters respawn OFF
set weapons on
set staffs off
set mode Elimination
`
	if err := os.WriteFile(filepath.Join(mapDir, "user.rul"), []byte(rules), 0o600); err != nil {
		t.Fatal(err)
	}
	active, loading := server.New(nil, nil, strman.New()), server.New(nil, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(loading.Close)
	noxServer = &Server{Server: active}
	legacy.SetConnectionMode_43AF50(2)
	const arena, elimination = uint16(noxflags.GameModeArena), uint16(noxflags.GameModeElimination)
	const initialFlags = 4 | 16
	for _, world := range []*server.Server{active, loading} {
		world.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
		world.ServerRuleWords().Flags_5D5330 = initialFlags
		legacy.GameSettingsRecordInWorld_416590(world, server.GameSettingsOptionsRecordIndex).GameFlags = arena
	}
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	legacy.ClearServerSettingsDirty_40A690()
	legacy.SelectMapFilenameInWorld_409D70(loading, name+maps.Ext)
	var selectedMode uint16
	legacy.ExecConsoleCmd = func(ctx context.Context, text string) bool {
		ok := execConsoleCmd(ctx, text)
		if text == "set mode Elimination" {
			selectedMode = legacy.GameSettingsRecordInWorld_416590(loading, server.GameSettingsOptionsRecordIndex).GameFlags
		}
		return ok
	}

	s := &Server{Server: loading}
	s.applyLoadedServerMapRules_4CF8E0(filepath.Join(mapDir, name+maps.Ext))
	if got := legacy.ServerRuleFlagsInWorld_409E60(loading); got != 1|8 {
		t.Errorf("loading match rule flags = %#x, want %#x", got, 1|8)
	}
	if selectedMode != elimination ||
		legacy.GameSettingsRecordInWorld_416590(loading, server.GameSettingsOptionsRecordIndex).GameFlags&uint16(noxflags.GameModeMask) != elimination {
		t.Errorf("map rules selected mode %#x in Chat, want %#x", selectedMode, elimination)
	}
	if legacy.ServerRuleFlagsInWorld_409E60(active) != initialFlags || legacy.ServerSettingsDirty_40A680() != 0 ||
		legacy.GameSettingsRecordInWorld_416590(active, server.GameSettingsOptionsRecordIndex).GameFlags != arena {
		t.Error("map rule commands modified the active world's rule flags or pending game mode")
	}
}

func TestLoadedWOLMapPublishesRulesBeforeMapRuleFile(t *testing.T) {
	core := server.NewHigh(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(core.Close)
	s := &Server{Server: core}

	oldServer, oldCommand := noxServer, legacy.ExecConsoleCmd
	oldMode, oldInternet := legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	oldFlags, oldMap := noxflags.GetGame(), legacy.CurrentMapFilename_409B30()
	oldCycle := legacy.MapCycleEnabled_4D0D70()
	settings := memmap.Slice(0x5D4594, legacy.GameSettingsRecordTableOffset_62F048)[:0x62F18C-0x62F048]
	oldSettings := bytes.Clone(settings)
	oldIndex, oldListing := legacy.ActiveGameSettingsIndex_416580(), legacy.WOLGameListingUpdatePending_416650()
	questSelected := memmap.PtrUint32(0x5D4594, legacy.QuestModeSelectionOffset_750454)
	oldQuestSelected := *questSelected
	const arena = uint16(noxflags.GameModeArena)
	oldScore := legacy.GameModeScoreLimit_40A020(arena)
	oldDirty := legacy.ServerSettingsDirty_40A680()
	t.Cleanup(func() {
		legacy.SetGameModeScoreLimit_409FB0(arena, uint16(oldScore))
		if oldDirty == 0 {
			legacy.ClearServerSettingsDirty_40A690()
		}
		noxServer, legacy.ExecConsoleCmd = oldServer, oldCommand
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
		legacy.SetCurrentMapFilename_409D70(oldMap)
		legacy.SetMapCycleEnabled_4D0D90(oldCycle)
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		copy(settings, oldSettings)
		legacy.SetActiveGameSettingsIndex_62F17C(oldIndex)
		legacy.SetWOLGameListingUpdatePending_62F188(int32(oldListing))
		*questSelected = oldQuestSelected
	})

	noxServer = s
	legacy.SetConnectionMode_43AF50(1)
	legacy.SetCurrentMapFilename_409D70("pubcheck.map")
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameOnline | noxflags.GameModeArena | noxflags.GameSuddenDeath)
	*questSelected = 0
	legacy.SetActiveGameSettingsIndex_62F17C(0)
	legacy.SetGameModeScoreLimit_409FB0(arena, 17)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "user.rul"), []byte("[DEATHMATCH]\nCHANGE_SCORE_LIMIT\n"), 0600); err != nil {
		t.Fatal(err)
	}

	published := getServerSettings().GameSettingsRecord()
	published.ScoreLimit = 0
	calls := 0
	legacy.ExecConsoleCmd = func(_ context.Context, cmd string) bool {
		calls++
		if cmd != "CHANGE_SCORE_LIMIT" || published.MapName() != "pubcheck" || published.ScoreLimit != 17 {
			t.Fatalf("rule file saw command %q and published rules %q/%d", cmd, published.MapName(), published.ScoreLimit)
		}
		if noxflags.HasGame(noxflags.GameSuddenDeath) {
			t.Fatal("map rule applied before sudden death was cleared")
		}
		legacy.SetGameModeScoreLimit_409FB0(arena, 23)
		return true
	}

	s.applyLoadedServerMapRules_4CF8E0(filepath.Join(dir, "pubcheck.map"))

	if limit := gameSettingsRecord_416590(0).ScoreLimit; calls != 1 || limit != 23 || published.ScoreLimit != 17 {
		t.Fatalf("rule file calls=%d, live limit=%d, published limit=%d", calls, limit, published.ScoreLimit)
	}
}

func TestWOLMapTransitionUpdatesLocalState(t *testing.T) {
	const ladders = noxflags.GameIndividualLadder | noxflags.GameClanLadder
	oldServer, oldMode, oldInternet := noxServer, legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	oldFlags, oldGameplay := noxflags.GetGame(), noxflags.GetGamePlay()
	oldSlots := legacyInputSlotFrames_62EFD8
	const settingsSize = 0x62F179 - 0x62F048
	settings := memmap.Slice(0x5D4594, legacy.GameSettingsRecordTableOffset_62F048)[:settingsSize]
	oldSettings := bytes.Clone(settings)
	questSelection := memmap.PtrUint32(0x5D4594, legacy.QuestModeSelectionOffset_750454)
	oldQuestSelection := *questSelection
	*questSelection = 0
	t.Cleanup(func() {
		noxServer = oldServer
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(oldGameplay)
		legacyInputSlotFrames_62EFD8 = oldSlots
		copy(settings, oldSettings)
		*questSelection = oldQuestSelection
	})

	for _, tc := range []struct {
		name       string
		connection int
		flags      noxflags.GameFlag
		wantFlags  noxflags.GameFlag
		resetTeams bool
		markFrame  bool
	}{
		{"network chat", 0, noxflags.GameModeChat | ladders, noxflags.GameModeChat | ladders, false, false},
		{"other connection", 2, noxflags.GameModeChat | ladders, noxflags.GameModeChat | ladders, false, false},
		{"individual chat", 1, noxflags.GameModeChat | noxflags.GameIndividualLadder, noxflags.GameModeChat, false, false},
		{"clan chat", 1, noxflags.GameModeChat | ladders, noxflags.GameModeChat, true, false},
		{"westwood quest", 1, noxflags.GameModeQuest | ladders, noxflags.GameModeQuest | ladders, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			core := server.NewHigh(nil, console.NewMultiPrinter(), strman.New())
			t.Cleanup(core.Close)
			s := &Server{Server: core}
			noxServer = s
			legacy.SetConnectionMode_43AF50(tc.connection)
			noxflags.ResetGame()
			noxflags.SetGame(noxflags.GameHost | tc.flags)
			const gameplay = noxflags.GameplayUseTeams | noxflags.GameplayAutoAssignTeams
			noxflags.UnsetGamePlay(noxflags.GetGamePlay())
			noxflags.SetGamePlay(gameplay)
			core.Teams.GetOrCreate(1)
			core.Teams.GetOrCreate(2)
			const frame = ^uint32(0)
			core.SetFrame(frame)
			var slots [legacyInputSlotCount]uint32
			slots[legacy.WOLStatsReportInputSlot] = 21
			legacyInputSlotFrames_62EFD8 = slots
			if tc.markFrame {
				slots[legacy.WOLStatsReportInputSlot] = frame
			}

			resets := 0
			core.NetSendPacketXxx = func(recipient int, packet []byte, object *server.Object, remove, sequence int) int {
				if !bytes.Equal(packet, []byte{byte(netmsg.MSG_TEAM_MSG), 7}) ||
					recipient != server.ImportantExcludeRecipient|server.HostPlayerIndex ||
					object != nil || remove != 1 || sequence != server.ImportantPacketSequenced {
					t.Fatalf("team reset sent to %d with packet %x and queue arguments %p/%d/%d", recipient, packet, object, remove, sequence)
				}
				if core.Teams.Count() != 0 || !noxflags.HasGame(noxflags.GameClanLadder) {
					t.Fatal("team reset must follow team retirement and precede clearing the ladder flags")
				}
				if getServerSettings().GameSettingsRecord().GameFlags&uint16(noxflags.GameClanLadder) == 0 {
					t.Fatal("team reset preceded publication of the clan rules")
				}
				resets++
				return 1
			}
			s.updateWOLMapTransitionState_4D29CF()
			if got := noxflags.GetGame(); got != noxflags.GameHost|tc.wantFlags {
				t.Fatalf("game flags = %v, want %v", got, noxflags.GameHost|tc.wantFlags)
			}
			wantTeams, wantResets, wantGameplay := 2, 0, gameplay
			if tc.resetTeams {
				wantTeams, wantResets = 0, 1
				wantGameplay &^= noxflags.GameplayUseTeams
			}
			if got := core.Teams.Count(); got != wantTeams || resets != wantResets || noxflags.GetGamePlay() != wantGameplay {
				t.Fatalf("team count, resets, gameplay = %d, %d, %v, want %d, %d, %v",
					got, resets, noxflags.GetGamePlay(), wantTeams, wantResets, wantGameplay)
			}
			if got := legacyInputSlotFrames_62EFD8; got != slots {
				t.Fatalf("input slots = %v, want %v", got, slots)
			}
		})
	}
}

func TestWOLPeriodicGameStatsUsesOriginalModeAndClock(t *testing.T) {
	const lastFrame = ^uint32(0) - 90
	const gameStatsSequence = 0x6896B8 - 0x5D4594
	core := server.NewHigh(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(core.Close)
	core.SetTickRate(30)
	s := &Server{Server: core}

	oldServer, oldSlots := noxServer, legacyInputSlotFrames_62EFD8
	oldMode, oldInternet := legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	oldFlags, oldCount := noxflags.GetGame(), legacy.TrackedStatsPlayerCount_668DD0()
	stats := memmap.Slice(0x5D4594, 0x666B48-0x5D4594)[:0x6896C0-0x666B48]
	oldStats := bytes.Clone(stats)
	t.Cleanup(func() {
		noxServer, legacyInputSlotFrames_62EFD8 = oldServer, oldSlots
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		legacy.SetTrackedStatsPlayerCount_668DD0(oldCount)
		copy(stats, oldStats)
	})
	noxServer = s

	for _, tc := range []struct {
		name  string
		mode  int
		flags noxflags.GameFlag
		delay uint32
		mark  bool
		flush bool
	}{
		{"before deadline", 1, noxflags.GameOnline, 1799, false, false},
		{"at deadline", 1, noxflags.GameOnline, 1800, false, false},
		{"past deadline with frame wrap", 1, noxflags.GameOnline, 1801, true, true},
		{"Quest updates the slot without a bulk report", 1, noxflags.GameOnline | noxflags.GameModeQuest, 1801, true, false},
		{"Chat", 1, noxflags.GameOnline | noxflags.GameModeChat, 1801, false, false},
		{"offline", 1, 0, 1801, false, false},
		{"network mode", 0, noxflags.GameOnline, 1801, false, false},
		{"other connection mode", 2, noxflags.GameOnline, 1801, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			legacy.SetConnectionMode_43AF50(tc.mode)
			noxflags.ResetGame()
			noxflags.SetGame(tc.flags)
			legacy.SetTrackedStatsPlayerCount_668DD0(0)
			start := uint32(lastFrame)
			frame := start + tc.delay
			core.SetFrame(frame)
			const slot = legacy.WOLStatsReportInputSlot
			legacyInputSlotFrames_62EFD8[slot] = start
			sequence := memmap.PtrUint32(0x5D4594, gameStatsSequence)
			*sequence = 41

			s.flushPeriodicWOLGameStats_4D2AF5()

			wantFrame, wantSequence := start, uint32(41)
			if tc.mark {
				wantFrame = frame
			}
			if tc.flush {
				wantSequence++
			}
			if got := legacyInputSlotFrames_62EFD8[slot]; got != wantFrame || *sequence != wantSequence {
				t.Fatalf("report slot/sequence = %d/%d, want %d/%d", got, *sequence, wantFrame, wantSequence)
			}
		})
	}
}

func TestWOLMapTransitionPublishesAndRetiresOnlyTheRequestedWorld(t *testing.T) {
	legacy.InitBlobData()
	const ladders = noxflags.GameIndividualLadder | noxflags.GameClanLadder
	const chatFlags = noxflags.GameHost | noxflags.GameModeChat | ladders
	newWorld := func() *Server {
		core := server.New(nil, console.NewMultiPrinter(), strman.New())
		t.Cleanup(core.Close)
		host := &Server{Server: core}
		core.ExtServer = host
		core.GameFlags.Flags_5D53A4 = chatFlags
		core.GameFlags.GameplayFlags_654D60 = noxflags.GameplayUseTeams
		core.Teams.GetOrCreate(1)
		return host
	}
	active, next := newWorld(), newWorld()
	oldServer, oldMode, oldInternet := noxServer, legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	oldSlots := legacyInputSlotFrames_62EFD8
	noxServer = active
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	legacy.SetConnectionMode_43AF50(2)
	t.Cleanup(func() {
		noxServer, legacyInputSlotFrames_62EFD8 = oldServer, oldSlots
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
	})
	activeSettings := getServerSettings()
	savedSettings := *activeSettings
	t.Cleanup(func() { *activeSettings = savedSettings })
	originalActive := *activeSettings
	next.ConnectionMode_59C56C = 1

	resetPackets := 0
	next.NetSendPacketXxx = func(recipient int, packet []byte, _ *server.Object, _, _ int) int {
		if recipient != server.ImportantExcludeRecipient|server.HostPlayerIndex ||
			!bytes.Equal(packet, []byte{byte(netmsg.MSG_TEAM_MSG), 7}) {
			t.Errorf("team reset to %d: %x", recipient, packet)
		}
		published := next.PublishedSettings_62F0D0().GameSettingsRecord()
		if !noxflags.GameFlag(published.GameFlags).Has(noxflags.GameClanLadder) ||
			next.Teams.Count() != 0 || !next.GameFlags.Flags_5D53A4.Has(noxflags.GameClanLadder) {
			t.Error("team reset ran outside the original publication and flag-clearing order")
		}
		resetPackets++
		return 1
	}
	next.updateWOLMapTransitionState_4D29CF()
	legacy.ApplyWOLGameIDInWorld_416670(next.Server, 73)
	if got := next.PublishedSettings_62F0D0().WOLGameID; got != 73 {
		t.Fatalf("outgoing Westwood game ID = %d, want 73", got)
	}

	if resetPackets != 1 || next.Teams.Count() != 0 ||
		next.GameFlags.Flags_5D53A4 != chatFlags&^ladders ||
		next.GameFlags.GameplayFlags_654D60.Has(noxflags.GameplayUseTeams) {
		t.Fatalf("Westwood Chat world retained its clan settings: sent=%d teams=%d flags=%v", resetPackets,
			next.Teams.Count(), next.GameFlags.Flags_5D53A4)
	}
	if active.Teams.Count() != 1 || active.GameFlags.Flags_5D53A4 != chatFlags ||
		!active.GameFlags.GameplayFlags_654D60.Has(noxflags.GameplayUseTeams) ||
		*activeSettings != originalActive || legacyInputSlotFrames_62EFD8 != oldSlots {
		t.Fatal("transferring the other game changed active Westwood or team state")
	}
}
