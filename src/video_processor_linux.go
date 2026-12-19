//go:build amd64 || 386

package opennox

import (
	"bufio"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func readVideoProcessorInfo() (videoProcessorInfo, bool) {
	file, err := os.Open("/proc/cpuinfo")
	if err != nil {
		return videoProcessorInfo{}, false
	}
	defer file.Close()

	var vendor, flags string
	mhz := int32(-1)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() && scanner.Text() != "" {
		name, value, _ := strings.Cut(scanner.Text(), ":")
		value = strings.TrimSpace(value)
		switch strings.TrimSpace(name) {
		case "vendor_id":
			vendor = value
		case "flags":
			flags = value
		case "cpu MHz":
			clock, err := strconv.ParseFloat(value, 64)
			if err == nil && clock >= 0 && clock <= math.MaxInt32 {
				mhz = int32(math.Round(clock))
			}
		}
	}
	if scanner.Err() != nil || flags == "" {
		return videoProcessorInfo{}, false
	}
	if !slices.Contains(strings.Fields(flags), "mmx") {
		return videoProcessorInfo{}, true
	}
	if vendor == "" {
		return videoProcessorInfo{}, false
	}
	// Prefer the reported CPUFreq clock to an instantaneous /proc reading.
	const freqDir = "/sys/devices/system/cpu/cpu0/cpufreq/"
	for _, property := range []string{"base_frequency", "cpuinfo_max_freq"} {
		raw, err := os.ReadFile(freqDir + property)
		if err != nil {
			continue
		}
		khz, err := strconv.ParseUint(strings.TrimSpace(string(raw)), 10, 32)
		if err == nil && khz != 0 {
			mhz = int32((khz + 500) / 1000)
			break
		}
	}
	if mhz < 0 {
		return videoProcessorInfo{}, false
	}
	return videoProcessorInfo{hasMMX: true, vendor: vendor, mhz: mhz}, true
}
