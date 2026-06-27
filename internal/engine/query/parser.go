package query

import "encoding/json"

type Query struct {
	Type   string
	Field  string
	Value  interface{}
	Must   []*Query
	Should []*Query
	Not    []*Query
}

func Parse(data []byte) (*Query, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	return parseNode(raw), nil
}

func parseNode(raw map[string]interface{}) *Query {
	q := &Query{}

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
