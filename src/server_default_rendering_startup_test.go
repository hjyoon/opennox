package opennox

import (
	"strconv"
	"testing"
)

func TestServerOnlyCLIDefaultFollowsDedicatedProduct(t *testing.T) {
	options, err := parseStartupOptions([]string{"opennox"})
	if err != nil {
		t.Fatal(err)
	}
	if options.serverOnly != isDedicatedServer {
		t.Fatalf("default -serveronly=%t, want %t", options.serverOnly, isDedicatedServer)
	}
	for _, want := range []bool{false, true} {
		arg := "-serveronly=" + strconv.FormatBool(want)
		options, err := parseStartupOptions([]string{"opennox", arg})
		if err != nil {
			t.Fatal(err)
		}
		if options.serverOnly != want {
			t.Fatalf("%s set serveronly=%t", arg, options.serverOnly)
		}
	}
}
