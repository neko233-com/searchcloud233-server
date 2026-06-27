package distributed

import "testing"

func TestHashRingBasic(t *testing.T) {
	ring := NewHashRing(256)
	ring.AddNode("node1")
	ring.AddNode("node2")
	ring.AddNode("node3")

	node := ring.GetNode("test-key")
	if node == "" {
		t.Fatal("expected non-empty node")
	}

	nodes := ring.GetNodes("test-key", 2)
	if len(nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d", len(nodes))
	}
}

func TestHashRingRemove(t *testing.T) {
	ring := NewHashRing(256)
	ring.AddNode("node1")
	ring.AddNode("node2")

	ring.RemoveNode("node2")

	nodes := ring.GetNodes("test-key", 3)
	if len(nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(nodes))
	}
}
