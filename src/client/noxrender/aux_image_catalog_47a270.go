package noxrender

import (
	"errors"
	"fmt"
	"image"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
)

const (
	auxFloorTexture        = 0
	auxFloorEdge           = 1
	auxColorSprite         = 3
	auxMaterialSprite      = 4
	auxAlphaSprite         = 5
	auxMaterialAlphaSprite = 6
	auxImageTypeFlag       = 0x80 // GAME.EXE 0047AD12 marks a separately owned image.
)

// GAME.EXE stores 0x150-byte entries at 006F6C64 and the count at 006E6A60.
// The PE32 record holds the directory at +0x00 and filename at +0x104.
type auxImageEntry struct {
	path  string
	name  string
	image *Image // Native owner for the PE32 handle at +0x144.
}

// readAuxImageCatalog_47A270 enumerates PCX files in breadth-first directory
// order. GAME.EXE PE32 file offset 0x07A270. 0047A310 collects directories
// and 0047A650 scans each for PCX.
func readAuxImageCatalog_47A270(root string) []auxImageEntry {
	directories := []string{root}
	var catalog []auxImageEntry
	for directoryIndex := 0; directoryIndex < len(directories); directoryIndex++ {
		dir := directories[directoryIndex]
		entries, err := ifs.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			path := filepath.Join(dir, name)
			if entry.IsDir() {
				directories = append(directories, path)
			} else if strings.EqualFold(filepath.Ext(name), ".pcx") {
				catalog = append(catalog, auxImageEntry{path: path, name: name})
			}
		}
	}
	return catalog
}

// LoadExternalImage resolves the first matching auxiliary PCX filename and
// shares the converted image across references. GAME.EXE PE32 offset 0x07A8C0.
func (b *RenderSprites) LoadExternalImage(imageType byte, name string) *Image {
	if name == "" {
		return nil
	}
	if !b.auxCatalogLoaded {
		b.auxCatalog = readAuxImageCatalog_47A270(datapath.Data("auxdir"))
		b.auxCatalogLoaded = true
	}
	for i := range b.auxCatalog {
		entry := &b.auxCatalog[i]
		if !strings.EqualFold(entry.name, name) {
			continue
		}
		if entry.image != nil {
			return entry.image
		}
		raw, err := loadAuxImage_47A960(entry.path, imageType)
		if err != nil {
			return nil
		}
		entry.image = &Image{c: b, typ: int(imageType | auxImageTypeFlag), raw: raw}
		return entry.image
	}
	return nil
}

// freeAuxImageCatalog_47D150 releases the cached auxiliary images. The PE32
// routine also clears its three conversion buffers, which Go owns per decode.
func (b *RenderSprites) freeAuxImageCatalog_47D150() {
	for _, entry := range b.auxCatalog {
		entry.image.Free()
	}
	b.auxCatalog = nil
	b.auxCatalogLoaded = false
}

// loadAuxImage_47A960 decodes the source and any companion masks before
// publishing the image. GAME.EXE PE32 file offset 0x07A960.
func loadAuxImage_47A960(path string, imageType byte) ([]byte, error) {
	switch imageType {
	case auxFloorTexture, auxFloorEdge, auxColorSprite, auxMaterialSprite, auxAlphaSprite, auxMaterialAlphaSprite:
	default:
		return nil, fmt.Errorf("unsupported auxiliary image type %d", imageType)
	}
	source, err := readAuxPCXFile(path)
	if err != nil {
		return nil, err
	}
	if imageType == auxFloorTexture || imageType == auxFloorEdge {
		if source.Bounds().Size() != image.Pt(auxTileSize, auxTileSize) {
			return nil, fmt.Errorf("invalid auxiliary floor image dimensions %v", source.Bounds().Size())
		}
		if imageType == auxFloorTexture {
			return encodeAuxFloorTexture_47AD60(source), nil
		}
		return encodeAuxFloorEdge_47AF30(source), nil
	}

	base := strings.TrimSuffix(path, filepath.Ext(path))
	var material, alpha *image.NRGBA
	if imageType == auxAlphaSprite || imageType == auxMaterialAlphaSprite {
		alpha, err = readAuxSpriteMask(base+".alp", source.Bounds())
		if err != nil {
			return nil, err
		}
	}
	if imageType == auxMaterialSprite || imageType == auxMaterialAlphaSprite {
		material, err = readAuxSpriteMask(base+".col", source.Bounds())
		if err != nil {
			return nil, err
		}
	}
	return encodeAuxSprite_47B7F0(source, material, alpha, imageType), nil
}

func readAuxPCXFile(path string) (*image.NRGBA, error) {
	file, err := ifs.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return decodeAuxPCX_4C57C0(file)
}

func readAuxSpriteMask(path string, bounds image.Rectangle) (*image.NRGBA, error) {
	mask, err := readAuxPCXFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if mask.Bounds() != bounds {
		return nil, fmt.Errorf("auxiliary sprite mask size %v differs from image size %v", mask.Bounds().Size(), bounds.Size())
	}
	return mask, nil
}
