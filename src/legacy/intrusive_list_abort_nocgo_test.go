//go:build !cgo && (unix || windows)

package legacy

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestIntrusiveListAbortWithoutCgo(t *testing.T) {
	const child = "OPENNOX_TEST_INTRUSIVE_LIST_ABORT_NOCGO"
	if os.Getenv(child) == "1" {
		fmt.Fprintln(os.Stderr, "before list abort")
		intrusiveListBefore4258E0(nil, nil)
		fmt.Fprintln(os.Stderr, "returned from list abort")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestIntrusiveListAbortWithoutCgo$")
	cmd.Env = append(os.Environ(), child+"=1")
	out, err := cmd.CombinedOutput()
	var failed *exec.ExitError
	if ctx.Err() != nil || !errors.As(err, &failed) ||
		!bytes.Contains(out, []byte("before list abort")) ||
		bytes.Contains(out, []byte("returned from list abort")) ||
		bytes.Contains(out, []byte("all goroutines are asleep")) {
		t.Fatalf("list abort child returned %v: %s", err, out)
	}
}
