package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestOpenClientVoteWindow_48CB10(t *testing.T) {
	type voteCase struct {
		Mode        int32
		Registered  bool
		PriorReset  legacyUint32 `json:"prior_reset"`
		Replacement string
		Result      uint32
		Trace       []string
		Hidden      [3]bool
	}
	cases := []voteCase{
		{Mode: 0, Replacement: "after row", Hidden: [3]bool{false, true, true}, Trace: []string{
			"clear players 7", "clear topics 7", "title title Kick Player", "add players 4 Åsa", "toggle players 0", "toggle players 0",
			"add players 4 별", "toggle players 1", "show root",
		}},
		{Mode: 2, PriorReset: 1, Replacement: "after clear", Hidden: [3]bool{true, true, false}, Trace: []string{
			"clear players 7", "clear new-topics 7", "title new-title Reset Quest?", "add new-topics 4 Yes", "add new-topics 4 No",
			"choose new-topics 0", "show new-root",
		}},
		{Mode: 4, Trace: []string{"clear players 7", "clear topics 7", "dialog 33 Vote Cannot vote"}, Hidden: [3]bool{true, true, true}},
	}
	if path := os.Getenv("NOX_CLIENT_VOTE_WINDOW_ORACLE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &cases); err != nil {
			t.Fatal(err)
		}
	}
	localized := strman.New()
	var entries []strman.Entry
	for key, text := range map[string]string{
		"GUIVote.c:NotAllowedVote": "Cannot vote", "guiquit.c:Vote": "Vote", "GUIVote.c:SelectVoteTopic": "Select a topic",
		"GUIVote.c:VoteTopicLabel": "Topic:", "GUIVote.c:VoteResetServer": "Reset this Quest", "GUIVote.c:VoteKickPlayer": "Kick Player",
		"Vote:ResetQuest": "Reset Quest?", "WindowDir:Yes": "Yes", "WindowDir:No": "No",
	} {
		entries = append(entries, strman.Entry{ID: strman.ID(key), Vals: []strman.Variant{{Str: text}}})
	}
	data, err := json.Marshal(struct {
		Entries []strman.Entry `json:"entries"`
	}{entries})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "vote-strings.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := localized.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
	world := server.NewHigh(nil, nil, localized)
	windows := gui.NewHigh(nil)
	oldClient, oldServer, oldDialog := GetClient, GetServer, OpenModalDialog_449A10
	oldWindow, oldLocal := voteWindow, LocalClientPlayer_853BB0()
	oldMode, oldReset := legacyWords.voteWindowMode_6F8A90, legacyWords.questResetVoteSelected_6F8AA8
	selected := selectedVoteTargetNames_6F7C8C()
	oldNames, oldCount := *selected, legacyWords.selectedVotePlayerCount_6F8AA0
	t.Cleanup(func() {
		windows.DestroyAll()
		SetLocalClientPlayer_853BB0(oldLocal)
		world.Close()
		GetClient, GetServer, OpenModalDialog_449A10 = oldClient, oldServer, oldDialog
		voteWindow = oldWindow
		legacyWords.voteWindowMode_6F8A90, legacyWords.questResetVoteSelected_6F8AA8 = oldMode, oldReset
		*selected, legacyWords.selectedVotePlayerCount_6F8AA0 = oldNames, oldCount
	})
	GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: windows}} }
	GetServer = func() Server { return &clientStringsTestServer{game: world} }
	for index, name := range []string{"Local", "Åsa", "별"} {
		player := world.Players.ByIndRaw(ntype.PlayerInd(index))
		*player = server.Player{Active: 1, PlayerInd: byte(index)}
		alloc.StrCopyZero16(player.NameFinal[:], name)
	}
	local := world.Players.ByIndRaw(0)
	SetLocalClientPlayer_853BB0(local)
	setSelection := func(values ...string) {
		for i, value := range values {
			alloc.StrCopyZero16(selected[i][:], value)
		}
		legacyWords.selectedVotePlayerCount_6F8AA0 = legacyUint32(len(values))
	}
	var tc voteCase
	var trace []string
	root := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 240, 120, nil)
	replacementRoot := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 240, 120, nil)
	var replacementTopics *gui.Window
	control := func(parent *gui.Window, label string, id int) *gui.Window {
		win := windows.NewWindowRaw(parent, gui.StatusEnabled, 0, 0, 20, 20, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
			first, second := event.EventArgsC()
			switch event.EventCode() {
			case gui.EventListClear:
				trace = append(trace, fmt.Sprintf("clear %s %d", label, legacyWords.voteWindowMode_6F8A90))
				if label == "players" && tc.Replacement == "after clear" {
					voteWindow.root_6F8A94, voteWindow.topicList_6F8A9C = replacementRoot, replacementTopics
				}
			case gui.EventStaticTextSetText:
				trace = append(trace, fmt.Sprintf("title %s %s", label, alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(first)))))
			case gui.EventListAddText:
				name := alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(first)))
				trace = append(trace, fmt.Sprintf("add %s %d %s", label, second, name))
				if label == "players" && tc.Replacement == "after row" && name == "Åsa" {
					setSelection("Åsa", "Åsa", "별")
				}
			case gui.EventListToggleSelection:
				trace = append(trace, fmt.Sprintf("toggle %s %d", label, first))
			case gui.EventListSetSelection:
				trace = append(trace, fmt.Sprintf("choose %s %d", label, first))
			}
			return nil
		})
		win.SetID(uint(id))
		return win
	}
	players := control(root, "players", 4320)
	topics := control(root, "topics", 4321)
	control(root, "title", 4301)
	replacementTopics = control(replacementRoot, "new-topics", 4321)
	control(replacementRoot, "new-title", 4301)
	OpenModalDialog_449A10 = func(owner *gui.Window, title, message string, flags gui.DialogFlags, confirm, cancel func()) {
		if owner != nil || confirm != nil || cancel != nil {
			t.Error("permission dialog has an unexpected owner or response callback")
		}
		trace = append(trace, fmt.Sprintf("dialog %d %s %s", flags, title, message))
	}
	for _, tc = range cases {
		local.QuestParticipation = uint32(bool2int(tc.Registered))
		legacyWords.voteWindowMode_6F8A90, legacyWords.questResetVoteSelected_6F8AA8 = 7, tc.PriorReset
		setSelection("Åsa")
		voteWindow.root_6F8A94, voteWindow.playerList_6F8A98, voteWindow.topicList_6F8A9C = root, players, topics
		for _, win := range []*gui.Window{root, replacementRoot, players, topics, replacementTopics} {
			win.Hide()
		}
		trace = trace[:0]
		got := uint32(openClientVoteWindow_48CB10(tc.Mode))
		if !root.GetFlags().IsHidden() {
			trace = append(trace, "show root")
		}
		if !replacementRoot.GetFlags().IsHidden() {
			trace = append(trace, "show new-root")
		}
		hidden := [3]bool{players.GetFlags().IsHidden(), topics.GetFlags().IsHidden(), replacementTopics.GetFlags().IsHidden()}
		if got != tc.Result || hidden != tc.Hidden || !slices.Equal(trace, tc.Trace) {
			t.Fatalf("mode=%d registered=%t reset=%d change=%q: result/hidden/trace = %d %v %q, want %d %v %q",
				tc.Mode, tc.Registered, tc.PriorReset, tc.Replacement, got, hidden, trace, tc.Result, tc.Hidden, tc.Trace)
		}
	}
	t.Logf("checked %d vote window cases", len(cases))
}
