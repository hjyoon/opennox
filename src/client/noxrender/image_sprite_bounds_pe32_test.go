package noxrender

import (
	"encoding/binary"
	"image"
	"testing"

	"github.com/opennox/libs/noximage"
	"github.com/stretchr/testify/require"
)

func TestSpriteBoundsAndCropPE32(t *testing.T) {
	const highCropBit int64 = 1 << 31
	for _, tc := range []struct {
		name           string
		imageType      int
		clip           image.Rectangle
		crop           int64
		reportedHeight int
		croppedBottom  int
		firstPixel     image.Point
		rows           [][]uint16
	}{
		{
			name: "raw", imageType: 2, clip: image.Rect(0, 0, 8, 8), crop: 1,
			reportedHeight: 3, croppedBottom: 5, firstPixel: image.Pt(2, 2),
			rows: [][]uint16{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}},
		},
		{
			name: "runs", imageType: 4, clip: image.Rect(0, 0, 8, 8), crop: 1,
			reportedHeight: 3, croppedBottom: 5, firstPixel: image.Pt(2, 2),
			rows: [][]uint16{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}},
		},
		{
			// GAME.EXE 004C7CB7 publishes Y + (visibleHeight - crop).
			name: "runs-clipped", imageType: 4, clip: image.Rect(3, 3, 7, 7), crop: 1,
			reportedHeight: 3, croppedBottom: 3, firstPixel: image.Pt(3, 3),
			rows: [][]uint16{{6, 7, 8}},
		},
		{
			// GAME.EXE 0047D374 reads the crop as a signed DWORD.
			name: "negative-crop-dword", imageType: 4, clip: image.Rect(0, 0, 8, 8), crop: highCropBit,
			reportedHeight: 4, croppedBottom: -771, firstPixel: image.Pt(2, 2),
			rows: [][]uint16{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}, {13, 14, 15, 16}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame := noximage.NewImage16(image.Rect(0, 0, 8, 8))
			render := NewRender(nil, nil)
			t.Cleanup(render.Part.Free)
			data := newRenderData(8, 8)
			data.SetClip(true)
			data.SetImageClipBounds(tc.clip)
			render.SetData(data)
			render.SetPixBuffer(frame)
			render.SetSpriteBottomCrop_47D370(int(tc.crop))
			render.croppedSpriteBottom_973F48 = -771
			calls := 0
			render.OnImageDrawBounds = func(origin, size image.Point) {
				calls++
				require.Equal(t, image.Pt(2, 2), origin)
				require.Equal(t, image.Pt(4, tc.reportedHeight), size)
			}
			sprite := testSequential4x4Sprite(tc.imageType, -2147483646)
			render.DrawImage16(sprite, image.Pt(-2147483648, -2147483648))

			expected := make([]uint16, len(frame.Pix))
			for row, colors := range tc.rows {
				copy(expected[frame.PixOffset(tc.firstPixel.X, tc.firstPixel.Y+row):], colors)
			}
			require.Equal(t, expected, frame.Pix)
			require.Equal(t, tc.croppedBottom, render.CroppedSpriteBottom_973F48())
			require.Equal(t, 1, calls)
		})
	}
}

func TestDrawSpriteRunsInFramebufferSubimage(t *testing.T) {
	for _, tc := range []struct {
		name  string
		x     int
		left  int
		width int
	}{
		{name: "contained", x: 2, left: 2, width: 4},
		{name: "clipped", x: 1, left: 2, width: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame := noximage.NewImage16(image.Rect(0, 0, 8, 7))
			view := frame.SubImage(image.Rect(2, 3, 8, 7))
			render := NewRender(nil, nil)
			t.Cleanup(render.Part.Free)
			data := newRenderData(8, 7)
			data.SetClip(true)
			data.SetImageClipBounds(view.Rect)
			render.SetData(data)
			render.SetPixBuffer(view)
			render.SetInterlacing_47D400(true, 0)
			render.DrawImage16(testSequential4x4Sprite(4, 0), image.Pt(tc.x, 3))

			expected := make([]uint16, len(frame.Pix))
			for row := range 4 {
				for column := range tc.width {
					value := 1 + 4*(row&^1) + tc.left - tc.x + column
					expected[frame.PixOffset(tc.left+column, 3+row)] = uint16(value)
				}
			}
			require.Equal(t, expected, frame.Pix)
		})
	}
}

func testSequential4x4Sprite(imageType int, offset int32) Image16 {
	encoded := make([]byte, imagePixelHeaderSize)
	binary.LittleEndian.PutUint32(encoded[0:], 4)
	binary.LittleEndian.PutUint32(encoded[4:], 4)
	binary.LittleEndian.PutUint32(encoded[8:], uint32(offset))
	binary.LittleEndian.PutUint32(encoded[12:], uint32(offset))
	for row := range 4 {
		if imageType != 2 {
			encoded = append(encoded, imageRunPackedColor, 4)
		}
		for column := range 4 {
			encoded = binary.LittleEndian.AppendUint16(encoded, uint16(1+4*row+column))
		}
	}
	return NewRawImage16(imageType, encoded)
}
