package decode

import (
	"math"
	"testing"

	"geohash/internal/encode"
)

func TestDecodeOrigin(t *testing.T) {
	c, bbox, err := Decode("s")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Lat != 22.5 || c.Lng != 22.5 {
		t.Fatalf("expected center (22.5,22.5), got (%v,%v)", c.Lat, c.Lng)
	}
	if bbox.MinLat != 0 || bbox.MaxLat != 45 || bbox.MinLng != 0 || bbox.MaxLng != 45 {
		t.Fatalf("unexpected bbox %+v", bbox)
	}
}

func TestDecodeWiki(t *testing.T) {
	c, _, err := Decode("u4pruydqqvj")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Lat < 57.649 || c.Lat > 57.650 {
		t.Fatalf("latitude out of range: %v", c.Lat)
	}
	if c.Lng < 10.406 || c.Lng > 10.408 {
		t.Fatalf("longitude out of range: %v", c.Lng)
	}
}

func TestDecodeRoundTrip(t *testing.T) {
	for _, c := range []struct{ lat, lng float64 }{
		{40.7128, -74.0060},
		{35.6895, 139.6917},
	} {
		h, err := encode.Encode(c.lat, c.lng, 8)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		center, bbox, err := Decode(h)
		if err != nil {
			t.Fatalf("unexpected decode error: %v", err)
		}
		// decoded center must lie within the decoded cell
		if center.Lat < bbox.MinLat-1e-9 || center.Lat > bbox.MaxLat+1e-9 {
			t.Fatalf("center latitude outside bbox")
		}
		// and within half a cell of the original coordinate
		cellH := bbox.MaxLat - bbox.MinLat
		cellW := bbox.MaxLng - bbox.MinLng
		if math.Abs(center.Lat-c.lat) > cellH/2+1e-9 {
			t.Fatalf("latitude too far: %v vs %v", center.Lat, c.lat)
		}
		if math.Abs(center.Lng-c.lng) > cellW/2+1e-9 {
			t.Fatalf("longitude too far: %v vs %v", center.Lng, c.lng)
		}
	}
}

func TestDecodeInvalidChar(t *testing.T) {
	if _, _, err := Decode("@00"); err == nil {
		t.Fatalf("expected error for invalid character")
	}
}

func TestDecodeEmpty(t *testing.T) {
	if _, _, err := Decode(""); err == nil {
		t.Fatalf("expected error for empty geohash")
	}
}
