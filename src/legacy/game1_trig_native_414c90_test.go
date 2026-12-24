//go:build cgo

package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
)

func TestGAME1Trig414C90ActualEntryFullOriginalBytesAndReturn(t *testing.T) {
	assertTrigInitMatchesGAMEEXE(t, cfixture.TrigFixturePublic414C90)
}
