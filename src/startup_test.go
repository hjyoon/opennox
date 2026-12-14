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
	if options.serverOnly != isDedicatedServer || options.autoServer != isDedicatedServer {
		t.Fatalf("serveronly=%t autosrv=%t, want %t for both", options.serverOnly, options.autoServer, isDedicatedServer)
	}
	if options.serverPort != common.GamePort || options.clientPort != 0 || options.autoExec != "load estate" {
		t.Fatalf("default ports or command changed: %d/%d %q", options.serverPort, options.clientPort, options.autoExec)
	}
	if options.frameTimingSet || options.mouseTimingSet {
		t.Fatal("omitted timing options must be eligible for diagnostic defaults")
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
