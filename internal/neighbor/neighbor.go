// Package neighbor computes adjacent geohash cells in the grid.
package neighbor

import (
	"geohash/internal/decode"
	"geohash/internal/encode"
)

// Move returns the neighbor of hash shifted by dLat cells vertically and
// dLng cells horizontally (each +1 / -1), keeping the same precision.
func Move(hash string, dLat, dLng int) (string, error) {
	center, bbox, err := decode.Decode(hash)
	if err != nil {
		return "", err
	}
	latStep := bbox.MaxLat - bbox.MinLat
	lngStep := bbox.MaxLng - bbox.MinLng
	newLat := center.Lat + float64(dLat)*latStep
	newLng := center.Lng + float64(dLng)*lngStep
	return encode.Encode(newLat, newLng, len(hash))
}

// Neighbors returns the eight surrounding cells (N, NE, E, SE, S, SW, W, NW)
// of hash, in that order.
func Neighbors(hash string) ([]string, error) {
	offsets := []struct{ dLat, dLng int }{
		{1, 0}, {1, 1}, {0, 1}, {-1, 1},
		{-1, 0}, {-1, -1}, {0, -1}, {1, -1},
	}
	out := make([]string, 0, 8)
	for _, o := range offsets {
		n, err := Move(hash, o.dLat, o.dLng)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}
