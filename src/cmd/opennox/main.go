//go:build (linux && !android && (386 || amd64 || arm64)) || (darwin && !ios && (amd64 || arm64)) || (windows && (amd64 || arm64))

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"github.com/opennox/opennox/v1"
	"github.com/opennox/opennox/v1/internal/diagnostics"
	"github.com/opennox/opennox/v1/internal/version"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "-diagnostics" && os.Getenv(diagnostics.SessionDirEnv) == "" {
		os.Exit(runDiagnostics(os.Args[2:]))
	}
	if err := opennox.RunArgs(os.Args); err != nil && err != flag.ErrHelp {
		if code, ok := err.(opennox.ErrExit); ok {
			os.Exit(int(code))
		} else {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

func runDiagnostics(args []string) int {
	executable, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	code, err := diagnostics.Run(ctx, executable, args, version.Version(), version.Commit(), os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	return code
}
