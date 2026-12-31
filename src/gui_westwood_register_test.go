package opennox

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestWestwoodRegistrationBirthdate(t *testing.T) {
	now := time.Date(2026, time.December, 9, 14, 0, 0, 0, time.UTC)
	const email = "player@example.invalid"
	const invalidAge = "Wolreg.c:ErrAge"
	for _, tc := range []struct {
		name, email, month, day, year string
		age                           int
		message                       strman.ID
	}{
		{"four digit year required before email", "", "12", "9", "26", 0, invalidAge},
		{"email required", "", "12", "9", "2000", 0, "Wolreg.c:ErrEmail"},
		{"month out of range", email, "13", "9", "2000", 0, invalidAge},
		{"invalid leap day", email, "2", "29", "2001", 0, invalidAge},
		{"valid leap day", email, "2", "29", "2000", 26, ""},
		{"future birthdate", email, "12", "10", "2026", 0, invalidAge},
		{"day before thirteenth birthday", email, "12", "10", "2013", 12, ""},
		{"thirteenth birthday", email, "12", "9", "2013", 13, ""},
		{"day before eighteenth birthday", email, "12", "10", "2008", 17, ""},
		{"eighteenth birthday", email, "12", "9", "2008", 18, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			age, message := validateWestwoodBirthdate(now, tc.email, tc.month, tc.day, tc.year)
			if age != tc.age || message != tc.message {
				t.Errorf("age and message = (%d, %q), want (%d, %q)", age, message, tc.age, tc.message)
			}
		})
	}
}

func TestWestwoodRegistrationMatchesOriginal4685D0(t *testing.T) {
	if isDedicatedServer {
		t.Skip("requires the client window loader")
	}
	const child = "OPENNOX_TEST_WESTWOOD_REGISTRATION"
	if os.Getenv(child) == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestWestwoodRegistrationMatchesOriginal4685D0$")
		cmd.Env = append(os.Environ(), child+"=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("Westwood registration: %v\n%s", err, output)
		}
		return
	}

	type snapshot struct {
		Name                   string
		Phase                  int
		Open, Enabled          bool
		LoginEnabled           bool
		SharedBackEnabled      bool
		OptionsEnabled         bool
		BackVisible, OKVisible bool
		ParentEmailVisible     bool
		Panes                  []uint
		Choices                []bool
	}
	var original struct {
		GameExeSHA256 string
		Cases         []snapshot
	}
	raw, err := os.ReadFile("testdata/westwood_registration_original_4685d0.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &original))
	require.Equal(t, "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a", original.GameExeSHA256)
	cases := make(map[string]snapshot, len(original.Cases))
	for _, c := range original.Cases {
		cases[c.Name] = c
	}

	t.Chdir(t.TempDir())
	require.NoError(t, os.Mkdir("window", 0700))
	var wnd strings.Builder
	wnd.WriteString("WINDOW\n1750 321 51 250 180 USER;\nSTATUS = ENABLED;\nCHILD\n")
	widget := func(id uint, kind, data string) {
		fmt.Fprintf(&wnd, "WINDOW\n%d 0 0 120 12 %s;\nSTATUS = ENABLED;\n%sEND\n", id, kind, data)
	}
	widget(registrationOK, "PUSHBUTTON", "")
	widget(registrationBack, "PUSHBUTTON", "")
	for _, id := range []uint{registrationAgePane, registrationAccountPane, registrationMessagePane} {
		widget(id, "USER", "")
	}
	for id := uint(registrationMonth); id <= registrationParentEmail; id++ {
		widget(id, "ENTRYFIELD", "DATA = 40 -1 0 0;\n")
	}
	widget(registrationNewsletter, "CHECKBOX", "")
	widget(registrationShareInfo, "CHECKBOX", "")
	widget(registrationMessage, "STATICTEXT", "DATA = 1 0 WindowDir:Blank;\n")
	wnd.WriteString("END\nEND\n")
	require.NoError(t, os.WriteFile("window/wolreg.wnd", []byte(wnd.String()), 0600))
	strMan = strman.New()
	require.NoError(t, os.WriteFile("labels.json", []byte(`{"entries":[
		{"id":"WindowDir:Blank","vals":[{"str":""}]},
		{"id":"OptsBack.wnd:Back","vals":[{"str":"Back"}]},
		{"id":"Wolstate.c:Timeout","vals":[{"str":"Timed out"}]}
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
	entry := func(id uint) *gui.Window {
		win := gui.NewEntryFieldRaw(g, root, gui.StatusEnabled, 0, 0, 60, 12,
			&gui.WindowData{Window: root, Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 16})
		win.SetID(id)
		return win
	}
	st := &westwoodOnlineScreen{
		root: root, profilePath: "profiles.json", name: entry(westwoodLoginName), password: entry(westwoodPassword),
		save: g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 60, 12, nil),
		list: gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 0, 0, 130, 65,
			&gui.WindowData{Window: root, Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: westwoodProfileLimit, LineHeight: 10}),
	}
	t.Cleanup(func() {
		st.closeLoginAttempt()
		g.DestroyAll()
	})

	inspect := func(label string) {
		t.Helper()
		want, ok := cases[label]
		require.True(t, ok, label)
		require.Equal(t, want.Phase, legacy.WOLState_41E2F0(), label)
		require.Equal(t, want.LoginEnabled, root.GetFlags().IsEnabled(), label)
		require.Equal(t, want.SharedBackEnabled, optionsBackWindow_713830.ChildByID(152).GetFlags().IsEnabled(), label)
		require.Equal(t, want.OptionsEnabled, optionsBackWindow_713830.ChildByID(151).GetFlags().IsEnabled(), label)
		w := st.dialog
		require.Equal(t, want.Open, w != nil, label)
		if w == nil {
			return
		}
		visible := func(id uint) bool { return !w.ChildByID(id).GetFlags().IsHidden() }
		require.Equal(t, want.Enabled, w.GetFlags().IsEnabled(), label)
		require.Equal(t, want.BackVisible, visible(registrationBack), label)
		require.Equal(t, want.OKVisible, visible(registrationOK), label)
		var panes []uint
		for _, id := range []uint{registrationAgePane, registrationAccountPane, registrationMessagePane} {
			if visible(id) {
				panes = append(panes, id)
			}
		}
		require.Equal(t, want.Panes, panes, label)
		require.Equal(t, want.ParentEmailVisible, visible(registrationAccountPane) && visible(registrationParentEmail), label)
		for i, id := range []uint{registrationNewsletter, registrationShareInfo} {
			require.Equal(t, want.Choices[i], w.ChildByID(id).DrawData().StateFlags&4 != 0, label)
		}
	}
	click := func(id uint) {
		st.dialog.DispatchWindowMessage(&WindowControlActivated{Control: st.dialog.ChildByID(id)})
	}
	fillAdult := func(name string) {
		for id, value := range map[uint]string{
			registrationEmail: "player@example.invalid", registrationMonth: "1", registrationDay: "1",
			registrationYear: strconv.Itoa(time.Now().Year() - 30),
		} {
			gui.SetEntryFieldValue(st.dialog.ChildByID(id), value)
		}
		click(registrationOK)
		inspect("adult account form")
		gui.SetEntryFieldValue(st.dialog.ChildByID(registrationName), name)
		gui.SetEntryFieldValue(st.dialog.ChildByID(registrationPassword), "testpass")
		gui.SetEntryFieldValue(st.dialog.ChildByID(registrationVerify), "testpass")
	}
	awaitReply := func() {
		t.Helper()
		for until := time.Now().Add(time.Second); st.attempt != nil && time.Now().Before(until); {
			st.pollLogin()
			time.Sleep(time.Millisecond)
		}
		require.Nil(t, st.attempt)
	}

	st.showWestwoodRegistration_4683B0()
	inspect("open registration")
	click(registrationBack)
	inspect("Back from age form")

	st.showWestwoodRegistration_4683B0()
	fillAdult("Expired")
	st.registerAccount = func(context.Context, westwoodProfile) error { return context.DeadlineExceeded }
	click(registrationOK)
	awaitReply()
	inspect("registration reply timeout")
	message := st.dialog.ChildByID(registrationMessage)
	require.Equal(t, "Timed out", alloc.GoString16((*gui.StaticTextData)(message.WidgetData).Text))
	click(registrationBack)
	inspect("Back from registration reply timeout")

	lateReply := make(chan error, 1)
	st.registerAccount = func(ctx context.Context, _ westwoodProfile) error {
		<-ctx.Done()
		lateReply <- ctx.Err()
		return nil // Simulate a successful server reply when the user has already canceled.
	}
	click(registrationOK)
	inspect("registration pending")
	st.dialog.DispatchInputEvent(gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: true})
	require.Nil(t, st.attempt)
	select {
	case err := <-lateReply:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("Escape left the registration request running")
	}
	st.pollLogin()
	inspect("Back to age form")
	require.Empty(t, st.profiles.Saved)
	require.NoFileExists(t, st.profilePath)

	fillAdult("TestNox")
	st.registerAccount = func(context.Context, westwoodProfile) error { return nil }
	click(registrationOK)
	awaitReply()
	inspect("registered account confirmation")
	profiles, err := loadWestwoodProfiles(st.profilePath)
	require.NoError(t, err)
	require.Equal(t, "TestNox", profiles.Selected)
	require.Len(t, profiles.Saved, 1)
	click(registrationOK)
	inspect("OK completes registration")
	require.Equal(t, profiles.Selected, gui.EntryFieldValue(st.name))
	require.Equal(t, westwoodSavedMask, gui.EntryFieldValue(st.password))

	for i := 1; i < westwoodProfileLimit; i++ {
		st.profiles.remember(westwoodProfile{Name: fmt.Sprintf("Name%03d", i), Token: "akMcGcIk"}, true)
	}
	require.NoError(t, st.profiles.save(st.profilePath))
	full, err := loadWestwoodProfiles(st.profilePath)
	require.NoError(t, err)
	require.Len(t, full.Saved, 128)
	st.showWestwoodRegistration_4683B0()
	fillAdult("NewLogin")
	var registered westwoodProfile
	st.registerAccount = func(_ context.Context, profile westwoodProfile) error {
		registered = profile
		return nil
	}
	click(registrationOK)
	awaitReply()
	require.Equal(t, full, st.profiles)
	click(registrationOK)
	require.Equal(t, "NewLogin", registered.Name)
	for range 2 {
		got, ok := st.loginProfile()
		require.True(t, ok)
		require.Equal(t, registered, got)
		require.Zero(t, st.save.DrawData().StateFlags&4)
		st.restoreLogin()
	}
	reopened, err := loadWestwoodProfiles(st.profilePath)
	require.NoError(t, err)
	require.Equal(t, full, reopened)
}
