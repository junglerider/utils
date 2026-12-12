package geolib

import "testing"

func TestRoundToAccuracyFloatingPointEdges(t *testing.T) {
	for _, tt := range []struct{ value, want float64 }{
		{0.49999999999999994, 0},
		{4503599627370497, 4503599627370497},
	} {
		if got := roundToAccuracy(tt.value, 1); got != tt.want {
			t.Errorf("roundToAccuracy(%v, 1) = %v; want %v", tt.value, got, tt.want)
		}
	}
}
