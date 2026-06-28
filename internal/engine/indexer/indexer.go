package indexer

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"searchcloud233-server/internal/engine/lsm"
)

type Index struct {
	name    string
	db      *lsm.LSM
 inverted *InvertedIndex
	mu      sync.RWMutex
}

type InvertedIndex struct {
	db *lsm.LSM
}

func NewInvertedIndex(db *lsm.LSM) *InvertedIndex {
	return &InvertedIndex{db: db}
}

func (idx *InvertedIndex) Index(docID string, field string, terms []string) {
	for _, term := range terms {
		key := []byte(fmt.Sprintf("idx:%s:%s:%s", field, term, docID))
		idx.db.Put(key, []byte(docID))
	}
}

func (idx *InvertedIndex) Search(field string, term string) []string {
	var results []string
	prefix := []byte(fmt.Sprintf("idx:%s:%s:", field, term))

	idx.db.Range(func(key, value []byte) bool {
		if len(key) > len(prefix) && string(key[:len(prefix)]) == string(prefix) {
			docID := string(key[len(prefix):])
			results = append(results, docID)
		}
		return true
	})
	return results
}

func NewIndex(name string, db *lsm.LSM) *Index {
	return &Index{
		name:     name,
		db:       db,
		inverted: NewInvertedIndex(db),
	}
}

func (idx *Index) IndexDoc(docID string, doc []byte) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	key := []byte(fmt.Sprintf("doc:%s", docID))
	idx.db.Put(key, doc)

	var data map[string]interface{}
	if err := json.Unmarshal(doc, &data); err != nil {
		return err
	}

	for field, val := range data {
		if str, ok := val.(string); ok {
			terms := tokenize(str)
			idx.inverted.Index(docID, field, terms)
		}
	}

	return nil
}

func (idx *Index) GetDoc(docID string) ([]byte, bool) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	key := []byte(fmt.Sprintf("doc:%s", docID))
	val, ok := idx.db.Get(key)
	return val, ok
}

func (idx *Index) DeleteDoc(docID string) {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	key := []byte(fmt.Sprintf("doc:%s", docID))
	idx.db.Delete(key)
}

func (idx *Index) Search(field string, query string) []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	terms := tokenize(query)
	if len(terms) == 0 {
		return nil
	}

	results := idx.inverted.Search(field, terms[0])
	for _, term := range terms[1:] {
		next := idx.inverted.Search(field, term)
		results = intersect(results, next)
	}
	return results
}

func tokenize(s string) []string {
	s = strings.ToLower(s)
	words := strings.Fields(s)
	var result []string
	for _, w := range words {
		w = strings.Trim(w, ".,!?;:\"'")
		if len(w) > 0 {
			result = append(result, w)
		}
	}
	return result
}

func intersect(a, b []string) []string {
	set := make(map[string]bool)
	for _, s := range b {
		set[s] = true
	}
	var result []string
	for _, s := range a {
		if set[s] {
			result = append(result, s)
		}
	}
	return result
}
