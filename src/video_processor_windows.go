//go:build amd64 || 386

package opennox

import (
	"math"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func readVideoProcessorInfo() (videoProcessorInfo, bool) {
	if !windows.IsProcessorFeaturePresent(windows.PF_MMX_INSTRUCTIONS_AVAILABLE) {
		return videoProcessorInfo{}, true
	}
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, registry.QUERY_VALUE)
	if err != nil {
		return videoProcessorInfo{}, false
	}
	defer key.Close()
	vendor, _, vendorErr := key.GetStringValue("VendorIdentifier")
	mhz, _, clockErr := key.GetIntegerValue("~MHz")
	if vendorErr != nil || vendor == "" || clockErr != nil || mhz > math.MaxInt32 {
		return videoProcessorInfo{}, false
	}
	return videoProcessorInfo{hasMMX: true, vendor: vendor, mhz: int32(mhz)}, true
}
