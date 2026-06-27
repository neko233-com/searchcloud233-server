package columnar

import (
	"os"
	"testing"

	"searchcloud233-server/internal/engine/lsm"
)

func TestColumnarStore(t *testing.T) {
	dir, _ := os.MkdirTemp("", "col-test-*")
	defer os.RemoveAll(dir)

	db, _ := lsm.OpenLSM(dir, 1024*1024)
	defer db.Close()

	store := NewColumnarStore(db)

	store.WriteRow(map[string]interface{}{"price": 100.0, "category": "electronics"})
	store.WriteRow(map[string]interface{}{"price": 200.0, "category": "clothing"})

	avg := store.Aggregate("price", "avg")
	if avg != 150.0 {
		t.Fatalf("expected 150, got %f", avg)
	}

	sum := store.Aggregate("price", "sum")
	if sum != 300.0 {
		t.Fatalf("expected 300, got %f", sum)
	}
}
