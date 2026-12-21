package opennox

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type castResultConsoleLine struct {
	Color console.Color
	Text  string
}

type castResultTestPrinter struct {
	lines []castResultConsoleLine
}

func (p *castResultTestPrinter) Print(color console.Color, text string) {
	p.lines = append(p.lines, castResultConsoleLine{Color: color, Text: text})
}

func (p *castResultTestPrinter) Printf(color console.Color, format string, args ...any) {
	p.Print(color, fmt.Sprintf(format, args...))
}

type originalCastMessage struct {
	Color         console.Color
	Console, HUD  string
	Index, Expiry uint32
}

type originalCastResult struct {
	Name, Route, Catalog string
	Status               uint32
	Seed, NextRNG        int
	Messages             []originalCastMessage
	Return               int
}

func TestClientCastResultNoticesAgainstGAMEEXE(t *testing.T) {
	const child = "OPENNOX_TEST_CAST_RESULT_NOTICES"
	if os.Getenv(child) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestClientCastResultNoticesAgainstGAMEEXE$", "-test.count=1", "-test.timeout=40s")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated cast result notices: %v\n%s", err, out)
		}
		return
	}
	legacy.InitBlobData()
	raw, err := os.ReadFile("legacy/testdata/client_cast_feedback_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		ExecutableSHA256 string
		Catalogs         map[string][]byte
		Cases            []originalCastResult
	}
	if err := json.Unmarshal(raw, &original); err != nil {
		t.Fatal(err)
	}
	if original.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" {
		t.Fatal("incorrect cast result reference executable")
	}
	catalogs := map[string]*strman.StringManager{"unloaded": strman.New()}
	for name, payload := range original.Catalogs {
		path := filepath.Join(t.TempDir(), name+".csf")
		if err := os.WriteFile(path, payload, 0600); err != nil {
			t.Fatal(err)
		}
		sm := strman.New()
		if err := sm.ReadCSF(path); err != nil {
			t.Fatal(err)
		}
		catalogs[name] = sm
	}
	s := &Server{Server: server.New(nil, console.NewMultiPrinter(), strman.New())}
	t.Cleanup(s.Server.Close)
	front := &Client{Client: &client.Client{Server: s.Server}}
	legacy.GetServer = func() legacy.Server { return s }
	legacy.GetClient = func() legacy.Client { return front }
	s.SetFrame(37)
	s.SetTickRate(30)
	otherRNG := s.Rand.Other.Index()
	cases := 0
	for _, tc := range original.Cases {
		subtype := byte(server.InformSpellResult)
		switch tc.Route {
		case "spell":
		case "ability":
			subtype = server.InformAbilityResult
		default:
			continue
		}
		cases++
		t.Run(tc.Name, func(t *testing.T) {
			s.Strings().ReplaceWith(catalogs[tc.Catalog])
			s.Rand.Logic.Reset(tc.Seed)
			legacy.ResetCenterMessages_445450()
			log := new(castResultTestPrinter)
			cn := console.New(log)
			legacy.GetConsole = func() *console.Console { return cn }
			legacy.ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				t.Errorf("unexpected sound %d at %d", id, volume)
			}
			packet := [6]byte{byte(netmsg.MSG_INFORM), subtype}
			binary.LittleEndian.PutUint32(packet[2:], tc.Status)
			if got := legacy.Nox_xxx_netOnPacketRecvCli_48EA70_switch(0, netmsg.MSG_INFORM, packet[:]); got != tc.Return {
				t.Errorf("consumed %d bytes, want %d", got, tc.Return)
			}
			var wantConsole []castResultConsoleLine
			for _, want := range tc.Messages {
				wantConsole = append(wantConsole, castResultConsoleLine{Color: want.Color, Text: want.Console})
				offset := uintptr(0x69D790-0x5D4594) + uintptr(want.Index)*0x284
				units := memmap.PtrT[[318]uint16](0x5D4594, offset)
				if got, expiry := alloc.GoString16S(units[:]), memmap.Uint32(0x5D4594, offset+0x27c); got != want.HUD || expiry != want.Expiry {
					t.Errorf("HUD slot %d = %q until %d, want %q until %d", want.Index, got, expiry, want.HUD, want.Expiry)
				}
			}
			if !slices.Equal(log.lines, wantConsole) {
				t.Errorf("console %v, want %v", log.lines, wantConsole)
			}
			if s.Rand.Logic.Index() != tc.NextRNG || s.Rand.Other.Index() != otherRNG {
				t.Errorf("logic RNG at %d, want %d with other stream unchanged", s.Rand.Logic.Index(), tc.NextRNG)
			}
		})
	}
	if cases != 104 {
		t.Fatalf("expected 104 original result packets, got %d", cases)
	}
}
