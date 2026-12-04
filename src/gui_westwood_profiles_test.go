package opennox

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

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

func TestWestwoodLoginUsesSavedTokenOnlyForItsName(t *testing.T) {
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
	profile := westwoodProfile{Name: "TestNox", Token: "akMcGcIk"}
	st.selectLogin(profile)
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
