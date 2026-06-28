package lsm

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
)

const (
	maxLevels      = 7
	compactionThreshold = 4
)

type LSM struct {
	dir      string
	mem      *Memtable
	wal      *WAL
	levels   [][]*SSTable
	memCap   int
	mu       sync.RWMutex
	closed   int32
	compactCh chan struct{}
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
		dir:       dir,
		mem:       NewMemtable(memtableSize),
		wal:       wal,
		memCap:    memtableSize,
		levels:    make([][]*SSTable, maxLevels),
		compactCh: make(chan struct{}, 1),
	}

	go l.compactWorker()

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

	for level := 0; level < maxLevels; level++ {
		for i := len(l.levels[level]) - 1; i >= 0; i-- {
			if val, ok := l.levels[level][i].Get(key); ok {
				return val, true
			}
		}
	}
	return nil, false
}

func (l *LSM) Delete(key []byte) {
	l.Put(key, nil)
}

func (l *LSM) Range(fn func(key, value []byte) bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	l.mem.Range(func(key, value []byte) bool {
		return fn(key, value)
	})

	for level := 0; level < maxLevels; level++ {
		for _, sst := range l.levels[level] {
			sst.scanAll(func(key, value []byte) bool {
				return fn(key, value)
			})
		}
	}
}

func (l *LSM) flush() {
	sstPath := filepath.Join(l.dir, fmt.Sprintf("L0-%d.sst", len(l.levels[0])))
	sst, _ := OpenSSTable(sstPath)

	for _, e := range l.mem.Snapshot() {
		sst.Put(e.key, e.value)
	}
	sst.Flush()
	sst.Close()

	l.levels[0] = append(l.levels[0], sst)
	l.mem = NewMemtable(l.memCap)

	select {
	case l.compactCh <- struct{}{}:
	default:
	}
}

func (l *LSM) compactWorker() {
	for range l.compactCh {
		l.compact()
	}
}

func (l *LSM) compact() {
	l.mu.Lock()
	defer l.mu.Unlock()

	for level := 0; level < maxLevels-1; level++ {
		if len(l.levels[level]) >= compactionThreshold {
			l.compactLevel(level)
		}
	}
}

func (l *LSM) compactLevel(level int) {
	ssts := l.levels[level]
	if len(ssts) < 2 {
		return
	}

	sort.Slice(ssts, func(i, j int) bool {
		return ssts[i].path < ssts[j].path
	})

	merged := make(map[string][]byte)
	for _, sst := range ssts {
		sst.scanAll(func(key, value []byte) bool {
			merged[string(key)] = value
			return true
		})
		sst.Close()
		os.Remove(sst.path)
	}

	newPath := filepath.Join(l.dir, fmt.Sprintf("L%d-%d.sst", level+1, len(l.levels[level+1])))
	newSST, _ := OpenSSTable(newPath)

	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		newSST.Put([]byte(k), merged[k])
	}
	newSST.Flush()
	newSST.Close()

	l.levels[level] = nil
	l.levels[level+1] = append(l.levels[level+1], newSST)
}

func (l *LSM) Close() {
	if atomic.CompareAndSwapInt32(&l.closed, 0, 1) {
		close(l.compactCh)
		l.wal.Close()
		for level := 0; level < maxLevels; level++ {
			for _, sst := range l.levels[level] {
				sst.Close()
			}
		}
	}
}
