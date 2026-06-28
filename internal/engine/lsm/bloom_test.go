package lsm

import "testing"

func TestBloomFilterBasic(t *testing.T) {
	bf := NewBloomFilter(1000, 0.01)

	bf.Add([]byte("hello"))
	bf.Add([]byte("world"))

	if !bf.MayContain([]byte("hello")) {
		t.Fatal("expected may contain hello")
	}
	if !bf.MayContain([]byte("world")) {
		t.Fatal("expected may contain world")
	}
	if bf.MayContain([]byte("missing")) {
		t.Log("false positive (expected occasionally)")
	}
}

func TestBloomFilterFalsePositive(t *testing.T) {
	bf := NewBloomFilter(1000, 0.01)

	for i := 0; i < 100; i++ {
		bf.Add([]byte("key" + string(rune(i))))
	}

	falsePositives := 0
	for i := 100; i < 200; i++ {
		if bf.MayContain([]byte("key" + string(rune(i)))) {
			falsePositives++
		}
	}

	if falsePositives > 10 {
		t.Fatalf("too many false positives: %d/100", falsePositives)
	}
}
