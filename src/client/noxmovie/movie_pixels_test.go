//go:build !server

package noxmovie

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/vqa-decode/movies"

	"github.com/opennox/opennox/v1/client/render"
	"github.com/opennox/opennox/v1/client/seat/headless"
)

// TestMovieFramePixels hashes every little-endian 16-bit word after surface
// upload. Regenerate the expected values with game_exe_vqa_pixels.py.
func TestMovieFramePixels(t *testing.T) {
	folder := os.Getenv("NOX_TEST_VQA_DIR")
	if folder == "" {
		t.Skip("set NOX_TEST_VQA_DIR to the original MOVIES directory")
	}
	for _, tc := range []struct {
		file   string
		frames int
		digest string
	}{
		{"CONJURER.VQA", 1961, "a7e6081a27f25dd86a3c81905ade53da610ee2b66d896c975a4f418fdc471258"},
		{"NOXLOGO.VQA", 151, "b85bdd5293ab31a256cfc19b64bc02f42ebb5cadd6ff10100736b9f258935b95"},
		{"WARRIOR.VQA", 857, "42e8c7f7b8822d80a516d11fbfa40bf8c9d71944f3f69d415570e5a9f64320b0"},
		// Q296 retains the two invalid tiles from frame 1259.
		{"WIZARD.VQA", 1460, "26a2db4f315d8f912b521b21e4940f6d7a68e0b7b5dbc0fbb3867b31a4e596b3"},
		{"WWLOGO.VQA", 130, "5aac10bb327e5892d391a7f12404f861d4cb5a063e8d3f71c40eb04e94b5649f"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			movie, file, err := movies.OpenMovie(filepath.Join(folder, tc.file))
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			screen := headless.New(image.Pt(640, 480))
			defer screen.Close()
			renderer, err := render.New(screen)
			if err != nil {
				t.Fatal(err)
			}
			defer renderer.Close()
			player := &MoviePlayer{
				movie: movie, renderer: renderer,
				queue: make(chan *Frame), stop: make(chan struct{}),
			}
			done := make(chan struct{})
			go func() {
				defer close(done)
				player.decode()
			}()
			defer func() { close(player.stop); <-done }()

			h := sha256.New()
			packed := make([]byte, 640*400*2)
			wantView := image.Rect(0, 40, 640, 440)
			var frames int
			for frame := range player.queue {
				if frames == tc.frames/2 {
					screen.ResizeScreen(image.Pt(1280, 720))
					wantView = image.Rect(64, 0, 1216, 720)
				}
				renderer.CopyBuffer(frame.Image)
				img, view := screen.Snapshot()
				if img == nil || img.Rect != image.Rect(0, 0, 640, 400) || img.Stride != 640 || view != wantView {
					t.Fatalf("frame %d: unexpected surface or viewport %v, want viewport %v", frames, view, wantView)
				}
				for i, pixel := range img.Pix {
					binary.LittleEndian.PutUint16(packed[2*i:], pixel)
				}
				h.Write(packed)
				frames++
			}
			// The resize presents the preceding frame one additional time.
			if frames != tc.frames || screen.PresentCount() != uint64(tc.frames+1) {
				t.Fatalf("decoded %d, want %d; presented %d, want %d", frames, tc.frames, screen.PresentCount(), tc.frames+1)
			}
			if got := fmt.Sprintf("%x", h.Sum(nil)); got != tc.digest {
				t.Fatalf("digest %s, want %s", got, tc.digest)
			}
		})
	}
}
