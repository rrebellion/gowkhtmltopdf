package convert

import "testing"

func TestPrintLayoutZoom(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		zoom   float64
		shrink bool
		want   float64
	}{
		{"default", 0, true, 0.8},
		{"unit", 1, true, 0.8},
		{"user-zoom", 1.5, true, 1.2},
		{"disabled", 1.5, false, 1.5},
		{"disabled-default", 0, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := printLayoutZoom(tc.zoom, tc.shrink); got != tc.want {
				t.Fatalf("printLayoutZoom(%g, %t) = %g, want %g", tc.zoom, tc.shrink, got, tc.want)
			}
		})
	}
}
