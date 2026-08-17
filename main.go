package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"geohash/internal/decode"
	"geohash/internal/encode"
	"geohash/internal/neighbor"
)

func usage() {
	fmt.Fprintln(os.Stderr, "usage: geohash <command> [args]")
	fmt.Fprintln(os.Stderr, "commands:")
	fmt.Fprintln(os.Stderr, "  encode <LAT> <LNG> [prec]     geohash string (prec 1-12, default 8)")
	fmt.Fprintln(os.Stderr, "  decode <HASH>                 center and bounding box")
	fmt.Fprintln(os.Stderr, "  neighbor <HASH> <DIR>         N|NE|E|SE|S|SW|W|NW (or 'all')")
}

func reorderArgs(args []string) []string {
	var flags, pos []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
		} else {
			pos = append(pos, a)
		}
	}
	return append(flags, pos...)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	cmd := args[0]
	rest := reorderArgs(args[1:])
	var err error
	switch cmd {
	case "encode":
		err = cmdEncode(rest)
	case "decode":
		err = cmdDecode(rest)
	case "neighbor":
		err = cmdNeighbor(rest)
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func cmdEncode(rest []string) error {
	if len(rest) < 2 {
		return fmt.Errorf("usage: geohash encode <LAT> <LNG> [prec]")
	}
	lat, err := strconv.ParseFloat(rest[0], 64)
	if err != nil {
		return fmt.Errorf("invalid latitude %q: %v", rest[0], err)
	}
	lng, err := strconv.ParseFloat(rest[1], 64)
	if err != nil {
		return fmt.Errorf("invalid longitude %q: %v", rest[1], err)
	}
	prec := 8
	if len(rest) >= 3 {
		prec, err = strconv.Atoi(rest[2])
		if err != nil {
			return fmt.Errorf("invalid precision %q: %v", rest[2], err)
		}
	}
	h, err := encode.Encode(lat, lng, prec)
	if err != nil {
		return err
	}
	fmt.Println(h)
	return nil
}

func cmdDecode(rest []string) error {
	if len(rest) != 1 {
		return fmt.Errorf("usage: geohash decode <HASH>")
	}
	c, bbox, err := decode.Decode(rest[0])
	if err != nil {
		return err
	}
	fmt.Printf("center: %.6f, %.6f\n", c.Lat, c.Lng)
	fmt.Printf("bbox:   lat[%.6f, %.6f] lng[%.6f, %.6f]\n",
		bbox.MinLat, bbox.MaxLat, bbox.MinLng, bbox.MaxLng)
	return nil
}

func cmdNeighbor(rest []string) error {
	if len(rest) != 2 {
		return fmt.Errorf("usage: geohash neighbor <HASH> <DIR|all>")
	}
	hash := rest[0]
	dir := strings.ToUpper(rest[1])
	if dir == "ALL" {
		ns, err := neighbor.Neighbors(hash)
		if err != nil {
			return err
		}
		dirs := []string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}
		for i, n := range ns {
			fmt.Printf("%s\t%s\n", dirs[i], n)
		}
		return nil
	}
	dLat, dLng, ok := dirOffset(dir)
	if !ok {
		return fmt.Errorf("unknown direction %q (use N|NE|E|SE|S|SW|W|NW|all)", dir)
	}
	n, err := neighbor.Move(hash, dLat, dLng)
	if err != nil {
		return err
	}
	fmt.Println(n)
	return nil
}

func dirOffset(dir string) (int, int, bool) {
	switch dir {
	case "N":
		return 1, 0, true
	case "NE":
		return 1, 1, true
	case "E":
		return 0, 1, true
	case "SE":
		return -1, 1, true
	case "S":
		return -1, 0, true
	case "SW":
		return -1, -1, true
	case "W":
		return 0, -1, true
	case "NW":
		return 1, -1, true
	default:
		return 0, 0, false
	}
}
