//go:build amd64

package opennox

import "golang.org/x/sys/unix"

func readVideoProcessorInfo() (videoProcessorInfo, bool) {
	maxLeaf, leafErr := unix.SysctlUint32("machdep.cpu.max_basic")
	features, featureErr := unix.SysctlUint64("machdep.cpu.feature_bits")
	if leafErr != nil || featureErr != nil {
		return videoProcessorInfo{}, false
	}
	// GAME.EXE 00444D90 checks the basic CPUID leaves and the MMX bit.
	if maxLeaf == 0 || byte(maxLeaf>>8) == 5 || features&(1<<23) == 0 {
		return videoProcessorInfo{}, true
	}
	vendor, vendorErr := unix.Sysctl("machdep.cpu.vendor")
	tscHz, clockErr := unix.SysctlUint64("machdep.tsc.frequency")
	if vendorErr != nil || vendor == "" || clockErr != nil || tscHz == 0 {
		return videoProcessorInfo{}, false
	}
	return videoProcessorInfo{hasMMX: true, vendor: vendor, mhz: int32((tscHz + 500_000) / 1_000_000)}, true
}
