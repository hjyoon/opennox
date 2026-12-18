package opennox

import (
	"testing"

	"github.com/opennox/libs/common"
)

func TestStartupOptionDefaults(t *testing.T) {
	options, err := parseStartupOptions([]string{"opennox"})
	if err != nil {
		t.Fatal(err)
	}
	if options.autoServer != isDedicatedServer {
		t.Fatalf("default -autosrv=%t, want %t", options.autoServer, isDedicatedServer)
	}
	if options.serverPort != common.GamePort || options.clientPort != 0 || options.autoExec != "load estate" {
		t.Fatalf("default ports or command changed: %d/%d %q", options.serverPort, options.clientPort, options.autoExec)
	}
	if options.oldReplayInput {
		t.Fatal("playback without input provenance must default to the original format")
	}
	if options.frameTimingSet || options.mouseTimingSet {
		t.Fatal("omitted timing options must be eligible for diagnostic defaults")
	}
}

func TestStartupOptionOpenNoxReplayInput(t *testing.T) {
	options, err := parseStartupOptions([]string{"opennox", "-replay", "match.replay", "-replay-opennox-input"})
	if err != nil || options.replayFile != "match.replay" || !options.oldReplayInput {
		t.Fatalf("replay file=%q, old OpenNox input=%t, err=%v", options.replayFile, options.oldReplayInput, err)
	}
}

func TestStartupOptionExplicitTimingOff(t *testing.T) {
	options, err := parseStartupOptions([]string{"opennox", "-frame-timing=0", "-mouse-timing=false"})
	if err != nil {
		t.Fatal(err)
	}
	if !options.frameTimingSet || !options.mouseTimingSet || options.frameTiming != 0 || options.mouseTiming {
		t.Fatal("diagnostic defaults must respect an explicit zero or false")
	}
}
