package lsm

import (
	"os"
	"testing"
)

func TestSSTablePutGet(t *testing.T) {
	f, _ := os.CreateTemp("", "sst-*")
	defer os.Remove(f.Name())
	f.Close()

	sst, err := OpenSSTable(f.Name())
	if err != nil {
		t.Fatal(err)
	}

	sst.Put([]byte("a"), []byte("1"))
	sst.Put([]byte("b"), []byte("2"))
	sst.Put([]byte("c"), []byte("3"))
	sst.Flush()
	sst.Close()

	sst2, _ := OpenSSTable(f.Name())
	val, ok := sst2.Get([]byte("b"))
	if !ok || string(val) != "2" {
		t.Fatalf("expected 2, got %s", val)
	}
	sst2.Close()
}
