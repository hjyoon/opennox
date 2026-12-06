//go:build !windows

package opennox

import "time"

func formatGeneratedMapDate_4D5EC0(localTime time.Time) string {
	return localTime.Format(generatedMapDateLayout)
}
