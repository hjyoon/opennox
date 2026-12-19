package legacy

import (
	"bytes"
	"os"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestServerMOTDReloadAndReleasedPayload_4464D0(t *testing.T) {
	t.Chdir(t.TempDir())
	wolBytes := memmap.PtrUint32(0x5D4594, motdLengthSlotOffset(0))
	serverBytes := memmap.PtrUint32(0x5D4594, motdLengthSlotOffset(1))
	oldBuffer, oldWOLBytes, oldServerBytes := motdBuffer_69E048, *wolBytes, *serverBytes
	motdBuffer_69E048, *wolBytes, *serverBytes = nil, 0, 0
	t.Cleanup(func() {
		FreeMOTD_446490(1)
		motdBuffer_69E048, *wolBytes, *serverBytes = oldBuffer, oldWOLBytes, oldServerBytes
	})

	const name = "motd.txt"
	const file = "Welcome\r\n\r\nLast line"
	if err := os.WriteFile(name, []byte(file), 0600); err != nil {
		t.Fatal(err)
	}
	LoadMOTD_4463E0(1)
	if got := ServerMOTDPayload_4464D0(1); !bytes.Equal(got, []byte(file+"\x00")) {
		t.Fatalf("MOTD payload = %q", got)
	}
	previous := motdBuffer_69E048
	if err := os.Remove(name); err != nil {
		t.Fatal(err)
	}
	LoadMOTD_4463E0(1)
	if _, live := alloc.AllocationSize(previous); live {
		t.Error("missing file on reload left the previous owner allocated")
	}
	if ServerMOTDPayload_4464D0(1) != nil || *serverBytes != 0 {
		t.Fatal("the removed file remains available for transfer")
	}

	if err := os.WriteFile(name, nil, 0600); err != nil {
		t.Fatal(err)
	}
	LoadMOTD_4463E0(1)
	if got := ServerMOTDPayload_4464D0(1); !bytes.Equal(got, []byte{0}) {
		t.Fatalf("empty MOTD payload = %q", got)
	}
	// WOL logout frees the shared owner and clears only its own count.
	FreeMOTD_446490(0)
	if ServerMOTDPayload_4464D0(1) != nil || *serverBytes != 1 {
		t.Fatal("the original shared-owner guard and separate counts must both apply")
	}
}
