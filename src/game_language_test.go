//go:build !server

package opennox

import (
	"encoding/json"
	"fmt"
	"image"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"
	"github.com/spf13/viper"
	"golang.org/x/image/math/fixed"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

var gameplayControlModeTranslations = []struct {
	flag    noxflags.GameFlag
	key     strman.ID
	english string
	korean  string
}{
	{noxflags.GameModeCTF, "guiserv.c:CTF", "Capture The Flag", "깃발뺏기"},
	{noxflags.GameModeArena, "guiserv.c:Arena", "Arena", "아레나"},
	{noxflags.GameModeElimination, "guiserv.c:Highlander", "Elimination", "엘리미네이션"},
	{noxflags.GameModeKOTR, "guiserv.c:KotR", "King of the Realm", "킹 오브 더 렐름"},
	{noxflags.GameModeFlagBall, "guiserv.c:Flagball", "Flag Ball", "플래그 볼"},
	{noxflags.GameModeQuest, "guiserv.c:Quest", "Quest", "퀘스트"},
	{noxflags.GameModeChat, "Noxworld.c:Chat", "Chat", "채팅"},
}

func writeLanguageFixture(t *testing.T, path, label string, entries ...strman.Entry) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	// Both portable string tables use legacy language code 8. Their identity
	// comes from the selected translation file.
	file := struct {
		Lang    int            `json:"lang"`
		Entries []strman.Entry `json:"entries"`
	}{8, append([]strman.Entry{{ID: "Menu:Options", Vals: []strman.Variant{{Str: label}}}}, entries...)}
	data, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestGameLanguageFallsBackWithMissingOrInvalidTranslation(t *testing.T) {
	dir := t.TempDir()
	writeLanguageFixture(t, filepath.Join(dir, "nox.csf.json"), "Existing translation")
	sm := strman.New()
	lang, err := loadGameLanguage(sm, dir, languageKorean, slog.Default())
	if err != nil || lang.canSelect() || sm.GetString("Menu:Options") != "Existing translation" {
		t.Fatalf("legacy data fallback = %+v, %q, %v", lang, sm.GetString("Menu:Options"), err)
	}
	writeLanguageFixture(t, filepath.Join(dir, "lang", "en", "nox.csf.json"), "Options")
	path := filepath.Join(dir, "lang", "ko", "nox.csf.json")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("invalid JSON"), 0600); err != nil {
		t.Fatal(err)
	}
	lang, err = loadGameLanguage(sm, dir, languageKorean, slog.Default())
	if err != nil || lang.active != languageEnglish || lang.canSelect() || sm.GetString("Menu:Options") != "Options" {
		t.Fatalf("English data fallback = %+v, %q, %v", lang, sm.GetString("Menu:Options"), err)
	}
}

func TestOptionsLanguageRoundTrip(t *testing.T) {
	dir := t.TempDir()
	writeLanguageFixture(t, filepath.Join(dir, "lang", "en", "nox.csf.json"), "Options",
		append([]strman.Entry{
			{ID: "WindowDir:Back", Vals: []strman.Variant{{Str: "Back"}}},
			{ID: "GUISave.c:SaveGUISave", Vals: []strman.Variant{{Str: "Save"}}},
			{ID: "GUISave.c:SaveGUILoad", Vals: []strman.Variant{{Str: "Load"}}},
			{ID: "SaveGame.c:AutoSaveComplete", Vals: []strman.Variant{{Str: "Game Saved."}}},
			{ID: "Netserv.c:InObservationMode", Vals: []strman.Variant{{Str: "You are observing the game."}}},
			{ID: "GuiInv.c:ElaborateNameFormat", Vals: []strman.Variant{{Str: "%s the %s"}}},
			{ID: "experience:Conjurer1", Vals: []strman.Variant{{Str: "Initiate Conjurer"}}},
		}, gameplayControlModeEntries(languageEnglish)...)...)
	writeLanguageFixture(t, filepath.Join(dir, "lang", "ko", "nox.csf.json"), "옵션",
		append([]strman.Entry{
			{ID: "WindowDir:Back", Vals: []strman.Variant{{Str: "이전"}}},
			{ID: "GUISave.c:SaveGUISave", Vals: []strman.Variant{{Str: "저장"}}},
			{ID: "GUISave.c:SaveGUILoad", Vals: []strman.Variant{{Str: "불러오기"}}},
			{ID: "SaveGame.c:AutoSaveComplete", Vals: []strman.Variant{{Str: "저장 완료."}}},
			{ID: "Netserv.c:InObservationMode", Vals: []strman.Variant{{Str: "게임을 관전 중입니다."}}},
			{ID: "GuiInv.c:ElaborateNameFormat", Vals: []strman.Variant{{Str: "%s %s."}}},
			{ID: "experience:Conjurer1", Vals: []strman.Variant{{Str: "초보 소환술사"}}},
		}, gameplayControlModeEntries(languageKorean)...)...)
	windowDir := filepath.Join(dir, "window")
	if err := os.MkdirAll(windowDir, 0700); err != nil {
		t.Fatal(err)
	}
	var saveWindow strings.Builder
	saveWindow.WriteString("WINDOW\n500 0 0 400 250 USER;\nSTATUS = ENABLED;\nCHILD\n")
	for id := 501; id <= 505; id++ {
		fmt.Fprintf(&saveWindow, "WINDOW\n%d 0 0 100 20 PUSHBUTTON;\nSTATUS = ENABLED;\nTEXT = Menu:Options;\nEND\n", id)
	}
	for id := 510; id <= 512; id++ {
		fmt.Fprintf(&saveWindow, "WINDOW\n%d 0 0 100 20 USER;\nSTATUS = ENABLED;\nEND\n", id)
	}
	saveWindow.WriteString("END\nEND\n")
	if err := os.WriteFile(filepath.Join(windowDir, "selchar.wnd"), []byte(saveWindow.String()), 0600); err != nil {
		t.Fatal(err)
	}
	var inputWindow strings.Builder
	inputWindow.WriteString("WINDOW\n900 0 0 640 423 USER;\nSTATUS = ENABLED;\nCHILD\n")
	for id := 910; id <= 913; id++ {
		ownsScrollbar := 0
		if id == 910 {
			ownsScrollbar = 1
		}
		fmt.Fprintf(&inputWindow, "WINDOW\n%d 0 0 100 100 SCROLLLISTBOX;\nSTATUS = ENABLED;\nDATA = 8 16 0 0 %d 0 0;\nEND\n", id, ownsScrollbar)
	}
	inputWindow.WriteString("WINDOW\n932 0 0 100 24 PUSHBUTTON;\nSTATUS = NOFOCUS;\nEND\n")
	inputWindow.WriteString("WINDOW\n980 0 0 160 120 USER;\nSTATUS = ENABLED;\nEND\nEND\nEND\n")
	if err := os.WriteFile(filepath.Join(windowDir, "InputCfg.wnd"), []byte(inputWindow.String()), 0600); err != nil {
		t.Fatal(err)
	}
	for _, phase := range []string{"language-save", "language-revert", "language-load"} {
		runOptionsConfigChild(t, dir, phase, 0)
	}
}

func TestOptionsEnglishFontRoundTrip(t *testing.T) {
	dir := t.TempDir()
	livesHeading := strman.Entry{ID: "guirank.c:LivesHeading", Vals: []strman.Variant{{Str: "000000"}}}
	writeLanguageFixture(t, filepath.Join(dir, "lang", "en", "nox.csf.json"), "Options", livesHeading,
		strman.Entry{ID: "Journal:OptionsEntry", Vals: []strman.Variant{{Str: "000000"}}})
	writeLanguageFixture(t, filepath.Join(dir, "lang", "ko", "nox.csf.json"), "옵션", livesHeading,
		strman.Entry{ID: "Journal:OptionsEntry", Vals: []strman.Variant{{Str: strings.Repeat("0", 70)}}})
	for name, height := range map[string]int{
		"default.fnt": 13, "large.fnt": 15, "small.fnt": 9, "number.fnt": 6, originalEnglishFontFile: 10,
	} {
		pixels := make([]byte, height)
		mask := byte(0x20)
		if name == "default.fnt" {
			mask = 0x90
		}
		width := 4
		if name == originalEnglishFontFile {
			width = 3
		}
		for row := range pixels {
			pixels[row] = mask
		}
		face := &noxfont.Font{Inline: true, Ranges: []noxfont.Range{{
			StartChar: '0', EndChar: '0', Glyphs: []*noxfont.Bitmap{
				{Rect: image.Rect(0, 0, width, height), Stride: 1, Pix: pixels},
			},
		}}}
		data, err := face.Encode()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	runOptionsConfigChild(t, dir, "english-font-save", 0)
	runOptionsConfigChild(t, dir, "english-font-load", 0)
}

func testOptionsEnglishFontConfig(t *testing.T, c *Client, phase string) {
	t.Helper()
	datapath.SetData(".")
	handles.InitHigh()
	t.Cleanup(handles.Release)
	t.Cleanup(c.r.Fonts.Free)
	if err := readConfig("opennox.yml"); err != nil {
		t.Fatal(err)
	}
	lang, err := loadGameLanguage(c.Strings(), ".", viper.GetString(configGameLanguage), c.Log)
	if err != nil {
		t.Fatal(err)
	}
	c.language = lang
	c.language.preferOriginalEnglishFont = viper.GetString(configEnglishFont) == englishFontOriginal
	if err := c.loadGameFonts(); err != nil {
		t.Fatal(err)
	}
	handle := c.r.Fonts.FontPtrByName(noxfont.DefaultName)
	var list *gui.Window
	var rankRoot *gui.Window
	checkFonts := func(original bool) {
		t.Helper()
		if c.language.originalEnglishFontLoaded != original || c.r.Fonts.AsFont(handle) != c.r.Fonts.DefaultFont() {
			t.Fatalf("original English font loaded = %t, want %t with the stable default handle", c.language.originalEnglishFontLoaded, original)
		}
		glyphHeights := [4]int{13, 13, 9, 6}
		linePadding := 1 // Both portable CSFs use legacy language code 8.
		if original {
			glyphHeights[0], glyphHeights[1] = 10, 15
			linePadding = 0
		}
		if shared := c.r.Fonts.FontByName(noxfont.LargeName) == c.r.Fonts.DefaultFont(); shared == original {
			t.Errorf("large and default slots share one face = %t with Original selected = %t", shared, original)
		}
		for i, slot := range []string{noxfont.DefaultName, noxfont.LargeName, noxfont.SmallName, noxfont.NumbersName} {
			face := c.r.Fonts.FontByName(slot)
			height := glyphHeights[i]
			if got := face.Metrics().CapHeight.Round(); got != height {
				t.Fatalf("%s height = %d, want %d", slot, got, height)
			}
			if got := c.r.FontHeight(face); got != height+linePadding {
				t.Errorf("%s line height = %d, want %d", slot, got, height+linePadding)
			}
			_, mask, origin, _, ok := face.Glyph(fixed.P(0, height), '0')
			if !ok {
				t.Fatalf("%s lost the digit glyph", slot)
			}
			_, _, _, alpha := mask.At(origin.X, origin.Y).RGBA()
			fromDefault := !original && i < 2
			if (alpha != 0) != fromDefault {
				t.Errorf("%s uses the wrong digit bitmap with Original selected = %t", slot, original)
			}
		}
		if list != nil {
			face := list.DrawData().Font()
			height := c.r.FontHeight(face)
			data := (*gui.ScrollListBoxData)(list.WidgetData)
			if got, expected := data.ContentHeight, uint32(2*(height+1)); got != expected {
				t.Errorf("existing list rows have height %d, want %d after the font change", got, expected)
			}
		}
		if rankRoot != nil {
			checkQuestRankFontLayout(t, c, rankRoot)
		}
	}
	if phase == "english-font-load" {
		checkFonts(true)
		if err := os.WriteFile(originalEnglishFontFile, []byte("invalid font"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := c.loadGameFonts(); err != nil {
			t.Fatal("invalid optional font prevented standard font startup:", err)
		}
		checkFonts(false)
		return
	}
	legacy.Nox_xxx_guiDrawRank_46E870()
	rankRoot = legacy.RankWindow_6DE794()
	if rankRoot == nil {
		t.Fatal("rank window was not created")
	}
	checkFonts(false)
	root := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 423, func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if ev.EventCode() != gui.EventControlActivated {
			return nil
		}
		word, _ := ev.EventArgsC()
		control := legacy.AsWindowP(alloc.PointerFromNativeWord(word))
		return gui.RawEventResp(nox_gui_menu_proc_ext(int(control.ID())))
	})
	root.SetID(guiIDOptionsRoot)
	c.addOptionsLanguage(root)
	c.addOptionsEnglishFont(root)
	draw, freeDraw := gui.NewWindowData()
	defer freeDraw()
	draw.Style = gui.StyleScrollListBox
	draw.SetFont(c.r.Fonts.FontPtrByName(noxfont.LargeName))
	list = gui.NewScrollListBoxRaw(c.GUI, root, gui.StatusEnabled|gui.StatusOneLine, 20, 20, 100, 60, draw, &gui.ScrollListBoxData{Capacity: 4})
	gui.AddScrollListBoxLine(list, "000")
	gui.AddScrollListBoxLine(list, "0")
	click := func(id uint) {
		t.Helper()
		button := root.ChildByID(id)
		pos := button.GlobalPos().Add(button.Size().Div(2))
		if root.ChildByPos(pos) != button {
			t.Fatalf("option %d is not mouse-accessible", id)
		}
		button.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_UP, Pos: pos})
	}
	journalHeight := memmap.PtrInt32(0x5D4594, 0x6D8524-0x5D4594)
	previousHeight, previousPlayer := *journalHeight, legacy.LocalClientPlayer_853BB0()
	t.Cleanup(func() {
		*journalHeight = previousHeight
		legacy.SetLocalClientPlayer_853BB0(previousPlayer)
	})
	local := new(server.Player)
	for range 8 {
		entry := &server.PlayerJournal{EntryType: 1, Next: local.Journal}
		copy(entry.MessageKeyBuf[:], "OptionsEntry")
		local.Journal = entry
	}
	legacy.SetLocalClientPlayer_853BB0(local)
	legacy.Nox_xxx_cliBuildJournalString_469BC0()
	checkJournalHeight := func(want int32) {
		t.Helper()
		if got := *journalHeight; got != want {
			t.Errorf("journal height after selecting %s (Original = %t) = %d, want %d",
				c.language.active, c.language.originalEnglishFontLoaded, got, want)
		}
	}
	checkJournalHeight(210)
	click(guiIDEnglishFontOriginal)
	checkFonts(true)
	checkJournalHeight(150)
	if label := root.ChildByID(guiIDLanguageKorean).DrawData().Text(); label != "Korean" {
		t.Fatalf("Korean option in the original English font = %q, want Korean", label)
	}
	click(guiIDLanguageKorean)
	checkFonts(false)
	checkJournalHeight(434)
	if label := root.ChildByID(guiIDLanguageKorean).DrawData().Text(); label != "한국어" {
		t.Fatalf("Korean option in the Korean font = %q, want 한국어", label)
	}
	if !root.ChildByID(guiIDEnglishFontPanel).GetFlags().IsHidden() {
		t.Fatal("the English font is selectable in Korean")
	}
	click(guiIDLanguageEnglish)
	checkFonts(true)
	checkJournalHeight(150)
	click(guiIDEnglishFontOpenNox)
	checkFonts(false)
	checkJournalHeight(210)
	// Both translations use the same font catalog in Gulim mode.
	click(guiIDLanguageKorean)
	checkJournalHeight(434)
	click(guiIDLanguageEnglish)
	checkJournalHeight(210)
	click(guiIDEnglishFontOriginal)
	checkFonts(true)
	maybeWriteConfig()
}

func checkQuestRankFontLayout(t *testing.T, c *Client, root *gui.Window) {
	t.Helper()
	const rankBase = 0x5D4594
	height := c.r.FontHeight(nil)
	if got := legacy.RankWindow_6DE794(); got != root || root.GlobalPos() != image.Pt(0, height+40) {
		t.Fatalf("rank root = %p at %v, want %p at (0,%d)", got, root.GlobalPos(), root, height+40)
	}
	if stage := legacy.PlayerRankLabel_6DE7C8(); stage.Offs().Y != height || stage.Size().Y != height+1 {
		t.Errorf("stage label has y=%d height=%d, want %d/%d", stage.Offs().Y, stage.Size().Y, height, height+1)
	}
	// Lives is the third column on both pages. The fixture glyph changes width
	// as well as height, so a layout cached at startup fails in both directions.
	livesWidth := c.r.GetStringSizeWrapped(nil, "000000", 0).X + 7
	listHeight := 439 - height - 2*(height+1)
	for page := range 2 {
		container := legacy.Get_nox_rank_window(0x6DE798 - rankBase + 4*page)
		lives := legacy.Get_nox_rank_window(0x6DE7B0 - rankBase + 4*page)
		if container.Offs().Y != 3*height+1 || lives.Offs().Y != 2*height || lives.Size() != image.Pt(livesWidth, listHeight) {
			t.Errorf("page %d y=%d, Lives y=%d size=%v, want %d, %d, (%d,%d)",
				page, container.Offs().Y, lives.Offs().Y, lives.Size(), 3*height+1, 2*height, livesWidth, listHeight)
		}
		for _, list := range []*gui.Window{container, lives} {
			data := (*gui.ScrollListBoxData)(list.WidgetData)
			if data.LineHeight != uint16(height+1) || data.ViewportHeight != uint16(listHeight) {
				t.Errorf("page %d list line/viewport = %d/%d, want %d/%d",
					page, data.LineHeight, data.ViewportHeight, height+1, listHeight)
			}
		}
	}
}

func gameplayControlModeEntries(language string) []strman.Entry {
	entries := make([]strman.Entry, 0, len(gameplayControlModeTranslations))
	for _, mode := range gameplayControlModeTranslations {
		label := mode.english
		if language == languageKorean {
			label = mode.korean
		}
		entries = append(entries, strman.Entry{ID: mode.key, Vals: []strman.Variant{{Str: label}}})
	}
	return entries
}

func testOptionsLanguageConfig(t *testing.T, c *Client, phase string) {
	t.Helper()
	if err := readConfig("opennox.yml"); err != nil {
		t.Fatal(err)
	}
	lang, err := loadGameLanguage(c.Strings(), ".", viper.GetString(configGameLanguage), c.Log)
	if err != nil || !lang.canSelect() {
		t.Fatalf("cannot load language choices: %+v, %v", lang, err)
	}
	c.language = lang
	strMan = c.Strings()
	if initCampaignSaveWindow_46C730() == 0 {
		t.Fatal("cannot initialize the campaign save window")
	}
	t.Cleanup(destroyCampaignSaveWindow_46CCB0)
	if legacy.InitGameInputBindings_4C3760() == 0 {
		t.Fatal("cannot initialize the in-game input settings window")
	}
	t.Cleanup(legacy.DestroyGameInputBindings_4C4220)
	inputBack := c.GUI.ChildByID(900).ChildByID(932)
	checkCaptions := func(language string) {
		t.Helper()
		wantSave, wantLoad, wantBack := "Save", "Load", "Back"
		if language == languageKorean {
			wantSave, wantLoad, wantBack = "저장", "불러오기", "이전"
		}
		save := campaignSaveWindow_6DCB7C.ChildByID(501).DrawData().Text()
		load := campaignSaveWindow_6DCB7C.ChildByID(502).DrawData().Text()
		if save != wantSave || load != wantLoad {
			t.Fatalf("campaign save buttons = %q, %q, want %q, %q", save, load, wantSave, wantLoad)
		}
		if back := inputBack.DrawData().Text(); back != wantBack {
			t.Fatalf("in-game input Back button = %q, want %q", back, wantBack)
		}
		for _, mode := range gameplayControlModeTranslations {
			want := mode.english
			if language == languageKorean {
				want = mode.korean
			}
			if got := legacy.Nox_xxx_guiServerOptionsGetGametypeName_4573C0(mode.flag); got != want {
				t.Errorf("Gameplay Controls %s in %s = %q, want %q", mode.key, language, got, want)
			}
		}
	}
	wantCode, wantText := languageEnglish, "Options"
	if phase == "language-revert" {
		wantCode, wantText = languageKorean, "옵션"
	}
	if lang.active != wantCode || c.Strings().GetString("Menu:Options") != wantText {
		t.Fatalf("initial language = %+v, %q; want %s, %q", lang, c.Strings().GetString("Menu:Options"), wantCode, wantText)
	}
	checkCaptions(wantCode)
	const (
		saveNoticeID        = "SaveGame.c:AutoSaveComplete"
		observerNoticeID    = "Netserv.c:InObservationMode"
		centerMessageBase   = 0x5D4594
		centerMessageStride = 0x284
		centerMessageText   = 0x69D790 - centerMessageBase
		centerMessageExpiry = 0x69DA0C - centerMessageBase
	)
	c.srv.SetTickRate(30)
	legacy.ResetCenterMessages_445450()
	t.Cleanup(legacy.ResetCenterMessages_445450)
	legacy.PrintCenteredMessage_445490(c.Strings().GetString(saveNoticeID), saveNoticeID)
	legacy.Nox_xxx_printCentered_445490("A literal server notice")
	packet := [server.InformSingleValueSize]byte{byte(netmsg.MSG_INFORM), server.InformObservationMode}
	if consumed := legacy.Nox_xxx_netOnPacketRecvCli_48EA70_switch(0, netmsg.MSG_INFORM, packet[:]); consumed != len(packet) {
		t.Fatalf("observation notice consumed %d bytes, want %d", consumed, len(packet))
	}
	saveNotice := memmap.PtrUint16(centerMessageBase, centerMessageText+centerMessageStride)
	literalNotice := memmap.PtrUint16(centerMessageBase, centerMessageText+2*centerMessageStride)
	observerNotice := memmap.PtrUint16(centerMessageBase, centerMessageText)
	expiry := memmap.PtrUint32(centerMessageBase, centerMessageExpiry+centerMessageStride)
	observerExpiry := memmap.PtrUint32(centerMessageBase, centerMessageExpiry)
	beforeExpiry := *expiry
	beforeObserverExpiry := *observerExpiry
	if text := alloc.GoString16(observerNotice); text != c.Strings().GetString(observerNoticeID) {
		t.Fatalf("initial observation notice = %q, want %q", text, c.Strings().GetString(observerNoticeID))
	}
	c.srv.SetFrame(25)
	previousPlayer := legacy.LocalClientPlayer_853BB0()
	pl := c.srv.Players.ResetInd(server.HostPlayerIndex)
	pl.Info().SetPlayerClass(player.Conjurer)
	pl.Level = 1
	alloc.StrCopy16(pl.NameFinal[:], "Jordan")
	legacy.SetLocalClientPlayer_853BB0(pl)
	t.Cleanup(func() { legacy.SetLocalClientPlayer_853BB0(previousPlayer) })
	checkInventoryTitle := func(language string) {
		t.Helper()
		want := "Jordan the Initiate Conjurer"
		if language == languageKorean {
			want = "Jordan 초보 소환술사."
		}
		got := alloc.GoString16(memmap.PtrUint16(0x5D4594, 1062588))
		if got != want {
			t.Fatalf("inventory title = %q, want %q", got, want)
		}
	}
	legacy.Nox_xxx_j_inventoryNameSignInit_467460()
	checkInventoryTitle(wantCode)
	root := newGUIParser(c.GUI, c.Strings(), strings.NewReader(`WINDOW
300 0 0 640 423 USER;
STATUS = ENABLED;
CHILD
WINDOW
400 10 10 100 20 PUSHBUTTON;
STATUS = ENABLED;
TEXT = Menu:Options;
TOOLTIP = Menu:Options;
END
WINDOW
401 10 40 100 20 PUSHBUTTON;
STATUS = ENABLED;
TEXT = Menu:Options;
END
END
END
`)).ParseRoot(nil)
	if root == nil {
		t.Fatal("could not parse the Options fixture")
	}
	label, dynamic := root.ChildByID(400), root.ChildByID(401)
	dynamic.DrawData().SetText("A player name")
	obj := new(client.ObjectType)
	c.Things.SetLocalizedName(obj, "Menu:Options")
	switch phase {
	case "language-save":
		nox_gui_menu_proc_ext(guiIDLanguageKorean)
		wantCode, wantText = languageKorean, "옵션"
	case "language-revert":
		nox_gui_menu_proc_ext(guiIDLanguageEnglish)
		wantCode, wantText = languageEnglish, "Options"
	case "language-load":
		return
	}
	if !configDirty || viper.GetString(configGameLanguage) != wantCode {
		t.Fatalf("new selection %q was not queued for saving", wantCode)
	}
	if c.language.active != wantCode || c.Strings().GetString("Menu:Options") != wantText {
		t.Fatalf("game strings did not change to %s during the current session", wantCode)
	}
	checkInventoryTitle(wantCode)
	checkCaptions(wantCode)
	if text, want := alloc.GoString16(saveNotice), c.Strings().GetString(saveNoticeID); text != want || *expiry != beforeExpiry {
		t.Fatalf("save notice = %q until frame %d, want %q until frame %d", text, *expiry, want, beforeExpiry)
	}
	if text, want := alloc.GoString16(observerNotice), c.Strings().GetString(observerNoticeID); text != want || *observerExpiry != beforeObserverExpiry {
		t.Fatalf("observation notice = %q until frame %d, want %q until frame %d", text, *observerExpiry, want, beforeObserverExpiry)
	}
	if text := alloc.GoString16(literalNotice); text != "A literal server notice" {
		t.Fatalf("literal HUD notice changed to %q", text)
	}
	if label.DrawData().Text() != wantText || label.DrawData().Tooltip() != wantText ||
		dynamic.DrawData().Text() != "A player name" || alloc.GoString16(obj.PrettyName) != wantText {
		t.Fatal("localized resource text was not refreshed correctly in place")
	}
	maybeWriteConfig()
}
