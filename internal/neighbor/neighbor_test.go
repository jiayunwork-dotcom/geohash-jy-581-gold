package neighbor

import "testing"

func TestMoveEast(t *testing.T) {
	got, err := Move("s", 0, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "t" {
		t.Fatalf("expected east neighbor t, got %q", got)
	}
}

func TestMoveNorth(t *testing.T) {
	got, err := Move("s", 1, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "u" {
		t.Fatalf("expected north neighbor u, got %q", got)
	}
}

func TestNeighbors8(t *testing.T) {
	ns, err := Neighbors("s")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ns) != 8 {
		t.Fatalf("expected 8 neighbors, got %d", len(ns))
	}
	seen := make(map[string]bool)
	for _, n := range ns {
		if len(n) != 1 {
			t.Fatalf("expected precision-1 neighbors, got %q", n)
		}
		if n == "s" {
			t.Fatalf("a neighbor must not equal the cell itself")
		}
		if seen[n] {
			t.Fatalf("duplicate neighbor %q", n)
		}
		seen[n] = true
	}
}

func TestMoveInvalidChar(t *testing.T) {
	if _, err := Move("@", 0, 0); err == nil {
		t.Fatalf("expected error for invalid geohash")
	}
}
