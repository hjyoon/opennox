package legacy

import (
	"testing"

	crypt "github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/internal/cryptfile"
)

func cryptFileGlobal236(t *testing.T, path string, mode cryptfile.Mode, key int) *cryptfile.CryptFile {
	t.Helper()
	cf, err := cryptfile.OpenFile(path, mode, key)
	if err != nil {
		t.Fatal(err)
	}
	previous := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	t.Cleanup(func() {
		cryptfile.SetGlobal(previous)
		if err := cf.Close(); err != nil {
			t.Error(err)
		}
	})
	return cf
}

func cryptFileWire236(t *testing.T, plain []byte, key int, xor bool) []byte {
	t.Helper()
	out := append([]byte(nil), plain...)
	if xor {
		for i := range out {
			out[i] ^= 126
		}
	} else if key >= 0 {
		out = append(out, make([]byte, (crypt.Block-len(out)%crypt.Block)%crypt.Block)...)
		c, err := crypt.NewCipher(key)
		if err != nil {
			t.Fatal(err)
		}
		for off := 0; off < len(out); off += crypt.Block {
			c.Encrypt(out[off:off+crypt.Block], out[off:off+crypt.Block])
		}
	}
	return out
}
