package query

import "testing"

func TestConvertESQuery(t *testing.T) {
	esJSON := []byte(`{
		"query": {
			"match": {
				"title": "wireless headphones"
			}
		}
	}`)

	q, err := ConvertESQuery(esJSON)
	if err != nil {
		t.Fatal(err)
	}
	if q.Type != "match" || q.Field != "title" {
		t.Fatalf("unexpected: %+v", q)
	}
}
