// Package decode turns a geohash string back into a center point and
// bounding box.
package decode

import (
	"fmt"
	"strings"
)

// alphabet is the standard geohash base32 alphabet.
const alphabet = "0123456789bcdefghjkmnpqrstuvwxyz"

// LatLng is a geographic coordinate.
type LatLng struct {
	Lat float64
	Lng float64
}

// BBox is the bounding box of a geohash cell.
type BBox struct {
	MinLat, MinLng float64
	MaxLat, MaxLng float64
}

func toLower(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 32
	}
	return c
}

// Decode returns the center point and bounding box of a geohash. It returns
// an error for an empty string or any character outside the geohash alphabet.
func Decode(hash string) (LatLng, BBox, error) {
	if hash == "" {
		return LatLng{}, BBox{}, fmt.Errorf("empty geohash")
	}
	latRange := [2]float64{-90, 90}
	lngRange := [2]float64{-180, 180}
	for i := 0; i < len(hash); i++ {
		idx := strings.IndexByte(alphabet, toLower(hash[i]))
		if idx < 0 {
			return LatLng{}, BBox{}, fmt.Errorf("invalid geohash character %q", hash[i])
		}
		for b := 4; b >= 0; b-- {
			bit := (idx >> b) & 1
			even := (i*5 + (4 - b)) % 2 == 0
			if even {
				mid := (lngRange[0] + lngRange[1]) / 2
				if bit == 1 {
					lngRange[0] = mid
				} else {
					lngRange[1] = mid
				}
			} else {
				mid := (latRange[0] + latRange[1]) / 2
				if bit == 1 {
					latRange[0] = mid
				} else {
					latRange[1] = mid
				}
			}
		}
	}
	center := LatLng{
		Lat: (latRange[0] + latRange[1]) / 2,
		Lng: (lngRange[0] + lngRange[1]) / 2,
	}
	bbox := BBox{
		MinLat: latRange[0], MinLng: lngRange[0],
		MaxLat: latRange[1], MaxLng: lngRange[1],
	}
	return center, bbox, nil
}
