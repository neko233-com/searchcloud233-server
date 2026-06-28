package search

import (
	"encoding/json"
	"fmt"
	"sort"
	"sync"

	"searchcloud233-server/internal/engine/indexer"
)

type Executor struct {
	indexes map[string]*indexer.Index
	mu      sync.RWMutex
}

type SearchRequest struct {
	Index  string          `json:"index"`
	Query  json.RawMessage `json:"query"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
}

type SearchResponse struct {
	Hits  []SearchHit `json:"hits"`
	Total int         `json:"total"`
}

type SearchHit struct {
	ID    string      `json:"id"`
	Score float64     `json:"score"`
	Doc   interface{} `json:"doc"`
}

type QueryNode struct {
	Type  string
	Field string
	Value interface{}
	Must  []*QueryNode
	Should []*QueryNode
}

func NewExecutor() *Executor {
	return &Executor{
		indexes: make(map[string]*indexer.Index),
	}
}

func (e *Executor) RegisterIndex(name string, idx *indexer.Index) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.indexes[name] = idx
}

func (e *Executor) Search(req *SearchRequest) (*SearchResponse, error) {
	e.mu.RLock()
	idx, ok := e.indexes[req.Index]
	e.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("index not found: %s", req.Index)
	}

	query, err := parseQuery(req.Query)
	if err != nil {
		return nil, err
	}

	docIDs := e.executeQuery(idx, query)

	if req.Limit <= 0 {
		req.Limit = 10
	}

	total := len(docIDs)
	start := req.Offset
	if start > total {
		start = total
	}
	end := start + req.Limit
	if end > total {
		end = total
	}

	var hits []SearchHit
	for _, docID := range docIDs[start:end] {
		doc, ok := idx.GetDoc(docID)
		if !ok {
			continue
		}

		var docData interface{}
		json.Unmarshal(doc, &docData)

		hits = append(hits, SearchHit{
			ID:    docID,
			Score: 1.0,
			Doc:   docData,
		})
	}

	return &SearchResponse{
		Hits:  hits,
		Total: total,
	}, nil
}

func (e *Executor) executeQuery(idx *indexer.Index, query *QueryNode) []string {
	switch query.Type {
	case "match":
		value, _ := query.Value.(string)
		return idx.Search(query.Field, value)

	case "term":
		value, _ := query.Value.(string)
		return idx.Search(query.Field, value)

	case "bool":
		var result []string
		if len(query.Must) > 0 {
			result = e.executeQuery(idx, query.Must[0])
			for _, sub := range query.Must[1:] {
				next := e.executeQuery(idx, sub)
				result = intersect(result, next)
			}
		}
		if len(query.Should) > 0 {
			seen := make(map[string]bool)
			for _, id := range result {
				seen[id] = true
			}
			for _, sub := range query.Should {
				for _, id := range e.executeQuery(idx, sub) {
					if !seen[id] {
						result = append(result, id)
						seen[id] = true
					}
				}
			}
		}
		return result
	}

	return nil
}

func parseQuery(data json.RawMessage) (*QueryNode, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	return parseNode(raw), nil
}

func parseNode(raw map[string]interface{}) *QueryNode {
	q := &QueryNode{}

	if m, ok := raw["match"].(map[string]interface{}); ok {
		q.Type = "match"
		for k, v := range m {
			q.Field = k
			q.Value = v
		}
	} else if t, ok := raw["term"].(map[string]interface{}); ok {
		q.Type = "term"
		for k, v := range t {
			q.Field = k
			q.Value = v
		}
	} else if b, ok := raw["bool"].(map[string]interface{}); ok {
		q.Type = "bool"
		if must, ok := b["must"].([]interface{}); ok {
			for _, m := range must {
				if n, ok := m.(map[string]interface{}); ok {
					q.Must = append(q.Must, parseNode(n))
				}
			}
		}
		if should, ok := b["should"].([]interface{}); ok {
			for _, s := range should {
				if n, ok := s.(map[string]interface{}); ok {
					q.Should = append(q.Should, parseNode(n))
				}
			}
		}
	}

	return q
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
	sort.Strings(result)
	return result
}
