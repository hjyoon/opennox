package maps

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/opennox/libs/ifs"
)

// NewNativeDownloader retains the directory argument for existing callers.
// Start supplies the complete path of the archive to open.
func NewNativeDownloader(_ string) *NativeDownloader {
	return &NativeDownloader{nextBlock_5B1518: 1}
}

// GAME.EXE 004AB820 appends a PE32 record with the block number, payload and links.
type pendingMapBlock struct {
	number   uint             // PE32 +0x00, stored as a WORD at 004AB857.
	data     []byte           // PE32 +0x04 points to the payload, +0x08 is its size.
	next     *pendingMapBlock // PE32 +0x0C.
	previous *pendingMapBlock // PE32 +0x10.
}

type NativeDownloader struct {
	archiveFile_7141D4   *os.File
	archivePath_7141E4   string
	nextBlock_5B1518     uint
	writtenBytes_7141DC  uint
	expectedBytes_7141E0 uint
	firstPending_7141E8  *pendingMapBlock
	lastPending_7141EC   *pendingMapBlock
}

// WritePart records an in-order block or queues it until its predecessors arrive.
// A write failure retires the partial archive and returns the filesystem error.
func (d *NativeDownloader) WritePart(blockNumber uint, data []byte) error {
	if len(data) == 0 || !d.DownloadOK() {
		return nil
	}
	var err error
	if blockNumber == d.nextBlock_5B1518 {
		err = d.writeBlock_4AB7F2(data)
	} else {
		d.queueBlock_4AB820(blockNumber, data)
	}
	if err == nil {
		err = d.drainPendingBlocks_4AB88E()
	}
	if err != nil {
		d.CancelAndDelete()
	}
	return err
}

func (d *NativeDownloader) writeBlock_4AB7F2(data []byte) error {
	if _, err := d.archiveFile_7141D4.Write(data); err != nil {
		return err
	}
	d.writtenBytes_7141DC += uint(len(data))
	d.nextBlock_5B1518++
	return nil
}

func (d *NativeDownloader) queueBlock_4AB820(blockNumber uint, data []byte) {
	block := &pendingMapBlock{
		number:   blockNumber,
		data:     bytes.Clone(data),
		previous: d.lastPending_7141EC,
	}
	if d.lastPending_7141EC == nil {
		d.firstPending_7141E8 = block
	} else {
		d.lastPending_7141EC.next = block
	}
	d.lastPending_7141EC = block
}

func (d *NativeDownloader) drainPendingBlocks_4AB88E() error {
	// Revisit earlier entries if a later entry filled a gap in this pass.
	for d.firstPending_7141E8 != nil {
		firstExpected := d.nextBlock_5B1518
		for block := d.firstPending_7141E8; block != nil; block = block.next {
			if block.number != d.nextBlock_5B1518 {
				continue
			}
			if err := d.writeBlock_4AB7F2(block.data); err != nil {
				return err
			}
			if block.previous == nil {
				d.firstPending_7141E8 = block.next
			} else {
				block.previous.next = block.next
			}
			if block.next == nil {
				d.lastPending_7141EC = block.previous
			} else {
				block.next.previous = block.previous
			}
			block.data = nil
		}
		if d.nextBlock_5B1518 == firstExpected {
			break
		}
	}
	return nil
}

func (d *NativeDownloader) CancelAndCleanup() {
	d.CancelAndDelete()
}

func (d *NativeDownloader) CancelAndDelete() {
	d.resetArchive_4AB580(true)
}

// DownloadOK represents the original receiver state at 007141D8.
func (d *NativeDownloader) DownloadOK() bool {
	return d.archiveFile_7141D4 != nil
}

func (d *NativeDownloader) Complete() bool {
	return d.DownloadOK() && d.writtenBytes_7141DC >= d.expectedBytes_7141E0
}

func (d *NativeDownloader) Progress() float64 {
	return float64(d.writtenBytes_7141DC) / float64(d.expectedBytes_7141E0)
}

// ProgressBytes reports the bytes written in order and the expected archive size.
func (d *NativeDownloader) ProgressBytes() (written, total uint) {
	return d.writtenBytes_7141DC, d.expectedBytes_7141E0
}

func (d *NativeDownloader) Reset() {
	d.resetArchive_4AB580(false)
}

// resetArchive_4AB580 closes the file before deleting it on cancellation.
func (d *NativeDownloader) resetArchive_4AB580(removeArchive bool) {
	if d.archiveFile_7141D4 != nil {
		_ = d.archiveFile_7141D4.Close()
		if removeArchive {
			_ = ifs.Remove(d.archivePath_7141E4)
		}
	}
	*d = NativeDownloader{nextBlock_5B1518: 1}
}

func (d *NativeDownloader) Start(path string, size uint) error {
	d.Reset()
	path = ifs.Normalize(path)
	if err := ifs.MkdirAll(filepath.Dir(path)); err != nil {
		return err
	}
	file, err := ifs.Create(path)
	if err != nil {
		return err
	}
	d.archiveFile_7141D4 = file
	d.archivePath_7141E4 = path
	d.expectedBytes_7141E0 = size
	return nil
}
