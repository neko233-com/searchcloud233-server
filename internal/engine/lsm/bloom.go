package lsm

import (
	"hash/fnv"
)

type BloomFilter struct {
	bits []uint64
	size uint64
	hash uint64
}

func NewBloomFilter(expectedItems int, fpRate float64) *BloomFilter {
	bits := optimalBits(expectedItems, fpRate)
	return &BloomFilter{
		bits: make([]uint64, (bits+63)/64),
		size: bits,
		hash: uint64(optimalHashes(bits, expectedItems)),
	}
}

func optimalBits(n int, p float64) uint64 {
	m := uint64(-float64(n) * ln(p) / (ln(2) * ln(2)))
	return m
}

func optimalHashes(m uint64, n int) uint64 {
	k := uint64(float64(m) / float64(n) * ln(2))
	if k == 0 {
		k = 1
	}
	return k
}

func ln(x float64) float64 {
	if x <= 0 {
		return 0
	}
	// Simple natural log approximation
	y := (x - 1) / (x + 1)
	sum := y
	for i := 1; i < 20; i++ {
		y *= (x - 1) * (x - 1) / ((x + 1) * (x + 1))
		sum += y / float64(2*i+1)
	}
	return 2 * sum
}

func (bf *BloomFilter) Add(data []byte) {
	for i := uint64(0); i < bf.hash; i++ {
		idx := bf.hashIndex(data, i)
		bf.bits[idx/64] |= 1 << (idx % 64)
	}
}

func (bf *BloomFilter) MayContain(data []byte) bool {
	for i := uint64(0); i < bf.hash; i++ {
		idx := bf.hashIndex(data, i)
		if bf.bits[idx/64]&(1<<(idx%64)) == 0 {
			return false
		}
	}
	return true
}

func (bf *BloomFilter) hashIndex(data []byte, seed uint64) uint64 {
	h := fnv.New32a()
	h.Write(data)
	h.Write([]byte{byte(seed), byte(seed >> 8), byte(seed >> 16), byte(seed >> 24)})
	return uint64(h.Sum32()) % bf.size
}
