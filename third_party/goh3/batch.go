package h3

import (
	"unsafe"

	"github.com/akhenakh/goh3/ch3"
)

// Batch provides a high-performance execution context for processing
// consecutive H3 operations on a single thread, bypassing sync.Pool overhead.
type Batch struct {
	s *h3State
}

func NewBatch() *Batch {
	return &Batch{
		s: getState(),
	}
}

func (b *Batch) LatLngToCell(latLng LatLng, resolution int) Cell {
	b.s.ll.Flat = float64(deg2rad * latLng.Lat)
	b.s.ll.Flng = float64(deg2rad * latLng.Lng)

	ch3.XlatLngToCell(b.s.tls, uintptr(unsafe.Pointer(&b.s.ll)), int32(resolution), uintptr(unsafe.Pointer(&b.s.idx)))

	return Cell(b.s.idx)
}

func (b *Batch) CellToLatLng(c Cell) LatLng {
	ch3.XcellToLatLng(b.s.tls, ch3.TH3Index(c), uintptr(unsafe.Pointer(&b.s.ll)))

	return LatLng{rad2deg * float64(b.s.ll.Flat), rad2deg * float64(b.s.ll.Flng)}
}

// Close returns the batch's state to the pool.
func (b *Batch) Close() {
	if b.s != nil {
		putState(b.s)
		b.s = nil
	}
}
