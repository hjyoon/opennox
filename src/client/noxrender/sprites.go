package noxrender

import (
	"archive/zip"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"iter"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unsafe"

	"github.com/opennox/libs/bag"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/log"
	"github.com/opennox/libs/noximage/pcx"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

var (
	debugBagImages = os.Getenv("NOX_DEBUG_BAG_IMAGES") == "true"
	imgLog         = log.New("images")
)

type ImageHandle unsafe.Pointer

type Image struct {
	c          *RenderSprites
	h          ImageHandle
	typ        int
	bag        *bag.ImageRec
	raw        []byte
	override   []byte
	nocgo      bool
	cdata      []byte
	cfree      func()
	LastDrawnX uint16 // PE32 +0x04. Signed coordinate stored as WORD bits at 0047D35F.
	LastDrawnY uint16 // PE32 +0x06. Signed coordinate stored as WORD bits at 0047D369.
}

func (img *Image) C() ImageHandle {
	if img == nil {
		return nil
	}
	if img.nocgo {
		panic("image not allowed in cgo context")
	}
	if img.h == nil {
		img.h = ImageHandle(handles.NewPtr())
		img.c.byHandle[uintptr(img.h)] = img
		img.c.registerLegacyHandle(img.h)
	}
	return img.h
}

func (img *Image) Free() {
	if img == nil {
		return
	}
	img.cdata = nil
	if img.cfree != nil {
		img.cfree()
	}
	img.cfree = nil
}

func (img *Image) String() string {
	if img == nil {
		return "<nil>"
	}
	if img.override != nil {
		return fmt.Sprintf("{type=%d, override=[%d]}", img.Type(), len(img.override))
	}
	if img.bag != nil {
		return fmt.Sprintf("{type=%d, idx=%d, data=[%d]}", img.Type(), img.bag.Index, len(img.raw))
	}
	return fmt.Sprintf("{type=%d, raw=[%d]}", img.Type(), len(img.raw))
}

func (img *Image) Type() int {
	if img == nil {
		return -1
	}
	if img.bag != nil {
		return int(img.bag.Type)
	}
	return img.typ
}

func (img *Image) loadOverride() []byte {
	if img == nil || img.raw != nil {
		return nil
	}
	switch img.Type() {
	default:
		return nil
	case 3, 4, 5, 6:
	}
	if img.override != nil {
		return img.override
	}
	sect := int(img.bag.SegmInd)
	offs := int(img.bag.Offset)

	im, err := img.c.ImageByBagSection(sect, offs)
	if err != nil {
		img.c.log.Error("cannot load sprite", "err", err)
		return nil
	} else if im == nil {
		return nil
	}
	img.override = pcx.Encode(im)
	return img.override
}

func (img *Image) Pixdata() []byte {
	if img == nil || img.Type()&imageTypeMask == imageTypeUnavailable_42FB5A {
		return nil
	}
	if img.cdata != nil {
		return img.cdata
	}
	data := img.loadOverride()
	if data == nil {
		data = img.bagPixdata()
	}
	if len(data) == 0 {
		panic("cannot load")
	}
	// TODO: remove interning when we get rid of C renderer
	img.cdata, img.cfree = alloc.CloneSlice(data)
	return img.cdata
}

func (img *Image) bagPixdata() []byte { // nox_video_getImagePixdata_42FB30
	if img == nil {
		return nil
	}
	if img.raw != nil {
		return img.raw
	}
	if img.Type()&auxImageTypeFlag != 0 {
		panic("unreachable")
	}
	data, err := img.bag.Raw()
	if err != nil {
		panic(err)
	}
	img.raw = data
	return data
}

func (img *Image) Meta() (off, sz image.Point, ok bool) {
	pix := img.Pixdata()
	if len(pix) < 8 {
		ok = false
		return
	}
	sz.X = int(int32(binary.LittleEndian.Uint32(pix[0:])))
	sz.Y = int(int32(binary.LittleEndian.Uint32(pix[4:])))
	if len(pix) < 16 {
		ok = false
		return
	}
	ok = true
	off.X = int(int32(binary.LittleEndian.Uint32(pix[8:])))
	off.Y = int(int32(binary.LittleEndian.Uint32(pix[12:])))
	return
}

func (b *RenderSprites) readVideobag(path string) error {
	f, err := bag.Open(path)
	if err != nil {
		return err
	}
	imgs, err := f.Images()
	if err != nil {
		_ = f.Close()
		return err
	}
	b.bag = f
	b.byIndex = make([]*Image, 0, len(imgs))
	for _, img := range imgs {
		b.byIndex = append(b.byIndex, &Image{c: b, bag: img})
	}
	return nil
}

func (b *RenderSprites) ReadVideoBag() error {
	if b.bag != nil {
		return nil
	}
	return b.readVideobag("video.bag")
}

type RenderSprites struct {
	log              *slog.Logger
	bag              *bag.File
	byHandle         map[uintptr]*Image
	byLegacyHandle   map[uint32]ImageHandle
	byIndex          []*Image
	auxCatalog       []auxImageEntry
	auxCatalogLoaded bool

	once    sync.Once
	err     error
	bagMeta map[*bag.ImageRec]pcx.ImageMeta
	seen    map[*bag.ImageRec]struct{}
	zip     *zip.ReadCloser
}

func (b *RenderSprites) init(log *slog.Logger) {
	b.log = log
	b.byHandle = make(map[uintptr]*Image)
	b.byLegacyHandle = make(map[uint32]ImageHandle)
}

func (b *RenderSprites) Free() {
	for _, img := range b.byIndex {
		img.Free()
	}
	b.freeAuxImageCatalog_47D150()
	if b.bag != nil {
		_ = b.bag.Close()
		b.bag = nil
	}
	if b.zip != nil {
		_ = b.zip.Close()
		b.zip = nil
	}
	b.byIndex = nil
	b.byHandle = make(map[uintptr]*Image)
	b.byLegacyHandle = make(map[uint32]ImageHandle)
	b.bagMeta = nil
	b.seen = nil
	b.err = nil
	b.once = sync.Once{}
}

func NewRawImage(typ int, data []byte) *Image {
	return &Image{typ: typ, raw: data, nocgo: true}
}

func (b *RenderSprites) AsImage(p ImageHandle) *Image {
	return b.imageByHandleKey(uintptr(p))
}

// PreloadSegments prepares the archives for sprites used after a transition.
// The normal draw path resolves image overrides and owns the pixel data.
func (b *RenderSprites) PreloadSegments(images iter.Seq[ImageHandle], budget int) error {
	for h := range images {
		img := b.AsImage(h)
		if img == nil || img.bag == nil || img.cdata != nil {
			continue
		}
		size, err := img.bag.PreloadSegment(budget)
		if err != nil {
			return err
		}
		budget -= size
		if budget == 0 {
			break
		}
	}
	return nil
}

// ImageByLegacyKey resolves the packed 32-bit handle stored by the PE32 renderer.
func (b *RenderSprites) ImageByLegacyKey(key uint32) *Image {
	return b.imageByHandleKey(uintptr(key))
}

func (b *RenderSprites) imageByHandleKey(key uintptr) *Image {
	if key == 0 {
		return nil
	}
	img := b.byHandle[key]
	if img == nil {
		img = b.imageByLegacyHandle(key)
	}
	if img == nil {
		imgLog.Printf("unexpected image handle: %x", key)
	}
	return img
}

// registerLegacyHandle indexes the low dword of an opaque image handle for
// the remaining PE32 renderer paths. A nil value marks an ambiguous alias;
// those are deliberately not recoverable.
func (b *RenderSprites) registerLegacyHandle(h ImageHandle) {
	if unsafe.Sizeof(uintptr(0)) <= 4 || h == nil {
		return
	}
	key := uint32(uintptr(h))
	if prev, ok := b.byLegacyHandle[key]; ok && prev != h {
		b.byLegacyHandle[key] = nil
		return
	}
	b.byLegacyHandle[key] = h
}

// imageByLegacyHandle repairs only zero- or sign-extended 32-bit aliases of
// image handles registered by this renderer. Image handles are opaque tokens,
// so resolving the unique live token is safe and avoids dereferencing the
// untrusted legacy value.
func (b *RenderSprites) imageByLegacyHandle(addr uintptr) *Image {
	if unsafe.Sizeof(addr) <= 4 || addr == 0 {
		return nil
	}
	low := uint32(addr)
	if addr != uintptr(low) && uint64(addr) != uint64(int64(int32(low))) {
		return nil
	}
	h := b.byLegacyHandle[low]
	if h == nil {
		return nil
	}
	return b.byHandle[uintptr(h)]
}

func (b *RenderSprites) ImageByIndex(ind int) *Image {
	return b.byIndex[ind]
}

func (b *RenderSprites) ThingsImageRef(ref *things.ImageRef) *Image {
	if ref == nil {
		return nil
	}
	return b.ImageRef(ref.BagIndex, byte(ref.ExternalType), ref.ExternalName)
}

// ImageRef resolves a bag index or dispatches a named external image reference.
// GAME.EXE 0042FAA0, PE32 file offset 0x02FAA0.
func (b *RenderSprites) ImageRef(imageIndex int, externalType byte, externalName string) *Image {
	if imageIndex != -1 {
		return b.ImageByIndex(imageIndex)
	}
	externalName, _, _ = strings.Cut(externalName, "\x00")
	log.Printf("ImageRef(%d, %d, %q)", imageIndex, int(externalType), externalName)
	return b.LoadExternalImage(externalType, externalName)
}

func (b *RenderSprites) openSpriteOverrides() error {
	if b.bag == nil {
		if err := b.readVideobag(datapath.Data("video.bag")); err != nil {
			return fmt.Errorf("error reading video bag: %w", err)
		}
	}
	zf, err := zip.OpenReader(datapath.Data("video.bag.zip"))
	if os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	b.zip = zf
	return nil
}

func (b *RenderSprites) bagImageByOffset(sect, offs int) (*bag.ImageRec, error) {
	sections, err := b.bag.Segments()
	if err != nil {
		return nil, err
	}
	if sect >= 0 && sect < len(sections) && offs >= 0 {
		images := sections[sect].Images
		// Empty records can share an offset. Use the last record there,
		// matching the insertion order of the previous offset map.
		i := sort.Search(len(images), func(i int) bool {
			return uint64(images[i].Offset) > uint64(offs)
		}) - 1
		if i >= 0 && uint64(images[i].Offset) == uint64(offs) {
			return images[i], nil
		}
	}
	return nil, fmt.Errorf("image not found: %d, %d", sect, offs)
}

func (b *RenderSprites) openImage(base string) (image.Image, error) {
	isJPG := false
	f, err := os.Open(base + ".png")
	if os.IsNotExist(err) {
		f, err = os.Open(base + ".jpg")
		isJPG = true
	}
	if os.IsNotExist(err) && b.zip != nil {
		if img, err := b.openImageZip(filepath.Base(base)); err == nil {
			return img, nil
		} else if !os.IsNotExist(err) {
			return nil, err
		}
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if !isJPG {
		return png.Decode(f)
	}
	return jpeg.Decode(f)
}

func (b *RenderSprites) openImageMeta(base string) (*pcx.ImageMeta, error) {
	if jdata, err := os.ReadFile(base + ".json"); err == nil {
		var meta pcx.ImageMeta
		if err := json.Unmarshal(jdata, &meta); err != nil {
			return nil, err
		}
		return &meta, nil
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if b.zip == nil {
		return nil, nil
	}
	zf, err := b.zip.Open(filepath.Base(base) + ".json")
	if os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	defer zf.Close()
	var meta pcx.ImageMeta
	err = json.NewDecoder(zf).Decode(&meta)
	if err != nil {
		return nil, err
	}
	return &meta, nil
}

func (b *RenderSprites) openImageZip(base string) (image.Image, error) {
	isJPG := false
	f, err := b.zip.Open(base + ".png")
	if os.IsNotExist(err) {
		f, err = b.zip.Open(base + ".jpg")
		isJPG = true
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if !isJPG {
		return png.Decode(f)
	}
	return jpeg.Decode(f)
}

func (b *RenderSprites) ImageByBagSection(sect, offs int) (*pcx.Image, error) {
	b.once.Do(func() {
		if err := b.openSpriteOverrides(); err != nil {
			b.err = err
			b.log.Error("cannot open sprite overrides", "err", err)
		}
	})
	if b.err != nil {
		return nil, b.err
	}
	img, err := b.bagImageByOffset(sect, offs)
	if err != nil {
		return nil, err
	}
	debug := debugBagImages
	if debug {
		if b.seen == nil {
			b.seen = make(map[*bag.ImageRec]struct{})
		}
		_, seen := b.seen[img]
		debug = !seen
		b.seen[img] = struct{}{}
	}
	ext := path.Ext(img.Name)
	base := strings.TrimSuffix(img.Name, ext)
	base = datapath.Data("images", base)
	im, err := b.openImage(base)
	if os.IsNotExist(err) {
		if debug {
			log.Printf("image access miss: %q", base)
		}
		return nil, nil
	} else if err != nil {
		if debug {
			log.Printf("image access error: %q: %v", base, err)
		}
		return nil, err
	}
	out := &pcx.Image{
		Image: im,
	}
	if mat, err := b.openImage(base + "_mat"); err == nil {
		if pal, ok := mat.(*image.Paletted); ok {
			out.Material = pal
		} else {
			log.Printf("image material error: %q: unexpected type: %T", base, mat)
		}
	}
	if meta, err := b.openImageMeta(base); err != nil {
		log.Printf("image meta error: %q: %v", base, err)
	} else if meta != nil {
		out.ImageMeta = *meta
	} else {
		fallback, cached := b.bagMeta[img]
		if !cached {
			meta, _, err := img.DecodeHeader()
			if err == nil {
				fallback = *meta
			} else if debug {
				log.Printf("error decoding header: %v", err)
			}
			if b.bagMeta == nil {
				b.bagMeta = make(map[*bag.ImageRec]pcx.ImageMeta)
			}
			b.bagMeta[img] = fallback
		}
		out.ImageMeta = fallback
	}
	if debug {
		log.Printf("image access: %q: type=%d, %dx%d, (%d, %d)",
			base, out.Type, out.Bounds().Dx(), out.Bounds().Dy(), out.Point.X, out.Point.Y)
	}
	return out, nil
}
