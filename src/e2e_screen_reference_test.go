package opennox

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/strman"
)

func TestE2EScreenReferenceMatchesLoadedText(t *testing.T) {
	references := e2eScreenReferences{
		{
			TextID:     "Briefing:Title",
			TextSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("Intro"))),
			Frames:     map[string]string{"opening": "English frame hash"},
		},
		{
			TextID:     "Briefing:Title",
			TextSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("소개"))),
			Frames:     map[string]string{"opening": "Korean frame hash"},
		},
	}
	path := filepath.Join(t.TempDir(), "strings.json")
	for _, test := range []struct {
		text         string
		want         string
		unrecognized bool
	}{
		{"Intro", "English frame hash", false},
		{"소개", "Korean frame hash", false},
		{"Introduction", "", true},
	} {
		if err := os.WriteFile(path, []byte(fmt.Sprintf(
			`{"lang":8,"entries":[{"id":"Briefing:Title","vals":[{"str":%q}]}]}`, test.text)), 0600); err != nil {
			t.Fatal(err)
		}
		strings := strman.New()
		if err := strings.ReadJSON(path); err != nil {
			t.Fatal(err)
		}
		if got, err := references.expectedFrame("opening", strings); got != test.want || (err != nil) != test.unrecognized {
			t.Errorf("reference for %q = %q, %v, want %q with unrecognized=%t", test.text, got, err, test.want, test.unrecognized)
		}
		if got, err := references.expectedFrame("other frame", strings); got != "" || err != nil {
			t.Errorf("unlisted frame = %q, %v", got, err)
		}
	}
}

func TestE2EScreenDigestUsesOnlyVisibleRows(t *testing.T) {
	parent := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	sub := parent.SubImage(image.Rect(1, 1, 3, 3)).(*image.NRGBA)
	want := e2eScreenDigest(image.NewNRGBA(image.Rect(0, 0, 2, 2)))
	parent.SetNRGBA(3, 1, color.NRGBA{R: 1, A: 255})
	if got := e2eScreenDigest(sub); got != want {
		t.Errorf("crop digest = %x, want %x", got, want)
	}
}

func TestE2EScreenDigestIncludesDimensionsAndPixels(t *testing.T) {
	frame := image.NewNRGBA(image.Rect(0, 0, 2, 3))
	original := e2eScreenDigest(frame)
	if got := e2eScreenDigest(image.NewNRGBA(image.Rect(0, 0, 3, 2))); got == original {
		t.Error("changing frame dimensions kept the same digest")
	}
	frame.Pix[0] = 1
	if got := e2eScreenDigest(frame); got == original {
		t.Error("changing a pixel kept the same digest")
	}
}
