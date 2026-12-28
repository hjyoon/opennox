//go:build !server

package opennox

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/server"
)

func TestWestwoodChatOptionsMatchOriginal449280(t *testing.T) {
	var original struct {
		GameExeSHA256 string
		Cases         []struct {
			Name        string
			OptionsPos  [2]int
			LocalePos   [2]int
			OptionsOpen bool
			LocaleOpen  bool
			Focus       uint
			Draft       [3]bool
			Effective   [3]bool
			Country     *int
			Rows        []string
			Selected    int
			Actions     [][]any
		}
	}
	raw, err := os.ReadFile("testdata/westwood_chat_options_original_449280.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &original))
	require.Len(t, original.Cases, 12)
	require.Equal(t, "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a", original.GameExeSHA256)
	cases := make(map[string]int, len(original.Cases))
	for i, tc := range original.Cases {
		cases[tc.Name] = i
	}

	t.Chdir(t.TempDir())
	require.NoError(t, os.Mkdir("window", 0700))
	var options strings.Builder
	options.WriteString("WINDOW\n1990 0 50 240 170 USER;\nSTATUS = ENABLED;\nCHILD\n")
	for id := 1991; id <= 1996; id++ {
		kind := "PUSHBUTTON"
		if id <= 1993 {
			kind = "CHECKBOX"
		}
		fmt.Fprintf(&options, "WINDOW\n%d 10 20 70 20 %s;\nSTATUS = ENABLED;\nEND\n", id, kind)
	}
	options.WriteString("END\nEND\n")
	require.NoError(t, os.WriteFile("window/wolopt.wnd", []byte(options.String()), 0600))
	require.NoError(t, os.WriteFile("window/locale.wnd", []byte(`
WINDOW
  1980 0 0 150 155 USER;
  STATUS = ENABLED;
  CHILD
    WINDOW
      1981 5 20 130 95 SCROLLLISTBOX;
      STATUS = ENABLED;
      DATA = 26 10 0 1 0 0 1;
    END
    WINDOW
      1985 80 125 55 20 PUSHBUTTON;
      STATUS = ENABLED;
    END
  END
END
`), 0600))

	oldClient, oldStrings := noxClient, strMan
	t.Cleanup(func() { noxClient, strMan = oldClient, oldStrings })
	strMan = strman.New()
	translations := map[strman.ID]string{
		"SouthAfrica": "South Africa", "SouthKorea": "South Korea", "USA": "United States", "UK": "United Kingdom",
	}
	for _, id := range westwoodCountryIDs {
		if _, ok := translations[id]; !ok {
			translations[id] = string(id)
		}
	}
	translations["Other"], translations["Unknown"] = "not listed", "Unknown"
	type entry struct {
		ID   strman.ID           `json:"id"`
		Vals []map[string]string `json:"vals"`
	}
	var entries []entry
	for id, value := range translations {
		entries = append(entries, entry{ID: "locale.c:" + id, Vals: []map[string]string{{"str": value}}})
	}
	catalog, err := json.Marshal(map[string][]entry{"entries": entries})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile("catalog.json", catalog, 0600))
	require.NoError(t, strMan.ReadJSON("catalog.json"))

	log := slog.Default()
	srv := server.New(log, nil, strMan)
	t.Cleanup(srv.Close)
	renderer := noxrender.NewRender(log, nil)
	g := gui.New(renderer)
	t.Cleanup(g.DestroyAll)
	noxClient = &Client{Client: &client.Client{GUI: g, Server: srv, Log: log}, r: NewNoxRender(renderer)}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cli, expectCommand := startWestwoodLobbyTestRelay(t, ctx)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	input := gui.NewEntryFieldRaw(g, root, gui.StatusEnabled, 32, 410, 350, 15,
		&gui.WindowData{Window: root, Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 40})
	input.SetID(westwoodLobbyEntry)
	st := &westwoodLobbyScreen{root: root, client: cli, chat: cli.Chat(),
		profilePath: filepath.Join(t.TempDir(), "westwood-logins.json"), profiles: westwoodProfiles{Country: 2}}
	st.anim = gui.NewAnim(root, image.Point{}, image.Point{}, image.Point{}, image.Point{})
	t.Cleanup(st.anim.Free)
	t.Cleanup(st.cancelRequest)
	st.anim.SetState(gui.AnimInDone)

	click := func(win *gui.Window, id uint) {
		t.Helper()
		require.NotNil(t, win)
		button := win.ChildByID(id)
		require.NotNil(t, button)
		win.DispatchWindowMessage(&WindowControlActivated{Control: button})
	}
	check := func(name string) {
		t.Helper()
		i, ok := cases[name]
		require.True(t, ok, name)
		tc := original.Cases[i]
		require.Equal(t, tc.OptionsOpen, st.dialog != nil, name)
		require.Equal(t, tc.LocaleOpen, st.locale != nil, name)
		require.Equal(t, tc.Focus, g.Focused().ID(), name)
		effective := st.profiles.Chat
		require.Equal(t, tc.Effective, [3]bool{effective.Filter, !effective.HideFromFind, !effective.IgnorePages}, name)
		if tc.Country != nil {
			id := *tc.Country
			if id == 0 {
				id = westwoodCountryUnknown
			}
			require.Equal(t, id, st.profiles.Country, name)
		}
		if st.dialog != nil {
			require.Equal(t, image.Pt(tc.OptionsPos[0], tc.OptionsPos[1]), st.dialog.Offs(), name)
			var draft [3]bool
			for i := range draft {
				draft[i] = st.dialog.ChildByID(uint(1991+i)).DrawData().StateFlags&4 != 0
			}
			require.Equal(t, tc.Draft, draft, name)
		}
		if st.locale != nil {
			require.Equal(t, image.Pt(tc.LocalePos[0], tc.LocalePos[1]), st.locale.Offs(), name)
			list := st.locale.ChildByID(1981)
			require.Equal(t, tc.Selected, gui.ScrollListBoxSelection(list), name)
			require.Equal(t, append([]string{"Australia"}, tc.Rows...), westwoodRosterTestLabels(list), name)
		}
	}
	setChecks := func(enabled [3]bool) {
		for i, checked := range enabled {
			st.dialog.ChildByID(uint(1991+i)).DrawData().SetStateFlags(4, checked)
		}
	}
	choose := func(name string) {
		t.Helper()
		require.NotNil(t, st.locale)
		list := st.locale.ChildByID(1981)
		for i, label := range westwoodRosterTestLabels(list) {
			if label == name {
				list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetSelection, uintptr(i), 0))
				click(st.locale, 1985)
				return
			}
		}
		t.Fatalf("missing country %q", name)
	}
	drain := func() {
		t.Helper()
		tick := time.NewTicker(time.Millisecond)
		defer tick.Stop()
		for st.request != nil {
			st.poll()
			select {
			case <-tick.C:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		}
	}
	expectOriginalCommands := func(name string) {
		t.Helper()
		for _, action := range original.Cases[cases[name]].Actions {
			switch action[0] {
			case "set permissions":
				expectCommand(fmt.Sprintf("SETOPT %d,%d", 16+int(action[1].(float64)), 32+int(action[2].(float64))))
			case "set locale":
				expectCommand(fmt.Sprintf("SETLOCALE %d", int(action[1].(float64))))
			}
		}
	}

	st.showWestwoodChatOptions_449280()
	check("open")
	setChecks([3]bool{true, false, false})
	click(st.dialog, 1995)
	check("cancel checkbox changes")

	st.showWestwoodChatOptions_449280()
	click(st.dialog, 1994)
	check("apply unchanged checkboxes")
	expectOriginalCommands("apply unchanged checkboxes")
	drain()

	st.showWestwoodChatOptions_449280()
	click(st.dialog, 1996)
	check("country directory")
	setChecks([3]bool{true, false, false})
	choose("South Korea")
	check("choose South Korea")
	click(st.dialog, 1995)
	check("cancel options after choosing country")
	expectOriginalCommands("choose South Korea")
	drain()
	saved, err := loadWestwoodProfiles(st.profilePath)
	require.NoError(t, err)
	require.Equal(t, st.profiles, saved)

	st.showWestwoodChatOptions_449280()
	click(st.dialog, 1996)
	choose("Unknown")
	check("choose unknown")
	setChecks([3]bool{true, false, false})
	click(st.dialog, 1994)
	expectOriginalCommands("choose unknown")
	drain()
	expectOriginalCommands("apply checkbox changes")
	saved, err = loadWestwoodProfiles(st.profilePath)
	require.NoError(t, err)
	require.Equal(t, st.profiles, saved)
	require.Equal(t, westwoodCountryUnknown, saved.Country)
	require.Equal(t, westwoodChatOptions{Filter: true, HideFromFind: true, IgnorePages: true}, saved.Chat)

	require.NoError(t, setWestwoodChatOptions(ctx, cli, saved.Country, saved.Chat))
	expectOriginalCommands("choose unknown")
	expectCommand("SETOPT 16,32")
}
