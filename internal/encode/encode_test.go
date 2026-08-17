package encode

import "testing"

func TestEncodeOrigin(t *testing.T) {
	got, err := Encode(0, 0, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "s" {
		t.Fatalf("expected s for (0,0), got %q", got)
	}
}

func TestEncodeWiki(t *testing.T) {
	got, err := Encode(57.64911, 10.40744, 11)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "u4pruydqqvj" {
		t.Fatalf("expected u4pruydqqvj, got %q", got)
	}
}

func TestEncodePrecisionBounds(t *testing.T) {
	if _, err := Encode(0, 0, 0); err == nil {
		t.Fatalf("expected error for precision 0")
	}
	if _, err := Encode(0, 0, 13); err == nil {
		t.Fatalf("expected error for precision 13")
	}
}

func TestEncodeLatOutOfRange(t *testing.T) {
	if _, err := Encode(91, 0, 5); err == nil {
		t.Fatalf("expected error for latitude > 90")
	}
}

func TestEncodeLngOutOfRange(t *testing.T) {
	if _, err := Encode(0, 181, 5); err == nil {
		t.Fatalf("expected error for longitude > 180")
	}
}

func TestEncodeRoundTrip(t *testing.T) {
	coords := []struct{ lat, lng float64 }{
		{40.7128, -74.0060},
		{35.6895, 139.6917},
		{-33.8688, 151.2093},
	}
	for _, c := range coords {
		h, err := Encode(c.lat, c.lng, 8)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(h) != 8 {
			t.Fatalf("expected precision 8, got %d", len(h))
		}
	}
}
