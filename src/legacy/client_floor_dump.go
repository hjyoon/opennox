package legacy

import (
	"bufio"
	"fmt"
	"image"
	"io"
)

// dumpFloorBitmap_430F00 is the standalone indexed-floor diagnostic, separate
// from the console's RGB555 capture. The caller supplies the output and CSF sink.
func dumpFloorBitmap_430F00(sequence *int32, indices *image.Gray, palette *[256][3]byte,
	open func(name string) (io.WriteCloser, error), notify func(key, name string)) {
	name := fmt.Sprintf("sshot%03d.ppm", *sequence)
	*sequence++
	f, err := open(name)
	if err != nil {
		notify("BadOpen", name)
		return
	}
	// The original opens in Windows text mode and emits this literal header
	// even when the source dimensions differ. Only x=60,120,... split lines.
	out := bufio.NewWriter(f)
	fmt.Fprint(out, "P3\r\n#Nox Bitmap dump\r\n640 480 256\r\n")
	for y := range indices.Rect.Dy() {
		row := indices.Pix[y*indices.Stride:][:indices.Rect.Dx()]
		for x, index := range row {
			if x != 0 && x%60 == 0 {
				fmt.Fprint(out, "\r\n")
			}
			rgb := palette[index]
			fmt.Fprintf(out, "%d %d %d ", rgb[0], rgb[1], rgb[2])
		}
	}
	// 00431003 selects the message solely by whether opening succeeded.
	notify("SnapshotWritten", name)
	_ = out.Flush()
	_ = f.Close()
}
