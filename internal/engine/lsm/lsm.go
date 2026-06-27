package lsm

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
)

type LSM struct {
	dir      string
	mem      *Memtable
	wal      *WAL
	sstables []*SSTable
	memCap   int
	mu       sync.RWMutex
	closed   int32
}

func OpenLSM(dir string, memtableSize int) (*LSM, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	walPath := filepath.Join(dir, "wal")
	wal, err := OpenWAL(walPath)
	if err != nil {
		return nil, err
	}

	l := &LSM{
		dir:    dir,
		mem:    NewMemtable(memtableSize),
		wal:    wal,
		memCap: memtableSize,
	}

	return l, nil
}

func (l *LSM) Put(key, value []byte) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.wal.Append(key)
	l.wal.Append(value)
	l.mem.Put(key, value)

	if l.mem.IsFull() {
		l.flush()
	}
}

func (l *LSM) Get(key []byte) ([]byte, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if val, ok := l.mem.Get(key); ok {
		return val, true
	}

	for i := len(l.sstables) - 1; i >= 0; i-- {
		if val, ok := l.sstables[i].Get(key); ok {
			return val, true
		}
	}
	return nil, false
}

func (l *LSM) Delete(key []byte) {
	l.Put(key, nil)
}

func (l *LSM) flush() {
	sstPath := filepath.Join(l.dir, fmt.Sprintf("sst-%d.sst", len(l.sstables)))
	sst, _ := OpenSSTable(sstPath)

	for _, e := range l.mem.Snapshot() {
		sst.Put(e.key, e.value)
	}
	sst.Flush()
	sst.Close()

	l.sstables = append(l.sstables, sst)
	l.mem = NewMemtable(l.memCap)
}

func (l *LSM) Close() {
	if atomic.CompareAndSwapInt32(&l.closed, 0, 1) {
		l.wal.Close()
		for _, sst := range l.sstables {
			sst.Close()
		}
	}
}
