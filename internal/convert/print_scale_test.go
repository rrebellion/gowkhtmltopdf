package convert

import "testing"

func TestPrintLayoutZoom(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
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
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := printLayoutZoom(testCase.zoom, testCase.shrink); got != testCase.want {
				t.Fatalf("printLayoutZoom(%g, %t) = %g, want %g",
					testCase.zoom, testCase.shrink, got, testCase.want)
			}
		})
	}
}
