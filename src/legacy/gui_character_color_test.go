package legacy

import (
	"slices"
	"testing"
	"unicode/utf16"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/server"
)

func TestNormalizeCharacterColorProfileName4A6B50(t *testing.T) {
	for _, tc := range []struct {
		input, want string
		ok          bool
	}{
		{input: "\u3000?용사\u202f", want: "-용사", ok: true},
		{input: "\u2029\u3000", want: "\u2029\u3000", ok: false},
		{input: "\u00a0Name\u00a0", want: "\u00a0Name\u00a0", ok: true},
		{input: " \t*Name? \r", want: "-Name?", ok: true},
	} {
		var p server.SavePlayerInfo
		p.SetName(tc.input)
		if ok := normalizeCharacterColorProfileName_4A6B50(p.NameBuf[:]); ok != tc.ok || p.Name() != tc.want {
			t.Errorf("normalize %q = %q, %v, want %q, %v", tc.input, p.Name(), ok, tc.want, tc.ok)
		}
	}
}

func TestCharacterColorNameFitsProfileBuffer(t *testing.T) {
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	old := colorSelectName
	t.Cleanup(func() { colorSelectName = old })
	colorSelectName = gui.NewEntryFieldRaw(g, nil, gui.StatusEnabled, 0, 0, 204, 20,
		&gui.WindowData{Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 25})
	name := utf16.Encode([]rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ"))
	gui.ReplaceEntryFieldTextUTF16(colorSelectName, name)
	profile := server.SavePlayerInfo{PlayerClassVal: 2, IsFemaleVal: 1}
	colorSelectionName(profile.NameBuf[:])
	if !slices.Equal(profile.NameBuf[:24], name[:24]) || profile.NameBuf[24] != 0 {
		t.Fatalf("profile name = %#v", profile.NameBuf)
	}
	if profile.PlayerClassVal != 2 || profile.IsFemaleVal != 1 {
		t.Fatal("writing a name changed adjacent character fields")
	}
}
