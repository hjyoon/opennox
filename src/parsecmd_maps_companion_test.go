package opennox

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type mapLoadCompanionCase struct {
	name              string
	mapName           string
	game              noxflags.GameFlag
	mode              mapModeFlags
	teams             int
	force             bool
	pending           bool
	missingMetadata   bool
	missingMap        bool
	wantError         string
	wantRelocation    bool
	wantTeamCreations int
}

const mapLoadExtensionProbeModes = mapModeQuest | mapModeChat

func TestMapLoadCompanionRepositionContract(t *testing.T) {
	const childCase = "OPENNOX_TEST_MAP_LOAD_COMPANION_CASE"
	const verified = "linked map load contract verified"
	solo := noxflags.GameModeCoop
	quest := noxflags.GameOnline | noxflags.GameModeQuest
	ctf := noxflags.GameOnline | noxflags.GameModeCTF
	chat := noxflags.GameOnline | noxflags.GameModeChat
	soloWithSessionFlags := solo | noxflags.GameHost | noxflags.GameClient |
		noxflags.GameWOLOfficialSession | noxflags.GameMapChangePending
	for _, tc := range []mapLoadCompanionCase{
		{name: "solo-fresh", mapName: "con02a", game: solo, mode: mapModeCampaign, wantRelocation: true},
		{name: "solo-extension", mapName: "con02a.map", game: solo, mode: mapModeCampaign, wantRelocation: true},
		{name: "solo-existing-pending", mapName: "con02a", game: solo, mode: mapModeCampaign, pending: true, wantRelocation: true},
		{name: "solo-forced-non-solo", mapName: "estate", game: solo, mode: mapModeArena, force: true, wantRelocation: true},
		{name: "solo-generated", mapName: "#generated", game: solo, mode: mapModeCampaign, wantRelocation: true},
		{name: "solo-extra-game-flags", mapName: "con02a", game: soloWithSessionFlags, mode: mapModeCampaign, wantRelocation: true},
		{name: "quest-matching", mapName: "quest", game: quest, mode: mapModeQuest},
		{name: "quest-forced-solo", mapName: "con02a", game: quest, mode: mapModeCampaign, force: true},
		{name: "quest-existing-pending", mapName: "quest", game: quest, mode: mapModeQuest, pending: true},
		{name: "online-coop-bit", mapName: "quest", game: quest | solo, mode: mapModeQuest},
		{name: "ctf-matching", mapName: "estate", game: ctf, mode: mapModeCTF},
		{name: "online-forced-empty-mode", mapName: "estate", game: ctf, force: true},
		{name: "chat-two-teams", mapName: "estate", game: chat, mode: mapModeCTF, teams: 2},
		{name: "chat-create-teams", mapName: "estate", game: chat, mode: mapModeFlagBall, teams: 1, wantTeamCreations: 2},
		{name: "chat-no-team-mode", mapName: "estate", game: chat, mode: mapModeArena},
		{name: "solo-reject-non-solo", mapName: "estate", game: solo, mode: mapModeArena, wantError: "non-Solo"},
		{name: "solo-reject-pending-preserved", mapName: "estate", game: solo, mode: mapModeArena, pending: true, wantError: "non-Solo"},
		{name: "quest-reject-solo", mapName: "con02a", game: quest, mode: mapModeCampaign, wantError: "to Solo"},
		{name: "online-reject-zero", mapName: "estate", game: ctf, wantError: "to Solo"},
		{name: "online-reject-mismatch", mapName: "estate", game: ctf, mode: mapModeFlagBall, wantError: "different mode"},
		{name: "invalid-file", mapName: "missing", game: solo, missingMetadata: true, wantError: "checking map"},
		{name: "invalid-file-pending-preserved", mapName: "missing", game: solo, missingMetadata: true, pending: true, wantError: "checking map"},
		{name: "inaccessible-file", mapName: "missing.map", game: solo, mode: mapModeCampaign, missingMap: true, wantError: "Cannot access"},
		{name: "inaccessible-forced-file", mapName: "missing.map", game: solo, mode: mapModeArena, force: true, missingMap: true, pending: true, wantError: "Cannot access"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Each case uses the linked loader with fresh legacy globals, including the
			// console, map metadata, and WOL state.
			if os.Getenv(childCase) != tc.name {
				cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestMapLoadCompanionRepositionContract$/^"+regexp.QuoteMeta(tc.name)+"$", "-test.count=1", "-test.v")
				cmd.Env = append(os.Environ(), childCase+"="+tc.name)
				output, err := cmd.CombinedOutput()
				if err != nil || !strings.Contains(string(output), verified) {
					t.Fatalf("linked map loader: %v\n%s", err, output)
				}
				return
			}
			runMapLoadCompanionCase(t, tc)
			t.Log(verified)
		})
	}
}

func runMapLoadCompanionCase(t *testing.T, tc mapLoadCompanionCase) {
	t.Helper()
	legacy.InitBlobData()
	datapath.SetData(t.TempDir())
	noxflags.ResetGame()
	noxflags.SetGame(tc.game)
	legacy.SetCoopLoadPending_4DCC70(0)
	setCoopExitMigrationPending_4DCBF0(bool2int(tc.pending))

	const previousMap = "previous.map"
	legacy.SetCurrentMapFilename_409D70(previousMap)
	writeCatalogTestMap(t, "previous", &maps.MapInfo{Format: 2, Flags: uint32(mapModeCampaign)})
	writeMapLoadCompanionFixture(t, tc)

	wantPending := tc.pending || tc.wantRelocation
	wantTeams := tc.teams + tc.wantTeamCreations
	var aborts, teamCreations int
	printer := mapLoadTestPrinter(func(message string) {
		if !strings.Contains(message, "downloadaborted") {
			return
		}
		// SwitchMap aborts the old transfer after setting the transition flag and
		// before publishing the new filename or requesting a WOL listing update.
		aborts++
		if busy, transition := legacy.CoopLoadPending_4DCC80(), noxServer.mapTransitionPending_74E680; busy != 1 || transition != 1 {
			t.Errorf("load/transition at transfer abort = %d/%d, want 1/1", busy, transition)
		}
		if coopExitMigrationPending_751F4C != wantPending {
			t.Errorf("companion relocation at transfer abort = %t, want %t", coopExitMigrationPending_751F4C, wantPending)
		}
		if mapName, listing := legacy.CurrentMapFilename_409B30(), legacy.WOLGameListingUpdatePending_416650(); mapName != previousMap || listing != 0 {
			t.Errorf("map/listing at transfer abort = %q/%d, want %q/0", mapName, listing, previousMap)
		}
		wantQuestDefaultItemFlags := tc.mode
		if strings.HasSuffix(tc.mapName, maps.Ext) {
			wantQuestDefaultItemFlags = mapLoadExtensionProbeModes
		}
		if got := uint32(legacy.QuestDefaultItemFlags_4CFE00()); got != uint32(wantQuestDefaultItemFlags) {
			t.Errorf("quest default item flags at transfer abort = %#x, want %#x", got, wantQuestDefaultItemFlags)
		}
		if got := legacy.CurrentMapMetadata_974880().ModeFlags(); got != uint32(tc.mode) {
			t.Errorf("restored MapInfo flags at transfer abort = %#x, want %#x", got, tc.mode)
		}
	})
	noxServer = &Server{Server: server.New(nil, printer, strMan)}
	t.Cleanup(noxServer.Close)
	mapConsole := console.New(printer)
	legacy.GetConsole = func() *console.Console { return mapConsole }
	noxServer.CurrentMapFilename_409B30 = legacy.CurrentMapFilename_409B30
	for range tc.teams {
		noxServer.Teams.Create(0)
	}
	noxServer.Teams.OnCreateOrRemove(func() {
		teamCreations++
		if legacy.CoopLoadPending_4DCC80() != 0 || noxServer.mapTransitionPending_74E680 != 0 {
			t.Error("team creation began after the load was queued")
		}
	})
	noxServer.MapSend.SetMapFile(datapath.Maps("previous", previousMap))
	noxServer.MapSend.StartSendShared(0)
	if noxServer.MapSend.Active() != 1 {
		t.Fatal("failed to schedule the previous map transfer")
	}

	err := noxLoadMap(tc.mapName, mapLoadOptions{Force: tc.force})
	queued := tc.wantError == ""
	if queued && err != nil || !queued && (err == nil || !strings.Contains(err.Error(), tc.wantError)) {
		t.Fatalf("map load error = %v, want %q", err, tc.wantError)
	}
	wantMap := previousMap
	if queued {
		wantMap = strings.TrimSuffix(tc.mapName, maps.Ext) + maps.Ext
	}
	if name := legacy.CurrentMapFilename_409B30(); name != wantMap {
		t.Errorf("map filename = %q, want %q", name, wantMap)
	}
	wantFlag := bool2int(queued)
	if busy, transition, listing := legacy.CoopLoadPending_4DCC80(), noxServer.mapTransitionPending_74E680, legacy.WOLGameListingUpdatePending_416650(); busy != wantFlag || transition != uint32(wantFlag) || listing != wantFlag {
		t.Errorf("load/transition/listing = %d/%d/%d, want %d for each", busy, transition, listing, wantFlag)
	}
	if aborts != wantFlag || noxServer.MapSend.Active() != 1-wantFlag {
		t.Errorf("map transfer aborts/active = %d/%d, want %d/%d", aborts, noxServer.MapSend.Active(), wantFlag, 1-wantFlag)
	}
	if coopExitMigrationPending_751F4C != wantPending {
		t.Errorf("companion relocation pending = %t, want %t", coopExitMigrationPending_751F4C, wantPending)
	}
	if teamCreations != tc.wantTeamCreations || noxServer.Teams.Count() != wantTeams {
		t.Errorf("team creations/count = %d/%d, want %d/%d", teamCreations, noxServer.Teams.Count(), tc.wantTeamCreations, wantTeams)
	}
}

func writeMapLoadCompanionFixture(t *testing.T, tc mapLoadCompanionCase) {
	t.Helper()
	if strings.HasPrefix(tc.mapName, "#") {
		metadata := legacy.CurrentMapMetadata_974880()
		binary.LittleEndian.PutUint32(metadata[legacy.MapMetadataModeFlagsFieldOffset_4CFFA4:], uint32(tc.mode))
		return
	}
	if tc.missingMetadata {
		return
	}
	info := &maps.MapInfo{Format: 2, Flags: uint32(tc.mode)}
	writeCatalogTestMap(t, tc.mapName, info)
	if name, ok := strings.CutSuffix(tc.mapName, maps.Ext); ok && !tc.missingMap {
		// The metadata reader appends the extension to the raw argument. The
		// access check and the transition use the supplied filename.
		data, err := os.ReadFile(datapath.Maps(tc.mapName, tc.mapName+maps.Ext))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(datapath.Maps(tc.mapName, tc.mapName), data, 0o600); err != nil {
			t.Fatal(err)
		}
		// SwitchMap probes the extension-stripped name and restores the metadata
		// read above. Different flags let the observer tell these records apart.
		writeCatalogTestMap(t, name, &maps.MapInfo{Format: 2, Flags: uint32(mapLoadExtensionProbeModes)})
	}
}

type mapLoadTestPrinter func(string)

func (p mapLoadTestPrinter) Print(_ console.Color, text string) {
	p(text)
}

func (p mapLoadTestPrinter) Printf(_ console.Color, format string, args ...any) {
	p(fmt.Sprintf(format, args...))
}
