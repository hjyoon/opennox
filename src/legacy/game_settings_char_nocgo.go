//go:build !cgo

package legacy

import "runtime"

// The Linux ARM64 release ABI defines plain char as unsigned.
const gameSettingsPlainCharSigned4161E0 = runtime.GOOS != "linux" || runtime.GOARCH != "arm64"
