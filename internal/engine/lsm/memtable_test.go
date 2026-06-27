package lsm

import "testing"

func TestMemtablePutGet(t *testing.T) {
	mt := NewMemtable(1024)
	mt.Put([]byte("hello"), []byte("world"))
	val, ok := mt.Get([]byte("hello"))
	if !ok || string(val) != "world" {
		t.Fatalf("expected world, got %s", val)
	}
}

func TestMemtableMiss(t *testing.T) {
	mt := NewMemtable(1024)
	_, ok := mt.Get([]byte("missing"))
	if ok {
		t.Fatal("expected miss")
	}
}

func TestMemtableOverwrite(t *testing.T) {
	mt := NewMemtable(1024)
	mt.Put([]byte("key"), []byte("v1"))
	mt.Put([]byte("key"), []byte("v2"))
	val, _ := mt.Get([]byte("key"))
	if string(val) != "v2" {
		t.Fatalf("expected v2, got %s", val)
	}
}
