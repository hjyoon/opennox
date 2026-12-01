package opennox

import "github.com/opennox/libs/env"

// applyOptionsVideoMode saves the in-game selection and updates the active window.
func applyOptionsVideoMode() {
	if !env.IsE2E() {
		videoUpdateGameMode(guiOptionsRes)
		if noxClient.Win != nil {
			noxClient.Win.SetWindowedSize(guiOptionsRes, true)
		}
	}
}
