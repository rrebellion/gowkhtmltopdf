package layout

import (
	"math"
	"testing"
)

func TestStatementSpanColumnsDoNotWidenEmptyColumn(t *testing.T) {
	t.Parallel()
	maxWidths := []float64{180, 270, 0}
	minWidths := []float64{100, 150, 0}
	cell := &box{contentW: 600, contentMin: 300}
	distributeSpanColumns(cell, tcell{col: 1, cSpan: 2}, maxWidths, minWidths, 3)

	if maxWidths[2] != 0 || minWidths[2] != 0 {
		t.Errorf("empty trailing column gained width: max=%v min=%v", maxWidths, minWidths)
	}

	if math.Abs(maxWidths[1]-600) > .01 || math.Abs(minWidths[1]-300) > .01 {
		t.Errorf("span constraint not satisfied: max=%v min=%v", maxWidths, minWidths)
	}
}

func TestStatementColumnSurplusIsNotAllocatedTwice(t *testing.T) {
	t.Parallel()
	widths := []float64{180, 270, 0}
	spreadRemainderOverHinted(widths, []float64{30, 40, -1}, 70, 3)

	if widths[0] != 210 || widths[1] != 310 || widths[2] != 0 {
		t.Errorf("column widths=%v, want [210 310 0]", widths)
	}
}

func TestStatementRowspanKeepsSignatureRowHeight(t *testing.T) {
	t.Parallel()
	table := &box{children: []*box{
		{kind: boxKindCell, row: 0, rowSpan: 2, contentH: 160},
	}}
	heights := []float64{60, 12}
	growRowspanRows(table, 2, heights, 0)

	if heights[0] != 60 || heights[1] != 100 {
		t.Errorf("row heights=%v, want [60 100]", heights)
	}
}

func TestRowspanGrowthUsesEndingRowOrder(t *testing.T) {
	t.Parallel()
	table := &box{children: []*box{
		{kind: boxKindCell, row: 0, rowSpan: 3, contentH: 250},
		{kind: boxKindCell, row: 0, rowSpan: 2, contentH: 200},
	}}
	heights := []float64{30, 30, 30}
	growRowspanRows(table, 3, heights, 0)
	want := []float64{30, 170, 50}

	for i := range heights {
		if heights[i] != want[i] {
			t.Fatalf("row heights=%v, want %v", heights, want)
		}
	}
}

func TestStatementZeroPixelBorders(t *testing.T) {
	t.Parallel()

	for _, zero := range []string{"0", "0px", "0pt", "0.0px", "0em"} {
		t.Run(zero, func(t *testing.T) {
			t.Parallel()

			res := layoutHTML(t, `<table><tr><td>A</td><td>B</td></tr></table>`, sheet(t, `
table { border-collapse:collapse }
td { border:1px solid black; border-left:`+zero+`; border-right:`+zero+`; border-color:#dcdcdc }
`))
			horizontal := 0

			for _, op := range resLineOps(res) {
				if op.Kind == OpLine && op.W == 0 && op.H > 0 {
					t.Errorf("unexpected vertical border at x=%g y=%g height=%g", op.X, op.Y, op.H)
				}

				if op.Kind == OpLine && op.W > 0 && op.H == 0 {
					horizontal++
				}
			}

			if horizontal == 0 {
				t.Fatal("declared horizontal borders are missing")
			}
		})
	}
}
