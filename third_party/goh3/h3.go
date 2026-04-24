//go:generate go run ./generator/generator.go
package h3

import (
	"math"
	"strconv"
	"sync"
	"unsafe"

	"github.com/akhenakh/goh3/ch3"
	"modernc.org/libc"
)

const (
	numCellEdges = 6
	numEdgeCells = 2

	// MaxCellBndryVerts is the maximum number of vertices that can be used
	// to represent the shape of a cell.
	MaxCellBndryVerts = ch3.DMAX_CELL_BNDRY_VERTS
)

var (
	deg2rad = math.Pi / 180.0
	rad2deg = 180.0 / math.Pi
)

// h3State acts as a heap-allocated scratchpad for C-interop variables.
// Because it is allocated on the heap (via sync.Pool), the Go GC will
// not move these variables in memory, making uintptr conversions perfectly safe.
type h3State struct {
	tls      *libc.TLS
	ll       ch3.TLatLng
	idx      ch3.TH3Index
	bnd      ch3.TCellBoundary
	int32Val int32
	int64Val int64
}

var statePool = sync.Pool{
	New: func() any {
		return &h3State{
			tls: libc.NewTLS(),
		}
	},
}

func getState() *h3State {
	return statePool.Get().(*h3State)
}

func putState(s *h3State) {
	statePool.Put(s)
}

type DirectedEdge int64

type H3Index ch3.TH3Index

// Cell is an Index that identifies a single hexagon cell at a resolution.
type Cell uint64

// CellBoundary is a slice of LatLng.
type CellBoundary []LatLng

// GeoLoop is a slice of LatLng points that make up a loop.
type GeoLoop []LatLng

// LatLng is a struct for geographic coordinates in degrees.
type LatLng struct {
	Lat, Lng float64
}

func NewLatLng(lat, lng float64) LatLng {
	return LatLng{lat, lng}
}

// LatLngToCell returns the Cell at resolution for a geographic coordinate.
func LatLngToCell(latLng LatLng, resolution int) Cell {
	s := getState()
	defer putState(s)

	s.ll.Flat = float64(deg2rad * latLng.Lat)
	s.ll.Flng = float64(deg2rad * latLng.Lng)

	ch3.XlatLngToCell(s.tls, uintptr(unsafe.Pointer(&s.ll)), int32(resolution), uintptr(unsafe.Pointer(&s.idx)))

	return Cell(s.idx)
}

func (c Cell) Resolution() int {
	s := getState()
	defer putState(s)

	return int(ch3.XgetResolution(s.tls, ch3.TH3Index(c)))
}

// CellToLatLng returns the geographic centerpoint of a Cell.
func CellToLatLng(c Cell) LatLng {
	s := getState()
	defer putState(s)

	ch3.XcellToLatLng(s.tls, ch3.TH3Index(c), uintptr(unsafe.Pointer(&s.ll)))

	return LatLng{rad2deg * float64(s.ll.Flat), rad2deg * float64(s.ll.Flng)}
}

// LatLng returns the Cell at resolution for a geographic coordinate.
func (c Cell) LatLng() LatLng {
	return CellToLatLng(c)
}

func (c Cell) String() string {
	return strconv.FormatUint(uint64(c), 16)
}

// IsValid returns if a Cell is a valid cell (hexagon or pentagon).
func (c Cell) IsValid() bool {
	s := getState()
	defer putState(s)

	return c != 0 && ch3.XisValidCell(s.tls, uint64(c)) == 1
}

// Parent returns the parent or grandparent Cell of this Cell.
func (c Cell) Parent(resolution int) Cell {
	s := getState()
	defer putState(s)

	ch3.XcellToParent(s.tls, uint64(c), int32(resolution), uintptr(unsafe.Pointer(&s.idx)))

	return Cell(s.idx)
}

// ImmediateParent returns the parent Cell of this Cell.
func (c Cell) ImmediateParent() Cell {
	return c.Parent(c.Resolution() - 1)
}

// Children returns the children or grandchildren cells of this Cell.
func (c Cell) Children(resolution int) []Cell {
	s := getState()
	defer putState(s)

	ch3.XcellToChildrenSize(s.tls, uint64(c), int32(resolution), uintptr(unsafe.Pointer(&s.int64Val)))

	outsz := s.int64Val
	out := make([]H3Index, outsz)

	ch3.XcellToChildren(s.tls, uint64(c), int32(resolution), uintptr(unsafe.Pointer(&out[0])))

	return cellsFromC(out, false, false)
}

func cellsFromC(chs []H3Index, prune, refit bool) []Cell {
	out := make([]Cell, 0, len(chs))
	for i := range chs {
		if prune && chs[i] <= 0 {
			continue
		}
		out = append(out, Cell(chs[i]))
	}
	if refit {
		for i := len(out) - 1; i >= 0; i-- {
			if out[i] == 0 {
				out = out[:i]
			}
		}
	}
	return out
}

func edgesFromC(chs []H3Index) []DirectedEdge {
	out := make([]DirectedEdge, 0, len(chs))
	for i := range chs {
		if chs[i] <= 0 {
			continue
		}
		out = append(out, DirectedEdge(chs[i]))
	}
	return out
}

func cellBndryFromC(cb *ch3.TCellBoundary) CellBoundary {
	g := make(CellBoundary, 0, MaxCellBndryVerts)
	for i := int32(0); i < cb.FnumVerts; i++ {
		g = append(g, latLngFromC(cb.Fverts[i]))
	}
	return g
}

func latLngFromC(cg ch3.TLatLng) LatLng {
	g := LatLng{}
	g.Lat = rad2deg * float64(cg.Flat)
	g.Lng = rad2deg * float64(cg.Flng)
	return g
}

// ImmediateChildren returns the children of this Cell.
func (c Cell) ImmediateChildren() []Cell {
	return c.Children(c.Resolution() + 1)
}

// IsPentagon returns true if this is a pentagon.
func (c Cell) IsPentagon() bool {
	s := getState()
	defer putState(s)

	return ch3.XisPentagon(s.tls, uint64(c)) == 1
}

// IsNeighbor returns true if this Cell is a neighbor of the other Cell.
func (c Cell) IsNeighbor(other Cell) bool {
	s := getState()
	defer putState(s)

	s.int32Val = 0
	ch3.XareNeighborCells(s.tls, uint64(c), uint64(other), uintptr(unsafe.Pointer(&s.int32Val)))
	return s.int32Val == 1
}

// DirectedEdge returns a DirectedEdge from this Cell to other.
func (c Cell) DirectedEdge(other Cell) DirectedEdge {
	s := getState()
	defer putState(s)

	ch3.XcellsToDirectedEdge(s.tls, uint64(c), uint64(other), uintptr(unsafe.Pointer(&s.idx)))
	return DirectedEdge(s.idx)
}

// DirectedEdges returns 6 directed edges with c as the origin.
func (c Cell) DirectedEdges() []DirectedEdge {
	s := getState()
	defer putState(s)

	out := make([]H3Index, numCellEdges)
	ch3.XoriginToDirectedEdges(s.tls, uint64(c), uintptr(unsafe.Pointer(&out[0])))
	return edgesFromC(out)
}

// ChildPosToCell returns the child cell at a given position within an ordered list.
func (c Cell) ChildPosToCell(pos, res int) Cell {
	s := getState()
	defer putState(s)

	ch3.XchildPosToCell(s.tls, int64(pos), uint64(c), int32(res), uintptr(unsafe.Pointer(&s.idx)))
	return Cell(s.idx)
}

// ChildPos returns the position of the cell within an ordered list of all children.
func (c Cell) ChildPos(res int) int {
	s := getState()
	defer putState(s)

	ch3.XcellToChildPos(s.tls, uint64(c), int32(res), uintptr(unsafe.Pointer(&s.int64Val)))
	return int(s.int64Val)
}

func (e DirectedEdge) IsValid() bool {
	s := getState()
	defer putState(s)

	return ch3.XisValidDirectedEdge(s.tls, uint64(e)) == 1
}

// Origin returns the origin cell of this directed edge.
func (e DirectedEdge) Origin() Cell {
	s := getState()
	defer putState(s)

	ch3.XgetDirectedEdgeOrigin(s.tls, uint64(e), uintptr(unsafe.Pointer(&s.idx)))
	return Cell(s.idx)
}

// Destination returns the destination cell of this directed edge.
func (e DirectedEdge) Destination() Cell {
	s := getState()
	defer putState(s)

	ch3.XgetDirectedEdgeDestination(s.tls, uint64(e), uintptr(unsafe.Pointer(&s.idx)))
	return Cell(s.idx)
}

// Cells returns the origin and destination cells in that order.
func (e DirectedEdge) Cells() []Cell {
	s := getState()
	defer putState(s)

	out := make([]H3Index, numEdgeCells)
	ch3.XdirectedEdgeToCells(s.tls, uint64(e), uintptr(unsafe.Pointer(&out[0])))
	return cellsFromC(out, false, false)
}

// Boundary provides the coordinates of the boundary of the directed edge.
func (e DirectedEdge) Boundary() CellBoundary {
	s := getState()
	defer putState(s)

	ch3.XdirectedEdgeToBoundary(s.tls, uint64(e), uintptr(unsafe.Pointer(&s.bnd)))
	return cellBndryFromC(&s.bnd)
}
