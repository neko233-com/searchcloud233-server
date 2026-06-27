package lsm

import (
	"os"
	"testing"
)

func TestWALAppendReplay(t *testing.T) {
	f, _ := os.CreateTemp("", "wal-test-*")
	defer os.Remove(f.Name())
	f.Close()

	wal, err := OpenWAL(f.Name())
	if err != nil {
		t.Fatal(err)
	}

	wal.Append([]byte("entry1"))
	wal.Append([]byte("entry2"))
	wal.Close()

	wal2, _ := OpenWAL(f.Name())
	var entries [][]byte
	wal2.Replay(func(e []byte) {
		entries = append(entries, e)
	})
	wal2.Close()

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if string(entries[0]) != "entry1" {
		t.Fatalf("expected entry1, got %s", entries[0])
	}
}
