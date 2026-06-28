package lsm

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"sync"
)

type SSTable struct {
	path  string
	f     *os.File
	w     *bufio.Writer
	bloom *BloomFilter
	mu    sync.Mutex
	count int
}

func OpenSSTable(path string) (*SSTable, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}
	return &SSTable{
		path:  path,
		f:     f,
		w:     bufio.NewWriter(f),
		bloom: NewBloomFilter(10000, 0.01),
	}, nil
}

func (s *SSTable) Put(key, value []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.bloom.Add(key)
	s.count++

	keyLen := make([]byte, 4)
	binary.LittleEndian.PutUint32(keyLen, uint32(len(key)))
	s.w.Write(keyLen)
	s.w.Write(key)

	valLen := make([]byte, 4)
	binary.LittleEndian.PutUint32(valLen, uint32(len(value)))
	s.w.Write(valLen)
	s.w.Write(value)
}

func (s *SSTable) Flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.w.Flush()
	s.f.Sync()
}

func (s *SSTable) Get(key []byte) ([]byte, bool) {
	s.f.Seek(0, io.SeekStart)
	r := bufio.NewReader(s.f)

	lenBuf := make([]byte, 4)
	for {
		if _, err := io.ReadFull(r, lenBuf); err != nil {
			break
		}
		keyLen := binary.LittleEndian.Uint32(lenBuf)
		k := make([]byte, keyLen)
		if _, err := io.ReadFull(r, k); err != nil {
			break
		}

		if _, err := io.ReadFull(r, lenBuf); err != nil {
			break
		}
		valLen := binary.LittleEndian.Uint32(lenBuf)
		v := make([]byte, valLen)
		if _, err := io.ReadFull(r, v); err != nil {
			break
		}

		if bytes.Equal(k, key) {
			return v, true
		}
	}
	return nil, false
}

func (s *SSTable) Close() error {
	s.Flush()
	return s.f.Close()
}

func (s *SSTable) scanAll(fn func(key, value []byte) bool) {
	s.f.Seek(0, io.SeekStart)
	r := bufio.NewReader(s.f)

	lenBuf := make([]byte, 4)
	for {
		if _, err := io.ReadFull(r, lenBuf); err != nil {
			break
		}
		keyLen := binary.LittleEndian.Uint32(lenBuf)
		k := make([]byte, keyLen)
		if _, err := io.ReadFull(r, k); err != nil {
			break
		}

		if _, err := io.ReadFull(r, lenBuf); err != nil {
			break
		}
		valLen := binary.LittleEndian.Uint32(lenBuf)
		v := make([]byte, valLen)
		if _, err := io.ReadFull(r, v); err != nil {
			break
		}

		if !fn(k, v) {
			break
		}
	}
}
