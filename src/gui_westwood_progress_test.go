//go:build !server

package opennox

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/strman"
	"github.com/opennox/xwis"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestWestwoodLoginProgressMatchesOriginal44AF0E(t *testing.T) {
	const child = "OPENNOX_TEST_WESTWOOD_LOGIN_PROGRESS"
	if os.Getenv(child) == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestWestwoodLoginProgressMatchesOriginal44AF0E$")
		cmd.Env = append(os.Environ(), child+"=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("Westwood login progress: %v\n%s", err, output)
		}
		return
	}

	type loginSnapshot struct {
		Name                                   string
		Phase, Focus                           int
		LoginEnabled, BackEnabled, SaveChecked bool
		Progress, Picker                       bool
		Error                                  *struct {
			Owner       uint
			Title, Body string
			Flags       gui.DialogFlags
		}
	}
	var original struct {
		GameExeSHA256 string
		Cases         []loginSnapshot
	}
	raw, err := os.ReadFile("testdata/westwood_login_progress_original_44af0e.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &original))
	require.Equal(t, "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a", original.GameExeSHA256)
	cases := make(map[string]loginSnapshot, len(original.Cases))
	for _, c := range original.Cases {
		cases[c.Name] = c
	}

	t.Chdir(t.TempDir())
	require.NoError(t, os.Mkdir("window", 0700))
	writeWindow := func(file string, id uint, widgets string) {
		t.Helper()
		wnd := fmt.Sprintf("WINDOW\n%d 0 0 250 180 USER;\nSTATUS = ENABLED;\nCHILD\n%sEND\nEND\n", id, widgets)
		require.NoError(t, os.WriteFile("window/"+file, []byte(wnd), 0600))
	}
	writeWindow("wolProg.wnd", 1800, `
WINDOW
1801 0 0 70 12 USER;
STATUS = IMAGE;
END
WINDOW
1802 0 12 70 12 USER;
STATUS = HIDDEN+IMAGE;
END
WINDOW
1803 0 24 70 12 USER;
STATUS = HIDDEN+IMAGE;
END
WINDOW
1806 5 40 70 12 PUSHBUTTON;
STATUS = ENABLED;
END
`)
	writeWindow("servlist.wnd", 1960, `
WINDOW
1961 0 0 120 65 SCROLLLISTBOX;
STATUS = ENABLED;
DATA = 16 10 0 1 0 0 0;
END
WINDOW
1962 0 80 70 12 PUSHBUTTON;
STATUS = ENABLED;
END
WINDOW
1963 0 100 70 12 PUSHBUTTON;
STATUS = ENABLED;
END
`)
	var dialog strings.Builder
	for id := uint(4001); id <= 4010; id++ {
		kind, status, data := "USER", "ENABLED+HIDDEN", ""
		if id == guiDialogTitleID || id == guiDialogTextID {
			kind, status, data = "STATICTEXT", "ENABLED", "DATA = 1 0 WindowDir:Blank;\n"
		}
		fmt.Fprintf(&dialog, "WINDOW\n%d 0 0 70 12 %s;\nSTATUS = %s;\n%sEND\n", id, kind, status, data)
	}
	writeWindow("dlg.wnd", 4000, dialog.String())
	strMan = strman.New()
	require.NoError(t, os.WriteFile("labels.json", []byte(`{"entries":[
		{"id":"WindowDir:Blank","vals":[{"str":""}]},
		{"id":"Wol.c:WolApierror","vals":[{"str":"Error!"}]},
		{"id":"Wol.c:NickInUse","vals":[{"str":"Nickname in use"}]}
	]}`), 0600))
	require.NoError(t, strMan.ReadJSON("labels.json"))
	log := slog.Default()
	srv := server.New(log, nil, strMan)
	t.Cleanup(srv.Close)
	renderer := noxrender.NewRender(log, nil)
	g := gui.New(renderer)
	noxClient = &Client{Client: &client.Client{GUI: g, Server: srv, Log: log}, r: NewNoxRender(renderer)}
	optionsBackWindow_713830 = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 40, 20, nil)
	for _, id := range []uint{151, 152} {
		g.NewWindowRaw(optionsBackWindow_713830, gui.StatusEnabled, 0, 0, 12, 12, nil).SetID(id)
	}
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 250, 180, nil)
	root.SetID(uint(westwoodOnlineState))
	entry := func(id uint) *gui.Window {
		w := gui.NewEntryFieldRaw(g, root, gui.StatusEnabled, 0, 0, 60, 12,
			&gui.WindowData{Window: root, Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 16})
		w.SetID(id)
		return w
	}
	list := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 0, 0, 130, 65,
		&gui.WindowData{Window: root, Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: 16, LineHeight: 10})
	st := &westwoodOnlineScreen{root: root, name: entry(westwoodLoginName), password: entry(westwoodPassword), list: list,
		save: g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 60, 12, nil)}
	t.Cleanup(func() {
		st.closeLoginAttempt()
		dismissActiveDialog_44A400()
		g.DestroyAll()
	})

	await := func(ready func() bool) {
		t.Helper()
		end := time.Now().Add(3 * time.Second)
		for !ready() && time.Now().Before(end) {
			st.pollLogin()
			time.Sleep(time.Millisecond)
		}
		require.True(t, ready(), "sign-in did not reach the expected stage")
	}
	inspect := func(label string) {
		t.Helper()
		want, ok := cases[label]
		require.True(t, ok, label)
		require.Equal(t, want.Phase, legacy.WOLState_41E2F0(), label)
		require.Equal(t, want.LoginEnabled, root.GetFlags().IsEnabled(), label)
		require.Equal(t, want.BackEnabled, optionsBackWindow_713830.ChildByID(152).GetFlags().IsEnabled(), label)
		require.Equal(t, want.SaveChecked, st.save.DrawData().StateFlags&4 != 0, label)
		require.Equal(t, want.Progress, st.attempt != nil && st.attempt.progress != nil, label)
		require.Equal(t, want.Picker, st.attempt != nil && st.attempt.serverList != nil, label)
		if want.Focus == westwoodLoginName && want.LoginEnabled {
			require.Same(t, st.name, g.Focused(), label)
		}
		if want.Error == nil {
			require.Nil(t, activeModalDialog_69F0A4, label)
			return
		}
		dialog := activeModalDialog_69F0A4
		require.NotNil(t, dialog, label)
		require.Same(t, dialog, g.StackHead(), label)
		require.Equal(t, want.Error.Owner, modalDialogOwner_69F0A8.ID(), label)
		require.Equal(t, want.Error.Flags, gui.DialogFlags(memmap.Uint32(0x5D4594, modalDialogFlagsOffset_69F0B4)), label)
		caption := func(id uint) string {
			return alloc.GoString16((*gui.StaticTextData)(dialog.ChildByID(id).WidgetData).Text)
		}
		require.Equal(t, "Error!", caption(guiDialogTitleID), label)
		require.Equal(t, "Nickname in use", caption(guiDialogTextID), label)
	}
	click := func(win *gui.Window, id uint) {
		t.Helper()
		win.DispatchWindowMessage(&WindowControlActivated{Control: win.ChildByID(id)})
	}
	completed := 0
	var directory chan []xwis.LobbyServer
	var authResult chan error
	begin := func() {
		directory, authResult = make(chan []xwis.LobbyServer, 1), make(chan error, 1)
		directoryReply, loginReply := directory, authResult
		st.listServers = func(ctx context.Context) ([]xwis.LobbyServer, error) {
			select {
			case reply := <-directoryReply:
				return reply, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		st.authenticate = func(ctx context.Context, _ xwis.LobbyServer, _ westwoodProfile, _ int, _ westwoodChatOptions) westwoodLoginResult {
			select {
			case err := <-loginReply:
				return westwoodLoginResult{err: err}
			case <-ctx.Done():
				return westwoodLoginResult{err: ctx.Err()}
			}
		}
		st.startLogin(westwoodProfile{Name: "TestNox"}, "", func(westwoodLoginResult) { completed++ })
	}
	servers := []xwis.LobbyServer{{Name: "Loopback", Addr: "127.0.0.1:4100"}}
	connect := func() {
		t.Helper()
		directory <- servers
		await(func() bool { return st.attempt != nil && st.attempt.serverList != nil })
		click(st.attempt.serverList.window, 1962)
		inspect("confirm server and begin authentication")
	}

	begin()
	inspect("start directory request")
	directory <- nil
	await(func() bool { return st.attempt != nil && st.attempt.serverList != nil })
	inspect("directory success opens picker")
	require.False(t, st.attempt.serverList.ok.GetFlags().IsEnabled())
	click(st.attempt.serverList.window, 1963)
	inspect("cancel server picker")

	begin()
	connect()
	click(st.attempt.progress, westwoodProgressCancel)
	inspect("cancel authentication")
	begin()
	inspect("retry after cancel")
	canceledDirectory := st.attempt.directory
	st.attempt.progress.DispatchInputEvent(gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: true})
	require.Nil(t, st.attempt)
	select {
	case result := <-canceledDirectory:
		require.ErrorIs(t, result.err, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("Escape left the directory request running")
	}
	st.pollLogin()
	inspect("cancel authentication") // The chosen Escape behavior also cancels the request.

	st.profiles = westwoodProfiles{Selected: "TestNox", Saved: []westwoodProfile{{Name: "TestNox", Token: "testtest"}}}
	begin()
	connect()
	authResult <- xwis.ErrNicknameInUse
	await(func() bool { return st.attempt == nil })
	inspect("nickname already in use")
	require.Equal(t, "TestNox", gui.EntryFieldValue(st.name))
	require.Equal(t, westwoodSavedMask, gui.EntryFieldValue(st.password))
	click(activeModalDialog_69F0A4, guiDialogOKID)
	require.Nil(t, activeModalDialog_69F0A4)

	begin()
	directory <- servers
	await(func() bool { return st.attempt != nil && st.attempt.serverList != nil })
	click(st.attempt.serverList.window, 1962)
	authResult <- nil
	await(func() bool { return st.attempt == nil })
	require.Equal(t, 1, completed)
	require.Equal(t, cases["successful authentication"].Phase, legacy.WOLState_41E2F0())
	require.Nil(t, g.StackHead())

	require.NoError(t, os.Rename("window/wolProg.wnd", "window/wolProg.fixture"))
	begin()
	require.NotNil(t, st.attempt.legacyDialog)
	st.attempt.legacyDialog.DispatchInputEvent(gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: true})
	require.Nil(t, st.attempt)
	inspect("cancel with a saved login")
}
