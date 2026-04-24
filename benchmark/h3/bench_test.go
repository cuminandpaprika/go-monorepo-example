package h3bench

import (
	"testing"

	uber "github.com/uber/h3-go/v4"
	goh3 "github.com/akhenakh/goh3"
	zrh3 "github.com/ziprecruiter/h3-go/pkg/h3"
)

const (
	testLat = 37.7749
	testLng = -122.4194
	testRes = 9
)

func BenchmarkUberH3_LatLngToCell(b *testing.B) {
	ll := uber.LatLng{Lat: testLat, Lng: testLng}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = uber.LatLngToCell(ll, testRes)
	}
}

func BenchmarkGoh3_LatLngToCell(b *testing.B) {
	ll := goh3.LatLng{Lat: testLat, Lng: testLng}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = goh3.LatLngToCell(ll, testRes)
	}
}

func BenchmarkZipRecruiter_LatLngToCell(b *testing.B) {
	ll := zrh3.NewLatLng(testLat, testLng)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = zrh3.NewCellFromLatLng(ll, testRes)
	}
}
