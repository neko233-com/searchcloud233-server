package lsm

import (
	"bufio"
	"encoding/binary"
	"io"
	"os"
)

type WAL struct {
	f *os.File
	w *bufio.Writer
}

func OpenWAL(path string) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}
	return &WAL{f: f, w: bufio.NewWriter(f)}, nil
}

func (w *WAL) Append(entry []byte) error {
	lenBuf := make([]byte, 4)
	binary.LittleEndian.PutUint32(lenBuf, uint32(len(entry)))
	if _, err := w.w.Write(lenBuf); err != nil {
		return err
	}
	if _, err := w.w.Write(entry); err != nil {
		return err
	}
	return w.w.Flush()
}

func (w *WAL) Replay(fn func(entry []byte)) {
	w.f.Seek(0, io.SeekStart)
	r := bufio.NewReader(w.f)
	lenBuf := make([]byte, 4)
	for {
		if _, err := io.ReadFull(r, lenBuf); err != nil {
			break
		}
		size := binary.LittleEndian.Uint32(lenBuf)
		entry := make([]byte, size)
		if _, err := io.ReadFull(r, entry); err != nil {
			break
		}
		fn(entry)
	}
}

func (w *WAL) Close() error {
	w.w.Flush()
	return w.f.Close()
}
