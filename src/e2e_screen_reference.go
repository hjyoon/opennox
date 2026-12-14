package opennox

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"

	"github.com/opennox/libs/strman"
)

type e2eScreenReference struct {
	TextID     strman.ID         `yaml:"text-id"`
	TextSHA256 string            `yaml:"text-sha256"`
	Frames     map[string]string `yaml:"frames"`
}

type e2eScreenReferences []*e2eScreenReference

func (refs e2eScreenReferences) expectedFrame(name string, messages *strman.StringManager) (string, error) {
	hasReference := false
	for _, ref := range refs {
		if ref == nil || ref.Frames[name] == "" {
			continue
		}
		hasReference = true
		entry, ok := messages.Get(ref.TextID)
		if !ok || len(entry.Vals) != 1 {
			continue
		}
		digest := sha256.Sum256([]byte(entry.Vals[0].Str))
		if hex.EncodeToString(digest[:]) == ref.TextSHA256 {
			return ref.Frames[name], nil
		}
	}
	if hasReference {
		return "", fmt.Errorf("screen %q has no reference for the loaded game text (language %d)", name, messages.Lang())
	}
	return "", nil
}

func e2eScreenDigest(frame *image.NRGBA) string {
	var dimensions [8]byte
	binary.LittleEndian.PutUint32(dimensions[:4], uint32(frame.Rect.Dx()))
	binary.LittleEndian.PutUint32(dimensions[4:], uint32(frame.Rect.Dy()))
	digest := sha256.New()
	digest.Write(dimensions[:])
	rowWidth := frame.Rect.Dx() * 4
	for y := range frame.Rect.Dy() {
		start := y * frame.Stride
		digest.Write(frame.Pix[start : start+rowWidth])
	}
	return hex.EncodeToString(digest.Sum(nil))
}
