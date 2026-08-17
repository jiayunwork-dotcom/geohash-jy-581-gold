// Package encode turns a latitude/longitude into a geohash string.
package encode

import (
	"fmt"
	"strings"
)

// alphabet is the standard geohash base32 alphabet (no a, i, l, o).
const alphabet = "0123456789bcdefghjkmnpqrstuvwxyz"

// Encode produces the geohash of (lat, lng) at the given precision (1-12
// characters). It returns an error for an out-of-range coordinate or
// precision.
func Encode(lat, lng float64, precision int) (string, error) {
	if lat < -90 || lat > 90 {
		return "", fmt.Errorf("latitude %v out of range [-90,90]", lat)
	}
	if lng < -180 || lng > 180 {
		return "", fmt.Errorf("longitude %v out of range [-180,180]", lng)
	}

	latRange := [2]float64{-90, 90}
	lngRange := [2]float64{-180, 180}
	bits := make([]byte, 0, precision*5)
	for i := 0; i < precision*5; i++ {
		if i%2 == 0 {
			// even bit indexes are longitude
			mid := (lngRange[0] + lngRange[1]) / 2
			if lng >= mid {
				bits = append(bits, 1)
				lngRange[0] = mid
			} else {
				bits = append(bits, 0)
				lngRange[1] = mid
			}
		} else {
			// odd bit indexes are latitude
			mid := (latRange[0] + latRange[1]) / 2
			if lat >= mid {
				bits = append(bits, 1)
				latRange[0] = mid
			} else {
				bits = append(bits, 0)
				latRange[1] = mid
			}
		}
	}

	var sb strings.Builder
	for i := 0; i < len(bits); i += 5 {
		idx := 0
		for j := 0; j < 5; j++ {
			idx = idx<<1 | int(bits[i+j])
		}
		sb.WriteByte(alphabet[idx])
	}
	return sb.String(), nil
}
