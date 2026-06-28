package lsm

import (
	"bytes"
	"sort"
	"sync"
)

type entry struct {
	key   []byte
	value []byte
}

type Memtable struct {
	mu       sync.RWMutex
	entries  []entry
	capacity int
}

func NewMemtable(capacity int) *Memtable {
	return &Memtable{
		entries:  make([]entry, 0, capacity/64),
		capacity: capacity,
	}
}

func (m *Memtable) Put(key, value []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()

	idx := sort.Search(len(m.entries), func(i int) bool {
		return bytes.Compare(m.entries[i].key, key) >= 0
	})

	if idx < len(m.entries) && bytes.Equal(m.entries[idx].key, key) {
		m.entries[idx].value = value
		return
	}

	m.entries = append(m.entries, entry{})
	copy(m.entries[idx+1:], m.entries[idx:])
	m.entries[idx] = entry{key: key, value: value}
}

func (m *Memtable) Get(key []byte) ([]byte, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	idx := sort.Search(len(m.entries), func(i int) bool {
		return bytes.Compare(m.entries[i].key, key) >= 0
	})

	if idx < len(m.entries) && bytes.Equal(m.entries[idx].key, key) {
		return m.entries[idx].value, true
	}
	return nil, false
}

func (m *Memtable) Size() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	total := 0
	for _, e := range m.entries {
		total += len(e.key) + len(e.value)
	}
	return total
}

func (m *Memtable) IsFull() bool {
	return m.Size() >= m.capacity
}

func (m *Memtable) Snapshot() []entry {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]entry, len(m.entries))
	copy(out, m.entries)
	return out
}

func (m *Memtable) Range(fn func(key, value []byte) bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, e := range m.entries {
		if !fn(e.key, e.value) {
			break
		}
	}
}
