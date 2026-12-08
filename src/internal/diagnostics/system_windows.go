package diagnostics

import (
	"context"
	"fmt"

	"golang.org/x/sys/windows"
)

func systemVersion(context.Context) string {
	version := windows.RtlGetVersion()
	return fmt.Sprintf("%d.%d.%d", version.MajorVersion, version.MinorVersion, version.BuildNumber)
}
