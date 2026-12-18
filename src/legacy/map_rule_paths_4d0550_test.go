package legacy

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func TestMapRulePaths4D0550(t *testing.T) {
	oldMode, oldInternet := ConnectionMode_43AF70(), InternetGameFlag_85B7B0()
	t.Cleanup(func() {
		SetConnectionMode_43AF50(int(oldMode))
		SetInternetGameFlag_85B7B0(oldInternet)
	})
	SetConnectionMode_43AF50(0)
	nested := "/" + strings.Repeat("campaign-save/", 26) + "war03c"
	for _, test := range []struct {
		name        string
		mapFile     string
		firstExists bool
		valid       bool
		want        []string
	}{
		{
			name:        "directory rules",
			mapFile:     `maps\crypt\crypt.map`,
			firstExists: true,
			valid:       true,
			want:        []string{`maps\crypt\user.rul`},
		},
		{
			name:    "map rules fallback",
			mapFile: `maps\crypt\crypt.map`,
			valid:   true,
			want:    []string{`maps\crypt\user.rul`, `maps\crypt\crypt.rul`},
		},
		{
			name:    "absolute saved map",
			mapFile: nested + ".map",
			valid:   true,
			want:    []string{nested + ".mapuser.rul", nested + ".rul"},
		},
		{
			name:    "root separator without directory",
			mapFile: `\crypt.map`,
			valid:   true,
			want:    []string{`\crypt.mapuser.rul`, `\crypt.rul`},
		},
		{
			name:    "C string terminator",
			mapFile: "crypt.map\x00ignored",
			valid:   true,
			want:    []string{"crypt.mapuser.rul", "crypt.rul"},
		},
		{name: "short filename", mapFile: "x"},
		{name: "empty filename"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var paths []string
			valid := applyMapRuleFiles_4D0550(test.mapFile, func(path string) bool {
				paths = append(paths, path)
				return test.firstExists && len(paths) == 1
			})
			if valid != test.valid || !slices.Equal(paths, test.want) {
				t.Fatalf("valid=%t paths=%q, want valid=%t paths=%q", valid, paths, test.valid, test.want)
			}
		})
	}
}

func TestLoadMapRulesWestwoodOverride4D0550(t *testing.T) {
	oldMode, oldInternet := ConnectionMode_43AF70(), InternetGameFlag_85B7B0()
	oldFlags, oldExec := noxflags.GetGame(), ExecConsoleCmd
	t.Cleanup(func() {
		SetConnectionMode_43AF50(int(oldMode))
		SetInternetGameFlag_85B7B0(oldInternet)
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		ExecConsoleCmd = oldExec
	})
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeArena)
	dir := filepath.Join("maps", "crypt")
	for _, tc := range []struct {
		name              string
		mode, internet    int
		mapFile, userFile bool
		want              []string
	}{
		{"Westwood after user rules", 1, 1, true, true, []string{"user rule", "Internet rule"}},
		{"Westwood after map rules", 1, 0, true, false, []string{"map rule", "Internet rule"}},
		{"Westwood without map rules", 1, 1, false, false, []string{"Internet rule"}},
		{"Go connection with Internet flag", 0, 1, true, true, []string{"user rule"}},
		{"other connection", 2, 0, true, false, []string{"map rule"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			write := func(path, text string) {
				t.Helper()
				data := "[DEATHMATCH]\n" + text + "\r\n[QUEST]\nignored\n"
				if err := os.WriteFile(path, []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			write("internet.rul", "Internet rule")
			if tc.mapFile {
				write(filepath.Join(dir, "crypt.rul"), "map rule")
			}
			if tc.userFile {
				write(filepath.Join(dir, "user.rul"), "user rule")
			}
			SetConnectionMode_43AF50(tc.mode)
			SetInternetGameFlag_85B7B0(tc.internet)
			var got []string
			ExecConsoleCmd = func(_ context.Context, command string) bool {
				got = append(got, command)
				return true
			}
			LoadMapRules_4D0550(`maps\crypt\crypt.map`)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("rules executed in order %q, want %q", got, tc.want)
			}
		})
	}
}
