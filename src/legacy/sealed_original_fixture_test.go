package legacy

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"testing"
)

// The original voice and equipment captures share the same fixture format.
func npcVoiceOriginalDecode(t *testing.T, compressed []byte, zippedSHA, rawSHA string, count int, dest any) {
	t.Helper()
	if got := fmt.Sprintf("%x", sha256.Sum256(compressed)); got != zippedSHA {
		t.Fatal("sealed original compressed fixture changed", got)
	}
	z, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(z)
	if err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != rawSHA {
		t.Fatal("sealed original raw fixture changed", got)
	}
	if err := json.Unmarshal(raw, dest); err != nil {
		t.Fatal(err)
	}
	if got := reflect.ValueOf(dest).Elem().Len(); got != count {
		t.Fatal("sealed original case count", got, count)
	}
}
