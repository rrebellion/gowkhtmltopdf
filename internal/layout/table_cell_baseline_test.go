package layout

import "testing"

func TestTableCellsAlignInlineBlockLastLineBaselines(t *testing.T) {
	t.Parallel()

	res := layoutHTML(t, `<html><body><table><tr>
	<td><div style="display:inline-block;margin-top:8pt"><span>SHORT</span></div></td>
	<td><div style="display:inline-block"><span>FIRST</span><br><span>LAST</span></div></td>
	</tr></table></body></html>`, sheet(t, `body{margin:0;font-size:10pt} td{vertical-align:baseline}`))

	var cells []*box

	for _, b := range res.boxes {
		if b.node != nil && b.node.Name == "td" {
			cells = append(cells, b)
		}
	}

	if len(cells) != 2 {
		t.Fatalf("found %d table cells, want 2", len(cells))
	}

	baselines := [2]float64{}
	for i, cell := range cells {
		baselines[i] = tableCellContentBaseline(cell)
	}

	if baselines[0] <= 0 || baselines[1] <= 0 {
		t.Fatalf("table cell baselines missing: %.2f, %.2f", baselines[0], baselines[1])
	}

	if !near(baselines[0], baselines[1]) {
		t.Fatalf("table cell baselines = %.2f and %.2f, want row-aligned", baselines[0], baselines[1])
	}
}

func TestTableCellBaselineAlignmentDoesNotMovePositionedDescendantOps(t *testing.T) {
	t.Parallel()

	text := &box{firstBaseline: 10}
	positioned := &box{firstBaseline: 5}
	row := []*box{text, positioned}
	text.style = &ResolvedStyle{VerticalAlign: "baseline"}
	positioned.style = &ResolvedStyle{VerticalAlign: "baseline"}
	text.contentOpStart, text.contentOpEnd = 0, 0
	positioned.contentOpStart, positioned.contentOpEnd = 1, 1
	eng := engine{ops: []Op{
		{Kind: OpText, Y: 10},
		{Kind: OpImage, Y: 5, Positioned: true},
	}}

	eng.alignTableRowCellBaselines(row)

	if !near(eng.ops[0].Y, 10) {
		t.Fatalf("row baseline text Y = %.2f, want 10", eng.ops[0].Y)
	}

	if !near(eng.ops[1].Y, 5) {
		t.Fatalf("positioned descendant Y = %.2f, want unchanged 5", eng.ops[1].Y)
	}
}
