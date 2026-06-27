package query

import "testing"

func TestParseMatch(t *testing.T) {
	q, err := Parse([]byte(`{"match": {"title": "wireless headphones"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if q.Type != "match" || q.Field != "title" || q.Value != "wireless headphones" {
		t.Fatalf("unexpected query: %+v", q)
	}
}

func TestParseTerm(t *testing.T) {
	q, err := Parse([]byte(`{"term": {"status": "active"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if q.Type != "term" || q.Field != "status" || q.Value != "active" {
		t.Fatalf("unexpected query: %+v", q)
	}
}

func TestParseBool(t *testing.T) {
	q, err := Parse([]byte(`{"bool": {"must": [{"term": {"status": "active"}}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if q.Type != "bool" {
		t.Fatalf("expected bool, got %s", q.Type)
	}
	if len(q.Must) != 1 {
		t.Fatalf("expected 1 must, got %d", len(q.Must))
	}
}
