package opennox

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/opennox/v1/client/gui"
)

func TestWestwoodProfilesRememberAndForget(t *testing.T) {
	path := filepath.Join(t.TempDir(), "westwood-logins.json")
	profile := westwoodProfile{Name: "TestNox", Token: "akMcGcIk"}
	p, err := loadWestwoodProfiles(path)
	if err != nil {
		t.Fatal(err)
	}
	p.Country = 20
	p.remember(profile, true)
	if err := p.save(path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatal("the profile file must be private")
	}
	loaded, err := loadWestwoodProfiles(path)
	if err != nil || !reflect.DeepEqual(loaded, p) {
		t.Fatalf("profile did not round-trip: %v", err)
	}
	loaded.remember(westwoodProfile{Name: "testnox"}, false)
	if err := loaded.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err = loadWestwoodProfiles(path)
	if err != nil || loaded.Country != 20 || loaded.Selected != "" || len(loaded.Saved) != 0 {
		t.Fatalf("the unchecked login remained saved: %v", err)
	}
}

func TestWestwoodFullLoginList(t *testing.T) {
	var p westwoodProfiles
	for i := range westwoodProfileLimit {
		p.remember(westwoodProfile{Name: fmt.Sprintf("Name%03d", i), Token: "akMcGcIk"}, true)
	}
	saved, selected := slices.Clone(p.Saved), p.Selected
	extra := westwoodProfile{Name: "NewLogin", Token: "gqDgGgiG"}
	for _, save := range []bool{true, false} {
		p.remember(extra, save)
		if !slices.Equal(p.Saved, saved) || p.Selected != selected {
			t.Fatalf("full list or selection changed with save=%t", save)
		}
	}
	updated := westwoodProfile{Name: "name000", Token: extra.Token}
	p.remember(updated, true)
	if len(p.Saved) != 128 || p.Saved[0] != updated || p.Selected != updated.Name {
		t.Fatal("could not update the first saved account in place")
	}
	p.remember(saved[0], false)
	p.remember(extra, true)
	if len(p.Saved) != 128 || !slices.Equal(p.Saved[:127], saved[1:]) || p.Saved[127] != extra || p.Selected != extra.Name {
		t.Fatal("explicit removal did not make room for the new login")
	}
}

func westwoodLoginFields(t *testing.T) *westwoodOnlineScreen {
	t.Helper()
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	st := &westwoodOnlineScreen{
		name: gui.NewEntryFieldRaw(g, root, gui.StatusEnabled, 0, 0, 200, 20,
			&gui.WindowData{Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 10}),
		password: gui.NewEntryFieldRaw(g, root, gui.StatusEnabled, 0, 20, 200, 20,
			&gui.WindowData{Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 9, MaskText: 1}),
		save: g.NewWindowRaw(root, gui.StatusEnabled, 0, 40, 200, 20, nil),
	}
	st.bindLoginEntries()
	return st
}

func TestWestwoodPasswordEdit44AAD0(t *testing.T) {
	st := westwoodLoginFields(t)
	profile := westwoodProfile{Name: "TestNox", Token: "akMcGcIk"}
	st.profiles.remember(profile, true)
	for _, event := range []gui.WindowKeyPress{
		{Key: keybind.KeyBackspace, Pressed: true},
		{Key: keybind.KeyBackspace, Pressed: false},
		{Key: keybind.KeyTab, Pressed: true},
	} {
		st.fillLogin(profile, true)
		st.password.DispatchWindowMessage(gui.WindowFocusGained)
		st.password.DispatchWindowMessage(gui.WindowFocusLost)
		if got, ok := st.loginProfile(); !ok || got != profile || gui.EntryFieldValue(st.password) != westwoodSavedMask {
			t.Fatal("focus alone cleared the saved login")
		}
		st.password.DispatchInputEvent(event)
		if st.useSavedPassword || st.selected.Token != "" || gui.EntryFieldValue(st.password) != "" {
			t.Fatalf("key event %+v retained the saved password", event)
		}
		gui.SetEntryFieldValue(st.password, "Fixture1")
		st.password.DispatchInputEvent(gui.WindowKeyPress{Key: keybind.KeyBackspace, Pressed: true})
		if gui.EntryFieldValue(st.password) != "Fixture" || st.profiles.Saved[0] != profile {
			t.Fatal("normal edit failed or changed the saved account")
		}
	}
}

func TestWestwoodLoginUsesSavedTokenOnlyForItsName(t *testing.T) {
	st := westwoodLoginFields(t)
	profile := westwoodProfile{Name: "TestNox", Token: "akMcGcIk"}
	st.fillLogin(profile, true)
	if gui.EntryFieldValue(st.password) != westwoodSavedMask || st.save.DrawData().StateFlags&4 == 0 {
		t.Fatal("selecting the saved login must fill the masked entry and checkbox")
	}
	if got, ok := st.loginProfile(); !ok || got != profile {
		t.Fatal("selected login did not reuse its saved token")
	}
	gui.SetEntryFieldValue(st.name, "Other")
	if _, ok := st.loginProfile(); ok {
		t.Fatal("editing the name reused another account's saved password")
	}
	st.useSavedPassword = false
	gui.SetEntryFieldValue(st.password, "Fixture1")
	if got, ok := st.loginProfile(); !ok || got.Name != "Other" || got.Token != "gqDgGgiG" {
		t.Fatal("replacing the password did not use the edited credentials")
	}
}
