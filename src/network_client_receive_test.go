package opennox

import (
	"encoding/hex"
	"fmt"
	"strings"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClientDatagramOverflowKeepsMessageBoundaries48EA70(t *testing.T) {
	const overflowOp = netmsg.MSG_CODE25
	oldDecode := legacy.DecodeNativeClientPacket
	legacy.DecodeNativeClientPacket = func(op netmsg.Op, data []byte) int {
		if op != overflowOp {
			return -1
		}
		return len(data) + 1
	}
	t.Cleanup(func() { legacy.DecodeNativeClientPacket = oldDecode })

	for _, count := range []int{0, 8, 64} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			c := localHostPacketTestClient(t)
			oneByte := []byte{byte(netmsg.MSG_SERVER_CLOSE_ACK)}
			twoBytes := []byte{byte(netmsg.MSG_RATE_CHANGE), 3}
			tail := []byte{byte(overflowOp), 0xab}
			var datagram []byte
			var lines []string
			for i := 0; i < count; i += 2 {
				datagram = append(datagram, oneByte...)
				datagram = append(datagram, twoBytes...)
				lines = append(lines, hex.EncodeToString(oneByte), hex.EncodeToString(twoBytes))
			}
			datagram = append(datagram, tail...)
			lines = append(lines, hex.EncodeToString(tail))
			want := fmt.Sprintf("overflow when handling net packet: [3:2]\nPACKET: (%d bytes)\n%x\nSPLIT:\n%s\n",
				len(datagram), datagram, strings.Join(lines, "\n"))

			defer func() {
				if got, ok := recover().(error); !ok || got.Error() != want {
					t.Fatalf("unexpected diagnostic %v, want %q", got, want)
				}
			}()
			c.receiveClientDatagram_48EA70(server.HostPlayerIndex, datagram)
		})
	}
}
