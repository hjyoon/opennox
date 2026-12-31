package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerGeneralEventWithoutSender4AD6DC(t *testing.T) {
	old := ClientPlaySoundSpecial
	t.Cleanup(func() { ClientPlaySoundSpecial = old })
	var calls [][2]int
	ClientPlaySoundSpecial = func(id sound.ID, volume int) {
		calls = append(calls, [2]int{int(id), volume})
	}
	for _, code := range []int{0x4010, 0x4011, 0, 0x4007} {
		calls = nil
		if got := handleServerGeneral(code, nil, 0); got != 0 {
			t.Fatalf("event %#x returned %d", code, got)
		}
		if code == 0x4007 {
			if len(calls) != 1 || calls[0] != [2]int{766, 100} {
				t.Fatalf("click sounds = %v, GAME.EXE played 766 once at volume 100", calls)
			}
		} else if len(calls) != 0 {
			t.Fatalf("event %#x played %v", code, calls)
		}
	}
}

func TestServerGeneralReadsControlBeforeSound4AD6E1(t *testing.T) {
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	sender := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	sender.SetID(10302)
	oldSound, oldMOTD := ClientPlaySoundSpecial, legacyWords.nox_server_sendMotd_108752
	t.Cleanup(func() { ClientPlaySoundSpecial, legacyWords.nox_server_sendMotd_108752 = oldSound, oldMOTD })
	ClientPlaySoundSpecial = func(sound.ID, int) { sender.SetID(0) }
	legacyWords.nox_server_sendMotd_108752 = 0
	handleServerGeneral(0x4007, sender.C(), 0)
	if sender.ID() != 0 || legacyWords.nox_server_sendMotd_108752 != 1 {
		t.Fatal("sound callback changed the selected control")
	}
}

func TestServerAccessPasswordEditUsesPublishedField4555E9(t *testing.T) {
	region, release := alloc.MakeHigh([]byte{}, 320)
	t.Cleanup(release)
	t.Cleanup(pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{Region: unsafe.Pointer(&region[0])}))
	settings := PublishedServerSettings_416640()
	const offset = int(publishedServerSettingsOffset_62F0D0 - GameSettingsRecordTableOffset_62F048)
	if unsafe.Pointer(settings) != unsafe.Pointer(&region[offset]) {
		t.Fatal("published settings reference does not track the original record")
	}

	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	previousClient := GetClient
	GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: g}} }
	t.Cleanup(func() { GetClient = previousClient })
	entry := gui.NewEntryFieldRaw(g, nil, gui.StatusEnabled, 0, 0, 108, 20,
		&gui.WindowData{Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 24})
	entry.SetID(10104)
	for _, tc := range []struct {
		name  string
		input string
		want  string
	}{
		{"set", "비밀鍵😀", "비밀鍵😀"},
		{"clear", "", ""},
		{"extended control", "abcdefghijk", "abcdefgh"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			copy(region, bytes.Repeat([]byte{0xa5}, len(region)))
			want := bytes.Clone(region)
			const field = offset + int(unsafe.Offsetof(server.Settings{}.JoinPassword))
			units := utf16.Encode([]rune(tc.want))
			for i, unit := range units {
				binary.LittleEndian.PutUint16(want[field+2*i:], unit)
			}
			binary.LittleEndian.PutUint16(want[field+2*len(units):], 0)
			gui.SetEntryFieldValue(entry, tc.input)
			handleServerAccessEvent_454BA0(gui.EventEntryCommit, uintptr(unsafe.Pointer(entry)), 0)
			if !bytes.Equal(region, want) {
				t.Fatal("server access edit wrote outside the expected password prefix or missed its terminator")
			}
		})
	}
}

type serverOptionEditTestServer struct {
	Server
	world *server.Server
}

func (s serverOptionEditTestServer) S() *server.Server { return s.world }

func useServerOptionEditTestStrings(t *testing.T, sm *strman.StringManager) {
	t.Helper()
	getServer := GetServer
	world := server.New(nil, nil, sm)
	GetServer = func() Server { return serverOptionEditTestServer{world: world} }
	t.Cleanup(func() { GetServer = getServer })
}

func TestServerPerformanceRefreshPreservesRadioState4BE120(t *testing.T) {
	useServerOptionEditTestStrings(t, strman.New())
	oldMode, oldInternet, oldWindow := connectionMode_59C56C, internetGameFlag_85B7B0, serverPerformanceWindow
	t.Cleanup(func() {
		connectionMode_59C56C, internetGameFlag_85B7B0, serverPerformanceWindow = oldMode, oldInternet, oldWindow
	})
	SetConnectionMode_43AF50(2)

	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 50, 50, nil)
	serverPerformanceWindow = root
	minimum := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 10, nil)
	minimum.SetID(performanceLatencyMinimumID)
	average := g.NewWindowRaw(root, gui.StatusEnabled, 0, 12, 20, 10, nil)
	average.SetID(performanceLatencyAverageID)
	setOptionRadio(average, true)
	entry := gui.NewEntryFieldRaw(g, root, gui.StatusEnabled, 21, 12, 20, 14,
		&gui.WindowData{Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 16})
	entry.SetID(performanceLatencyDelayID)

	settings := new(server.Settings)
	settings.SetLatencyMode(0xffffffff)
	settings.SetLatencyDelay(0xffffff9c)
	if got := refreshServerPerformance_4BE120(settings); got != 2 {
		t.Fatalf("LAN refresh returned %d, want 2", got)
	}
	if average.DrawData().StateFlags&4 == 0 || minimum.DrawData().StateFlags&4 != 0 || !entry.GetFlags().Has(gui.StatusEnabled) {
		t.Fatal("an unknown latency mode changed existing input and radio state")
	}
	reply := entry.DispatchWindowMessage(gui.AsWindowEvent(gui.EventEntryGetData, 0, 0))
	if got := alloc.GoString16((*uint16)(gui.EventRespPtr(reply))); got != "-100" {
		t.Fatalf("displayed latency %q, want -100", got)
	}

	settings.SetLatencyMode(server.LatencyCompensationMinimum)
	refreshServerPerformance_4BE120(settings)
	if average.DrawData().StateFlags&4 == 0 || minimum.DrawData().StateFlags&4 == 0 || entry.GetFlags().Has(gui.StatusEnabled) {
		t.Fatal("minimum mode failed to select its radio and disable fixed delay entry")
	}
}

func newServerOptionResetTestWindow(t *testing.T) (*gui.GUI, *gui.Window, *server.GameSettingsRecord) {
	t.Helper()
	t.Chdir(t.TempDir())
	useServerOptionEditTestStrings(t, strman.New())
	gameFlags := noxflags.GetGame()
	noxflags.UnsetGame(gameFlags)
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeChat)
	t.Cleanup(func() {
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.SetGame(gameFlags)
	})
	region, release := alloc.MakeHigh([]byte{}, 320)
	t.Cleanup(release)
	t.Cleanup(pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{Region: unsafe.Pointer(&region[0])}))
	settings := (*server.GameSettingsRecord)(selectGameSettingsRecord_4165D0(0))

	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
	previousRoot, previousChildren, previousName := serverWindows.options, serverOptionChildren, serverOptionsNameEntry_6D3D84
	serverWindows.options, serverOptionsNameEntry_6D3D84 = root, nil
	t.Cleanup(func() {
		serverWindows.options, serverOptionChildren, serverOptionsNameEntry_6D3D84 = previousRoot, previousChildren, previousName
	})
	serverOptionChildren = serverOptionWindowChildren{}
	for _, id := range []uint{10121, 10118, 10117, 10122} {
		g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 10, 10, nil).SetID(id)
	}
	oldDirty := ServerOptionsDirty_459D60()
	oldInternet := internetGameFlag_85B7B0
	SetServerOptionsDirty_459D50(0)
	internetGameFlag_85B7B0 = 0
	spellMask := memmap.PtrT[server.Settings3](0x5D4594, serverSpellFilterMaskOffset_6D3984)
	weaponMask := memmap.PtrT[[4]byte](0x5D4594, serverWeaponFilterMaskOffset_6D3960)
	armorMask := memmap.PtrUint32(0x5D4594, serverArmorFilterMaskOffset_6D3964)
	oldSpells, oldWeapons, oldArmor := *spellMask, *weaponMask, *armorMask
	t.Cleanup(func() {
		SetServerOptionsDirty_459D50(oldDirty)
		internetGameFlag_85B7B0 = oldInternet
		*spellMask, *weaponMask, *armorMask = oldSpells, oldWeapons, oldArmor
	})
	return g, root, settings
}

func writeTestMapRuleOverride(t *testing.T, mapName string) string {
	t.Helper()
	mapDir := filepath.Join("maps", mapName)
	if err := os.MkdirAll(mapDir, 0o700); err != nil {
		t.Fatal(err)
	}
	rules := filepath.Join(mapDir, "user.rul")
	if err := os.WriteFile(rules, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return rules
}

func TestServerOptionResetWithNoSelectionKeepsMapListEmpty(t *testing.T) {
	g, root, settings := newServerOptionResetTestWindow(t)
	settings.SetMapName("castle")
	rules := writeTestMapRuleOverride(t, "castle")
	list := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 0, 0, 50, 40,
		&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: 4, LineHeight: 10})
	serverOptionChildren.mapList_6D3D74 = list
	resetSelectedServerMapRules_459700()
	if count := (*gui.ScrollListBoxData)(list.WidgetData).ItemCount; count != 0 {
		t.Fatalf("rule reset inserted %d rows without a selected map row", count)
	}
	if _, err := os.Stat(rules); !os.IsNotExist(err) {
		t.Fatalf("user rules after reset: %v", err)
	}
	if settings.AllowedSpellMask.Words[1] != 0xffffffff || ServerOptionsDirty_459D60() != 1 {
		t.Fatal("rule reset did not restore the allowance mask and mark options dirty")
	}
}

type serverOptionModeTestClient struct{ Client }

func (serverOptionModeTestClient) R2() Render2 { return serverOptionModeTestRender{} }

type serverOptionModeTestRender struct{ Render2 }

func (serverOptionModeTestRender) GetFonts() *noxrender.RenderFonts {
	return new(noxrender.RenderFonts)
}
func (serverOptionModeTestRender) FontHeight(font.Face) int { return 11 }
func (serverOptionModeTestRender) GetStringSizeWrapped(_ font.Face, title string, _ int) image.Point {
	return image.Pt(7*len(title), 11)
}

func TestServerOptionModeListMeasuresHiddenQuestTitle(t *testing.T) {
	const questTitle = "Quest has the widest localized text"
	var entries []map[string]any
	for _, mode := range serverOptionModeChoices_5A6A80 {
		key, title := mode.localizationKey, "Mode"
		if mode.gameModeFlag == noxflags.GameModeQuest {
			title = questTitle
		}
		if key != "Noxworld.c:Chat" {
			key = "guiserv.c:" + key
		}
		entries = append(entries, map[string]any{"id": key, "vals": []map[string]string{{"str": title}}})
	}
	smf, err := json.Marshal(map[string]any{"entries": entries})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "strings.json")
	if err := os.WriteFile(file, smf, 0o600); err != nil {
		t.Fatal(err)
	}
	sm := strman.New()
	if err := sm.ReadJSON(file); err != nil {
		t.Fatal(err)
	}
	useServerOptionEditTestStrings(t, sm)
	previousClient, previousRoot := GetClient, serverWindows.options
	GetClient = func() Client { return serverOptionModeTestClient{} }
	t.Cleanup(func() { GetClient, serverWindows.options = previousClient, previousRoot })

	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 300, 100, nil)
	serverWindows.options = root
	list := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 20, 8, 110, 33,
		&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: 8, LineHeight: 11})
	list.SetID(serverOptionModeListID)
	loadServerOptionModeTitles_457410()
	sizeServerOptionModeList_457A10()
	fillServerOptionModeList_4596A0()
	if size := list.Size(); size != image.Pt(7*len(questTitle)+7, 74) || list.EndPos.X != 130 {
		t.Fatalf("mode list size %v, right edge %d", size, list.EndPos.X)
	}
	if count := (*gui.ScrollListBoxData)(list.WidgetData).ItemCount; count != 6 {
		t.Fatalf("mode list displays %d rows", count)
	}
}
