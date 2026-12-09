package fixturetests

import "testing"

// TestOutputFixture38FloatInsideTD checks the floated cell labels and the
// neighboring top-aligned text.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture38FloatInsideTD(t *testing.T) {
	committed := readCommittedOps(t, "fixture-38-float-inside-td.pdf")
	fresh := freshOps(t, "fixture-38-float-inside-td.html")

	assertPageOpsMatch(t, committed, fresh)

	blue := [3]float64{26.0 / 255, 61.0 / 255, 109.0 / 255}
	dark := [3]float64{34.0 / 255, 34.0 / 255, 34.0 / 255}

	assertOpsTextRun(t, committed, 1, "Float-inside-td quality sample", 28.346, 804.567, 11.2, "LiberationSans-Bold", blue)
	assertOpsTextRun(t, committed, 1, "FLOAT-TABLE-CLEARS-BELOW", 329.366, 794.17, 8, "LiberationSans-Bold", blue)
	assertOpsTextRun(t, committed, 1, "FLOAT-INSIDE-TD-CLEAR", 194.162, 729.988, 8, "LiberationSans-Bold", blue)
	assertOpsTextRun(
		t,
		committed,
		1,
		"vertical-align:top so row packing stays report-friendly.",
		319.34,
		753.532,
		8,
		"LiberationSans-Regular",
		dark,
	)

	assertFixtureOpsShape(t, committed, 1, 20, 7, 2, 0, [4]float64{0, 0, 595, 842})
}
