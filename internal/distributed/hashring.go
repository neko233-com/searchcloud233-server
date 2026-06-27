package distributed

import (
	"crypto/sha256"
	"encoding/binary"
	"sort"
	"sync"
)

type HashRing struct {
	vnodes  int
	ring    []uint32
	nodes   map[uint32]string
	nodeMap map[string]bool
	mu      sync.RWMutex
}

func NewHashRing(vnodes int) *HashRing {
	return &HashRing{
		vnodes:  vnodes,
		ring:    make([]uint32, 0),
		nodes:   make(map[uint32]string),
		nodeMap: make(map[string]bool),
	}
}

func (h *HashRing) hash(key string) uint32 {
	sum := sha256.Sum256([]byte(key))
	return binary.LittleEndian.Uint32(sum[:4])
}

func (h *HashRing) AddNode(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.nodeMap[id] {
		return
	}
	h.nodeMap[id] = true

	for i := 0; i < h.vnodes; i++ {
		key := h.hash(id + string(rune(i)))
		h.ring = append(h.ring, key)
		h.nodes[key] = id
	}
	sort.Slice(h.ring, func(i, j int) bool {
		return h.ring[i] < h.ring[j]
	})
}

func (h *HashRing) RemoveNode(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.nodeMap[id] {
		return
	}
	delete(h.nodeMap, id)

	newRing := make([]uint32, 0)
	for _, k := range h.ring {
		if h.nodes[k] != id {
			newRing = append(newRing, k)
		} else {
			delete(h.nodes, k)
		}
	}
	h.ring = newRing
}

func (h *HashRing) GetNode(key string) string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if len(h.ring) == 0 {
		return ""
	}

	hash := h.hash(key)
	idx := sort.Search(len(h.ring), func(i int) bool {
		return h.ring[i] >= hash
	})
	if idx >= len(h.ring) {
		idx = 0
	}
	return h.nodes[h.ring[idx]]
}

func (h *HashRing) GetNodes(key string, replicas int) []string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if len(h.ring) == 0 {
		return nil
	}

	hash := h.hash(key)
	idx := sort.Search(len(h.ring), func(i int) bool {
		return h.ring[i] >= hash
	})

	var result []string
	seen := make(map[string]bool)
	for i := 0; len(result) < replicas && i < len(h.ring); i++ {
		pos := (idx + i) % len(h.ring)
		node := h.nodes[h.ring[pos]]
		if !seen[node] {
			seen[node] = true
			result = append(result, node)
		}
	}
	return result
}
