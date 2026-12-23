package opennox

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

type originalNetworkSendBudget struct {
	SHA256    string
	Admission []struct {
		Route                 string
		Kind                  netlist.Kind
		Player                ntype.PlayerInd
		Queued, World, Packed int
		Count, Size           int
		Accepted              bool
	}
	Publication []struct {
		Name     string
		Access   int
		Frame    uint32
		Flags    noxflags.GameFlag
		Capacity int
		Packets  []string
		Packed   int
		Flushed  bool
		Wire     string
	}
}

func readOriginalNetworkSendBudget(t *testing.T) originalNetworkSendBudget {
	t.Helper()
	data, err := os.ReadFile("testdata/network_send_budget_original_40eac0_4df630.json")
	if err != nil {
		t.Fatal(err)
	}
	var original originalNetworkSendBudget
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.SHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(original.Admission) != 56 || len(original.Publication) != 8 {
		t.Fatal("unexpected network send budget reference")
	}
	return original
}

func TestPacketQueueAdmissionMatchesGAMEEXE40EAC0(t *testing.T) {
	original := readOriginalNetworkSendBudget(t)
	list := netlist.New()
	list.Init()
	t.Cleanup(list.Free)
	for i, tc := range original.Admission {
		t.Run(fmt.Sprintf("%02d_%s_kind%d", i, tc.Route, tc.Kind), func(t *testing.T) {
			list.ResetAll()
			remaining := tc.Queued
			for j := 0; j < tc.Count; j++ {
				size := remaining / (tc.Count - j)
				if !list.AddToMsgListCli(tc.Player, tc.Kind, make([]byte, size)) {
					t.Fatal("could not prepare queued messages")
				}
				remaining -= size
			}
			if tc.World != 0 && !list.AddToMsgListSrv(tc.Player, make([]byte, tc.World), nil) {
				t.Fatal("could not prepare queued world data")
			}
			list.SetPackedServerUpdateBytes(tc.Packed)
			packet := make([]byte, tc.Size)
			var accepted bool
			switch tc.Route {
			case "ordinary":
				accepted = list.AddToMsgListCli(tc.Player, tc.Kind, packet)
			case "after_update":
				accepted = list.QueueAfterServerUpdate_40ECA0(tc.Player, tc.Kind, packet)
			default:
				t.Fatal("unexpected message route", tc.Route)
			}
			if accepted != tc.Accepted {
				t.Fatalf("admission with %d queued, %d world, %d packed and %d new bytes = %t, want %t",
					tc.Queued, tc.World, tc.Packed, tc.Size, accepted, tc.Accepted)
			}
			wantSize := tc.Queued
			if tc.Accepted {
				wantSize += tc.Size
			}
			if got := list.ByInd(tc.Player, tc.Kind).Size(); got != wantSize {
				t.Fatalf("queued size = %d, want %d", got, wantSize)
			}
		})
	}
}

func TestPacketBuilderPublishesBudgetBeforeImportantMessages4DF630(t *testing.T) {
	const isolated = "OPENNOX_TEST_SEND_BUDGET_4DF630"
	if os.Getenv(isolated) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestPacketBuilderPublishesBudgetBeforeImportantMessages4DF630$", "-test.timeout=45s")
		cmd.Env = append(os.Environ(), isolated+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated packet builder comparison: %v\n%s", err, out)
		}
		return
	}

	legacy.InitBlobData()
	handles.InitHigh()
	t.Cleanup(handles.Release)
	srv := &Server{Server: server.New(nil, nil, strman.New())}
	noxServer = srv
	t.Cleanup(srv.Server.Close)
	srv.SetTickRate(30)
	*memmap.PtrUint32(0x587000, serverUpdateIntervalOffset_588278) = 3
	srv.NetList.Init()
	t.Cleanup(srv.NetList.Free)
	t.Cleanup(func() { legacy.ResetImportantPacketQueue_4E4DE0() })
	const recipient = 7
	player := srv.Players.ByIndRaw(recipient)
	player.Active = 1
	player.StatusFlags |= server.PlayerStatusMapReady
	legacy.SetImportantRecipientMask_85B404(1 << recipient)

	for _, tc := range readOriginalNetworkSendBudget(t).Publication {
		t.Run(tc.Name, func(t *testing.T) {
			noxflags.ResetGame()
			noxflags.SetGame(noxflags.GameHost | tc.Flags)
			legacy.SetInternetGameFlag_85B7B0(tc.Access)
			srv.SetFrame(tc.Frame)
			legacy.ResetImportantPacketQueue_4E4DE0()
			srv.NetList.ResetAll()
			srv.NetList.SetPackedServerUpdateBytes(165)
			for _, encoded := range tc.Packets {
				packet, err := hex.DecodeString(encoded)
				if err != nil || !srv.NetList.AddToMsgListCli(recipient, netlist.Kind1, packet) {
					t.Fatalf("could not queue original ordinary packet %q: %v", encoded, err)
				}
			}
			important := []byte{byte(netmsg.MSG_REPORT_INVENTORY_LOADED)}
			if legacy.QueueImportantPacket_4E5030(recipient, important, nil, 0, server.ImportantPacketUnsequenced) != 1 {
				t.Fatal("could not queue the important message")
			}
			output := make([]byte, tc.Capacity)
			n := srv.writeServerUpdate_4DF630(updateStreamTestRecipient{index: recipient}, output)
			if got := hex.EncodeToString(output[:n]); got != tc.Wire {
				t.Errorf("output bytes = %q, want %q", got, tc.Wire)
			}
			if tc.Flushed && tc.Capacity == tc.Packed {
				if got := srv.NetList.ByInd(recipient, netlist.Kind1).Get(); len(got) != 1 || got[0] != important[0] {
					t.Errorf("important message left after a full output = %x, want %x", got, important)
				}
			}

			srv.NetList.ResetByInd(recipient, netlist.Kind1)
			remaining := make([]byte, 0x7f0-tc.Packed)
			if !srv.NetList.QueueAfterServerUpdate_40ECA0(recipient, netlist.Kind1, remaining) ||
				srv.NetList.QueueAfterServerUpdate_40ECA0(recipient, netlist.Kind1, important) {
				t.Errorf("published budget must reserve exactly %d bytes", tc.Packed)
			}
		})
	}
}
