//go:build !(amd64 || 386) || !(darwin || linux || windows)

package opennox

func readVideoProcessorInfo() (videoProcessorInfo, bool) {
	return videoProcessorInfo{}, false
}
