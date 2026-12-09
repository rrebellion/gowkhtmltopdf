package layout

import "testing"

func TestFullWidthSealCoverage(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name string
		ops  []Op
		want bool
	}{
		{
			name: "single line",
			ops:  []Op{{Kind: OpLine, X: 0, Y: 100, W: 500}},
			want: true,
		},
		{
			name: "adjacent cell edges",
			ops: []Op{
				{Kind: OpLine, X: 200, Y: 100, W: 300},
				{Kind: OpLine, X: 0, Y: 100, W: 200},
			},
			want: true,
		},
		{
			name: "batched grid",
			ops: []Op{{Kind: OpGridRun, Grid: &GridRun{Segs: []GridSeg{
				{X: 0, Y: 100, W: 200},
				{X: 200, Y: 100, W: 300},
			}}}},
			want: true,
		},
		{
			name: "gap",
			ops: []Op{
				{Kind: OpLine, X: 0, Y: 100, W: 200},
				{Kind: OpLine, X: 210, Y: 100, W: 290},
			},
		},
		{
			name: "overlap does not cover right edge",
			ops: []Op{
				{Kind: OpLine, X: 0, Y: 100, W: 300},
				{Kind: OpLine, X: 100, Y: 100, W: 300},
			},
		},
		{
			name: "wrong height",
			ops:  []Op{{Kind: OpLine, X: 0, Y: 102, W: 500}},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := &Result{Ops: testCase.ops}
			if got := hasFullWidthSeal(res, 100, 0, 500); got != testCase.want {
				t.Fatalf("full-width coverage = %v, want %v", got, testCase.want)
			}
		})
	}
}
