package opennox

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type dedicatedStartupCase struct {
	name     string
	quest    bool
	replay   noxflags.EngineFlag
	failAt   string
	want     []string
	realBoot bool
}

func TestDedicatedServerStartup(t *testing.T) {
	const childCase = "OPENNOX_TEST_DEDICATED_STARTUP_CASE"
	const verified = "dedicated startup contract verified"
	ready := []string{"gamedata", "session", "first map", "rule", "cli", "tick"}
	for _, tc := range []dedicatedStartupCase{
		{name: "arena", want: ready},
		{name: "quest", quest: true, want: ready},
		{name: "recording", replay: noxflags.EngineReplayWrite, want: ready},
		{name: "quest playback", quest: true, replay: noxflags.EngineReplayRead, want: ready},
		{name: "gamedata failure", failAt: "gamedata", want: ready[:1]},
		{name: "session failure", failAt: "session", want: ready[:2]},
		{name: "first map failure", failAt: "first map", want: ready[:3]},
		{name: "missing gamedata file", failAt: "gamedata", realBoot: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if os.Getenv(childCase) != t.Name() {
				// The real startup updates legacy globals and the console.
				pattern := strings.Join(strings.Split(regexp.QuoteMeta(t.Name()), "/"), "$/^")
				cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+pattern+"$", "-test.count=1", "-test.v")
				cmd.Env = append(os.Environ(), childCase+"="+t.Name())
				output, err := cmd.CombinedOutput()
				if err != nil || !strings.Contains(string(output), verified) {
					t.Fatalf("dedicated startup: %v\n%s", err, output)
				}
				return
			}
			runDedicatedStartupCase(t, tc)
			t.Log(verified)
		})
	}
}

func runDedicatedStartupCase(t *testing.T, tc dedicatedStartupCase) {
	t.Helper()
	legacy.InitBlobData()
	dir := t.TempDir()
	t.Chdir(dir)
	datapath.SetData(dir)

	consoleCommandTestFlags(t)
	noxflags.SetEngine(noxflags.EngineNoRendering | noxflags.EngineGodMode)
	isServer, isServerQuest = true, tc.quest
	consoleWaitSysOpPass = false
	c, printer := consoleCommandTestConsole(t)
	c.SetCheats(false)
	noxConsole = c
	s := &Server{Server: server.New(nil, printer, strMan)}
	s.SetTickRate(30)
	noxServer = s
	t.Cleanup(s.Close)

	const loadedMap = "loaded.map"
	const replayMap = "replay.map"
	const startupLogicIndex, replayLogicIndex = 61, 37
	var recording bytes.Buffer
	var playback *bytes.Reader
	switch tc.replay {
	case noxflags.EngineReplayWrite:
		replay.recordingWriter = &recording
	case noxflags.EngineReplayRead:
		// The replay must choose Quest regardless of the process's options.
		isServerQuest = false
		header := binary.LittleEndian.AppendUint32(nil, replayLogicIndex)
		header = append(header, make([]byte, 0x99)...)
		header[len(header)-1] = 0xc0 // Dedicated host, Quest.
		header = binary.LittleEndian.AppendUint32(header, 1)
		header = append(header, 2, byte(len(replayMap)+1))
		header = append(header, replayMap...)
		header = append(header, 0)
		header = binary.LittleEndian.AppendUint32(header, 0x0001039a)
		header = append(header, 2, 0, 0, 0, 4)
		playback = bytes.NewReader(header)
		replay.playbackReader = playback
	}
	noxflags.SetEngine(tc.replay)

	const unpublished = 0x19
	rulesFrame := memmap.PtrUint32(0x5D4594, nextServerRulesPublishFrameOffset_69BAA4)
	*rulesFrame = unpublished
	setActiveGameSettingsIndex_62F17C(2)

	var stages []string
	mode := noxflags.GameModeArena
	if tc.quest {
		mode = noxflags.GameModeQuest
	}
	c.Register(&console.Command{
		Token: "startupcheck",
		Flags: console.Server | console.Cheat,
		Func: func(ctx context.Context, _ *console.Console, args []string) bool {
			if len(args) != 1 || !console.IsServer(ctx) || !console.IsCheats(ctx) {
				t.Fatal("startup command lost its server context or arguments")
			}
			stages = append(stages, args[0])
			if legacy.CurrentMapFilename_409B30() != loadedMap || !noxflags.HasGame(noxflags.GameInitialMapLoaded) {
				t.Fatal("startup command ran before map publication")
			}
			if legacy.LobbyHostSelectionActive_69B55C() != 0 {
				t.Fatal("startup command ran before resetting the host selection")
			}
			const size = server.SettingsRecordSizePE32
			live := memmap.Slice(0x5D4594, legacy.GameSettingsRecordTableOffset_62F048)
			if activeGameSettingsIndex_416580() != 1 || !bytes.Equal(live[:size], live[size:2*size]) ||
				!noxflags.GameFlag(gameSettingsRecord_416590(1).GameFlags).Has(mode) {
				t.Fatal("startup command ran before copying and selecting the current server settings")
			}
			if *rulesFrame != unpublished {
				t.Fatal("startup command ran after the tick schedule was initialized")
			}
			return true
		},
	})
	if err := os.WriteFile(filepath.Join(dir, "autoexec.rul"), []byte("startupcheck rule\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	serverExec = []string{"startupcheck cli"}
	s.SetUpdateFunc(func() bool {
		stages = append(stages, "tick")
		if *rulesFrame != s.SecToFrames(60) {
			t.Fatal("first tick ran before initializing the rules publish deadline")
		}
		return false
	})

	checkHostMode := func() {
		t.Helper()
		if !noxflags.GetGame().HasAll(noxflags.GameHost|noxflags.GameOnline) ||
			!noxflags.HasEngine(noxflags.EngineAdmin) || noxflags.HasEngine(noxflags.EngineGodMode) {
			t.Fatal("dedicated startup lost ordinary multiplayer permissions")
		}
		if s.questModeSelected_4D6F50() != tc.quest || noxflags.HasGame(noxflags.GameNotQuest) == tc.quest ||
			legacy.LobbyHostSelectionActive_69B55C() != 1 {
			t.Fatal("session initialization did not see the selected host Quest mode")
		}
	}
	serviceFailure := errors.New("controlled startup service failure")
	var err error
	if tc.realBoot {
		err = s.MainLoop()
		checkHostMode()
	} else {
		err = s.runDedicatedServer(dedicatedServerStartup{
			loadGameData: func() int {
				stages = append(stages, "gamedata")
				checkHostMode()
				return bool2int(tc.failAt != "gamedata")
			},
			startSession: func() error {
				stages = append(stages, "session")
				checkHostMode()
				s.Rand.Logic.Reset(startupLogicIndex)
				if tc.failAt == "session" {
					return serviceFailure
				}
				return nil
			},
			loadFirstMap: func() error {
				stages = append(stages, "first map")
				if tc.replay == noxflags.EngineReplayRead {
					if got := legacy.CurrentMapFilename_409B30(); got != replayMap || s.Rand.Logic.Index() != replayLogicIndex || playback.Len() != 5 {
						t.Fatalf("replay map/RNG/tail before load = %q/%d/%d", got, s.Rand.Logic.Index(), playback.Len())
					}
					if s.Players.ByInd(server.HostPlayerIndex) != nil {
						t.Fatal("dedicated replay created a local player")
					}
					if !replay.playbackOpenNoxInput {
						t.Fatal("unmarked dedicated recording lost its OpenNox input format")
					}
				}
				if legacy.LobbyHostSelectionActive_69B55C() != 1 || activeGameSettingsIndex_416580() != 2 {
					t.Fatal("host settings were published before loading the first map")
				}
				if tc.failAt == "first map" {
					return serviceFailure
				}
				s.setCurrentMapFilename_409D70(loadedMap)
				noxflags.SetGame(noxflags.GameInitialMapLoaded | mode)
				return nil
			},
		})
	}

	switch tc.failAt {
	case "":
		if err != nil {
			t.Fatal(err)
		}
	case "gamedata":
		if err == nil || err.Error() != "failed to initialize dedicated-server game data" || s.Frame() != 0 {
			t.Fatalf("gamedata bootstrap error/frame = %v/%d, want initialization failure at frame zero", err, s.Frame())
		}
	default:
		if err != serviceFailure {
			t.Fatalf("startup error = %v, want %v", err, serviceFailure)
		}
	}
	if !slices.Equal(stages, tc.want) {
		t.Errorf("startup stages = %v, want %v", stages, tc.want)
	}
	if tc.replay == noxflags.EngineReplayWrite {
		want := binary.LittleEndian.AppendUint32(nil, startupLogicIndex)
		want = append(want, make([]byte, 0x99)...)
		want[len(want)-1] = 0x40 // Dedicated host, no local player.
		want = append(want, 1, 0, 0, 0, 2, 13)
		want = append(want, "so_beach.map\x00"...)
		want = binary.LittleEndian.AppendUint32(want, uint32(NOX_CLIENT_VERS_CODE))
		want = append(want, 1, 0, 0, 0, 7, 1, 0, 0, 0, 4)
		if !bytes.Equal(recording.Bytes(), want) {
			t.Fatalf("dedicated replay = %x, want %x", recording.Bytes(), want)
		}
	}
}
