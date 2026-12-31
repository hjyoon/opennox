package legacy

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestTeamDescriptorPacket4184D0(t *testing.T) {
	checkTeamDescriptorPacket4184D0(t, sendTeamDescriptor_4184D0)
}

func checkTeamDescriptorPacket4184D0(t *testing.T, send func(*server.Team)) {
	t.Helper()
	data, err := os.ReadFile("testdata/team_packet_native_before_port_v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		ActualOldNativeC bool `json:"actual_old_native_C"`
		Cases            []struct {
			Index                 int
			Nil, Flag512, Mutate  bool
			Before, After, Packet string
			Events                []string
		}
	}
	if err := json.Unmarshal(data, &golden); err != nil {
		t.Fatal(err)
	}
	if !golden.ActualOldNativeC || len(golden.Cases) != 8 {
		t.Fatal("retained old native C packet scope")
	}
	for _, row := range golden.Cases {
		t.Run(fmt.Sprintf("case%d", row.Index), func(t *testing.T) {
			before, err := hex.DecodeString(row.Before)
			if err != nil || len(before) != 1024 {
				t.Fatal("before owner")
			}
			expectedAfter, err := hex.DecodeString(row.After)
			if err != nil || len(expectedAfter) != 1024 {
				t.Fatal("after owner")
			}
			expectedPacket, err := hex.DecodeString(row.Packet)
			if err != nil {
				t.Fatal(err)
			}
			if row.Index == 7 {
				// The retained C result and GAME.EXE 00418534 both truncate
				// length 260 to 4 after reading past the 22-word name.
				// Q190 caps the scan at the field boundary in both Go paths.
				if len(expectedPacket) != 26 || expectedPacket[15] != 4 ||
					!bytes.Equal(before[:520], bytes.Repeat([]byte{0x41}, 520)) ||
					before[520] != 0 || before[521] != 0 {
					t.Fatal("missing historical unterminated-name case")
				}
				expectedPacket = append(expectedPacket[:18], before[:44]...)
				expectedPacket[15] = 22
			}
			owner, release := alloc.MallocHigh(1024)
			defer release()
			bank := unsafe.Slice((*byte)(owner), 1024)
			copy(bank, before)
			team := (*server.Team)(owner)
			if row.Nil {
				team = nil
			}
			var order []string
			var packet []byte
			var allocated unsafe.Pointer
			var releasePacket func()
			rt := teamEntriesRuntime417CF0{
				AddRosterTeam: func(p *server.Team) {
					if p != team {
						t.Fatal("wrong Prepare owner")
					}
					order = append(order, "prepare")
					if row.Mutate {
						*(*uint16)(owner) = 'Z'
						*(*uint32)(unsafe.Add(owner, 60)) = 0x89abcdef
						*(*int32)(unsafe.Add(owner, 52)) = -17
						*(*byte)(unsafe.Add(owner, 57)) = 0x81
						*(*byte)(unsafe.Add(owner, 56)) = 0xe2
						*(*uint32)(unsafe.Add(owner, 68)) = 0xab234556
					}
				},
				CoopTeams: func() bool { order = append(order, "flag512"); return row.Flag512 },
				Alloc: func(n uintptr) unsafe.Pointer {
					order = append(order, "alloc")
					p, free := alloc.MallocHigh(n + 16)
					releasePacket = free
					raw := unsafe.Slice((*byte)(p), int(n)+16)
					for i := range raw {
						raw[i] = 0xa5
					}
					allocated = unsafe.Add(p, 8)
					return allocated
				},
				Send: func(p unsafe.Pointer, n int) {
					order = append(order, "send")
					if p != allocated {
						t.Fatal("wrong packet owner")
					}
					packet = bytes.Clone(unsafe.Slice((*byte)(p), n))
					for _, off := range []int{-8, -1, n, n + 7} {
						if *(*byte)(unsafe.Add(p, off)) != 0xa5 {
							t.Fatal("packet boundary overwritten")
						}
					}
					runtime.GC()
				},
				Free: func(p unsafe.Pointer) {
					order = append(order, "free")
					if p != allocated {
						t.Fatal("wrong Free owner")
					}
					releasePacket()
				},
			}
			func() {
				pop := pushTeamEntriesRuntime417CF0(&rt)
				defer pop()
				send(team)
			}()
			if len(order) == 0 {
				order = []string{}
			}
			if !reflect.DeepEqual(order, row.Events) || !bytes.Equal(packet, expectedPacket) || !bytes.Equal(bank, expectedAfter) {
				t.Fatalf("packet/order/wholeowner mismatch case%d events%v/%v packet%x/%x", row.Index, order, row.Events, packet, expectedPacket)
			}
		})
	}
}
