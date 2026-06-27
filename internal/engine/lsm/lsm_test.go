package lsm

import (
	"os"
	"testing"
)

func TestLSMPutGet(t *testing.T) {
	dir, _ := os.MkdirTemp("", "lsm-test-*")
	defer os.RemoveAll(dir)

	db, err := OpenLSM(dir, 1024)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	db.Put([]byte("key1"), []byte("val1"))
	db.Put([]byte("key2"), []byte("val2"))

	val, ok := db.Get([]byte("key1"))
	if !ok || string(val) != "val1" {
		t.Fatalf("expected val1, got %s", val)
	}
}

func TestLSMFlush(t *testing.T) {
	dir, _ := os.MkdirTemp("", "lsm-test-*")
	defer os.RemoveAll(dir)

	db, _ := OpenLSM(dir, 100)
	defer db.Close()

	for i := 0; i < 10; i++ {
		db.Put([]byte("key"), []byte("val"))
	}

	val, ok := db.Get([]byte("key"))
	if !ok || string(val) != "val" {
		t.Fatal("expected val after flush")
	}
}
