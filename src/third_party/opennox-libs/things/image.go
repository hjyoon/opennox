package things

import (
	"encoding"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type Image struct {
	Name string     `json:"name"`
	Img  *ImageRef  `json:"img,omitempty"`
	Ani  *Animation `json:"ani,omitempty"`
}

var (
	_ encoding.TextMarshaler   = AnimationKind(0)
	_ encoding.TextUnmarshaler = (*AnimationKind)(nil)
)

type AnimationKind int

func (k AnimationKind) String() string {
	switch k {
	case AnimationOneShot:
		return "OneShot"
	case AnimationOneShotRemove:
		return "OneShotRemove"
	case AnimationLoop:
		return "Loop"
	case AnimationLoopAndFade:
		return "LoopAndFade"
	case AnimationRandom:
		return "Random"
	case AnimationSlave:
		return "Slave"
	}
	return fmt.Sprintf("AnimationKind(%d)", int(k))
}

func (k AnimationKind) MarshalText() ([]byte, error) {
	return []byte(k.String()), nil
}

func (k *AnimationKind) UnmarshalText(text []byte) error {
	name := string(text)
	kind, ok := animationKindByName(name)
	if !ok {
		return fmt.Errorf("unsupported anim type: %q", name)
	}
	*k = kind
	return nil
}

func animationKindByName(name string) (AnimationKind, bool) {
	switch name {
	case "OneShot":
		return AnimationOneShot, true
	case "OneShotRemove":
		return AnimationOneShotRemove, true
	case "Loop":
		return AnimationLoop, true
	case "LoopAndFade":
		return AnimationLoopAndFade, true
	case "Random":
		return AnimationRandom, true
	case "Slave":
		return AnimationSlave, true
	default:
		return AnimationOneShot, false
	}
}

// ParseDrawAnimationKind_44B4C0 decodes a GAME.EXE DRAW playback name. The
// original compares a NUL-terminated string and uses OneShot for unknown names.
func ParseDrawAnimationKind_44B4C0(name string) AnimationKind {
	name, _, _ = strings.Cut(name, "\x00")
	kind, _ := animationKindByName(name)
	return kind
}

// ParseNamedImageAnimationKind_42F865 decodes a GAME.EXE IMAG playback name.
// Named images accept OneShot and Loop.
func ParseNamedImageAnimationKind_42F865(name string) (AnimationKind, bool) {
	name, _, _ = strings.Cut(name, "\x00")
	kind, ok := animationKindByName(name)
	return kind, ok && (kind == AnimationOneShot || kind == AnimationLoop)
}

const (
	AnimationOneShot       = AnimationKind(0)
	AnimationOneShotRemove = AnimationKind(1)
	AnimationLoop          = AnimationKind(2)
	AnimationLoopAndFade   = AnimationKind(3)
	AnimationRandom        = AnimationKind(4)
	AnimationSlave         = AnimationKind(5)
)

type Animation struct {
	FrameDelay byte          `json:"field"` // GAME.EXE 0044B3C6 and 0042F83F store the second archive byte.
	Kind       AnimationKind `json:"kind"`
	Frames     []ImageRef    `json:"frames"`
}

var (
	_ json.Marshaler   = &ImageRef{}
	_ json.Unmarshaler = &ImageRef{}
)

type ImageRef struct {
	BagIndex     int    `json:"ind,omitempty" yaml:"ind,omitempty"` // Signed archive index. GAME.EXE 0042FAA4 uses -1 for external images.
	ExternalType int    `json:"ind_2,omitempty" yaml:"ind_2,omitempty"`
	ExternalName string `json:"name,omitempty" yaml:"name,omitempty"`
}

// The external image object in thing2json uses "ind" for the image type.
type externalImageRefJSON struct {
	Type int    `json:"ind,omitempty"`
	Name string `json:"name,omitempty"`
}

func (ref ImageRef) MarshalJSON() ([]byte, error) {
	if ref.BagIndex == -1 {
		return json.Marshal(externalImageRefJSON{Type: ref.ExternalType, Name: ref.ExternalName})
	}
	return json.Marshal(ref.BagIndex)
}

func (ref *ImageRef) UnmarshalJSON(data []byte) error {
	*ref = ImageRef{}
	var index int
	if err := json.Unmarshal(data, &index); err == nil {
		ref.BagIndex = index
		return nil
	}
	var external externalImageRefJSON
	if err := json.Unmarshal(data, &external); err != nil {
		return err
	}
	ref.BagIndex = -1
	ref.ExternalType = external.Type
	ref.ExternalName = external.Name
	return nil
}

func (f *Reader) readImageRefs8() ([]ImageRef, error) {
	n, err := f.readU8()
	if err != nil {
		return nil, err
	}
	out := make([]ImageRef, 0, n)
	for i := 0; i < int(n); i++ {
		img, err := f.readImageRef()
		if err != nil {
			return out, err
		}
		out = append(out, *img)
	}
	return out, nil
}

func (f *Reader) readImageRef() (*ImageRef, error) {
	index, err := f.readI32()
	if err != nil {
		return nil, err
	}
	ref := &ImageRef{BagIndex: int(index)}
	if index != -1 {
		return ref, nil
	}
	imageType, err := f.readU8()
	if err != nil {
		return nil, err
	}
	name, err := f.readString8()
	if err != nil {
		return nil, err
	}
	ref.ExternalType = int(imageType)
	ref.ExternalName, _, _ = strings.Cut(name, "\x00")
	return ref, nil
}

func (f *Reader) skipImageRefs8() error {
	n, err := f.readU8()
	if err != nil {
		return err
	}
	for i := 0; i < int(n); i++ {
		if err := f.skipImageRef(); err != nil {
			return err
		}
	}
	return nil
}

func (f *Reader) skipImageRef() error {
	ind, err := f.readI32()
	if err != nil {
		return err
	}
	if ind != -1 {
		return nil
	}
	if err := f.skip(1); err != nil {
		return err
	}
	return f.skipBytes8()
}

func (f *Reader) readImage() (*Image, error) {
	name, err := f.readString8()
	if err != nil {
		return nil, err
	}
	typ, err := f.readI8()
	if err != nil {
		return nil, err
	}
	img := &Image{
		Name: name,
	}
	switch typ {
	default:
		return nil, fmt.Errorf("invalid image type: %d", typ)
	case 1:
		iind, err := f.readImageRef()
		if err != nil {
			return nil, err
		}
		img.Img = iind
		return img, nil
	case 2:
		ani, err := f.readAnimation(true)
		if err != nil {
			return nil, err
		}
		img.Ani = ani
		return img, nil
	}
}

func (f *Reader) readImages() ([]Image, error) {
	n, err := f.readU32()
	if err != nil {
		return nil, err
	}
	out := make([]Image, 0, n)
	for i := 0; i < int(n); i++ {
		img, err := f.readImage()
		if err != nil {
			return out, err
		}
		out = append(out, *img)
	}
	return out, nil
}

func (f *Reader) ReadImages() ([]Image, error) {
	if err := f.seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	var out []Image
	for {
		ok, err := f.skipUntil("IMAG")
		if !ok {
			return out, err
		}
		list, err := f.readImages()
		if err != nil {
			return out, err
		}
		out = append(out, list...)
	}
}

func (f *Reader) skipIMAG() error {
	n, err := f.readU32()
	if err != nil {
		return err
	}
	for i := 0; i < int(n); i++ {
		if err := f.skipBytes8(); err != nil {
			return err
		}
		typ, err := f.readI8()
		if err != nil {
			return err
		}
		switch typ {
		default:
			return fmt.Errorf("invalid image type: %d", typ)
		case 1:
			if err := f.skipImageRef(); err != nil {
				return err
			}
		case 2:
			frames, err := f.readU8()
			if err != nil {
				return err
			}
			if err := f.skip(1); err != nil {
				return err
			}
			if err := f.skipBytes8(); err != nil {
				return err
			}
			for j := 0; j < int(frames); j++ {
				if err := f.skipImageRef(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
