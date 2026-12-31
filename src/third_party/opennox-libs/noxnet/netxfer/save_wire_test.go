package netxfer

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// An optional capture supplies synthetic SAVEDATA messages to the original
// client in toolchain/oracle/game_exe_save_receiver.py. No sockets are used.
func TestSavedataWireLengths(t *testing.T) {
	for _, size := range []int{65535, 65536, 65537, 131072, 131073} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			payload := make([]byte, size)
			for i := range payload {
				payload[i] = byte(i) ^ 0xa5
			}
			const action = Action(2)
			received := false
			s := newState(func(_ *TestState, data Data) {
				if data.Action != action || data.Type != "SAVEDATA" || !bytes.Equal(data.Data, payload) {
					t.Fatalf("received %d bytes with action %d type %q", len(data.Data), data.Action, data.Type)
				}
				received = true
			})
			if !s.StartSend(Data{Action: action, Type: "SAVEDATA", Data: payload}, nil, nil) {
				t.Fatal("start failed")
			}
			var capture []byte
			var chunks int
			for tick := 0; tick < 512; tick++ {
				for _, msg := range s.Recv.Buf {
					packet := MsgXfer{Msg: msg}
					buf := make([]byte, 1+packet.EncodeSize())
					buf[0] = byte(packet.NetOp())
					n, err := packet.Encode(buf[1:])
					if err != nil || n != len(buf)-1 {
						t.Fatalf("encode %T: %d %v", msg, n, err)
					}
					switch m := msg.(type) {
					case *MsgStart:
						if m.Size != uint32(size) || chunks != 0 {
							t.Fatal("wrong start size or order")
						}
					case *MsgData:
						chunks++
						if int(m.Chunk) != chunks {
							t.Fatalf("chunk %d, want %d", m.Chunk, chunks)
						}
					default:
						t.Fatalf("unexpected %T", m)
					}
					capture = binary.LittleEndian.AppendUint16(capture, uint16(len(buf)))
					capture = append(capture, buf...)
				}
				if received {
					break
				}
				s.Tick()
			}
			if !received || chunks != (size+511)/512 {
				t.Fatalf("received=%v chunks=%d", received, chunks)
			}
			if dir := os.Getenv("NOX_TEST_SAVEDATA_CAPTURE"); dir != "" {
				path := filepath.Join(dir, fmt.Sprintf("savedata-%d.bin", size))
				f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
				if err != nil {
					t.Fatal(err)
				}
				_, err = f.Write(capture)
				if closeErr := f.Close(); err != nil || closeErr != nil {
					t.Fatalf("capture: %v %v", err, closeErr)
				}
			}
		})
	}
}
