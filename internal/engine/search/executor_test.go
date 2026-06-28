package search

import (
	"os"
	"testing"

	"searchcloud233-server/internal/engine/indexer"
	"searchcloud233-server/internal/engine/lsm"
)

func TestSearchExecutor(t *testing.T) {
	dir, _ := os.MkdirTemp("", "search-test-*")
	defer os.RemoveAll(dir)

	db, _ := lsm.OpenLSM(dir, 1024*1024)
	defer db.Close()

	idx := indexer.NewIndex("products", db)
	executor := NewExecutor()
	executor.RegisterIndex("products", idx)

	idx.IndexDoc("p1", []byte(`{"title": "wireless headphones", "price": 99.99}`))
	idx.IndexDoc("p2", []byte(`{"title": "wired headphones", "price": 49.99}`))
	idx.IndexDoc("p3", []byte(`{"title": "wireless earbuds", "price": 79.99}`))

	query := []byte(`{"match": {"title": "wireless"}}`)
	resp, err := executor.Search(&SearchRequest{
		Index: "products",
		Query: query,
		Limit: 10,
	})

	if err != nil {
		t.Fatal(err)
	}

	if resp.Total != 2 {
		t.Fatalf("expected 2 results, got %d", resp.Total)
	}

	if len(resp.Hits) != 2 {
		t.Fatalf("expected 2 hits, got %d", len(resp.Hits))
	}
}

func TestSearchBoolQuery(t *testing.T) {
	dir, _ := os.MkdirTemp("", "search-test-*")
	defer os.RemoveAll(dir)

	db, _ := lsm.OpenLSM(dir, 1024*1024)
	defer db.Close()

	idx := indexer.NewIndex("products", db)
	executor := NewExecutor()
	executor.RegisterIndex("products", idx)

	idx.IndexDoc("p1", []byte(`{"title": "wireless headphones", "status": "active"}`))
	idx.IndexDoc("p2", []byte(`{"title": "wired headphones", "status": "active"}`))
	idx.IndexDoc("p3", []byte(`{"title": "wireless earbuds", "status": "inactive"}`))

	query := []byte(`{"bool": {"must": [{"match": {"title": "wireless"}}]}}`)
	resp, err := executor.Search(&SearchRequest{
		Index: "products",
		Query: query,
		Limit: 10,
	})

	if err != nil {
		t.Fatal(err)
	}

	if resp.Total != 2 {
		t.Fatalf("expected 2 results, got %d", resp.Total)
	}
}
