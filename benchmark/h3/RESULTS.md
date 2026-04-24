# H3 Go Library Benchmark: LatLngToCell at Resolution 9

Comparing three H3 implementations for the `LatLngToCell` operation (lat: 37.7749, lng: -122.4194, resolution: 9).

## Libraries

| Library | Version | Type | Import |
|---------|---------|------|--------|
| [uber/h3-go](https://github.com/uber/h3-go) | v4.4.1 | CGo (official Uber binding) | `github.com/uber/h3-go/v4` |
| [akhenakh/goh3](https://github.com/akhenakh/goh3) | v0.0.0-20260315153541 | Pure Go (C transpiled via ccgo + modernc.org/libc) | `github.com/akhenakh/goh3` |
| [ZipRecruiter/h3-go](https://github.com/ZipRecruiter/h3-go) | v0.5.0 | Pure Go (native reimplementation) | `github.com/ziprecruiter/h3-go/pkg/h3` |

## Environment

- **CPU:** Intel Xeon @ 2.80 GHz
- **OS:** Linux (amd64)
- **Go:** 1.25.0
- **CGO_ENABLED:** 1 (gcc 13.3.0)

## Results

Benchmarks run with `-benchtime=5s -count=3 -benchmem`:

```
BenchmarkUberH3_LatLngToCell-4         6588427    905.2 ns/op    24 B/op    2 allocs/op
BenchmarkUberH3_LatLngToCell-4         6553338    893.4 ns/op    24 B/op    2 allocs/op
BenchmarkUberH3_LatLngToCell-4         6798271    896.9 ns/op    24 B/op    2 allocs/op

BenchmarkGoh3_LatLngToCell-4           6463239    918.9 ns/op     0 B/op    0 allocs/op
BenchmarkGoh3_LatLngToCell-4           6210673    925.5 ns/op     0 B/op    0 allocs/op
BenchmarkGoh3_LatLngToCell-4           6587400    925.6 ns/op     0 B/op    0 allocs/op

BenchmarkZipRecruiter_LatLngToCell-4   9590460    631.2 ns/op     0 B/op    0 allocs/op
BenchmarkZipRecruiter_LatLngToCell-4   9613382    627.4 ns/op     0 B/op    0 allocs/op
BenchmarkZipRecruiter_LatLngToCell-4   9319663    642.6 ns/op     0 B/op    0 allocs/op
```

### Summary Table

| Library | Mean ns/op | Relative | B/op | allocs/op |
|---------|-----------|----------|------|-----------|
| ZipRecruiter/h3-go | **634** | **1.00x (fastest)** | 0 | 0 |
| uber/h3-go (CGo) | 898 | 1.42x slower | 24 | 2 |
| akhenakh/goh3 | 923 | 1.46x slower | 0 | 0 |

## Analysis

**ZipRecruiter wins by a significant margin (~30% faster than CGo).** This is counter-intuitive—CGo typically delegates to the same optimised C library—but the CGo call overhead (thread pinning, cgo prologue/epilogue, two heap allocations for the result) adds up at this operation size.

**goh3 is the slowest** despite being pure Go. It uses `modernc.org/libc` to run transpiled H3 C code without CGo, which carries its own overhead (a sync.Pool-managed TLS state and unsafe pointer wrangling). It does have zero allocations, which gives it an edge in GC pressure over the CGo library.

**uber/h3-go (CGo)** sits between the two pure Go options. Its 2 allocations per call (24 bytes total, likely for the Go error wrapper and result boxing) are a minor cost but observable.

## Recommendation

- **Prefer ZipRecruiter/h3-go** for production use: fastest by ~30%, zero allocations, no CGo required (simpler cross-compilation, no C toolchain dependency).
- **Use uber/h3-go** only if you need the full breadth of the H3 API surface or require guaranteed bit-for-bit parity with the upstream C library.
- **Avoid goh3** for this use case: it offers the worst of both worlds—pure Go complexity without a speed advantage.

## Caveats

- **goh3 requires Go ≥ 1.26.1** per its go.mod. In this benchmark it was compiled with a local `replace` directive pointing to a copy with the minimum version relaxed to 1.24—no language-level 1.26 features were used in its source, so the results are valid.
- Results were measured on a virtualised CPU; absolute nanosecond values will differ on bare metal. The relative ordering is expected to hold.
- Only `LatLngToCell` at resolution 9 was measured. Other operations (cell-to-boundary, grid traversal, etc.) are not covered.

## Reproducing

```bash
go test -run=^$ -bench=. -benchmem -benchtime=5s -count=3 ./benchmark/h3/
```
