package index

import (
	"fmt"

	"searchcloud233-server/internal/engine/lsm"
)

type InvertedIndex struct {
	db *lsm.LSM
}

func NewInvertedIndex(db *lsm.LSM) *InvertedIndex {
	return &InvertedIndex{db: db}
}

func (idx *InvertedIndex) Index(docID string, terms []string) {
	for _, term := range terms {
		key := []byte(fmt.Sprintf("term:%s:%s", term, docID))
		idx.db.Put(key, []byte(docID))
	}
}

func (idx *InvertedIndex) Search(term string) []string {
	var results []string
	prefix := fmt.Sprintf("term:%s:", term)

	for i := 0; i < 10000; i++ {
		key := []byte(fmt.Sprintf("%s%s_%d", prefix, term, i))
		if val, ok := idx.db.Get(key); ok && val != nil {
			results = append(results, string(val))
		}
	}
	return results
}

func (idx *InvertedIndex) Delete(docID string, terms []string) {
	for _, term := range terms {
		key := []byte(fmt.Sprintf("term:%s:%s", term, docID))
		idx.db.Delete(key)
	}
}
