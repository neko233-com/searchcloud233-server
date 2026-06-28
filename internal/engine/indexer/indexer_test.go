package indexer

import (
	"os"
	"testing"

	"searchcloud233-server/internal/engine/lsm"
)

func TestIndexDocAndSearch(t *testing.T) {
	dir, _ := os.MkdirTemp("", "indexer-test-*")
	defer os.RemoveAll(dir)

	db, _ := lsm.OpenLSM(dir, 1024*1024)
	defer db.Close()

	idx := NewIndex("test", db)

	doc1 := []byte(`{"title": "wireless headphones", "category": "electronics"}`)
	doc2 := []byte(`{"title": "wired headphones", "category": "electronics"}`)
	doc3 := []byte(`{"title": "wireless earbuds", "category": "electronics"}`)

	idx.IndexDoc("doc1", doc1)
	idx.IndexDoc("doc2", doc2)
	idx.IndexDoc("doc3", doc3)

	results := idx.Search("title", "wireless")
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	got, ok := idx.GetDoc("doc1")
	if !ok || len(got) == 0 {
		t.Fatal("expected to get doc1")
	}
}

func TestTokenize(t *testing.T) {
	terms := tokenize("Hello, World! This is a test.")
	if len(terms) != 6 {
		t.Fatalf("expected 6 terms, got %d: %v", len(terms), terms)
	}
}
