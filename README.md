# geohash

CLI engine that encodes latitude/longitude into a geohash string and decodes
a geohash back to its center point and bounding box, plus grid-neighbor
computation. Uses the standard base32 geohash alphabet
(`0123456789bcdefghjkmnpqrstuvwxyz`). Offline, pure standard library.

## Build

```text
go build ./...
```

## Test

```text
go test ./...
```
