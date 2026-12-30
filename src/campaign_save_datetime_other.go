//go:build !darwin && !linux && !windows

package opennox

import (
	"time"

	"github.com/opennox/opennox/v1/server"
)

func localizedCampaignSaveTimestamp(_ server.SystemTime, _ time.Time) (string, string) {
	return "", ""
}
