package layout

import (
	"fmt"
	"testing"
)

//nolint:cyclop // One questionnaire fixture checks row heights, baselines, and painted borders.
func TestCollapsedCellVerticalBordersQuestionnaire(t *testing.T) {
	t.Parallel()

	for _, zoom := range []float64{0.8, 1, 1.27} {
		t.Run(fmt.Sprint(zoom), func(t *testing.T) {
			t.Parallel()

			styles := sheet(t, `body { margin:0 }
				table { border-collapse:collapse; width:300pt }
				td { font:14px sans-serif; padding:0.5rem;
					border:1px solid #dcdcdc; border-left:0; border-right:0;
					vertical-align:top }`)
			res := layoutHTMLZoom(t, `<body><table>
				<tr><td>A<br>B<br>C</td></tr>
				<tr><td>D<br>E<br>F<br>G</td></tr>
				<tr><td>H<br>I<br>J</td></tr>
				</table></body>`, zoom, styles)
			table := findBox(t, res, "table")

			if len(table.children) != 3 {
				t.Fatalf("table children = %d, want 3", len(table.children))
			}

			for row, lines := range []float64{3, 4, 3} {
				cell := table.rows[row][0]
				want := (lines*10.5 + 12 + 0.75) * zoom

				if !near(cell.height, want) || !near(cell.contentH, want) {
					t.Errorf("row %d height = %.3f, measured %.3f, want %.3f",
						row, cell.height, cell.contentH, want)
				}

				if !near(cell.style.BorderTop.Width, 1) || !near(cell.style.BorderTop.PaintWidth, 0.75) {
					t.Error("cell layout changed the shared border declaration")
				}
			}
			wantBaseline := table.rows[0][0].y + (6+0.375+10.5*qtSansAscent/qtSansUnitsPerEm)*zoom

			if got := textOp(t, res, "A").Y; !near(got, wantBaseline) {
				t.Errorf("first baseline = %.3f, want %.3f", got, wantBaseline)
			}

			for _, line := range resLineOps(res) {
				if line.Kind == OpLine && !near(line.Width, 0.75*zoom) {
					t.Errorf("grid width = %.3f, want %.3f", line.Width, 0.75*zoom)
				}
			}
		})
	}
}

func TestCollapsedCellVerticalBordersUseWinningEdge(t *testing.T) {
	t.Parallel()

	styles := sheet(t, `body { margin:0 } table { border-collapse:collapse }
		td { font:12pt sans-serif; line-height:12pt; padding:0; border:0 }
		.upper { border-bottom:1px solid black }
		.lower { border-top:2pt solid black }`)
	res := layoutHTML(t, `<body><table><tr><td class="upper">A</td></tr>
		<tr><td class="lower">B</td></tr></table></body>`, styles)
	table := findBox(t, res, "table")

	for row, want := range [][2]float64{{0, 1}, {1, 0}} {
		cell := table.rows[row][0]
		if cell.collapsedVerticalBorders == nil || *cell.collapsedVerticalBorders != want {
			t.Errorf("row %d insets = %v, want %v", row, cell.collapsedVerticalBorders, want)
		}

		if !near(cell.height, 13) {
			t.Errorf("row %d height = %.3f, want 13", row, cell.height)
		}
	}
}

func TestSeparateCellVerticalBordersUnchanged(t *testing.T) {
	t.Parallel()

	styles := sheet(t, `body { margin:0 } table { border-collapse:separate; border-spacing:0 }
		td { font:12pt sans-serif; line-height:12pt; padding:0; border:1px solid black }`)
	res := layoutHTML(t, `<body><table><tr><td>A</td></tr></table></body>`, styles)
	cell := findBox(t, res, "td")

	if cell.collapsedVerticalBorders != nil || !near(cell.height, 14) {
		t.Errorf("separate borders changed: insets=%v height=%.3f", cell.collapsedVerticalBorders, cell.height)
	}
}

func TestCollapsedBorderConflictUsesConvertedWidths(t *testing.T) {
	t.Parallel()

	// 1px is 0.75pt, so 0.8pt must beat it despite the smaller raw number.
	px := border{Width: 1, PaintWidth: 0.75, Style: solidKeyword}
	pt := border{Width: 0.8, PaintWidth: 0.8, Style: solidKeyword}

	if got := resolveBorderConflict(px, pt); got != pt {
		t.Errorf("winning border = %+v, want %+v", got, pt)
	}
}

func TestCollapsedCellVerticalBordersRowspan(t *testing.T) {
	t.Parallel()

	styles := sheet(t, `body { margin:0 } table { border-collapse:collapse }
		td { font:12pt sans-serif; line-height:12pt; padding:0;
			border-top:2pt solid black; border-bottom:4pt solid black }
		.upper { border-bottom:6pt solid black }
		.lower { border-top:1pt solid black }`)
	res := layoutHTML(t, `<body><table>
		<tr><td rowspan="2">Span</td><td class="upper">A</td></tr>
		<tr><td class="lower">B</td></tr></table></body>`, styles)
	table := findBox(t, res, "table")

	for i, want := range [][2]float64{{1, 2}, {1, 3}, {3, 2}} {
		cell := table.children[i]
		if cell.collapsedVerticalBorders == nil || *cell.collapsedVerticalBorders != want {
			t.Errorf("cell %d insets = %v, want %v", i, cell.collapsedVerticalBorders, want)
		}
	}
}

func TestCollapsedCellVerticalBordersRowGroup(t *testing.T) {
	t.Parallel()

	styles := sheet(t, `body { margin:0 } table { border-collapse:collapse }
		tbody { border-top:3pt solid black }
		td { font:12pt sans-serif; line-height:12pt; padding:0; border-top:1px solid black }`)
	res := layoutHTML(t, `<body><table><tbody><tr><td>A</td></tr></tbody></table></body>`, styles)
	cell := findBox(t, res, "td")

	if cell.collapsedVerticalBorders == nil || !near(cell.collapsedVerticalBorders[0], 1.5) {
		t.Errorf("group border inset = %v, want top 1.5", cell.collapsedVerticalBorders)
	}

	if !near(cell.height, 13.5) {
		t.Errorf("group-bordered row height = %.3f, want 13.5", cell.height)
	}
}

func TestCollapsedCellVerticalBordersColspan(t *testing.T) {
	t.Parallel()

	styles := sheet(t, `body { margin:0 } table { border-collapse:collapse }
		td { font:12pt sans-serif; line-height:12pt; padding:0; border:0 }
		.left { border-bottom:1px solid black }
		.right { border-bottom:4pt solid black }
		.span { border-top:2pt solid black }`)
	res := layoutHTML(t, `<body><table>
		<tr><td class="left">A</td><td class="right">B</td></tr>
		<tr><td colspan="2" class="span">Span</td></tr></table></body>`, styles)
	table := findBox(t, res, "table")

	for i, want := range [][2]float64{{0, 1}, {0, 2}, {2, 0}} {
		cell := table.children[i]
		if cell.collapsedVerticalBorders == nil || *cell.collapsedVerticalBorders != want {
			t.Errorf("cell %d insets = %v, want %v", i, cell.collapsedVerticalBorders, want)
		}
	}
}
